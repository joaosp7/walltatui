package preview

import (
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadScalesDown(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 400, 200))
	draw.Draw(source, source.Bounds(), image.NewUniform(color.RGBA{R: 255, A: 255}), image.Point{}, draw.Src)
	path := filepath.Join(t.TempDir(), "red.jpg")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(file, source, nil); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path, image.Pt(100, 100))
	if err != nil {
		t.Fatal(err)
	}
	if size := got.Bounds().Size(); size != image.Pt(100, 50) {
		t.Errorf("got size %v", size)
	}
	if r, g, b, _ := got.At(50, 25).RGBA(); r>>8 < 250 || g>>8 > 5 || b>>8 > 5 {
		t.Errorf("got color %d %d %d, want red", r>>8, g>>8, b>>8)
	}
}

func TestLoadRejectsCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.png")
	if err := os.WriteFile(path, []byte("not an image"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path, image.Pt(10, 10)); err == nil {
		t.Error("expected an error")
	}
}

func TestFit(t *testing.T) {
	tests := []struct{ size, box, want image.Point }{
		{image.Pt(50, 40), image.Pt(100, 100), image.Pt(50, 40)},
		{image.Pt(400, 200), image.Pt(100, 100), image.Pt(100, 50)},
		{image.Pt(200, 400), image.Pt(100, 100), image.Pt(50, 100)},
		{image.Pt(10000, 1), image.Pt(100, 100), image.Pt(100, 1)},
	}
	for _, test := range tests {
		if got := fit(test.size, test.box); got != test.want {
			t.Errorf("fit(%v, %v) = %v, want %v", test.size, test.box, got, test.want)
		}
	}
}
