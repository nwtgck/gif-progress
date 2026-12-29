package gif_progress

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"testing"
)

func TestBarColor(t *testing.T) {
	magenta := color.RGBA{R: 255, B: 255, A: 255}
	for _, size := range []int{2, 256} {
		palette := make(color.Palette, size)
		for i := range palette {
			palette[i] = color.Gray{Y: uint8(i)}
		}
		for _, top := range []bool{false, true} {
			frame := image.NewPaletted(image.Rect(0, 0, 2, 2), palette)
			frame.SetColorIndex(1, 0, 1)
			frame.SetColorIndex(1, 1, 1)
			g := &gif.GIF{
				Image:  []*image.Paletted{frame},
				Delay:  []int{0},
				Config: image.Config{ColorModel: palette, Width: 2, Height: 2},
			}
			AddProgressBar(g, top, 1, magenta)
			var buf bytes.Buffer
			if err := gif.EncodeAll(&buf, g); err != nil {
				t.Fatal(err)
			}
			out, err := gif.DecodeAll(&buf)
			if err != nil {
				t.Fatal(err)
			}
			y := 1
			if top {
				y = 0
			}
			for x := 0; x < 2; x++ {
				if got := out.Image[0].At(x, y); got != magenta {
					t.Errorf("palette size %d, top %t: got %v, want %v", size, top, got, magenta)
				}
				if got := out.Image[0].At(x, 1-y); got != color.RGBAModel.Convert(palette[x]) {
					t.Errorf("pixel outside bar changed to %v", got)
				}
			}
			for i, c := range palette {
				if c != (color.Gray{Y: uint8(i)}) {
					t.Errorf("global palette changed at index %d", i)
				}
			}
		}
	}
}

func TestBarPreservesAllUsedColors(t *testing.T) {
	palette := make(color.Palette, 256)
	for i := range palette {
		palette[i] = color.Gray{Y: uint8(i)}
	}
	frame := image.NewPaletted(image.Rect(0, 0, 256, 2), palette)
	for x := range palette {
		frame.SetColorIndex(x, 0, uint8(x))
	}
	g := &gif.GIF{
		Image:  []*image.Paletted{frame},
		Config: image.Config{ColorModel: palette, Width: 256, Height: 2},
	}
	c := color.RGBA{R: 255, B: 255, A: 255}
	want := uint8(palette.Index(c))
	AddProgressBar(g, false, 1, c)
	for x := range palette {
		if got := frame.At(x, 0); got != (color.Gray{Y: uint8(x)}) {
			t.Fatalf("pixel at %d changed to %v", x, got)
		}
		if got := frame.ColorIndexAt(x, 1); got != want {
			t.Fatalf("bar color index = %d, want %d", got, want)
		}
	}
}
