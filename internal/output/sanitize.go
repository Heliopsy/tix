// SPDX-License-Identifier: AGPL-3.0-or-later

package output

import (
	"fmt"
	"reflect"
	"strings"
	"unicode/utf8"
)

// Sanitize makes a value somebody else wrote safe to print on a terminal, on
// one line. A newline becomes a space, so a title cannot start a row of its
// own, and every other control character but a tab, a carriage return
// included, is written out as an escape a person can read, so a title cannot
// move the cursor, retitle the window, clear the screen or write the
// clipboard. Machine formats never pass through it: JSON,
// YAML, NDJSON and CSV carry the text as it was stored.
func Sanitize(s string) string { return sanitize(s, false) }

// SanitizeText is Sanitize for text that may run over several lines, such as
// an error message: newlines are kept.
func SanitizeText(s string) string { return sanitize(s, true) }

func sanitize(s string, keepNewlines bool) string {
	if clean(s, keepNewlines) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 8)
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			fmt.Fprintf(&b, `\x%02x`, s[i])
		case r == '\t', r == '\n' && keepNewlines:
			b.WriteRune(r)
		case r == '\n':
			b.WriteByte(' ')
		case r == '\r':
			b.WriteString(`\r`)
		case r < 0x20, r == 0x7f:
			fmt.Fprintf(&b, `\x%02x`, r)
		case r >= 0x80 && r <= 0x9f:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	return b.String()
}

// clean reports whether s holds nothing sanitize would change, so the common
// case allocates nothing.
func clean(s string, keepNewlines bool) bool {
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			return false
		case r == '\t', r == '\n' && keepNewlines:
		case r < 0x20, r == 0x7f, r >= 0x80 && r <= 0x9f:
			return false
		}
		i += size
	}
	return true
}

// maxScrubDepth bounds the walk, so a value that refers to itself cannot
// recurse forever. Domain values are a few levels deep.
const maxScrubDepth = 32

// ForDisplay returns a copy of v with every string in it passed through
// Sanitize, for a renderer that writes to a terminal. v itself is not changed,
// and the copy has the same types, so a renderer switching on them still
// recognises it.
func ForDisplay[T any](v T) T { return forDisplay(v, false) }

// ForDisplayText is ForDisplay for a renderer that draws text over several
// lines, such as the terminal interface: newlines are kept.
func ForDisplayText[T any](v T) T { return forDisplay(v, true) }

func forDisplay[T any](v T, keepNewlines bool) T {
	rv := reflect.ValueOf(&v).Elem()
	out, ok := scrub(rv, keepNewlines, 0).Interface().(T)
	if !ok {
		return v
	}
	return out
}

// scrub returns a sanitized copy of v. A value it cannot copy, an unexported
// field among them, is returned as it was.
func scrub(v reflect.Value, keepNewlines bool, depth int) reflect.Value {
	if depth > maxScrubDepth || !v.IsValid() {
		return v
	}
	t := v.Type()
	switch v.Kind() {
	case reflect.String:
		s := v.String()
		if c := sanitize(s, keepNewlines); c != s {
			return reflect.ValueOf(c).Convert(t)
		}
		return v
	case reflect.Pointer:
		if v.IsNil() {
			return v
		}
		n := reflect.New(t.Elem())
		n.Elem().Set(scrub(v.Elem(), keepNewlines, depth+1))
		return n
	case reflect.Interface:
		if v.IsNil() {
			return v
		}
		n := reflect.New(t).Elem()
		n.Set(scrub(v.Elem(), keepNewlines, depth+1))
		return n
	case reflect.Struct:
		n := reflect.New(t).Elem()
		n.Set(v)
		for i := 0; i < t.NumField(); i++ {
			if f := n.Field(i); f.CanSet() {
				f.Set(scrub(v.Field(i), keepNewlines, depth+1))
			}
		}
		return n
	case reflect.Slice:
		if v.IsNil() || t.Elem().Kind() == reflect.Uint8 {
			return v
		}
		n := reflect.MakeSlice(t, v.Len(), v.Len())
		for i := 0; i < v.Len(); i++ {
			n.Index(i).Set(scrub(v.Index(i), keepNewlines, depth+1))
		}
		return n
	case reflect.Array:
		n := reflect.New(t).Elem()
		for i := 0; i < v.Len(); i++ {
			n.Index(i).Set(scrub(v.Index(i), keepNewlines, depth+1))
		}
		return n
	case reflect.Map:
		if v.IsNil() {
			return v
		}
		n := reflect.MakeMapWithSize(t, v.Len())
		iter := v.MapRange()
		for iter.Next() {
			n.SetMapIndex(scrub(iter.Key(), keepNewlines, depth+1), scrub(iter.Value(), keepNewlines, depth+1))
		}
		return n
	default:
		return v
	}
}
