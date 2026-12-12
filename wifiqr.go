package wifiqr

import (
	"strconv"
	"strings"

	qr "github.com/piglig/go-qr/v2"
)

// There are several levels of error detection/recovery capacity. Higher levels
// of error recovery are able to correct more errors, with the trade-off of
// increased symbol size. The highest level also leaves room for a logo.
const defaultRecoveryLevel = qr.ECCHigh

// InitCode returns the QR code for the configuration. Render it with the
// methods of qr.Code, for example PNG, SVG or Image.
func InitCode(config *Config) (*qr.Code, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	return qr.Encode(buildSchema(config), qr.WithECC(defaultRecoveryLevel))
}

// escapeString escapes the special characters with a backslash.
func escapeString(s string) string {
	// https://github.com/zxing/zxing/wiki/Barcode-Contents#wi-fi-network-config-android-ios-11

	for _, c := range []byte{'\\', ';', ',', '"', ':'} {
		s = strings.ReplaceAll(s, string(c), `\`+string(c))
	}

	return s
}

// WIFI:S:My_SSID;T:WPA;P:key goes here;H:false;
// ^    ^         ^     ^               ^
// |    |         |     |               +-- hidden SSID (true/false)
// |    |         |     +-- WPA key
// |    |         +-- encryption type
// |    +-- ESSID
// +-- code type
func buildSchema(config *Config) string {
	if config.Encryption == WPA3 {
		return buildWPA3Schema(config)
	}

	return "WIFI:S:" +
		escapeString(config.SSID) +
		";T:" +
		config.Encryption.Code() +
		";P:" +
		escapeString(config.Key) +
		";H:" +
		strconv.FormatBool(config.Hidden) +
		";"
}

// percentEncode encodes a value for the WIFI URI defined in section 8.1 of the
// WPA3 Specification. Octets outside the "printable" set (%x20-3a / %x3c-7e)
// are percent-encoded. The semicolon is outside that set. The percent sign is
// also encoded, so that a parser does not decode a literal "%41" as "A".
func percentEncode(s string) string {
	const hex = "0123456789ABCDEF"

	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 || c > 0x7e || c == ';' || c == '%' {
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&0x0f])
			continue
		}
		b.WriteByte(c)
	}

	return b.String()
}

// buildWPA3Schema builds the WIFI URI defined in section 8.1 of the WPA3
// Specification. The components occur in the order of the WIFI-qr ABNF rule:
//
//	WIFI:T:WPA;R:1;S:MyNet;H:true;I:id;P:MyPassword;K:base64key;;
func buildWPA3Schema(config *Config) string {
	var b strings.Builder

	b.WriteString("WIFI:")
	writeField(&b, "T", config.Encryption.Code())
	if td := config.transitionDisable(); td != 0 {
		writeField(&b, "R", strings.ToUpper(strconv.FormatInt(int64(td), 16)))
	}
	writeField(&b, "S", percentEncode(config.SSID))
	if config.Hidden {
		writeField(&b, "H", "true")
	}
	if config.PasswordID != "" {
		writeField(&b, "I", percentEncode(config.PasswordID))
	}
	writeField(&b, "P", percentEncode(config.Key))
	if config.PublicKey != "" {
		writeField(&b, "K", config.PublicKey)
	}
	b.WriteString(";")

	return b.String()
}

// writeField writes one "name:value;" component of the WIFI URI.
func writeField(b *strings.Builder, name, value string) {
	b.WriteString(name)
	b.WriteByte(':')
	b.WriteString(value)
	b.WriteByte(';')
}
