package service

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	maxDimension = 1920
	minDimension = 640 // upscale crops smaller than this for better AI recognition
	jpegQuality  = 92
)

// ProcessedImage — результат обработки: всегда JPEG, не больше 1920px по длинной стороне.
type ProcessedImage struct {
	Data     []byte
	MIMEType string
}

// DetectMIME определяет тип по magic bytes — не доверяем заголовку браузера.
func DetectMIME(data []byte) (string, error) {
	if len(data) < 12 {
		return "", fmt.Errorf("file too small to be an image")
	}
	switch {
	case data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return "image/jpeg", nil
	case data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47:
		return "image/png", nil
	case string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "image/webp", nil
	default:
		return "", fmt.Errorf("unsupported format: only JPEG, PNG, WebP are accepted")
	}
}

// ProcessImage валидирует формат, ресайзит если нужно, конвертирует в JPEG 88%.
// Если фото уже меньше maxDimension — просто re-encode для нормализации.
func ProcessImage(data []byte) (*ProcessedImage, error) {
	if _, err := DetectMIME(data); err != nil {
		return nil, err
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}

	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	isSmall := w < minDimension && h < minDimension
	if w > maxDimension || h > maxDimension {
		img = scaleDown(img, w, h)
	} else if isSmall {
		img = scaleUp(img, w, h)
	}

	img = enhanceForVision(img, isSmall)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, fmt.Errorf("encode jpeg: %w", err)
	}

	return &ProcessedImage{Data: buf.Bytes(), MIMEType: "image/jpeg"}, nil
}

// enhanceForVision sharpens and boosts contrast to improve brand logo legibility.
// Small images (upscaled crops) get stronger sharpening since they tend to be blurry.
func enhanceForVision(src image.Image, isSmall bool) image.Image {
	contrastFactor := 1.15
	if isSmall {
		src = sharpen(src) // double sharpen pass for upscaled crops
		contrastFactor = 1.25
	}
	return adjustContrast(sharpen(src), contrastFactor)
}

// sharpen applies a 3x3 unsharp kernel [0,-1,0 / -1,5,-1 / 0,-1,0].
func sharpen(src image.Image) image.Image {
	b := src.Bounds()
	dst := image.NewRGBA(b)
	kernel := [3][3]float64{
		{0, -1, 0},
		{-1, 5, -1},
		{0, -1, 0},
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			var r, g, bl float64
			for ky := -1; ky <= 1; ky++ {
				for kx := -1; kx <= 1; kx++ {
					nx := clampInt(x+kx, b.Min.X, b.Max.X-1)
					ny := clampInt(y+ky, b.Min.Y, b.Max.Y-1)
					cr, cg, cb, _ := src.At(nx, ny).RGBA()
					k := kernel[ky+1][kx+1]
					r += float64(cr>>8) * k
					g += float64(cg>>8) * k
					bl += float64(cb>>8) * k
				}
			}
			_, _, _, oa := src.At(x, y).RGBA()
			dst.SetRGBA(x, y, color.RGBA{
				R: clampUint8(r),
				G: clampUint8(g),
				B: clampUint8(bl),
				A: uint8(oa >> 8),
			})
		}
	}
	return dst
}

// adjustContrast scales pixel values around midpoint 128 by factor.
func adjustContrast(src image.Image, factor float64) image.Image {
	b := src.Bounds()
	dst := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := src.At(x, y).RGBA()
			dst.SetRGBA(x, y, color.RGBA{
				R: clampUint8((float64(r>>8)-128)*factor + 128),
				G: clampUint8((float64(g>>8)-128)*factor + 128),
				B: clampUint8((float64(bl>>8)-128)*factor + 128),
				A: uint8(a >> 8),
			})
		}
	}
	return dst
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampUint8(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

// scaleUp увеличивает маленькие кропы до minDimension по длинной стороне.
func scaleUp(src image.Image, w, h int) image.Image {
	var newW, newH int
	if w >= h {
		newW = minDimension
		newH = h * minDimension / w
	} else {
		newH = minDimension
		newW = w * minDimension / h
	}
	if newH == 0 {
		newH = 1
	}
	if newW == 0 {
		newW = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, newW, newH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	return dst
}

// scaleDown уменьшает изображение до maxDimension по длинной стороне, сохраняя пропорции.
// Использует CatmullRom — лучшее качество для текста и логотипов.
func scaleDown(src image.Image, w, h int) image.Image {
	var newW, newH int
	if w >= h {
		newW = maxDimension
		newH = h * maxDimension / w
	} else {
		newH = maxDimension
		newW = w * maxDimension / h
	}
	if newH == 0 {
		newH = 1
	}
	if newW == 0 {
		newW = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, newW, newH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	return dst
}
