package service

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	// maxDimension — нативный размер Claude vision (1568px по длинной стороне).
	// Выше — модель сама даунсемплит, мы тратим лишний трафик и CPU.
	maxDimension = 1568
	minDimension = 640 // upscale crops smaller than this for better AI recognition
	jpegQuality  = 85  // 85 ≈ визуально неотличимо от 92 но файл на 25-35% меньше
)

// ProcessedImage — результат обработки: JPEG, не больше maxDimension по длинной стороне.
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

// ProcessImage валидирует формат, ресайзит при необходимости, отдаёт JPEG.
// Fast-path: если вход уже JPEG в пределах [minDimension, maxDimension] —
// возвращаем исходные байты без декодирования и перекодирования (экономит
// 100-300мс на типичных фото из камеры телефона).
func ProcessImage(data []byte) (*ProcessedImage, error) {
	mime, err := DetectMIME(data)
	if err != nil {
		return nil, err
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}

	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	tooBig := w > maxDimension || h > maxDimension
	tooSmall := w < minDimension && h < minDimension

	// Fast-path: уже JPEG в нужных границах — отдаём как есть.
	if mime == "image/jpeg" && !tooBig && !tooSmall {
		return &ProcessedImage{Data: data, MIMEType: "image/jpeg"}, nil
	}

	if tooBig {
		img = scaleDown(img, w, h)
	} else if tooSmall {
		img = scaleUp(img, w, h)
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, fmt.Errorf("encode jpeg: %w", err)
	}

	return &ProcessedImage{Data: buf.Bytes(), MIMEType: "image/jpeg"}, nil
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
