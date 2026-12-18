// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// auditCall is one audit entry the service's source writes, with the action
// and subject type it names when they are literal or constant.
type auditCall struct {
	action, subject, at string
}

// readAuditCalls parses this package's source for every m.Record and m.Audit
// call, resolving string constants declared anywhere in the package, and
// returns those calls and every constant whose name starts with audit.
func readAuditCalls(t *testing.T) ([]auditCall, map[string]string) {
	t.Helper()
	fset := token.NewFileSet()
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("listing the service package: %v", err)
	}
	consts := map[string]string{}
	var files []*ast.File
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", name, err)
		}
		files = append(files, f)
		ast.Inspect(f, func(n ast.Node) bool {
			spec, ok := n.(*ast.ValueSpec)
			if !ok {
				return true
			}
			for i, name := range spec.Names {
				if i >= len(spec.Values) {
					continue
				}
				if lit, ok := spec.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
					consts[name.Name], _ = strconv.Unquote(lit.Value)
				}
			}
			return true
		})
	}
	value := func(e ast.Expr) string {
		switch v := e.(type) {
		case *ast.BasicLit:
			s, _ := strconv.Unquote(v.Value)
			return s
		case *ast.Ident:
			return consts[v.Name]
		}
		return ""
	}
	var calls []auditCall
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			switch {
			case sel.Sel.Name == "Record" && len(call.Args) == 8:
				calls = append(calls, auditCall{value(call.Args[0]), value(call.Args[2]), fset.Position(call.Pos()).String()})
			case sel.Sel.Name == "Audit" && len(call.Args) == 5:
				calls = append(calls, auditCall{value(call.Args[0]), value(call.Args[1]), fset.Position(call.Pos()).String()})
			}
			return true
		})
	}
	named := map[string]string{}
	for name, v := range consts {
		if strings.HasPrefix(name, "audit") && strings.Contains(v, ".") {
			named[name] = v
		}
	}
	return calls, named
}

// The audit vocabulary in core is what every picker, the CLI's completion and
// GET /audit/facets offer, so a kind or an action the service writes and the
// vocabulary leaves out is one nobody can filter for.
func TestTheAuditVocabularyHoldsEverythingTheServiceWrites(t *testing.T) {
	calls, named := readAuditCalls(t)
	if len(calls) < 100 {
		t.Fatalf("found only %d audit calls; the scan is reading the wrong thing", len(calls))
	}
	var everyAction []string
	for _, k := range core.AuditKinds() {
		everyAction = append(everyAction, k.Actions...)
	}
	for _, c := range calls {
		if c.subject == "" {
			continue
		}
		kind, ok := core.AuditKindOf(c.subject)
		if !ok {
			t.Errorf("%s records subject type %q, which core.AuditKinds does not list", c.at, c.subject)
			continue
		}
		if c.action != "" && !slices.Contains(kind.Actions, c.action) {
			t.Errorf("%s records %q on %q, which its kind's actions do not list", c.at, c.action, c.subject)
		}
	}
	for name, action := range named {
		if !slices.Contains(everyAction, action) {
			t.Errorf("the constant %s = %q is in no kind's actions", name, action)
		}
	}
}
