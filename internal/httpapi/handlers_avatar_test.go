// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi_test

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"io"
	"math/rand/v2"
	"net/http"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/client"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/httpapi"
	"github.com/heliopsy/tix/internal/wire"
)

func avatarPath(ref string) string { return strings.Replace(wire.RouteActorAvatar, "{id}", ref, 1) }

// solidPNG is a PNG of side by side pixels in one colour.
func solidPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetNRGBA(x, y, color.NRGBA{G: 200, A: 255})
		}
	}
	return encodePNG(t, img)
}

func encodePNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// noisePNG is a PNG of random pixels, which compresses to about its raw size.
func noisePNG(t *testing.T, side int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, side, side))
	r := rand.New(rand.NewPCG(1, 2))
	for i := range img.Pix {
		img.Pix[i] = uint8(r.UintN(256))
	}
	return encodePNG(t, img)
}

// getAvatar requests a picture with an optional If-None-Match.
func (f *apiFixture) getAvatar(path, host, token, etag string) *http.Response {
	f.t.Helper()
	req, err := http.NewRequest(http.MethodGet, f.server.URL+path, nil)
	if err != nil {
		f.t.Fatal(err)
	}
	req.Host = host
	req.Header.Set(wire.HeaderAuth, "Bearer "+token)
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	resp, err := f.server.Client().Do(req)
	if err != nil {
		f.t.Fatal(err)
	}
	return resp
}

func TestActorAvatarEndpoints(t *testing.T) {
	f := newFixture(t)
	self := avatarPath(wire.ActorSelf)

	resp := f.call(http.MethodGet, self, nil)
	mustStatus(t, resp, http.StatusNotFound)
	if body := readBody(t, resp); !strings.Contains(body, `"code"`) {
		t.Fatalf("an actor without a picture answered %q, not the error envelope", body)
	}

	upload := solidPNG(t, 300, 200)
	resp = f.call(http.MethodPut, self, core.AvatarFile{Name: "me.png", ContentType: "image/png", Data: upload})
	mustStatus(t, resp, http.StatusOK)
	var actor core.Actor
	decodeBody(t, resp, &actor)
	if actor.ID != f.actorA.ID || actor.AvatarImage == "" {
		t.Fatalf("put answered %+v", actor)
	}

	resp = f.call(http.MethodGet, strings.Replace(wire.RouteActor, "{id}", f.actorA.ID, 1), nil)
	mustStatus(t, resp, http.StatusOK)
	var read core.Actor
	decodeBody(t, resp, &read)
	if read.AvatarImage != actor.AvatarImage {
		t.Fatalf("GET actor carries avatar_image %q, want %q", read.AvatarImage, actor.AvatarImage)
	}
	resp = f.call(http.MethodGet, wire.RouteActors, nil)
	mustStatus(t, resp, http.StatusOK)
	if body := readBody(t, resp); !strings.Contains(body, `"avatar_image":"`+actor.AvatarImage+`"`) {
		t.Fatalf("the directory does not carry avatar_image: %s", body)
	}

	etag := `"` + actor.AvatarImage + `"`
	for _, ref := range []string{wire.ActorSelf, f.actorA.ID, "alice"} {
		resp = f.getAvatar(avatarPath(ref), f.hostA, f.tokenA, "")
		mustStatus(t, resp, http.StatusOK)
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		cfg, err := png.DecodeConfig(bytes.NewReader(body))
		if err != nil || cfg.Width != core.AvatarSide || cfg.Height != core.AvatarSide {
			t.Fatalf("%s: served %dx%d (%v), want a %d square PNG", ref, cfg.Width, cfg.Height, err, core.AvatarSide)
		}
		if bytes.Equal(body, upload) {
			t.Fatalf("%s: served the upload as sent", ref)
		}
		want := map[string]string{
			"Content-Type":            "image/png",
			"X-Content-Type-Options":  "nosniff",
			"Content-Security-Policy": wire.IconPolicy,
			"Cache-Control":           "private, no-cache",
			"ETag":                    etag,
		}
		for name, value := range want {
			if got := resp.Header.Get(name); got != value {
				t.Errorf("%s: %s = %q, want %q", ref, name, got, value)
			}
		}
	}

	cached := f.getAvatar(self, f.hostA, f.tokenA, etag)
	body, _ := io.ReadAll(cached.Body)
	_ = cached.Body.Close()
	if cached.StatusCode != http.StatusNotModified || len(body) != 0 {
		t.Fatalf("revalidation answered %d with %d bytes, want 304 and none", cached.StatusCode, len(body))
	}
	stale := f.getAvatar(self, f.hostA, f.tokenA, `"stale"`)
	mustStatus(t, stale, http.StatusOK)
	_ = stale.Body.Close()

	resp = f.call(http.MethodDelete, self, nil)
	mustStatus(t, resp, http.StatusNoContent)
	_ = resp.Body.Close()
	resp = f.call(http.MethodGet, self, nil)
	mustStatus(t, resp, http.StatusNotFound)
	_ = resp.Body.Close()
}

func TestActorAvatarIsNotReachableFromAnotherTenant(t *testing.T) {
	f := newFixture(t)
	resp := f.call(http.MethodPut, avatarPath(wire.ActorSelf), core.AvatarFile{Data: solidPNG(t, 32, 32)})
	mustStatus(t, resp, http.StatusOK)
	_ = resp.Body.Close()

	for _, ref := range []string{f.actorA.ID, "alice"} {
		got := f.getAvatar(avatarPath(ref), f.hostB, f.tokenB, "")
		mustStatus(t, got, http.StatusNotFound)
		_ = got.Body.Close()
		resp = f.do(http.MethodPut, avatarPath(ref), f.hostB, f.tokenB, core.AvatarFile{Data: solidPNG(t, 8, 8)})
		mustStatus(t, resp, http.StatusNotFound)
		_ = resp.Body.Close()
		resp = f.do(http.MethodDelete, avatarPath(ref), f.hostB, f.tokenB, nil)
		mustStatus(t, resp, http.StatusNotFound)
		_ = resp.Body.Close()
	}
	got := f.getAvatar(avatarPath(wire.ActorSelf), f.hostA, f.tokenA, "")
	mustStatus(t, got, http.StatusOK)
	_ = got.Body.Close()
}

func TestActorAvatarUploadRefusals(t *testing.T) {
	f := newFixture(t)
	good := solidPNG(t, 16, 16)
	cases := []struct {
		name string
		file core.AvatarFile
		want string
	}{
		{"not an image", core.AvatarFile{Name: "notes.txt", Data: []byte("hello")}, "not a PNG, JPEG or WebP"},
		{"wrong extension", core.AvatarFile{Name: "me.jpg", Data: good}, "named as JPEG"},
		{"polyglot", core.AvatarFile{Data: append(append([]byte{}, good...), []byte("PK\x03\x04<script>")...)}, "data after the PNG"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := f.call(http.MethodPut, avatarPath(wire.ActorSelf), tc.file)
			mustStatus(t, resp, http.StatusBadRequest)
			if body := readBody(t, resp); !strings.Contains(body, tc.want) || !strings.Contains(body, `"field":"avatar"`) {
				t.Fatalf("refusal %s does not say %q on the avatar field", body, tc.want)
			}
		})
	}
}

// The fixture's general body limit is 4 KiB; a picture upload has its own.
func TestActorAvatarUploadHasItsOwnBodyLimit(t *testing.T) {
	f := newFixture(t)
	big := noisePNG(t, 500)
	if len(big) <= 4096 || len(big) > core.MaxAvatarBytes {
		t.Fatalf("the fixture picture is %d bytes; it must sit between the general limit and the picture limit", len(big))
	}
	resp := f.call(http.MethodPut, avatarPath(wire.ActorSelf), core.AvatarFile{Data: big})
	mustStatus(t, resp, http.StatusOK)
	_ = resp.Body.Close()

	over := make([]byte, 2*core.MaxAvatarBytes)
	resp = f.call(http.MethodPut, avatarPath(wire.ActorSelf), core.AvatarFile{Data: over})
	mustStatus(t, resp, http.StatusRequestEntityTooLarge)
	if body := readBody(t, resp); !strings.Contains(body, "1 MiB") {
		t.Fatalf("an oversized body answered %q", body)
	}

	resp = f.call(http.MethodPatch, strings.Replace(wire.RouteTenant, "{ref}", wire.TenantSelf, 1),
		map[string]any{"description": strings.Repeat("x", 8192)})
	mustStatus(t, resp, http.StatusRequestEntityTooLarge)
	_ = resp.Body.Close()
}

func TestActorAvatarSurvivesTheClientRoundTrip(t *testing.T) {
	f := newFixtureWith(t, func(fx *apiFixture, cfg *httpapi.Config) {
		cfg.DefaultTenantID = fx.tenantA.ID
	})
	remote, err := client.New(f.server.URL, f.tokenA)
	if err != nil {
		t.Fatalf("building client: %v", err)
	}
	t.Cleanup(func() { _ = remote.Close() })
	ctx := context.Background()

	if _, err := remote.GetActorAvatar(ctx, ""); core.KindOf(err) != core.KindNotFound {
		t.Fatalf("reading a missing picture = %v, want not found", err)
	}
	actor, err := remote.SetActorAvatar(ctx, "", core.AvatarFile{Name: "me.png", Data: solidPNG(t, 64, 64)})
	if err != nil || actor.AvatarImage == "" {
		t.Fatalf("set = %+v, %v", actor, err)
	}
	img, err := remote.GetActorAvatar(ctx, "alice")
	if err != nil || img.Digest != actor.AvatarImage || img.ContentType != core.AvatarContentType ||
		core.AvatarDigest(img.Data) != actor.AvatarImage {
		t.Fatalf("get = %+v, %v", img, err)
	}
	if _, err := remote.SetActorAvatar(ctx, "", core.AvatarFile{Name: "x.gif", Data: []byte("GIF89a")}); core.KindOf(err) != core.KindInvalid {
		t.Fatalf("a GIF = %v, want invalid", err)
	}
	if err := remote.RemoveActorAvatar(ctx, ""); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if _, err := remote.GetActorAvatar(ctx, ""); core.KindOf(err) != core.KindNotFound {
		t.Fatalf("reading a removed picture = %v, want not found", err)
	}
}
