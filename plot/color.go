package plot

import (
	"encoding/hex"
	"fmt"
	"image/color"
	"math"
	"strings"
)

var palette = [...]color.NRGBA{Hex("0072B2"), Hex("E69F00"), Hex("009E73"), Hex("CC79A7")}

// ParseHex accepts RRGGBB or RRGGBBAA, optionally preceded by '#'.
func ParseHex(s string) (color.NRGBA, error) {
	raw := strings.TrimPrefix(s, "#")
	if len(raw) != 6 && len(raw) != 8 {
		return color.NRGBA{}, fmt.Errorf("plot: invalid HEX color %q", s)
	}
	v := [4]byte{3: 255}
	if _, err := hex.Decode(v[:], []byte(raw)); err != nil {
		return color.NRGBA{}, err
	}
	return color.NRGBA{R: v[0], G: v[1], B: v[2], A: v[3]}, nil
}

// Hex is for constant colors. It panics on malformed input.
func Hex(s string) color.NRGBA {
	c, err := ParseHex(s)
	if err != nil {
		panic(err)
	}
	return c
}

func fallback(c, other color.Color) color.Color {
	if c != nil {
		return c
	}
	return other
}

// over composites premultiplied RGBA components before measuring contrast.
func over(fg, bg color.Color) color.Color {
	r, g, b, a := fg.RGBA()
	x, y, z, _ := bg.RGBA()
	return color.RGBA64{R: uint16(r + x*(65535-a)/65535), G: uint16(g + y*(65535-a)/65535), B: uint16(b + z*(65535-a)/65535), A: 65535}
}

func luminance(c color.Color) float64 {
	linear := func(v uint32) float64 {
		x := float64(v) / 65535
		if x <= .04045 {
			return x / 12.92
		}
		return math.Pow((x+.055)/1.055, 2.4)
	}
	r, g, b, _ := c.RGBA()
	return .2126*linear(r) + .7152*linear(g) + .0722*linear(b)
}

func (o Outline) resolve(fg, bg color.Color, threshold, scale float64) (color.Color, float64) {
	if o.Mode == Off {
		return nil, 0
	}
	a, b := luminance(over(fg, bg))+.05, luminance(bg)+.05
	if o.Mode == Auto && max(a, b)/min(a, b) >= threshold {
		return nil, 0
	}
	if o.Width <= 0 {
		o.Width = 1
	}
	if o.Color == nil {
		o.Color = color.Black
		if 1.05/b > b/.05 {
			o.Color = color.White
		}
	}
	return o.Color, float64(o.Width) * scale
}
