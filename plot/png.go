package plot

import (
	"errors"
	"image"
	"image/png"
	"io"
	"os"
)

// SavePNG renders a fresh frame before opening the destination file.
// It creates or truncates path. Size limits are the same as for [Plot.WritePNG].
func (p *Plot) SavePNG(path string, width, height int) error {
	im, err := p.pngFrame(width, height)
	if err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	err = png.Encode(f, im)
	return errors.Join(err, f.Close())
}

// WritePNG encodes the current data at the requested pixel size. The caller owns w.
// Both dimensions must be positive, with at most 2^26 pixels in total.
// Export is synchronous and does not resize the widget or require a visible window.
func (p *Plot) WritePNG(w io.Writer, width, height int) error {
	if w == nil {
		return errors.New("plot: nil PNG writer")
	}
	im, err := p.pngFrame(width, height)
	if err != nil {
		return err
	}
	return png.Encode(w, im)
}

func (p *Plot) pngFrame(w, h int) (image.Image, error) {
	if w <= 0 || h <= 0 || w > (1<<26)/h {
		return nil, errors.New("plot: expected positive PNG dimensions up to 64 megapixels")
	}
	return p.render(w, h, 1)
}
