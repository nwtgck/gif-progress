package gif_progress

import (
	"image"
	"image/color"
	"image/gif"
)

func AddProgressBar(inOutGif *gif.GIF, barTop bool, barHeight int, barColor color.RGBA) {
	// NOTE: inOutGif is changed destructively
	width := inOutGif.Config.Width
	height := inOutGif.Config.Height
	image_len := len(inOutGif.Image)
	for i, paletted := range inOutGif.Image {
		w := int(float32(width) * ((float32(i) + 1) / float32(image_len)))
		y := 0
		if !barTop {
			y = height - barHeight
		}
		bar := image.Rectangle{Max: image.Pt(w, barHeight)}.Add(image.Pt(0, y)).Intersect(paletted.Bounds())
		if bar.Empty() {
			continue
		}
		index := barColorIndex(paletted, bar, barColor)
		for y := bar.Min.Y; y < bar.Max.Y; y++ {
			for x := bar.Min.X; x < bar.Max.X; x++ {
				paletted.SetColorIndex(x, y, index)
			}
		}
	}
}

func barColorIndex(frame *image.Paletted, bar image.Rectangle, c color.RGBA) uint8 {
	nearest := frame.Palette.Index(c)
	if color.RGBAModel.Convert(frame.Palette[nearest]) == c {
		return uint8(nearest)
	}

	// Frames can share the global palette. Only change a private copy.
	if len(frame.Palette) < 256 {
		frame.Palette = append(append(color.Palette(nil), frame.Palette...), c)
		return uint8(len(frame.Palette) - 1)
	}

	// A full table may still have a slot unused outside the bar.
	var used [256]bool
	for y := frame.Rect.Min.Y; y < frame.Rect.Max.Y; y++ {
		for x := frame.Rect.Min.X; x < frame.Rect.Max.X; x++ {
			if !image.Pt(x, y).In(bar) {
				used[frame.ColorIndexAt(x, y)] = true
			}
		}
	}
	for i, inUse := range used {
		if !inUse {
			frame.Palette = append(color.Palette(nil), frame.Palette...)
			frame.Palette[i] = c
			return uint8(i)
		}
	}
	// All 256 colors are needed to preserve the rest of the frame.
	return uint8(nearest)
}
