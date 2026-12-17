// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

// Limits and shape of an actor's picture.
const (
	// MaxAvatarBytes bounds an uploaded picture before anything is parsed.
	MaxAvatarBytes = 1 << 20
	// MaxAvatarDimension bounds the width and the height an upload declares,
	// checked from its header before it is decoded.
	MaxAvatarDimension = 4096
	// AvatarSide is the width and height of every stored picture.
	AvatarSide = 128
	// AvatarContentType is the media type of every stored picture, whatever
	// was uploaded.
	AvatarContentType = "image/png"
	// AvatarField names the submitted field a picture refusal is about.
	AvatarField = "avatar"
)

// AvatarFile is an image a caller uploads as an actor's picture. The bytes
// decide its format; a name or content type, when given, must agree with them.
type AvatarFile struct {
	// Name is the uploaded file's name. When set, its extension must be
	// .png, .jpg, .jpeg or .webp and name the format the bytes are.
	Name string `json:"name,omitempty" yaml:"name,omitempty"`
	// ContentType is the declared media type. When set to anything but
	// application/octet-stream it must agree with the bytes.
	ContentType string `json:"content_type,omitempty" yaml:"content_type,omitempty"`
	// Data is the image, base64 in JSON: a PNG, JPEG or WebP of at most
	// 1 MiB, at most 4096 pixels on each side. It is stored re-encoded as a
	// 128x128 PNG.
	Data []byte `json:"data" yaml:"data"`
}

// AvatarImage is a stored actor picture: always a square PNG of AvatarSide.
type AvatarImage struct {
	// ActorID is the actor the picture belongs to.
	ActorID string `json:"actor_id" yaml:"actor_id"`
	// ContentType is the stored media type, image/png.
	ContentType string `json:"content_type" yaml:"content_type"`
	// Digest fingerprints the bytes, hex, and serves as the ETag.
	Digest string `json:"digest" yaml:"digest"`
	// Data is the image bytes.
	Data []byte `json:"data" yaml:"data"`
	// UpdatedAt is when the picture was last stored, RFC 3339.
	UpdatedAt time.Time `json:"updated_at" yaml:"updated_at"`
}

// AvatarDigest fingerprints picture bytes for the actor row and the ETag.
func AvatarDigest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:16])
}

// InvalidAvatar is a picture refusal, placed on the picture's field.
func InvalidAvatar(format string, args ...any) *Error {
	return Invalid(format, args...).WithDetail(DetailField, AvatarField)
}
