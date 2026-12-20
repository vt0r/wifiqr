# Wi-Fi QR Code Generator

<!-- markdownlint-disable MD033 -->
<img alt="WiFi QR code example for 'test' SSID" src="docs/images/qr.png" width="128" align="right"/>
<!-- markdownlint-enable MD033 -->

[![Test Status](https://github.com/reugn/wifiqr/workflows/Test/badge.svg)](https://github.com/reugn/wifiqr/actions?query=workflow%3ATest)
[![PkgGoDev](https://pkg.go.dev/badge/github.com/reugn/wifiqr)](https://pkg.go.dev/github.com/reugn/wifiqr)
[![Go Report Card](https://goreportcard.com/badge/github.com/reugn/wifiqr)](https://goreportcard.com/report/github.com/reugn/wifiqr)
[![codecov](https://codecov.io/gh/reugn/wifiqr/branch/main/graph/badge.svg)](https://codecov.io/gh/reugn/wifiqr)

Create a QR code with your Wi-Fi login details.

Use Google Lens or other application to scan it and connect automatically.

## Installation

Choose a binary from the [releases](https://github.com/reugn/wifiqr/releases).

### Build from Source

Download and [install Go](https://golang.org/doc/install), version 1.23 or later.

Install the application:

```sh
go install github.com/reugn/wifiqr/cmd/wifiqr@latest
```

See the [go install](https://go.dev/ref/mod#go-install) instructions for more information about the command.

## Usage

```text
$ wifiqr --help
wifiqr is a WiFi QR code generator

It is used to create a QR code containing the login details such as
the name, password, and encryption type. This Android and iOS
compatible QR code can be scanned using Google Lens or other QR code
reader to connect to the network.

The WPA3 protocol writes the WIFI URI format from the Wi-Fi Alliance
WPA3 Specification. That URI also works for WPA2 networks, unless you
use --wpa3-only or --sae-pk-only. The --wpa3-only, --sae-pk-only,
--sae-pk-key and --password-id flags require --protocol WPA3.

If the output file name ends in .svg, the code is written as SVG,
otherwise as PNG. The style flags (--style, --finder, --fg, --bg,
--gradient, --gradient-angle, --logo and --logo-ratio) require an
output file. wifiqr decodes every styled code before it saves it,
and stops if the code is not readable.

If the options necessary for creating the QR code are not given on
the command line, the user will be prompted for the information.

Usage:
  wifiqr [flags]

Flags:
      --bg string              Background color, or transparent (default white)
      --fg string              Foreground color, for example #1a237e (default black)
      --finder string          Corner finder pattern shape (square, rounded, circle) (default "square")
      --gradient string        Foreground gradient: two colors separated by a comma, for example #1a237e,#6a1b9a
      --gradient-angle float   Gradient angle in degrees (0 is left to right, 90 is top to bottom)
  -h, --help                   help for wifiqr
      --hidden                 Hidden SSID
  -k, --key string             Wireless password (pre-shared key / PSK)
      --logo string            PNG or JPEG image to draw in the center of the code
      --logo-ratio float       Logo width as a fraction of the code width (default 0.2)
  -o, --output string          PNG or SVG file for output (default stdout)
      --password-id string     WPA3: SAE password identifier
  -p, --protocol string        Wireless network encryption protocol (WPA2, WPA3, WPA, WEP, NONE). (default "WPA2")
      --sae-pk-key string      WPA3: base64-encoded SAE-PK public key
      --sae-pk-only            WPA3: use SAE-PK only (requires --sae-pk-key)
  -s, --size int               Image width and height in pixels (default 256)
  -i, --ssid string            Wireless network name
      --style string           Module style (square, dots, rounded) (default "square")
  -v, --version                version for wifiqr
      --wpa3-only              WPA3: disable WPA3-Personal Transition Mode, so that devices use SAE only
```

## Usage Example

```sh
./wifiqr --ssid some_ssid --key 1234 --output qr.png --size 128
```

## WPA3

The `WPA3` protocol writes the WIFI URI format from section 8 of the Wi-Fi Alliance
WPA3 Specification, for example `WIFI:T:WPA;S:MyNet;P:MyPassword;;`.
This URI also works for WPA2 networks. A device without WPA3 support connects with WPA2.

If the network uses WPA3 only, add `--wpa3-only`. Devices that support WPA3 then
refuse to fall back to WPA2. Do not use `--wpa3-only` for a WPA2 network.

```sh
./wifiqr --ssid some_ssid --key some_password --protocol WPA3 --wpa3-only --output qr.png
```

> [!NOTE]
> The WPA3 format uses percent-encoding (for example `%3B` for `;`) for special
> characters, not backslash escapes. Some scanners can misread a password or SSID
> that contains `;`, `%`, `\`, or control characters.
>
> The specification also requires percent-encoding for non-ASCII characters, such as
> emoji and accented letters. wifiqr writes them as raw UTF-8 instead, because some
> scanners do not decode percent-encoding and then look for the wrong network name.

## Styles

<!-- markdownlint-disable MD033 -->
<p align="center">
  <img alt="Six different WiFi QR code style examples rendered by go-qr" src="docs/images/styles.png" width="540"/>
</p>
<!-- markdownlint-enable MD033 -->

If you write the code to a file, you can change its appearance:

```sh
./wifiqr --ssid some_ssid --key some_password --output qr.png --size 400 \
  --style dots --finder circle --gradient '#1a237e,#6a1b9a' --gradient-angle 45
```

The style flags are `--style` (square, dots, rounded), `--finder` (square, rounded, circle),
`--fg`, `--bg`, `--gradient`, `--gradient-angle`, `--logo` and `--logo-ratio`.
Colors use the `#RGB`, `#RRGGBB` or `#RRGGBBAA` format. `--bg transparent` removes the background.

If the output file name ends in `.svg`, wifiqr writes an SVG image, otherwise a PNG image.

wifiqr decodes every code before it saves the file. If a style makes the code unreadable,
for example a foreground color with too little contrast or a logo that is too large,
wifiqr shows an error and does not save the file.

## License

MIT
