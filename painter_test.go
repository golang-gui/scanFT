package scanFT_test

import (
	"image"
	"image/color"
	"image/draw"
	"strconv"
	"testing"

	"github.com/golang-gui/rasterx"
	"github.com/golang-gui/scanFT"
)

// 使用标准库独立计算 Src/Over 的预乘结果，覆盖非零原点和子图 Stride。
func TestColorFuncComposition(t *testing.T) {
	for _, op := range []draw.Op{draw.Src, draw.Over} {
		for _, coverage := range []uint8{0, 128, 255} {
			t.Run(map[draw.Op]string{draw.Src: "Src", draw.Over: "Over"}[op]+"/"+strconv.Itoa(int(coverage)), func(t *testing.T) {
				bounds := image.Rect(4, 7, 8, 10)
				got := image.NewRGBA(image.Rect(0, 0, 12, 14)).SubImage(bounds).(*image.RGBA)
				want := image.NewRGBA(bounds)
				background := image.NewUniform(color.NRGBA{R: 190, G: 60, B: 30, A: 160})
				draw.Draw(got, bounds, background, image.Point{}, draw.Src)
				draw.Draw(want, bounds, background, image.Point{}, draw.Src)
				paint := rasterx.ColorFunc(func(x, y int) color.Color {
					return color.NRGBA{R: uint8(20 + x), G: uint8(140 + y), B: 50, A: 192}
				})
				p := scanFT.NewRGBAPainter(got)
				p.Op = op
				s := scanFT.NewScannerFT(bounds.Dx(), bounds.Dy(), p)
				s.SetColor(paint)
				for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
					s.Pntr.Paint([]scanFT.Span{{Y: y, X0: bounds.Min.X, X1: bounds.Max.X, Alpha: uint32(coverage) * 0x101}}, false, image.Rectangle{})
					for x := bounds.Min.X; x < bounds.Max.X; x++ {
						r := image.Rect(x, y, x+1, y+1)
						draw.DrawMask(want, r, image.NewUniform(paint(x, y)), image.Point{}, image.NewUniform(color.Alpha{A: coverage}), image.Point{}, op)
						if actual, expected := got.RGBAAt(x, y), want.RGBAAt(x, y); actual != expected {
							t.Fatalf("像素 (%d,%d) = %v，期望 %v", x, y, actual, expected)
						}
					}
				}
			})
		}
	}
}

func TestRGBAPainterSolidSpans(t *testing.T) {
	// 在有行间隔的子图中依次绘制单像素、非 2 的幂宽度和被裁剪的长段。
	// 以标准库的 16 位覆盖率合成为准，逐字节比较预乘 RGBA 和子图外的像素。
	parent := image.Rect(-9, 2, 416, 9)
	bounds := image.Rect(-6, 3, 410, 8)
	clip := image.Rect(-3, 4, 380, 7)
	spans := []scanFT.Span{
		{Y: 3, X0: 0, X1: 8, Alpha: 0xffff},
		{Y: 4, X0: -20, X1: -2, Alpha: 0xffff},
		{Y: 4, X0: 1, X1: 18, Alpha: 0xffff},
		{Y: 5, X0: -20, X1: 450, Alpha: 0xffff},
		{Y: 6, X0: 1, X1: 12, Alpha: 0xfffe},
		{Y: 6, X0: 12, X1: 31, Alpha: 0x8000},
		{Y: 6, X0: 381, X1: 400, Alpha: 0xffff},
	}
	for _, op := range []draw.Op{draw.Over, draw.Src} {
		got, want := image.NewRGBA(parent), image.NewRGBA(parent)
		bg := image.NewUniform(color.RGBA{R: 11, G: 37, B: 53, A: 115})
		draw.Draw(got, parent, bg, image.Point{}, draw.Src)
		draw.Draw(want, parent, bg, image.Point{}, draw.Src)
		p := scanFT.NewRGBAPainter(got.SubImage(bounds).(*image.RGBA))
		p.Op = op
		for _, a := range []uint16{0xfffe, 0xffff, 0x9000, 0xffff} {
			src := color.RGBA64{R: 0x8000, G: 0x29a1, B: 0x7fa3, A: a}
			p.SetColor(src)
			p.Paint(spans, true, clip)
			for _, s := range spans {
				r := image.Rect(s.X0, s.Y, s.X1, s.Y+1).Intersect(clip)
				mask := image.NewUniform(color.Alpha16{A: uint16(s.Alpha)})
				draw.DrawMask(want, r, image.NewUniform(src), image.Point{}, mask, image.Point{}, op)
			}
			for i, v := range want.Pix {
				if got.Pix[i] != v {
					t.Fatalf("op=%v alpha=%#x byte %d: got %d, want %d", op, a, i, got.Pix[i], v)
				}
			}
		}
	}
}

func BenchmarkRGBAPainterSolidSpans(b *testing.B) {
	for _, tc := range []struct {
		name     string
		width    int
		alpha    uint8
		coverage uint32
	}{
		{"Opaque1", 1, 255, 0xffff},
		{"Opaque16", 16, 255, 0xffff},
		{"Opaque380", 380, 255, 0xffff},
		{"PartialCoverage", 380, 255, 0x8000},
		{"Translucent", 380, 128, 0xffff},
	} {
		b.Run(tc.name, func(b *testing.B) {
			p := scanFT.NewRGBAPainter(image.NewRGBA(image.Rect(0, 0, tc.width, 1)))
			p.SetColor(color.NRGBA{R: 226, G: 235, B: 240, A: tc.alpha})
			spans := []scanFT.Span{{X1: tc.width, Alpha: tc.coverage}}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				p.Paint(spans, true, image.Rectangle{})
			}
		})
	}
}
