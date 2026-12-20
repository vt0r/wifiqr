package wifiqr

import (
	"testing"

	qr "github.com/piglig/go-qr/v2"
)

const (
	testSSID = "ssid1"
	testKey  = "key1"
)

// TestCode encodes each configuration, decodes the rendered image and
// compares the decoded text with the URI.
func TestCode(t *testing.T) {
	tests := []struct {
		name   string
		config *Config
	}{
		{name: wpa2Str, config: NewConfig(testSSID, "1234", WPA2, false)},
		{name: "open, hidden", config: NewConfig(testSSID, "", NONE, true)},
		{name: "escaped characters", config: NewConfig(`a;b,c`, `x\y:z"`, WPA2, false)},
		{name: "WPA3 emoji", config: &Config{SSID: "🗿", Key: "pw", Encryption: WPA3}},
		{name: "WPA3 with percent-encoding", config: &Config{
			SSID: "Café;Net", Key: "p%ss;wörd", Encryption: WPA3, WPA3Only: true, PasswordID: "guest",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, err := InitCode(tt.config)
			if err != nil {
				t.Fatal(err)
			}
			if code.ECC() != defaultRecoveryLevel {
				t.Errorf("ECC() = %v, want %v", code.ECC(), defaultRecoveryLevel)
			}
			img, err := code.Image()
			if err != nil {
				t.Fatal(err)
			}
			res, err := qr.Decode(img)
			if err != nil {
				t.Fatal(err)
			}
			if want := buildSchema(tt.config); res.Text != want {
				t.Errorf("decoded text = %q, want %q", res.Text, want)
			}
		})
	}
}

func Test_escapeString(t *testing.T) {
	type args struct {
		in string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "all escapes",
			args: args{
				in: `abc\;,":xyz`,
			},
			want: `abc\\\;\,\"\:xyz`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := escapeString(tt.args.in); got != tt.want {
				t.Errorf("escapeString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_buildSchema(t *testing.T) {
	type args struct {
		config *Config
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "no encryption protocol",
			args: args{
				config: &Config{
					SSID:       testSSID,
					Encryption: NONE,
				},
			},
			want: `WIFI:S:ssid1;T:nopass;P:;H:false;;`,
		},
		{
			name: "WEP encryption protocol",
			args: args{
				config: &Config{
					SSID:       testSSID,
					Key:        testKey,
					Encryption: WEP,
				},
			},
			want: `WIFI:S:ssid1;T:WEP;P:key1;H:false;;`,
		},
		{
			name: "WPA encryption protocol",
			args: args{
				config: &Config{
					SSID:       testSSID,
					Key:        testKey,
					Encryption: WPA,
				},
			},
			want: `WIFI:S:ssid1;T:WPA;P:key1;H:false;;`,
		},
		{
			name: "WPA2 encryption protocol",
			args: args{
				config: &Config{
					SSID:       testSSID,
					Key:        testKey,
					Encryption: WPA2,
				},
			},
			want: `WIFI:S:ssid1;T:WPA;P:key1;H:false;;`,
		},
		{
			name: "WPA2 encryption protocol, hidden",
			args: args{
				config: &Config{
					SSID:       testSSID,
					Key:        testKey,
					Encryption: WPA2,
					Hidden:     true,
				},
			},
			want: `WIFI:S:ssid1;T:WPA;P:key1;H:true;;`,
		},
		{
			name: "escaped characters, WPA2 encryption protocol",
			args: args{
				config: &Config{
					SSID:       `abc\;,":xyz`,
					Key:        `xyz\;,":abc`,
					Encryption: WPA2,
					Hidden:     false,
				},
			},
			want: `WIFI:S:abc\\\;\,\"\:xyz;T:WPA;P:xyz\\\;\,\"\:abc;H:false;;`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := buildSchema(tt.args.config); got != tt.want {
				t.Errorf("buildSchema() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_buildWPA3Schema(t *testing.T) {
	const ssid = "MyNet"
	const pk = "MDkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDIgADURzxmttZoIRIPWGoQMV00XHWCAQIhXruVWOz0NjlkIA="
	tests := []struct {
		name   string
		config *Config
		want   string
	}{
		{
			name:   "spec example 1: transition mode",
			config: &Config{SSID: ssid, Key: "MyPassword", Encryption: WPA3},
			want:   `WIFI:T:WPA;S:MyNet;P:MyPassword;;`,
		},
		{
			name:   "spec example 2: WPA3-Personal only",
			config: &Config{SSID: ssid, Key: "MyPassword", Encryption: WPA3, WPA3Only: true},
			want:   `WIFI:T:WPA;R:1;S:MyNet;P:MyPassword;;`,
		},
		{
			name: "spec example 3: SAE-PK only",
			config: &Config{SSID: ssid, Key: "a2bc-de3f-ghi4", Encryption: WPA3,
				SAEPKOnly: true, PublicKey: pk},
			want: `WIFI:T:WPA;R:3;S:MyNet;P:a2bc-de3f-ghi4;K:` + pk + `;;`,
		},
		{
			name: "hidden with password identifier",
			config: &Config{SSID: ssid, Key: "pw", Encryption: WPA3, Hidden: true,
				PasswordID: "guest"},
			want: `WIFI:T:WPA;S:MyNet;H:true;I:guest;P:pw;;`,
		},
		{
			name:   "percent-encoding",
			config: &Config{SSID: `a;b%c`, Key: "x\\,\":y\u00e9\t", Encryption: WPA3},
			want:   `WIFI:T:WPA;S:a%3Bb%25c;P:x\,":yé%09;;`,
		},
		{
			name:   "emoji SSID stays raw UTF-8",
			config: &Config{SSID: "🗿", Key: "pw", Encryption: WPA3, WPA3Only: true},
			want:   `WIFI:T:WPA;R:1;S:🗿;P:pw;;`,
		},
		{
			name:   "invalid UTF-8 and control characters",
			config: &Config{SSID: "a\xffb", Key: "x\u0085\x7f", Encryption: WPA3},
			want:   `WIFI:T:WPA;S:a%FFb;P:x%C2%85%7F;;`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.config.Validate(); err != nil {
				t.Fatalf("Validate() error = %v", err)
			}
			if got := buildSchema(tt.config); got != tt.want {
				t.Errorf("buildSchema() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name   string
		config *Config
	}{
		{name: "WPA3 option with WPA2", config: &Config{SSID: "n", Key: "k", Encryption: WPA2, WPA3Only: true}},
		{name: "password identifier with NONE", config: &Config{SSID: "n", Encryption: NONE, PasswordID: "id"}},
		{name: "WPA3 without password", config: &Config{SSID: "n", Encryption: WPA3}},
		{name: "SAE-PK only without key", config: &Config{SSID: "n", Key: "k", Encryption: WPA3, SAEPKOnly: true}},
		{name: "SAE-PK key not base64", config: &Config{SSID: "n", Key: "k", Encryption: WPA3, PublicKey: "a;b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.config.Validate(); err == nil {
				t.Error("Validate() error = nil, want an error")
			}
			if _, err := InitCode(tt.config); err == nil {
				t.Error("InitCode() error = nil, want an error")
			}
		})
	}
}
