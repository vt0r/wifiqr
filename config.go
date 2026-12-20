package wifiqr

import (
	"encoding/base64"
	"errors"
	"strings"
)

// EncryptionProtocol represents a WiFi encryption protocol.
type EncryptionProtocol int

const (
	WPA2 EncryptionProtocol = iota
	WPA
	WEP
	NONE
	// WPA3 selects the WIFI URI format defined in section 8 of the
	// Wi-Fi Alliance WPA3 Specification. The URI also works for
	// WPA2-Personal and WPA3-Personal Transition Mode networks.
	WPA3

	wpa3Str = "WPA3"
	wpa2Str = "WPA2"
	wpaStr  = "WPA"
	wepStr  = "WEP"
	noneStr = "NONE"

	// The ZXing format uses "WPA" for WPA and WPA2 networks.
	wpa2Code = wpaStr
	wpaCode  = wpaStr
	wepCode  = wepStr
	noneCode = "nopass"
	// The WPA3 specification uses "WPA" for all password-based networks.
	wpa3Code = wpaStr
)

// String returns the string representation of the EncryptionProtocol.
func (ep EncryptionProtocol) String() string {
	switch ep {
	case WPA2:
		return wpa2Str
	case WPA:
		return wpaStr
	case WEP:
		return wepStr
	case NONE:
		return noneStr
	case WPA3:
		return wpa3Str
	}
	return ""
}

// Code returns a string code for the EncryptionProtocol.
func (ep EncryptionProtocol) Code() string {
	switch ep {
	case WPA2:
		return wpa2Code
	case WPA:
		return wpaCode
	case WEP:
		return wepCode
	case NONE:
		return noneCode
	case WPA3:
		return wpa3Code
	}
	return ""
}

// NewEncryptionProtocol returns a new EncryptionProtocol from the specified string.
func NewEncryptionProtocol(t string) (EncryptionProtocol, error) {
	switch strings.ToUpper(t) {
	case wpa3Str:
		return WPA3, nil
	case wpa2Str:
		return WPA2, nil
	case wpaStr:
		return WPA, nil
	case wepStr:
		return WEP, nil
	case noneStr, noneCode, "":
		return NONE, nil
	}
	return WPA2, errors.New("no such protocol")
}

// Config is the Wi-Fi network configuration parameters.
type Config struct {
	// The Service Set Identifier (SSID) is the name of the wireless network.
	// It can be contained in the beacons sent out by APs, or it can be ‘hidden’ so that clients
	// who wish to associate must first know the name of the network. Early security guidance was
	// to hide the SSID of your network, but modern networking tools can detect the SSID by simply
	// watching for legitimate client association, as SSIDs are transmitted in cleartext.
	SSID string
	// A pre-shared key (PSK).
	Key string
	// The wireless network encryption protocol (WEP, WPA, WPA2, WPA3).
	Encryption EncryptionProtocol
	// Defines if the SSID is ‘hidden’.
	Hidden bool

	// The fields below apply only to the WPA3 encryption protocol.

	// WPA3Only disables WPA3-Personal Transition Mode (the "R:" Transition
	// Disable bit 0). Devices that support Transition Disable then use SAE only.
	WPA3Only bool
	// SAEPKOnly disables SAE without SAE-PK and all PSK algorithms
	// (Transition Disable bits 0 and 1). It requires PublicKey.
	SAEPKOnly bool
	// PasswordID is the SAE password identifier ("I:"), if the password has one.
	PasswordID string
	// PublicKey is the base64-encoded SAE-PK public key ("K:"): the DER of the
	// ASN.1 SubjectPublicKeyInfo in compressed form.
	PublicKey string
}

// Transition Disable bitmap bits (WPA3 Specification, Table 6).
const (
	transitionDisableWPA3Personal = 1 << 0
	transitionDisableSAEPK        = 1 << 1
)

// transitionDisable returns the Transition Disable bitmap for the configuration.
func (c *Config) transitionDisable() int {
	var bitmap int
	if c.WPA3Only || c.SAEPKOnly {
		bitmap |= transitionDisableWPA3Personal
	}
	if c.SAEPKOnly {
		bitmap |= transitionDisableSAEPK
	}
	return bitmap
}

// Validate returns an error if the configuration cannot produce a valid code.
func (c *Config) Validate() error {
	if c.Encryption != WPA3 {
		if c.WPA3Only || c.SAEPKOnly || c.PasswordID != "" || c.PublicKey != "" {
			return errors.New("WPA3 options require the WPA3 encryption protocol")
		}
		return nil
	}

	if c.Key == "" {
		return errors.New("the WPA3 encryption protocol requires a password")
	}
	if c.SAEPKOnly && c.PublicKey == "" {
		return errors.New("SAE-PK only mode requires an SAE-PK public key")
	}
	if c.PublicKey != "" {
		if _, err := base64.StdEncoding.Strict().DecodeString(c.PublicKey); err != nil {
			return errors.New("the SAE-PK public key is not valid base64")
		}
	}
	return nil
}

// NewConfig returns a new Config.
func NewConfig(ssid string, key string, enc EncryptionProtocol, hidden bool) *Config {
	return &Config{
		SSID:       ssid,
		Key:        key,
		Encryption: enc,
		Hidden:     hidden,
	}
}
