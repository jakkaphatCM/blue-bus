// Command gen draws the demo bus illustrations (flat shapes, brand blue on a
// light background, 1200x800) into the parent directory.
package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
	"path/filepath"
)

const w, h = 1200, 800

var (
	bg     = color.RGBA{0xEE, 0xF4, 0xFB, 0xFF}
	ground = color.RGBA{0xCF, 0xDB, 0xEA, 0xFF}
	blue   = color.RGBA{0x1D, 0x5B, 0xD8, 0xFF}
	dark   = color.RGBA{0x14, 0x3E, 0x96, 0xFF}
	glass  = color.RGBA{0xBF, 0xDD, 0xFA, 0xFF}
	white  = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	tyre   = color.RGBA{0x24, 0x2B, 0x38, 0xFF}
	amber  = color.RGBA{0xF6, 0xB9, 0x3B, 0xFF}
)

var palette = color.Palette{bg, ground, blue, dark, glass, white, tyre, amber}

func rect(img *image.Paletted, x0, y0, x1, y1 int, c color.Color) {
	draw.Draw(img, image.Rect(x0, y0, x1, y1), image.NewUniform(c), image.Point{}, draw.Src)
}

func disc(img *image.Paletted, cx, cy, r int, c color.Color) {
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			if x*x+y*y <= r*r {
				img.Set(cx+x, cy+y, c)
			}
		}
	}
}

func canvas() *image.Paletted {
	img := image.NewPaletted(image.Rect(0, 0, w, h), palette)
	rect(img, 0, 0, w, h, bg)
	return img
}

func front() *image.Paletted {
	img := canvas()
	rect(img, 0, 640, w, h, ground)
	rect(img, 330, 120, 870, 650, blue)
	rect(img, 330, 120, 870, 170, dark)
	rect(img, 370, 200, 830, 400, glass)
	rect(img, 596, 200, 604, 400, blue)
	rect(img, 440, 430, 760, 480, dark)
	disc(img, 400, 560, 38, amber)
	disc(img, 800, 560, 38, amber)
	rect(img, 330, 600, 870, 640, dark)
	rect(img, 360, 640, 440, 700, tyre)
	rect(img, 760, 640, 840, 700, tyre)
	return img
}

func side() *image.Paletted {
	img := canvas()
	rect(img, 0, 600, w, h, ground)
	rect(img, 120, 230, 1090, 590, blue)
	rect(img, 120, 520, 1090, 560, dark)
	for i := 0; i < 6; i++ {
		x := 190 + i*125
		rect(img, x, 280, x+100, 400, glass)
	}
	rect(img, 960, 280, 1060, 500, glass)
	rect(img, 1060, 540, 1090, 575, amber)
	for _, cx := range []int{300, 900} {
		disc(img, cx, 590, 62, tyre)
		disc(img, cx, 590, 26, white)
	}
	return img
}

func interior() *image.Paletted {
	img := canvas()
	rect(img, 0, 560, w, h, ground)
	rect(img, 80, 100, 1120, 720, dark)
	rect(img, 80, 100, 1120, 150, blue)
	rect(img, 560, 150, 640, 720, glass) // aisle
	for r := 0; r < 4; r++ {
		y := 190 + r*140
		for _, x := range []int{130, 270, 700, 840} {
			rect(img, x, y, x+110, y+100, blue)
			rect(img, x+10, y-12, x+100, y+16, white)
		}
	}
	return img
}

func main() {
	for name, img := range map[string]*image.Paletted{"front.png": front(), "side.png": side(), "interior.png": interior()} {
		f, err := os.Create(filepath.Join(".", name))
		if err != nil {
			log.Fatal(err)
		}
		if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(f, img); err != nil {
			log.Fatal(err)
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
	}
}
