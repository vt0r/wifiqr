package main

import (
	"bytes"
	"image/color"
	"image/png"
	"math/rand"
	"testing"

	qr "github.com/piglig/go-qr/v2"
	"github.com/reugn/wifiqr"
)

//nolint:gosec
func Test_generateCode(t *testing.T) {
	const letterBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

	b := make([]byte, 7100)
	for i := range b {
		b[i] = letterBytes[rand.Intn(len(letterBytes))]
	}
	longString := string(b)

	type args struct {
		ssid     string
		key      string
		encoding wifiqr.EncryptionProtocol
		hidden   bool
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "encoder success",
			args: args{
				ssid:     "testssid",
				key:      "testkeytestkey",
				encoding: wifiqr.WPA2,
				hidden:   false,
			},
			want:    "WIFI:S:testssid;T:WPA2;P:testkeytestkey;H:false;",
			wantErr: false,
		},
		{
			name: "encoder failure",
			args: args{
				ssid:     longString,
				key:      "test",
				encoding: wifiqr.WPA2,
				hidden:   false,
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := generateCode(wifiqr.NewConfig(tt.args.ssid, tt.args.key, tt.args.encoding, tt.args.hidden))
			if (err != nil) != tt.wantErr {
				t.Errorf("generateCode() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if text := decodePNG(t, got, 512, nil); text != tt.want {
					t.Errorf("generateCode() decoded text = %q, want %q", text, tt.want)
				}
			}
		})
	}
}

// decodePNG renders the code with writePNG, checks that the image is size
// pixels wide and high, and returns the decoded text.
func decodePNG(t *testing.T, code *qr.Code, size int, opts []qr.RenderOption) string {
	t.Helper()

	var buf bytes.Buffer
	if err := writePNG(&buf, code, size, opts, color.White); err != nil {
		t.Fatalf("writePNG() error = %v", err)
	}

	img, err := png.Decode(&buf)
	if err != nil {
		t.Fatalf("png.Decode() error = %v", err)
	}
	if b := img.Bounds(); b.Dx() != size || b.Dy() != size {
		t.Fatalf("image size = %dx%d, want %dx%d", b.Dx(), b.Dy(), size, size)
	}

	res, err := qr.Decode(img)
	if err != nil {
		t.Fatalf("qr.Decode() error = %v", err)
	}

	return res.Text
}

func Test_validateAndGetFileName(t *testing.T) {
	const want = "imagefilename.png"

	type args struct {
		filename string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "no png suffix",
			args: args{
				filename: "imagefilename",
			},
			want: want,
		},
		{
			name: "with svg suffix",
			args: args{
				filename: "imagefilename.svg",
			},
			want: "imagefilename.svg",
		},
		{
			name: "with png suffix",
			args: args{
				filename: want,
			},
			want: want,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validateAndGetFilename(tt.args.filename); got != tt.want {
				t.Errorf("validateAndGetFileName() = %v, want %v", got, tt.want)
			}
		})
	}
}
