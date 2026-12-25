package appicon

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestSupported(t *testing.T) {
	cases := map[string]bool{
		"app.apk":     true,
		"APP.APK":     true,
		"setup.exe":   true,
		"Setup.EXE":   true,
		"readme.txt":  false,
		"archive.zip": false,
	}
	for name, want := range cases {
		if got := Supported(name); got != want {
			t.Fatalf("Supported(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestExtractIconUnsupported(t *testing.T) {
	if _, err := ExtractIcon("missing.txt", "missing.txt"); err != ErrUnsupported {
		t.Fatalf("expected ErrUnsupported, got %v", err)
	}
}

func TestAPKFallbackIcon(t *testing.T) {
	dir := t.TempDir()
	apkPath := filepath.Join(dir, "demo.apk")
	f, err := os.Create(apkPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	// 64x64 red PNG as a fallback launcher-like resource.
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.SetRGBA(x, y, color.RGBA{uint8(100 + x*2), uint8(30 + y*3), uint8((x*y)%200 + 20), 255})
		}
	}
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatal(err)
	}
	w, err := zw.Create("res/mipmap-xxxhdpi-v4/ic_launcher.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(pngBuf.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := ExtractIcon(apkPath, "demo.apk")
	if err != nil {
		t.Fatalf("fallback APK icon extraction failed: %v", err)
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		t.Fatalf("extracted icon is not valid PNG: %v", err)
	}
}
