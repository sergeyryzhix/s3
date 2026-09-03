package imageutil

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const (
	jpegQuality  = 75
	maxImageSize = 10 << 20 // 10 MB
)

func CompressToJPEG(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", path, err)
	}
	if info.Size() > maxImageSize {
		return nil, fmt.Errorf("file %s: size %d exceeds limit %d", path, info.Size(), maxImageSize)
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	limited := io.LimitReader(f, maxImageSize)
	img, format, err := image.Decode(limited)
	if err != nil {
		return nil, fmt.Errorf("decode %s (supported: jpeg, png): %w", path, err)
	}
	if format == "" {
		return nil, fmt.Errorf("decode %s: unknown image format", path)
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, fmt.Errorf("encode jpeg %s: %w", path, err)
	}

	return buf.Bytes(), nil
}

func IsImage(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".jpg", ".jpeg", ".jfif", ".png":
		return true
	default:
		return false
	}
}

func JPEGObjectName(prefix, fileName string) string {
	base := strings.TrimSuffix(fileName, filepath.Ext(fileName))
	return path.Join(prefix, base+".jpg")
}
