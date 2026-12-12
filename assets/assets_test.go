package assets

import (
	"bytes"
	"image"
	_ "image/png"
	"testing"
)

func TestEmbeddedIcons(t *testing.T) {
	cases := []struct {
		name string
		data []byte
	}{
		{"Icon", Icon},
		{"TabDevice", TabDevice},
		{"TabPlays", TabPlays},
		{"TabMe", TabMe},
	}
	for _, tc := range cases {
		img, format, err := image.Decode(bytes.NewReader(tc.data))
		if err != nil {
			t.Fatalf("%s: decode failed: %v", tc.name, err)
		}
		if format != "png" {
			t.Fatalf("%s: expected png, got %q", tc.name, format)
		}
		b := img.Bounds()
		if b.Dx() < 16 || b.Dy() < 16 {
			t.Fatalf("%s: unexpected size %dx%d", tc.name, b.Dx(), b.Dy())
		}
	}
}
