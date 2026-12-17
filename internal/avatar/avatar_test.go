// SPDX-License-Identifier: AGPL-3.0-or-later

package avatar

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// fill paints an image of w by h with the colour paint picks for each pixel.
func fill(w, h int, paint func(x, y int) color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetNRGBA(x, y, paint(x, y))
		}
	}
	return img
}

func solid(c color.NRGBA) func(int, int) color.NRGBA {
	return func(int, int) color.NRGBA { return c }
}

var (
	red   = color.NRGBA{R: 255, A: 255}
	green = color.NRGBA{G: 255, A: 255}
	blue  = color.NRGBA{B: 255, A: 255}
)

func encodePNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func encodeJPEG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// withEXIF inserts an APP1 EXIF segment after a JPEG's SOI, carrying an
// orientation and an extra ASCII value standing in for a GPS position.
func withEXIF(t *testing.T, jpg []byte, orientation uint16, extra string) []byte {
	t.Helper()
	var tiff bytes.Buffer
	tiff.WriteString("MM\x00*")
	_ = binary.Write(&tiff, binary.BigEndian, uint32(8))
	_ = binary.Write(&tiff, binary.BigEndian, uint16(2))
	_ = binary.Write(&tiff, binary.BigEndian, []uint16{0x0112, 3})
	_ = binary.Write(&tiff, binary.BigEndian, uint32(1))
	_ = binary.Write(&tiff, binary.BigEndian, []uint16{orientation, 0})
	_ = binary.Write(&tiff, binary.BigEndian, []uint16{0x010E, 2})
	_ = binary.Write(&tiff, binary.BigEndian, uint32(len(extra)+1))
	_ = binary.Write(&tiff, binary.BigEndian, uint32(8+2+2*12+4))
	_ = binary.Write(&tiff, binary.BigEndian, uint32(0))
	tiff.WriteString(extra + "\x00")
	body := append([]byte("Exif\x00\x00"), tiff.Bytes()...)
	seg := []byte{0xFF, markerAPP1, 0, 0}
	binary.BigEndian.PutUint16(seg[2:], uint16(len(body)+2))
	out := append([]byte{}, jpg[:2]...)
	out = append(out, seg...)
	out = append(out, body...)
	return append(out, jpg[2:]...)
}

// pngChunk frames one PNG chunk with its length and CRC.
func pngChunk(typ string, data []byte) []byte {
	out := make([]byte, 8, 12+len(data))
	binary.BigEndian.PutUint32(out, uint32(len(data)))
	copy(out[4:], typ)
	out = append(out, data...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(out[4:]))
}

// declaredPNG is a well-formed PNG whose header declares w by h pixels while
// its data holds a single row, so only a full decode would notice.
func declaredPNG(t *testing.T, w, h uint32) []byte {
	t.Helper()
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr, w)
	binary.BigEndian.PutUint32(ihdr[4:], h)
	ihdr[8], ihdr[9] = 8, 6
	var z bytes.Buffer
	zw := zlib.NewWriter(&z)
	_, _ = zw.Write(make([]byte, 1+4*16))
	_ = zw.Close()
	out := append([]byte{}, pngSignature...)
	out = append(out, pngChunk("IHDR", ihdr)...)
	out = append(out, pngChunk("IDAT", z.Bytes())...)
	return append(out, pngChunk("IEND", nil)...)
}

// declaredJPEG rewrites the frame header of a real JPEG to declare w by h.
func declaredJPEG(t *testing.T, w, h uint16) []byte {
	t.Helper()
	jpg := encodeJPEG(t, fill(8, 8, solid(red)))
	i := bytes.Index(jpg, []byte{0xFF, 0xC0})
	if i < 0 {
		t.Fatal("no baseline frame header in the encoded JPEG")
	}
	binary.BigEndian.PutUint16(jpg[i+5:], h)
	binary.BigEndian.PutUint16(jpg[i+7:], w)
	return jpg
}

// stored decodes a normalised picture and checks the shape every one has.
func stored(t *testing.T, img core.AvatarImage) image.Image {
	t.Helper()
	if img.ContentType != "image/png" {
		t.Fatalf("content type %q, want image/png", img.ContentType)
	}
	if img.Digest != core.AvatarDigest(img.Data) {
		t.Fatalf("digest %q does not fingerprint the stored bytes", img.Digest)
	}
	cfgFormat, err := png.Decode(bytes.NewReader(img.Data))
	if err != nil {
		t.Fatalf("stored bytes are not a PNG: %v", err)
	}
	if b := cfgFormat.Bounds(); b.Dx() != core.AvatarSide || b.Dy() != core.AvatarSide {
		t.Fatalf("stored picture is %dx%d, want %dx%d", b.Dx(), b.Dy(), core.AvatarSide, core.AvatarSide)
	}
	return cfgFormat
}

// near reports whether a pixel is within a JPEG's rounding of a colour.
func near(c color.Color, want color.NRGBA) bool {
	got := color.NRGBAModel.Convert(c).(color.NRGBA)
	d := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
	return d(got.R, want.R) < 40 && d(got.G, want.G) < 40 && d(got.B, want.B) < 40 && d(got.A, want.A) < 40
}

func TestNormalizeReencodesEveryAcceptedFormat(t *testing.T) {
	cases := []struct {
		name string
		file core.AvatarFile
	}{
		{"png", core.AvatarFile{Name: "me.png", Data: encodePNG(t, fill(300, 200, solid(green)))}},
		{"jpeg", core.AvatarFile{Name: "me.jpg", ContentType: "image/jpeg", Data: encodeJPEG(t, fill(200, 300, solid(green)))}},
		{"progressive jpeg", core.AvatarFile{Name: "p.jpeg", Data: fixture(t, "progressive.jpg")}},
		{"jpeg with restart markers", core.AvatarFile{Name: "r.jpg", Data: fixture(t, "restart.jpg")}},
		{"lossy webp", core.AvatarFile{Name: "me.webp", ContentType: "image/webp", Data: fixture(t, "lossy.webp")}},
		{"lossless webp with alpha", core.AvatarFile{Data: fixture(t, "alpha.webp")}},
		{"tiny png scaled up", core.AvatarFile{Data: encodePNG(t, fill(16, 16, solid(green)))}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Normalize(tc.file)
			if err != nil {
				t.Fatalf("Normalize: %v", err)
			}
			stored(t, got)
			if bytes.Equal(got.Data, tc.file.Data) {
				t.Fatal("the upload was stored as sent rather than re-encoded")
			}
		})
	}
}

func TestNormalizeKeepsTheCentreSquare(t *testing.T) {
	stripes := fill(300, 100, func(x, _ int) color.NRGBA {
		switch {
		case x < 100:
			return red
		case x < 200:
			return green
		default:
			return blue
		}
	})
	got, err := Normalize(core.AvatarFile{Data: encodePNG(t, stripes)})
	if err != nil {
		t.Fatal(err)
	}
	img := stored(t, got)
	for _, p := range []image.Point{{2, 64}, {64, 64}, {125, 64}} {
		if !near(img.At(p.X, p.Y), green) {
			t.Errorf("pixel %v is %v; the centre square is all green", p, img.At(p.X, p.Y))
		}
	}
}

func TestNormalizeKeepsTransparency(t *testing.T) {
	got, err := Normalize(core.AvatarFile{Data: fixture(t, "alpha.webp")})
	if err != nil {
		t.Fatal(err)
	}
	img := stored(t, got)
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Errorf("corner alpha %d; a transparent corner stays transparent", a)
	}
	if !near(img.At(64, 64), color.NRGBA{G: 0xaa, A: 255}) {
		t.Errorf("centre %v; want the opaque green circle", img.At(64, 64))
	}
}

func TestNormalizeTurnsAJPEGUprightByItsOrientation(t *testing.T) {
	halves := fill(64, 64, func(_, y int) color.NRGBA {
		if y < 32 {
			return red
		}
		return blue
	})
	cases := []struct {
		orientation       uint16
		left, right, top  color.NRGBA
		bottom            color.NRGBA
		checkLeftAndRight bool
	}{
		{orientation: 1, top: red, bottom: blue},
		{orientation: 3, top: blue, bottom: red},
		{orientation: 6, left: blue, right: red, checkLeftAndRight: true},
		{orientation: 8, left: red, right: blue, checkLeftAndRight: true},
	}
	for _, tc := range cases {
		jpg := withEXIF(t, encodeJPEG(t, halves), tc.orientation, "x")
		got, err := Normalize(core.AvatarFile{Data: jpg})
		if err != nil {
			t.Fatalf("orientation %d: %v", tc.orientation, err)
		}
		img := stored(t, got)
		if tc.checkLeftAndRight {
			if !near(img.At(10, 64), tc.left) || !near(img.At(117, 64), tc.right) {
				t.Errorf("orientation %d: left %v right %v, want %v and %v",
					tc.orientation, img.At(10, 64), img.At(117, 64), tc.left, tc.right)
			}
			continue
		}
		if !near(img.At(64, 10), tc.top) || !near(img.At(64, 117), tc.bottom) {
			t.Errorf("orientation %d: top %v bottom %v, want %v and %v",
				tc.orientation, img.At(64, 10), img.At(64, 117), tc.top, tc.bottom)
		}
	}
}

func TestOrientCoversEveryEXIFValue(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	src.SetRGBA(0, 0, color.RGBA{R: 1, A: 255})
	src.SetRGBA(1, 0, color.RGBA{R: 2, A: 255})
	src.SetRGBA(0, 1, color.RGBA{R: 3, A: 255})
	src.SetRGBA(1, 1, color.RGBA{R: 4, A: 255})
	want := map[int][4]uint8{
		1: {1, 2, 3, 4}, 2: {2, 1, 4, 3}, 3: {4, 3, 2, 1}, 4: {3, 4, 1, 2},
		5: {1, 3, 2, 4}, 6: {3, 1, 4, 2}, 7: {4, 2, 3, 1}, 8: {2, 4, 1, 3}, 0: {1, 2, 3, 4}, 9: {1, 2, 3, 4},
	}
	for o, w := range want {
		got := orient(src, o)
		have := [4]uint8{got.RGBAAt(0, 0).R, got.RGBAAt(1, 0).R, got.RGBAAt(0, 1).R, got.RGBAAt(1, 1).R}
		if have != w {
			t.Errorf("orientation %d: %v, want %v", o, have, w)
		}
	}
}

func TestNormalizeDropsEXIFAndEveryOtherChunk(t *testing.T) {
	const secret = "GPS 42.6977N 23.3219E"
	jpg := withEXIF(t, encodeJPEG(t, fill(300, 200, solid(green))), 1, secret)
	if !bytes.Contains(jpg, []byte(secret)) || !bytes.Contains(jpg, []byte("Exif")) {
		t.Fatal("the fixture does not carry the EXIF it is meant to test")
	}
	got, err := Normalize(core.AvatarFile{Name: "photo.jpg", Data: jpg})
	if err != nil {
		t.Fatal(err)
	}
	stored(t, got)
	if bytes.Contains(got.Data, []byte(secret)) || bytes.Contains(got.Data, []byte("Exif")) {
		t.Fatal("the stored picture still carries the upload's EXIF")
	}
	var chunks []string
	for i := len(pngSignature); i+8 <= len(got.Data); {
		n := int(binary.BigEndian.Uint32(got.Data[i:]))
		chunks = append(chunks, string(got.Data[i+4:i+8]))
		i += 12 + n
	}
	for _, c := range chunks {
		if c != "IHDR" && c != "IDAT" && c != "IEND" {
			t.Errorf("stored picture carries a %s chunk; only IHDR, IDAT and IEND are written", c)
		}
	}
}

// refused runs Normalize and returns its refusal, failing unless it is an
// invalid input placed on the picture's field.
func refused(t *testing.T, f core.AvatarFile) string {
	t.Helper()
	_, err := Normalize(f)
	if err == nil {
		t.Fatal("Normalize accepted it")
	}
	if !core.IsKind(err, core.KindInvalid) {
		t.Fatalf("refusal %v is not invalid input", err)
	}
	var ce *core.Error
	if !errors.As(err, &ce) || ce.Details[core.DetailField] != core.AvatarField {
		t.Fatalf("refusal %v is not placed on the %q field", err, core.AvatarField)
	}
	return err.Error()
}

func TestNormalizeRefusesOverTheByteLimit(t *testing.T) {
	data := encodePNG(t, fill(8, 8, solid(red)))
	data = append(data, make([]byte, core.MaxAvatarBytes+1-len(data))...)
	msg := refused(t, core.AvatarFile{Data: data})
	if !strings.Contains(msg, "the limit is 1 MiB") {
		t.Fatalf("refusal %q does not name the 1 MiB limit", msg)
	}
	if got := refused(t, core.AvatarFile{}); !strings.Contains(got, "empty") {
		t.Fatalf("an empty upload is refused with %q", got)
	}
}

func TestNormalizeRefusesAHugeDeclaredCanvasWithoutDecoding(t *testing.T) {
	cases := []struct {
		name string
		data []byte
	}{
		{"png 20000 square", declaredPNG(t, 20000, 20000)},
		{"png too wide", declaredPNG(t, 4097, 16)},
		{"jpeg 20000 square", declaredJPEG(t, 20000, 20000)},
		{"jpeg too tall", declaredJPEG(t, 16, 4097)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			msg := refused(t, core.AvatarFile{Data: tc.data})
			runtime.ReadMemStats(&after)
			if !strings.Contains(msg, "the limit is 4096 on each side") {
				t.Fatalf("refusal %q does not name the pixel limit", msg)
			}
			if grew := after.TotalAlloc - before.TotalAlloc; grew > 4<<20 {
				t.Fatalf("refusing allocated %d bytes; the canvas was decoded", grew)
			}
		})
	}
	if _, err := Normalize(core.AvatarFile{Data: encodePNG(t, fill(core.MaxAvatarDimension, 4, solid(red)))}); err != nil {
		t.Fatalf("a picture exactly at the limit is refused: %v", err)
	}
}

func TestNormalizeRefusesWhatIsNotAnAcceptedImage(t *testing.T) {
	var gifData bytes.Buffer
	if err := gif.Encode(&gifData, fill(4, 4, solid(red)), nil); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{
		"html":  []byte("<!doctype html><script>alert(1)</script>"),
		"svg":   []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`),
		"gif":   gifData.Bytes(),
		"text":  []byte("just some notes"),
		"zip":   []byte("PK\x03\x04rest of an archive"),
		"riff":  []byte("RIFF\x04\x00\x00\x00WAVE"),
		"bmp":   []byte("BM\x00\x00\x00\x00"),
		"short": {0x89, 'P'},
	} {
		t.Run(name, func(t *testing.T) {
			if msg := refused(t, core.AvatarFile{Data: data}); !strings.Contains(msg, "not a PNG, JPEG or WebP image") {
				t.Fatalf("refusal %q", msg)
			}
		})
	}
}

func TestNormalizeRefusesDataAfterTheImage(t *testing.T) {
	zipTail := []byte("PK\x03\x04\x14\x00\x00\x00payload.html<script>alert(1)</script>")
	pngData := encodePNG(t, fill(32, 32, solid(green)))
	jpgData := encodeJPEG(t, fill(32, 32, solid(green)))
	webpData := fixture(t, "lossy.webp")
	for name, data := range map[string][]byte{
		"png and a zip":       append(append([]byte{}, pngData...), zipTail...),
		"jpeg and html":       append(append([]byte{}, jpgData...), []byte("<html><script>alert(1)</script>")...),
		"webp and a zip":      append(append([]byte{}, webpData...), zipTail...),
		"jpeg and a jpeg":     append(append([]byte{}, jpgData...), jpgData...),
		"png and a stray end": append(append([]byte{}, pngData...), 0),
	} {
		t.Run(name, func(t *testing.T) {
			if msg := refused(t, core.AvatarFile{Data: data}); !strings.Contains(msg, "data after the") {
				t.Fatalf("refusal %q does not name the trailing data", msg)
			}
		})
	}
}

func TestNormalizeRefusesATruncatedImage(t *testing.T) {
	pngData := encodePNG(t, fill(32, 32, solid(green)))
	jpgData := encodeJPEG(t, fill(32, 32, solid(green)))
	webpData := fixture(t, "lossy.webp")
	for name, data := range map[string][]byte{
		"png":  pngData[:len(pngData)-6],
		"jpeg": jpgData[:len(jpgData)/2],
		"webp": webpData[:len(webpData)-8],
	} {
		t.Run(name, func(t *testing.T) {
			if msg := refused(t, core.AvatarFile{Data: data}); !strings.Contains(msg, "not a complete") {
				t.Fatalf("refusal %q", msg)
			}
		})
	}
}

func TestNormalizeRefusesANameOrTypeThatDisagreesWithTheBytes(t *testing.T) {
	pngData := encodePNG(t, fill(8, 8, solid(red)))
	jpgData := encodeJPEG(t, fill(8, 8, solid(red)))
	refusals := []struct {
		name string
		file core.AvatarFile
		want string
	}{
		{"png named jpg", core.AvatarFile{Name: "photo.jpg", Data: pngData}, "is a PNG image but is named as JPEG"},
		{"jpeg named webp", core.AvatarFile{Name: "photo.webp", Data: jpgData}, "is a JPEG image but is named as WebP"},
		{"png named html", core.AvatarFile{Name: "page.html", Data: pngData}, "must end in .png, .jpg, .jpeg or .webp"},
		{"png named gif", core.AvatarFile{Name: "a.gif", Data: pngData}, "must end in .png"},
		{"png named svg in a path", core.AvatarFile{Name: `C:\pics\a.svg`, Data: pngData}, `name "a.svg"`},
		{"png declared jpeg", core.AvatarFile{ContentType: "image/jpeg", Data: pngData}, "is a PNG image but is declared as JPEG"},
		{"png declared html", core.AvatarFile{ContentType: "text/html", Data: pngData}, "declared as text/html"},
		{"png declared svg", core.AvatarFile{ContentType: "image/svg+xml", Data: pngData}, "declared as image/svg+xml"},
		{"unreadable type", core.AvatarFile{ContentType: "image/", Data: pngData}, "could not be read"},
	}
	for _, tc := range refusals {
		t.Run(tc.name, func(t *testing.T) {
			if msg := refused(t, tc.file); !strings.Contains(msg, tc.want) {
				t.Fatalf("refusal %q, want it to say %q", msg, tc.want)
			}
		})
	}
	accepted := []core.AvatarFile{
		{Name: "PHOTO.PNG", Data: pngData},
		{Name: "/home/me/photo.png", ContentType: "image/png; charset=binary", Data: pngData},
		{Name: `C:\pics\photo.jpeg`, ContentType: "image/pjpeg", Data: jpgData},
		{Name: "photo", ContentType: "application/octet-stream", Data: jpgData},
		{Name: "photo.jfif.jpg", Data: jpgData},
	}
	for _, f := range accepted {
		if _, err := Normalize(f); err != nil {
			t.Errorf("name %q type %q refused: %v", f.Name, f.ContentType, err)
		}
	}
}

func TestNormalizeRefusesAnImageItCannotDecode(t *testing.T) {
	broken := declaredPNG(t, 64, 64)
	if msg := refused(t, core.AvatarFile{Data: broken}); !strings.Contains(msg, "could not be read as a PNG image") {
		t.Fatalf("refusal %q", msg)
	}
	zero := declaredPNG(t, 0, 0)
	if msg := refused(t, core.AvatarFile{Data: zero}); !strings.Contains(msg, "could not be read") && !strings.Contains(msg, "no pixels") {
		t.Fatalf("refusal %q", msg)
	}
}

func TestTIFFOrientation(t *testing.T) {
	little := []byte{'I', 'I', '*', 0, 8, 0, 0, 0, 1, 0, 0x12, 0x01, 3, 0, 1, 0, 0, 0, 6, 0, 0, 0}
	big := []byte{'M', 'M', 0, '*', 0, 0, 0, 8, 0, 1, 0x01, 0x12, 0, 3, 0, 0, 0, 1, 0, 8, 0, 0}
	cases := map[string]struct {
		tiff []byte
		want int
	}{
		"little endian":      {little, 6},
		"big endian":         {big, 8},
		"short":              {[]byte("II*"), 1},
		"not tiff":           {[]byte("XXXXXXXXXXXX"), 1},
		"ifd past the end":   {[]byte{'I', 'I', '*', 0, 0xFF, 0, 0, 0}, 1},
		"entries cut short":  {little[:14], 1},
		"out of range value": {[]byte{'I', 'I', '*', 0, 8, 0, 0, 0, 1, 0, 0x12, 0x01, 3, 0, 1, 0, 0, 0, 9, 0, 0, 0}, 1},
		"wrong type":         {[]byte{'I', 'I', '*', 0, 8, 0, 0, 0, 1, 0, 0x12, 0x01, 4, 0, 1, 0, 0, 0, 6, 0, 0, 0}, 1},
	}
	for name, tc := range cases {
		if got := tiffOrientation(tc.tiff); got != tc.want {
			t.Errorf("%s: %d, want %d", name, got, tc.want)
		}
	}
}
