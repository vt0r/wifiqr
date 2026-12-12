package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg" // register the JPEG decoder for logos
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	qr "github.com/piglig/go-qr/v2"
)

const (
	// quietZone is the width of the light margin around the symbol, in modules.
	quietZone = 4

	defaultStyle     = "square"
	defaultFinder    = "square"
	defaultLogoRatio = 0.2

	svgExt = ".svg"
	pngExt = ".png"
)

var (
	moduleShapes = map[string]qr.ModuleShape{
		defaultStyle: qr.ModuleSquare,
		"dots":       qr.ModuleDot,
		"rounded":    qr.ModuleRounded,
	}
	finderShapes = map[string]qr.FinderShape{
		defaultFinder: qr.FinderSquare,
		"rounded":     qr.FinderRounded,
		"circle":      qr.FinderCircle,
	}
)

// styleOptions holds the appearance options for image output.
type styleOptions struct {
	style         string
	finder        string
	foreground    string
	background    string
	gradient      string
	gradientAngle float64
	logo          string
	logoRatio     float64
}

// styled reports whether any option differs from the plain black-on-white code.
func (o *styleOptions) styled() bool {
	return o.style != defaultStyle || o.finder != defaultFinder ||
		o.foreground != "" || o.background != "" || o.gradient != "" || o.logo != ""
}

// renderOptions converts the style options to go-qr render options.
func (o *styleOptions) renderOptions() ([]qr.RenderOption, error) {
	shape, ok := moduleShapes[o.style]
	if !ok {
		return nil, fmt.Errorf("unknown style %q", o.style)
	}
	finder, ok := finderShapes[o.finder]
	if !ok {
		return nil, fmt.Errorf("unknown finder shape %q", o.finder)
	}
	opts := []qr.RenderOption{
		qr.WithModuleShape(shape),
		qr.WithFinderShape(finder),
		qr.WithQuietZone(quietZone),
	}

	if o.foreground != "" && o.gradient != "" {
		return nil, errors.New("use either a foreground color or a gradient, not both")
	}
	if o.foreground != "" {
		fg, err := parseColor(o.foreground)
		if err != nil {
			return nil, err
		}
		opts = append(opts, qr.WithForeground(fg))
	}
	if o.gradient != "" {
		gradient, err := o.gradientOption()
		if err != nil {
			return nil, err
		}
		opts = append(opts, gradient)
	}

	bg, err := o.backgroundColor()
	if err != nil {
		return nil, err
	}
	opts = append(opts, qr.WithBackground(bg))

	if o.logo != "" {
		logo, err := loadImage(o.logo)
		if err != nil {
			return nil, err
		}
		opts = append(opts, qr.WithLogo(logo, o.logoRatio))
	}

	return opts, nil
}

// gradientOption parses a gradient given as two comma-separated colors.
func (o *styleOptions) gradientOption() (qr.RenderOption, error) {
	parts := strings.Split(o.gradient, ",")
	if len(parts) != 2 {
		return nil, errors.New("a gradient needs two colors separated by a comma")
	}
	from, err := parseColor(strings.TrimSpace(parts[0]))
	if err != nil {
		return nil, err
	}
	to, err := parseColor(strings.TrimSpace(parts[1]))
	if err != nil {
		return nil, err
	}
	return qr.WithGradient(from, to, o.gradientAngle), nil
}

// backgroundColor returns the background color, white by default.
func (o *styleOptions) backgroundColor() (color.Color, error) {
	if o.background == "" {
		return color.White, nil
	}
	return parseColor(o.background)
}

// parseColor parses "transparent" or a hex color: #RGB, #RRGGBB or #RRGGBBAA.
func parseColor(s string) (color.Color, error) {
	if strings.EqualFold(s, "transparent") {
		return color.Transparent, nil
	}

	digits := strings.TrimPrefix(s, "#")
	if len(digits) == 3 {
		digits = string([]byte{digits[0], digits[0], digits[1], digits[1], digits[2], digits[2]})
	}
	if len(digits) == 6 {
		digits += "ff"
	}

	b, err := hex.DecodeString(digits)
	if err != nil || len(b) != 4 {
		return nil, fmt.Errorf("invalid color %q: use #RGB, #RRGGBB or #RRGGBBAA", s)
	}

	return color.NRGBA{R: b[0], G: b[1], B: b[2], A: b[3]}, nil
}

// loadImage reads a PNG or JPEG image from a file.
func loadImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("cannot read logo %s: %w", path, err)
	}
	return img, nil
}

// moduleScale returns the side of one module, in pixels, so that the symbol
// and its quiet zone fit in size pixels. The minimum is one pixel.
func moduleScale(code *qr.Code, size int) int {
	scale := size / (code.Size() + 2*quietZone)
	if scale < 1 {
		return 1
	}
	return scale
}

// writePNG writes the code as a PNG image that is size pixels wide and high.
// If size is not a multiple of the module count, the extra pixels go into the
// margin. If size is too small for the code, the image is larger than size.
func writePNG(w io.Writer, code *qr.Code, size int, opts []qr.RenderOption, bg color.Color) error {
	img, err := code.Image(append(opts, qr.WithScale(moduleScale(code, size)))...)
	if err != nil {
		return err
	}

	if side := img.Bounds().Dx(); side < size {
		canvas := image.NewRGBA(image.Rect(0, 0, size, size))
		draw.Draw(canvas, canvas.Bounds(), image.NewUniform(bg), image.Point{}, draw.Src)
		offset := (size - side) / 2
		draw.Draw(canvas, img.Bounds().Add(image.Pt(offset, offset)), img, image.Point{}, draw.Src)
		img = canvas
	}

	return png.Encode(w, img)
}

// writeSVG writes the code as an SVG image about size user units wide and high.
func writeSVG(w io.Writer, code *qr.Code, size int, opts []qr.RenderOption) error {
	return code.WriteSVG(w, append(opts, qr.WithScale(moduleScale(code, size)))...)
}

// isSVG reports whether the file name has the SVG extension.
func isSVG(filename string) bool {
	return strings.EqualFold(filepath.Ext(filename), svgExt)
}

// textString returns the code as Unicode block text, two module rows per
// line. Light modules are drawn as blocks, so the code reads correctly on a
// terminal with a dark background.
func textString(code *qr.Code) string {
	lo, hi := -quietZone, code.Size()+quietZone
	light := func(x, y int) bool {
		return y < hi && !code.Module(x, y)
	}

	var sb strings.Builder
	for y := lo; y < hi; y += 2 {
		for x := lo; x < hi; x++ {
			top, bottom := light(x, y), light(x, y+1)
			switch {
			case top && bottom:
				sb.WriteString("█")
			case top:
				sb.WriteString("▀")
			case bottom:
				sb.WriteString("▄")
			default:
				sb.WriteString(" ")
			}
		}
		sb.WriteString("\n")
	}

	return sb.String()
}
