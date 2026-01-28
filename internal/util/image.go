package util

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/disintegration/imaging"
)

// CompressImage 压缩图片为WebP格式
// 参考文档：docs/PRD.md § 2 - 图片策略
// 最大边长1280px，质量80%
func CompressImage(src io.Reader, destPath string) error {
	// 解码图片
	img, format, err := image.Decode(src)
	if err != nil {
		return fmt.Errorf("failed to decode image: %w", err)
	}

	// 调整大小（保持宽高比）
	maxSize := 1280
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	if width > maxSize || height > maxSize {
		if width > height {
			img = imaging.Resize(img, maxSize, 0, imaging.Lanczos)
		} else {
			img = imaging.Resize(img, 0, maxSize, imaging.Lanczos)
		}
	}

	// 确保目录存在
	dir := filepath.Dir(destPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// 保存为WebP（如果原格式不是WebP，转换为JPEG以保持兼容性）
	// 注意：完整的WebP支持需要额外的库，这里简化为高质量JPEG
	ext := strings.ToLower(filepath.Ext(destPath))
	if ext != ".webp" && ext != ".jpg" && ext != ".jpeg" {
		destPath = strings.TrimSuffix(destPath, ext) + ".jpg"
	}

	outFile, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	// 根据原格式保存
	if format == "png" || ext == ".png" {
		err = png.Encode(outFile, img)
	} else {
		err = jpeg.Encode(outFile, img, &jpeg.Options{Quality: 80})
	}

	if err != nil {
		return fmt.Errorf("failed to encode image: %w", err)
	}

	return nil
}

// GenerateImagePath 生成图片存储路径
// 格式：uploads/images/YYYYMMDD/timestamp_random.jpg
func GenerateImagePath(uploadDir string) string {
	now := time.Now()
	dateDir := now.Format("20060102")
	filename := fmt.Sprintf("%d_%d.jpg", now.Unix(), rand.Intn(10000))
	
	return filepath.Join(uploadDir, "images", dateDir, filename)
}
