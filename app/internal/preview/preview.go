// Package preview decodes images and scales them down for the terminal.
package preview

import (
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

// Load decodes the image at path and scales it down to fit inside box, in
// pixels, keeping its aspect ratio. Smaller images keep their size.
func Load(path string, box image.Point) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	source, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}
	size := fit(source.Bounds().Size(), box)
	if size == source.Bounds().Size() {
		return source, nil
	}
	scaled := image.NewRGBA(image.Rectangle{Max: size})
	draw.BiLinear.Scale(scaled, scaled.Bounds(), source, source.Bounds(), draw.Src, nil)
	return scaled, nil
}

// fit returns the largest size with the aspect ratio of size that is no bigger
// than size or box.
func fit(size, box image.Point) image.Point {
	if size.X <= box.X && size.Y <= box.Y {
		return size
	}
	if size.X*box.Y > size.Y*box.X {
		return image.Pt(max(box.X, 1), max(size.Y*box.X/size.X, 1))
	}
	return image.Pt(max(size.X*box.Y/size.Y, 1), max(box.Y, 1))
}
