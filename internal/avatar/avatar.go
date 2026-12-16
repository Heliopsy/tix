// SPDX-License-Identifier: AGPL-3.0-or-later

// Package avatar turns an uploaded picture into the one shape tix stores: a
// square PNG of core.AvatarSide pixels, decoded and re-encoded so nothing of
// the upload but its pixels survives.
package avatar

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"mime"
	"path"
	"strings"

	"golang.org/x/image/draw"
	"golang.org/x/image/webp"

	"github.com/heliopsy/tix/internal/core"
)

// format is one of the image formats a picture may be uploaded as.
type format string

// The accepted formats, named as a refusal names them.
const (
	formatPNG  format = "PNG"
	formatJPEG format = "JPEG"
	formatWebP format = "WebP"
)

// extensions maps a file name's extension to the format it names.
var extensions = map[string]format{
	".png": formatPNG, ".jpg": formatJPEG, ".jpeg": formatJPEG, ".webp": formatWebP,
}

// mediaTypes maps a declared content type to the format it names.
var mediaTypes = map[string]format{
	"image/png": formatPNG, "image/jpeg": formatJPEG, "image/jpg": formatJPEG,
	"image/pjpeg": formatJPEG, "image/webp": formatWebP,
}

// decodeSlots bounds how many pictures are decoded at once. A decode may hold
// a canvas of MaxAvatarDimension squared, 64 MiB as RGBA, so a burst of
// uploads must not multiply it.
var decodeSlots = make(chan struct{}, 2)

// Normalize checks an upload and returns the picture to store: the centre
// square of the image, upright, scaled to core.AvatarSide and encoded as PNG.
func Normalize(f core.AvatarFile) (core.AvatarImage, error) {
	kind, err := check(f)
	if err != nil {
		return core.AvatarImage{}, err
	}
	src, err := decode(kind, f.Data)
	if err != nil {
		return core.AvatarImage{}, err
	}
	orientation := 1
	if kind == formatJPEG {
		orientation = jpegOrientation(f.Data)
	}
	out, err := encode(orient(square(src), orientation))
	if err != nil {
		return core.AvatarImage{}, err
	}
	return core.AvatarImage{ContentType: core.AvatarContentType, Digest: core.AvatarDigest(out), Data: out}, nil
}

// check runs every refusal that needs no decode: size, format, the name and
// type agreeing with the bytes, data after the image, and the declared size.
func check(f core.AvatarFile) (format, error) {
	switch {
	case len(f.Data) == 0:
		return "", core.InvalidAvatar("the picture is empty")
	case len(f.Data) > core.MaxAvatarBytes:
		return "", core.InvalidAvatar("the picture is %d bytes; the limit is %s",
			len(f.Data), core.ByteSize(core.MaxAvatarBytes))
	}
	kind, ok := sniff(f.Data)
	if !ok {
		return "", core.InvalidAvatar("the picture is not a PNG, JPEG or WebP image")
	}
	if err := agree(kind, f.Name, f.ContentType); err != nil {
		return "", err
	}
	if err := wholeFile(kind, f.Data); err != nil {
		return "", err
	}
	return kind, checkDimensions(kind, f.Data)
}

// sniff names the format the leading bytes are, and nothing else.
func sniff(data []byte) (format, bool) {
	switch {
	case bytes.HasPrefix(data, pngSignature):
		return formatPNG, true
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}):
		return formatJPEG, true
	case len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return formatWebP, true
	}
	return "", false
}

// agree refuses a file name or declared type naming another format than the
// bytes are, or naming none of the accepted ones.
func agree(kind format, name, contentType string) error {
	if base := path.Base(strings.ReplaceAll(strings.TrimSpace(name), `\`, "/")); base != "." && base != "/" {
		if ext := strings.ToLower(path.Ext(base)); ext != "" {
			named, ok := extensions[ext]
			if !ok {
				return core.InvalidAvatar("the picture's name %q must end in .png, .jpg, .jpeg or .webp", base)
			}
			if named != kind {
				return core.InvalidAvatar("the file is a %s image but is named as %s", kind, named)
			}
		}
	}
	contentType = strings.TrimSpace(contentType)
	if contentType == "" {
		return nil
	}
	media, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return core.InvalidAvatar("the picture's declared type %q could not be read", contentType)
	}
	if media == "application/octet-stream" {
		return nil
	}
	declared, ok := mediaTypes[media]
	if !ok {
		return core.InvalidAvatar("the picture is declared as %s; only image/png, image/jpeg and image/webp are accepted", media)
	}
	if declared != kind {
		return core.InvalidAvatar("the file is a %s image but is declared as %s", kind, declared)
	}
	return nil
}

// checkDimensions reads the width and height the header declares and refuses
// a picture over the limit before any pixel is decoded.
func checkDimensions(kind format, data []byte) error {
	var (
		cfg image.Config
		err error
	)
	r := bytes.NewReader(data)
	switch kind {
	case formatPNG:
		cfg, err = png.DecodeConfig(r)
	case formatJPEG:
		cfg, err = jpeg.DecodeConfig(r)
	default:
		cfg, err = webp.DecodeConfig(r)
	}
	if err != nil {
		return core.InvalidAvatar("the picture could not be read as a %s image", kind)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return core.InvalidAvatar("the picture has no pixels")
	}
	if cfg.Width > core.MaxAvatarDimension || cfg.Height > core.MaxAvatarDimension {
		return core.InvalidAvatar("the picture is %dx%d pixels; the limit is %d on each side",
			cfg.Width, cfg.Height, core.MaxAvatarDimension)
	}
	return nil
}

// decode reads the pixels with the one decoder for the detected format,
// never image.Decode, so no other registered format can be reached.
func decode(kind format, data []byte) (image.Image, error) {
	decodeSlots <- struct{}{}
	defer func() { <-decodeSlots }()
	var (
		img image.Image
		err error
	)
	r := bytes.NewReader(data)
	switch kind {
	case formatPNG:
		img, err = png.Decode(r)
	case formatJPEG:
		img, err = jpeg.Decode(r)
	default:
		img, err = webp.Decode(r)
	}
	if err != nil {
		return nil, core.InvalidAvatar("the picture could not be read as a %s image", kind)
	}
	return img, nil
}

// square scales the centre square of src to core.AvatarSide.
func square(src image.Image) *image.RGBA {
	b := src.Bounds()
	side := min(b.Dx(), b.Dy())
	x0 := b.Min.X + (b.Dx()-side)/2
	y0 := b.Min.Y + (b.Dy()-side)/2
	dst := image.NewRGBA(image.Rect(0, 0, core.AvatarSide, core.AvatarSide))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, image.Rect(x0, y0, x0+side, y0+side), draw.Src, nil)
	return dst
}

// orient turns a square image upright for an EXIF orientation, 1 to 8.
func orient(src *image.RGBA, orientation int) *image.RGBA {
	if orientation < 2 || orientation > 8 {
		return src
	}
	n := src.Bounds().Dx()
	last := n - 1
	dst := image.NewRGBA(src.Bounds())
	for y := range n {
		for x := range n {
			var sx, sy int
			switch orientation {
			case 2:
				sx, sy = last-x, y
			case 3:
				sx, sy = last-x, last-y
			case 4:
				sx, sy = x, last-y
			case 5:
				sx, sy = y, x
			case 6:
				sx, sy = y, last-x
			case 7:
				sx, sy = last-y, last-x
			default:
				sx, sy = last-y, x
			}
			dst.SetRGBA(x, y, src.RGBAAt(sx, sy))
		}
	}
	return dst
}

// encode writes the stored form.
func encode(img *image.RGBA) ([]byte, error) {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, core.Internal("encoding the picture").Wrap(err)
	}
	return buf.Bytes(), nil
}
