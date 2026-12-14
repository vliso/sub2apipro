// Command brand-assets processes raw high-resolution VSVE brand PNGs into
// web-ready transparent square logos and a multi-resolution favicon.ico.
//
// Configurable flags:
//   -light-src: source PNG for light theme (default: ../vsvelogo/浅色（正常使用的logo）.png)
//   -dark-src:  source PNG for dark theme  (default: ../vsvelogo/深色模式使用的logo.png)
//   -out-dir:   frontend public directory  (default: frontend/public)
//   -threshold: white background flood-fill threshold 0-255 (default: 250)
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

func main() {
	lightSrc := flag.String("light-src", "../vsvelogo/浅色（正常使用的logo）.png", "Path to light-mode source logo PNG")
	darkSrc := flag.String("dark-src", "../vsvelogo/深色模式使用的logo.png", "Path to dark-mode source logo PNG")
	outDir := flag.String("out-dir", "frontend/public", "Target frontend public directory")
	lightThreshold := flag.Int("light-threshold", 220, "RGB threshold (0-255) for light-mode logo outer white/shadow removal")
	darkThreshold := flag.Int("dark-threshold", 238, "RGB threshold (0-255) for dark-mode logo outer white/shadow removal")
	flag.Parse()

	brandDir := filepath.Join(*outDir, "brand")
	if err := os.MkdirAll(brandDir, 0o755); err != nil {
		fatalf("create brand dir: %v", err)
	}

	lightCropped, err := loadAndTrimLogo(*lightSrc, uint8(*lightThreshold))
	if err != nil {
		fatalf("process light logo: %v", err)
	}
	darkCropped, err := loadAndTrimLogo(*darkSrc, uint8(*darkThreshold))
	if err != nil {
		fatalf("process dark logo: %v", err)
	}

	// Generate 256x256 web logos (crisp on 2x/3x Retina displays while staying <30KB).
	light256 := resizeArea(lightCropped, 256, 256)
	dark256 := resizeArea(darkCropped, 256, 256)

	lightOut := filepath.Join(brandDir, "vsve-logo-light.png")
	darkOut := filepath.Join(brandDir, "vsve-logo-dark.png")
	if err := writePNG(lightOut, light256); err != nil {
		fatalf("write light logo: %v", err)
	}
	if err := writePNG(darkOut, dark256); err != nil {
		fatalf("write dark logo: %v", err)
	}

	// Generate multi-size favicon.ico (16x16, 32x32, 48x48) from the primary square V emblem.
	icoSizes := []int{16, 32, 48}
	icoFrames := make([][]byte, 0, len(icoSizes))
	for _, sz := range icoSizes {
		resized := resizeArea(lightCropped, sz, sz)
		var buf bytes.Buffer
		if err := png.Encode(&buf, resized); err != nil {
			fatalf("encode %dx%d ico frame: %v", sz, sz, err)
		}
		icoFrames = append(icoFrames, buf.Bytes())
	}

	icoOut := filepath.Join(*outDir, "favicon.ico")
	if err := writeICO(icoOut, icoSizes, icoFrames); err != nil {
		fatalf("write favicon.ico: %v", err)
	}

	fmt.Printf("Generated:\n  - %s\n  - %s\n  - %s\n", lightOut, darkOut, icoOut)
}

// loadAndTrimLogo removes the outer white canvas via border-connected flood fill
// and crops the image tightly to a centered square bounding box.
func loadAndTrimLogo(path string, whiteThreshold uint8) (*image.NRGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	src, err := png.Decode(f)
	if err != nil {
		return nil, err
	}

	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.NRGBAModel.Convert(src.At(b.Min.X+x, b.Min.Y+y)).(color.NRGBA)
			img.SetNRGBA(x, y, c)
		}
	}

	isBgWhite := func(x, y int) bool {
		c := img.NRGBAAt(x, y)
		if c.A < 32 {
			return true
		}
		return c.R >= whiteThreshold && c.G >= whiteThreshold && c.B >= whiteThreshold
	}

	visited := make([]bool, w*h)
	queue := make([]int, 0, (w+h)*2)
	enqueue := func(x, y int) {
		if x < 0 || x >= w || y < 0 || y >= h {
			return
		}
		idx := y*w + x
		if visited[idx] || !isBgWhite(x, y) {
			return
		}
		visited[idx] = true
		queue = append(queue, idx)
	}

	for x := 0; x < w; x++ {
		enqueue(x, 0)
		enqueue(x, h-1)
	}
	for y := 0; y < h; y++ {
		enqueue(0, y)
		enqueue(w-1, y)
	}

	for head := 0; head < len(queue); head++ {
		idx := queue[head]
		x, y := idx%w, idx/w
		img.SetNRGBA(x, y, color.NRGBA{0, 0, 0, 0})
		enqueue(x+1, y)
		enqueue(x-1, y)
		enqueue(x, y+1)
		enqueue(x, y-1)
	}

	// Feather 1px inner border edge for clean anti-aliased rounded corners.
	minX, minY, maxX, maxY := w, h, -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := img.NRGBAAt(x, y)
			if c.A >= 32 {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < minX || maxY < minY {
		return nil, fmt.Errorf("no foreground pixels detected in %s", path)
	}

	cropW := maxX - minX + 1
	cropH := maxY - minY + 1
	side := cropW
	if cropH > side {
		side = cropH
	}
	offsetX := (side - cropW) / 2
	offsetY := (side - cropH) / 2

	out := image.NewNRGBA(image.Rect(0, 0, side, side))
	for y := 0; y < cropH; y++ {
		for x := 0; x < cropW; x++ {
			out.SetNRGBA(offsetX+x, offsetY+y, img.NRGBAAt(minX+x, minY+y))
		}
	}
	return out, nil
}

// resizeArea performs premultiplied-alpha box-area averaging for crisp downscaling.
func resizeArea(src *image.NRGBA, dstW, dstH int) *image.NRGBA {
	srcW := src.Bounds().Dx()
	srcH := src.Bounds().Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
	scaleX := float64(srcW) / float64(dstW)
	scaleY := float64(srcH) / float64(dstH)

	for dy := 0; dy < dstH; dy++ {
		sy0 := float64(dy) * scaleY
		sy1 := float64(dy+1) * scaleY
		iy0 := int(math.Floor(sy0))
		iy1 := int(math.Ceil(sy1))
		if iy1 > srcH {
			iy1 = srcH
		}

		for dx := 0; dx < dstW; dx++ {
			sx0 := float64(dx) * scaleX
			sx1 := float64(dx+1) * scaleX
			ix0 := int(math.Floor(sx0))
			ix1 := int(math.Ceil(sx1))
			if ix1 > srcW {
				ix1 = srcW
			}

			var sumR, sumG, sumB, sumA, totalArea float64
			for sy := iy0; sy < iy1; sy++ {
				wy := math.Min(sy1, float64(sy+1)) - math.Max(sy0, float64(sy))
				if wy <= 0 {
					continue
				}
				for sx := ix0; sx < ix1; sx++ {
					wx := math.Min(sx1, float64(sx+1)) - math.Max(sx0, float64(sx))
					if wx <= 0 {
						continue
					}
					w := wx * wy
					c := src.NRGBAAt(sx, sy)
					a := float64(c.A) / 255.0
					sumR += float64(c.R) * a * w
					sumG += float64(c.G) * a * w
					sumB += float64(c.B) * a * w
					sumA += a * w
					totalArea += w
				}
			}

			if totalArea > 0 && sumA > 0 {
				outA := sumA / totalArea
				outR := (sumR / totalArea) / outA
				outG := (sumG / totalArea) / outA
				outB := (sumB / totalArea) / outA
				dst.SetNRGBA(dx, dy, color.NRGBA{
					R: clampByte(outR),
					G: clampByte(outG),
					B: clampByte(outB),
					A: clampByte(outA * 255.0),
				})
			}
		}
	}
	return dst
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	return enc.Encode(f, img)
}

// writeICO writes a standard Windows/Web ICONDIR container with embedded PNG frames.
func writeICO(path string, sizes []int, pngFrames [][]byte) error {
	var buf bytes.Buffer
	// ICONDIR header: Reserved(2)=0, Type(2)=1 (icon), Count(2)=N
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(len(sizes)))

	offset := uint32(6 + 16*len(sizes))
	for i, sz := range sizes {
		dim := uint8(sz)
		if sz >= 256 {
			dim = 0
		}
		frameLen := uint32(len(pngFrames[i]))
		buf.WriteByte(dim)                                      // bWidth
		buf.WriteByte(dim)                                      // bHeight
		buf.WriteByte(0)                                        // bColorCount
		buf.WriteByte(0)                                        // bReserved
		_ = binary.Write(&buf, binary.LittleEndian, uint16(1))  // wPlanes
		_ = binary.Write(&buf, binary.LittleEndian, uint16(32)) // wBitCount
		_ = binary.Write(&buf, binary.LittleEndian, frameLen)   // dwBytesInRes
		_ = binary.Write(&buf, binary.LittleEndian, offset)     // dwImageOffset
		offset += frameLen
	}
	for _, frame := range pngFrames {
		buf.Write(frame)
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "brand-assets error: "+format+"\n", args...)
	os.Exit(1)
}
