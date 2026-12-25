// Package appicon extracts application icons embedded in APK and Windows EXE files
// so the file manager can display the real app icon in listings.
package appicon

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
)

var (
	ErrUnsupported = errors.New("app icon extraction is not supported for this file")
	ErrNoIcon      = errors.New("no application icon found in file")
)

const (
	maxIconInputBytes = 12 << 20 // 12 MiB per embedded icon image
	maxIconDimension  = 4096
	outputIconSize    = 256
)

// Supported reports whether the filename extension can have an app icon extracted.
func Supported(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return ext == ".apk" || ext == ".exe"
}

// ExtractIcon extracts and normalizes an app icon from realPath and returns PNG bytes.
func ExtractIcon(realPath, filename string) ([]byte, error) {
	if !Supported(filename) {
		return nil, ErrUnsupported
	}
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".apk":
		return extractAPK(realPath)
	case ".exe":
		return extractPE(realPath)
	default:
		return nil, ErrUnsupported
	}
}

// ExtractCached returns a cached normalized PNG icon, extracting it on first use.
// Negative results are cached as an empty file to avoid repeatedly parsing bad archives.
func ExtractCached(realPath, filename string, modTime time.Time, size int64) ([]byte, error) {
	if !Supported(filename) {
		return nil, ErrUnsupported
	}
	cacheDir := appIconCacheDir()
	cacheKey := cacheKeyFor(realPath, modTime, size)
	cachePath := filepath.Join(cacheDir, cacheKey+".png")
	if data, err := os.ReadFile(cachePath); err == nil {
		if len(data) == 0 {
			return nil, ErrNoIcon
		}
		return data, nil
	}

	data, err := ExtractIcon(realPath, filename)
	if err != nil {
		writeCacheFile(cachePath, nil)
		return nil, err
	}
	writeCacheFile(cachePath, data)
	return data, nil
}

func appIconCacheDir() string {
	base := settings.Config.Server.CacheDir
	if strings.TrimSpace(base) == "" {
		base = filepath.Join(os.TempDir(), "filebrowser-cache")
	}
	return filepath.Join(base, "appicons")
}

func cacheKeyFor(realPath string, modTime time.Time, size int64) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d", realPath, size, modTime.UnixNano())))
	return hex.EncodeToString(sum[:16])
}

func writeCacheFile(path string, data []byte) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, ".appicon-*")
	if err != nil {
		return
	}
	tmpName := tmp.Name()
	_, werr := tmp.Write(data)
	cerr := tmp.Close()
	if werr != nil || cerr != nil {
		_ = os.Remove(tmpName)
		return
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
	}
}

// normalizeIcon decodes an embedded icon image (PNG/WebP/JPEG/GIF) and encodes a
// clean PNG no larger than 256x256.
func normalizeIcon(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, ErrNoIcon
	}
	if len(data) > maxIconInputBytes {
		return nil, fmt.Errorf("icon data too large")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode icon config: %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxIconDimension || cfg.Height > maxIconDimension {
		return nil, fmt.Errorf("invalid icon dimensions %dx%d", cfg.Width, cfg.Height)
	}
	if int64(cfg.Width)*int64(cfg.Height) > 16*1024*1024 {
		return nil, fmt.Errorf("icon dimensions too large")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode icon: %w", err)
	}
	return encodeIconImage(img)
}

// encodeIconImage converts img to RGBA, scales it down to at most 256x256 and encodes PNG.
func encodeIconImage(img image.Image) ([]byte, error) {
	b := img.Bounds()
	rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)

	w, h := rgba.Bounds().Dx(), rgba.Bounds().Dy()
	if w > outputIconSize || h > outputIconSize {
		scale := float64(outputIconSize) / float64(max(w, h))
		nw := max(1, int(float64(w)*scale+0.5))
		nh := max(1, int(float64(h)*scale+0.5))
		dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
		draw.CatmullRom.Scale(dst, dst.Bounds(), rgba, rgba.Bounds(), draw.Over, nil)
		rgba = dst
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, rgba); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// readLimited reads at most max+1 bytes from r and errors if the content exceeds max.
func readLimited(r io.Reader, max int64) ([]byte, error) {
	if max <= 0 {
		return nil, fmt.Errorf("invalid read limit")
	}
	lr := io.LimitReader(r, max+1)
	data, err := io.ReadAll(lr)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > max {
		return nil, fmt.Errorf("data exceeds limit of %d bytes", max)
	}
	return data, nil
}
