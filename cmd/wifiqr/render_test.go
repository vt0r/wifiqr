package main

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	qr "github.com/piglig/go-qr/v2"
	"github.com/reugn/wifiqr"
)

const (
	testURI = "WIFI:T:WPA;S:MyNet;P:MyPassword;;"
	testPNG = "a.png"
)

func testCode(t *testing.T) *qr.Code {
	t.Helper()

	code, err := wifiqr.InitCode(&wifiqr.Config{SSID: "MyNet", Key: "MyPassword", Encryption: wifiqr.WPA3})
	if err != nil {
		t.Fatal(err)
	}
	return code
}

// plainStyle returns the style options for the default black-on-white code.
func plainStyle() styleOptions {
	return styleOptions{style: defaultStyle, finder: defaultFinder, logoRatio: defaultLogoRatio}
}

func Test_parseColor(t *testing.T) {
	tests := []struct {
		in      string
		want    color.Color
		wantErr bool
	}{
		{in: "#1a237e", want: color.NRGBA{R: 0x1a, G: 0x23, B: 0x7e, A: 0xff}},
		{in: "1A237E80", want: color.NRGBA{R: 0x1a, G: 0x23, B: 0x7e, A: 0x80}},
		{in: "#fff", want: color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}},
		{in: "Transparent", want: color.Transparent},
		{in: "#12345", wantErr: true},
		{in: "#gggggg", wantErr: true},
		{in: "red", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := parseColor(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseColor() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("parseColor() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_renderOptions_errors(t *testing.T) {
	tests := []struct {
		name   string
		out    outputOptions
		modify func(*styleOptions)
	}{
		{name: "style without output file", modify: func(s *styleOptions) { s.style = "dots" }},
		{name: "unknown style", out: outputOptions{filename: testPNG}, modify: func(s *styleOptions) { s.style = "stars" }},
		{name: "unknown finder", out: outputOptions{filename: testPNG}, modify: func(s *styleOptions) { s.finder = "x" }},
		{name: "foreground and gradient", out: outputOptions{filename: testPNG}, modify: func(s *styleOptions) {
			s.foreground, s.gradient = "#000", "#000,#111"
		}},
		{name: "gradient with one color", out: outputOptions{filename: testPNG}, modify: func(s *styleOptions) {
			s.gradient = "#000"
		}},
		{name: "missing logo", out: outputOptions{filename: testPNG}, modify: func(s *styleOptions) {
			s.logo = filepath.Join(t.TempDir(), "missing.png")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.out.style = plainStyle()
			tt.modify(&tt.out.style)
			if _, err := renderOptions(tt.out); err == nil {
				t.Error("renderOptions() error = nil, want an error")
			}
		})
	}
}

// TestStyledCodes renders styled codes and checks that they decode.
func TestStyledCodes(t *testing.T) {
	logo := filepath.Join(t.TempDir(), "logo.png")
	writeTestLogo(t, logo)

	tests := []struct {
		name   string
		modify func(*styleOptions)
	}{
		{name: "plain", modify: func(*styleOptions) {}},
		{name: "dots, circle finders, colors", modify: func(s *styleOptions) {
			s.style, s.finder, s.foreground, s.background = "dots", "circle", "#1a237e", "#fff8e1"
		}},
		{name: "rounded, gradient, transparent", modify: func(s *styleOptions) {
			s.style, s.finder, s.background = "rounded", "rounded", "transparent"
			s.gradient, s.gradientAngle = "#1a237e,#4a148c", 45
		}},
		{name: "logo", modify: func(s *styleOptions) { s.logo = logo }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := outputOptions{filename: testPNG, style: plainStyle()}
			tt.modify(&out.style)

			opts, err := renderOptions(out)
			if err != nil {
				t.Fatal(err)
			}
			code := testCode(t)
			if err := code.Verify(opts...); err != nil {
				t.Fatalf("Verify() error = %v", err)
			}
			// 333 is not a multiple of the module count, so writePNG pads the image.
			if text := decodePNG(t, code, 333, opts); text != testURI {
				t.Errorf("decoded text = %q, want %q", text, testURI)
			}

			var svg bytes.Buffer
			if err := writeSVG(&svg, code, 333, opts); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(svg.String(), "<svg") {
				t.Error("writeSVG() output has no <svg> element")
			}
		})
	}
}

func TestLowContrastIsRejected(t *testing.T) {
	out := outputOptions{filename: testPNG, style: plainStyle()}
	out.style.foreground = "#dddddd"

	opts, err := renderOptions(out)
	if err != nil {
		t.Fatal(err)
	}
	if err := testCode(t).Verify(opts...); !errors.Is(err, qr.ErrUnreadable) {
		t.Errorf("Verify() error = %v, want ErrUnreadable", err)
	}
}

func Test_textString(t *testing.T) {
	code := testCode(t)
	lines := strings.Split(strings.TrimSuffix(textString(code), "\n"), "\n")

	side := code.Size() + 2*quietZone
	if want := (side + 1) / 2; len(lines) != want {
		t.Fatalf("line count = %d, want %d", len(lines), want)
	}

	// The first line is quiet zone: light modules, drawn as full blocks.
	if want := strings.Repeat("█", side); lines[0] != want {
		t.Errorf("first line = %q, want only full blocks", lines[0])
	}
	for i, line := range lines {
		if n := len([]rune(line)); n != side {
			t.Errorf("line %d has %d characters, want %d", i, n, side)
		}
	}
}

func writeTestLogo(t *testing.T, path string) {
	t.Helper()

	img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, color.NRGBA{R: 0xd3, G: 0x2f, B: 0x2f, A: 0xff})
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}
