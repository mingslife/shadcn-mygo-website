package item

import (
	"bytes"
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestPreviewWidth(t *testing.T) {
	for _, tc := range []struct {
		canvas float32
		want   float32
	}{{320, 280}, {800, 448}} {
		var got float32
		tt := ui.NewTester(func() {
			theme.Apply()
			got = previewWidth(448)
			ui.Box().Style(s.Width(got), s.Height(1))
		}, tc.canvas, 200)
		tt.Frame()
		if got != tc.want {
			t.Errorf("canvas width %v: got %v, want %v", tc.canvas, got, tc.want)
		}
	}
}

func TestEmbeddedImages(t *testing.T) {
	for name, data := range map[string][]byte{
		"midnight": midnightPNG, "coffee": coffeePNG, "digital": digitalPNG,
		"model-small": modelSmallJPG, "model-large": modelLargeJPG, "model-mini": modelMiniJPG,
	} {
		t.Run(name, func(t *testing.T) {
			config, _, err := image.DecodeConfig(bytes.NewReader(data))
			if err != nil || config.Width < 32 || config.Height < 32 {
				t.Fatalf("invalid embedded image: %v, %v", config, err)
			}
			if _, err := ui.DecodeBitmap(data); err != nil {
				t.Fatalf("MyGo cannot decode image: %v", err)
			}
		})
	}
}

func TestImageDemosRender(t *testing.T) {
	for name, demo := range map[string]func(){"image": Image, "header": Header} {
		t.Run(name, func(t *testing.T) {
			tt := ui.NewTester(func() { theme.Apply(); demo() }, 640, 500)
			tt.Frame()
			if name == "image" && !tt.HasText("Midnight City Lights - ") {
				t.Fatal("music demo did not render")
			}
			if name == "header" && !tt.HasText("v0-1.5-sm") {
				t.Fatal("model demo did not render")
			}
		})
	}
}
