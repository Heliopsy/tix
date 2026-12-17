// SPDX-License-Identifier: AGPL-3.0-or-later

package avatar

import (
	"bytes"
	"encoding/binary"

	"github.com/heliopsy/tix/internal/core"
)

// pngSignature opens every PNG file.
var pngSignature = []byte("\x89PNG\r\n\x1a\n")

// JPEG markers the walk distinguishes.
const (
	markerEOI  = 0xD9
	markerSOS  = 0xDA
	markerAPP1 = 0xE1
	markerTEM  = 0x01
	markerRST0 = 0xD0
	markerRST7 = 0xD7
)

// wholeFile refuses a picture that is cut short or carries bytes after the
// image's own end, which is where a polyglot keeps its second document.
func wholeFile(kind format, data []byte) error {
	var (
		end int
		ok  bool
	)
	switch kind {
	case formatPNG:
		end, ok = pngEnd(data)
	case formatJPEG:
		end, ok = jpegEnd(data)
	default:
		end, ok = webpEnd(data)
	}
	switch {
	case !ok:
		return core.InvalidAvatar("the picture is not a complete %s image", kind)
	case end < len(data):
		return core.InvalidAvatar("the picture carries %d bytes of data after the %s image; upload the image alone",
			len(data)-end, kind)
	}
	return nil
}

// pngEnd walks the chunks to the end of IEND.
func pngEnd(data []byte) (int, bool) {
	i := len(pngSignature)
	for {
		if i+8 > len(data) {
			return 0, false
		}
		n := int64(binary.BigEndian.Uint32(data[i:]))
		end := int64(i) + 12 + n
		if n > 1<<31-1 || end > int64(len(data)) {
			return 0, false
		}
		if string(data[i+4:i+8]) == "IEND" {
			return int(end), true
		}
		i = int(end)
	}
}

// jpegEnd walks the segments and the entropy-coded scans to the end of the
// EOI marker that closes them.
func jpegEnd(data []byte) (int, bool) {
	i := 2
	for {
		marker, next, ok := jpegMarker(data, i)
		if !ok {
			return 0, false
		}
		i = next
		if marker == markerEOI {
			return i, true
		}
		if marker == markerTEM || (marker >= markerRST0 && marker <= markerRST7) {
			continue
		}
		seg, ok := jpegSegment(data, i)
		if !ok {
			return 0, false
		}
		i += seg
		if marker == markerSOS {
			if i, ok = jpegScanEnd(data, i); !ok {
				return 0, false
			}
		}
	}
}

// jpegMarker reads the marker at i, after any fill bytes, and the offset
// after it.
func jpegMarker(data []byte, i int) (byte, int, bool) {
	if i >= len(data) || data[i] != 0xFF {
		return 0, 0, false
	}
	for i+1 < len(data) && data[i+1] == 0xFF {
		i++
	}
	if i+1 >= len(data) {
		return 0, 0, false
	}
	return data[i+1], i + 2, true
}

// jpegSegment reads the length of the segment starting at i, its length
// field included.
func jpegSegment(data []byte, i int) (int, bool) {
	if i+2 > len(data) {
		return 0, false
	}
	n := int(binary.BigEndian.Uint16(data[i:]))
	if n < 2 || i+n > len(data) {
		return 0, false
	}
	return n, true
}

// jpegScanEnd skips entropy-coded data, stuffed zeros and restart markers
// included, to the next real marker.
func jpegScanEnd(data []byte, i int) (int, bool) {
	for i+1 < len(data) {
		if data[i] != 0xFF {
			i++
			continue
		}
		next := data[i+1]
		if next == 0x00 || (next >= markerRST0 && next <= markerRST7) {
			i += 2
			continue
		}
		return i, true
	}
	return 0, false
}

// webpEnd is the end the RIFF header declares, with its pad byte when the
// file carries one.
func webpEnd(data []byte) (int, bool) {
	if len(data) < 12 {
		return 0, false
	}
	end := 8 + int64(binary.LittleEndian.Uint32(data[4:]))
	if end%2 == 1 && end < int64(len(data)) {
		end++
	}
	if end > int64(len(data)) {
		return 0, false
	}
	return int(end), true
}

// exifHeader opens the APP1 segment that carries EXIF.
var exifHeader = []byte("Exif\x00\x00")

// jpegOrientation reads the EXIF orientation of a JPEG, 1 when it has none.
func jpegOrientation(data []byte) int {
	i := 2
	for {
		marker, next, ok := jpegMarker(data, i)
		if !ok || marker == markerSOS || marker == markerEOI {
			return 1
		}
		i = next
		if marker == markerTEM || (marker >= markerRST0 && marker <= markerRST7) {
			continue
		}
		seg, ok := jpegSegment(data, i)
		if !ok {
			return 1
		}
		if body := data[i+2 : i+seg]; marker == markerAPP1 && bytes.HasPrefix(body, exifHeader) {
			return tiffOrientation(body[len(exifHeader):])
		}
		i += seg
	}
}

// tiffOrientation reads tag 0x0112 from the first IFD of a TIFF header.
func tiffOrientation(t []byte) int {
	if len(t) < 8 {
		return 1
	}
	var order binary.ByteOrder
	switch string(t[:4]) {
	case "II*\x00":
		order = binary.LittleEndian
	case "MM\x00*":
		order = binary.BigEndian
	default:
		return 1
	}
	ifd := int64(order.Uint32(t[4:]))
	if ifd+2 > int64(len(t)) {
		return 1
	}
	count := int64(order.Uint16(t[ifd:]))
	for n := range count {
		at := ifd + 2 + n*12
		if at+12 > int64(len(t)) {
			return 1
		}
		if order.Uint16(t[at:]) == 0x0112 && order.Uint16(t[at+2:]) == 3 {
			if v := int(order.Uint16(t[at+8:])); v >= 1 && v <= 8 {
				return v
			}
			return 1
		}
	}
	return 1
}
