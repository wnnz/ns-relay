package nodeimage

import (
	"errors"
	"net/http"
	"path/filepath"
	"strings"
)

const (
	// MaxUploadBytes restricts single image uploads to 20 MiB.
	MaxUploadBytes = 20 << 20
)

var allowedMIMEs = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/gif":  ".gif",
	"image/webp": ".webp",
	"image/avif": ".avif",
}

// ValidateImage verifies image size and magic-byte MIME type before forwarding to NodeImage.
func ValidateImage(filename string, data []byte) (string, string, error) {
	if len(data) == 0 {
		return "", "", errors.New("上传的图片内容为空")
	}
	if len(data) > MaxUploadBytes {
		return "", "", errors.New("单张图片大小不能超过 20MB")
	}

	mimeType := http.DetectContentType(data)
	// Handle AVIF ISO BMFF signature where DetectContentType may return application/octet-stream.
	if mimeType == "application/octet-stream" && len(data) >= 12 && string(data[4:8]) == "ftyp" &&
		(string(data[8:12]) == "avif" || string(data[8:12]) == "avis") {
		mimeType = "image/avif"
	}

	ext, ok := allowedMIMEs[mimeType]
	if !ok {
		return "", "", errors.New("仅支持 PNG、JPEG、GIF、WebP、AVIF 格式图片")
	}

	safeName := strings.TrimSpace(filepath.Base(filename))
	if safeName == "" || safeName == "." || safeName == "/" {
		safeName = "image" + ext
	}
	if filepath.Ext(safeName) == "" {
		safeName += ext
	}
	return safeName, mimeType, nil
}
