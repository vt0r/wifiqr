package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/manifoldco/promptui"
	qr "github.com/piglig/go-qr/v2"
	"github.com/reugn/wifiqr"
	"github.com/spf13/cobra"
)

const (
	ssidDesc = "network name (SSID)"
	pskDesc  = "network key (password)"
)

var version = "develop"

// protocols lists the supported encryption protocols, in the order shown to the user.
var protocols = []string{
	wifiqr.WPA2.String(),
	wifiqr.WPA3.String(),
	wifiqr.WPA.String(),
	wifiqr.WEP.String(),
	wifiqr.NONE.String(),
}

// outputOptions holds the options for the output file and its appearance.
type outputOptions struct {
	filename string
	size     int
	style    styleOptions
}

// generateCode creates a WiFi QR code.
func generateCode(config *wifiqr.Config) (*qr.Code, error) {
	q, err := wifiqr.InitCode(config)

	if err != nil {
		fmt.Fprintln(os.Stderr, "Error generating WiFi QR code:", err)
	}

	return q, err
}

// validateAndGetFilename adds the .png extension to the filename
// if it doesn't already have the .png or .svg extension.
func validateAndGetFilename(filename string) string {
	if filepath.Ext(filename) != pngExt && !isSVG(filename) {
		filename += pngExt
	}

	return filename
}

// saveCode checks that the QR code is readable with the style options,
// then saves it to a PNG or SVG file.
func saveCode(q *qr.Code, out outputOptions, opts []qr.RenderOption) error {
	if err := q.Verify(opts...); err != nil {
		fmt.Fprintln(os.Stderr, "Error: the WiFi QR code is not readable with these style options:", err)
		return err
	}

	bg, err := out.style.backgroundColor()
	if err != nil {
		return err
	}

	filename := validateAndGetFilename(out.filename)
	if err := writeFile(filename, func(f *os.File) error {
		if isSVG(filename) {
			return writeSVG(f, q, out.size, opts)
		}
		return writePNG(f, q, out.size, opts, bg)
	}); err != nil {
		fmt.Fprintln(os.Stderr, "Error saving WiFi QR code:", err)
		return err
	}

	fmt.Println("WiFi QR code saved to " + filename + ".")

	return nil
}

// writeFile creates the file, calls write, and closes the file.
func writeFile(filename string, write func(*os.File) error) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}

	if err := write(f); err != nil {
		_ = f.Close()
		return err
	}

	return f.Close()
}

// outputCode outputs the QR code to stdout or to a file.
func outputCode(q *qr.Code, out outputOptions, opts []qr.RenderOption) error {
	if out.filename == "" {
		fmt.Println(textString(q))
		return nil
	}

	return saveCode(q, out, opts)
}

// renderOptions checks the style options before the user is prompted
// for anything, and converts them to go-qr render options.
func renderOptions(out outputOptions) ([]qr.RenderOption, error) {
	if out.filename == "" && out.style.styled() {
		return nil, errors.New("style options require an output file (--output)")
	}

	return out.style.renderOptions()
}

// getInput gets user input using promptui.
func getInput(prompt string, validate func(string) error) (string, error) {
	return (&promptui.Prompt{
		Label:    prompt,
		Validate: validate,
	}).Run()
}

// inputValidator is a generic function for getting user input if the value is empty.
func inputValidator(value, prompt string, validate func(string) error) (string, error) {
	var err error

	if value == "" {
		value, err = getInput(prompt, validate)
	}

	return value, err
}

// validateSSID	gets the SSID from the user if it is empty.
func validateSSID(ssid string) (string, error) {
	return inputValidator(ssid, "Enter the "+ssidDesc, func(input string) error {
		if len(input) == 0 {
			return errors.New("empty")
		}

		// https://serverfault.com/questions/45439/what-is-the-maximum-length-of-a-wifi-access-points-ssid
		if len(input) > 32 {
			return errors.New("maximum length exceeded")
		}

		return nil
	})
}

// validateKey gets the key from the user if it is empty.
func validateKey(key string) (string, error) {
	return inputValidator(key, "Enter the "+pskDesc, func(input string) error {
		if len(input) == 0 {
			return errors.New("empty")
		}

		// no check for maximum length because it can get messy
		return nil
	})
}

// validateEncryption gets the encryption protocol from the user
// if the provided protocol is empty or not valid.
func validateEncryption(protocol string) (wifiqr.EncryptionProtocol, error) {
	encProtocol, err := wifiqr.NewEncryptionProtocol(protocol)
	if err != nil {
		fmt.Println("Invalid encryption protocol.")
	} else {
		return encProtocol, nil
	}

	prompt := promptui.Select{
		Label: "Select the encryption protocol type",
		Items: protocols,
	}

	_, enc, _ := prompt.Run()

	return wifiqr.NewEncryptionProtocol(enc)
}

// process generates the QR code given the parameters and can be
// considered to be a layer below that of the CLI.
// The config argument holds the WPA3 options and the hidden flag. process
// fills in the SSID, key and encryption protocol.
func process(ssid, protocolIn, key string, keySet bool, config wifiqr.Config, out outputOptions) int {
	opts, err := renderOptions(out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 1
	}

	ssid, err = validateSSID(ssid)
	if err != nil {
		return 1
	}

	protocol, err := validateEncryption(protocolIn)
	if err != nil {
		return 1
	}

	if protocol != wifiqr.NONE && !keySet {
		key, err = validateKey(key)
		if err != nil {
			return 1
		}
	}

	config.SSID = ssid
	config.Key = key
	config.Encryption = protocol

	q, err := generateCode(&config)
	if err != nil {
		return 1
	}

	if outputCode(q, out, opts) != nil {
		return 1
	}

	return 0
}

// run processes the CLI arguments using Cobra then passes control
// to the process function, using the CLI options as function
// parameters.
func run() int {
	const optionKey = "key"
	var (
		ssid, key, protocolIn string
		exitVal               int
		keySet                bool
		config                wifiqr.Config
		out                   outputOptions
	)

	rootCmd := &cobra.Command{
		Use:   "wifiqr",
		Short: "wifiqr is a WiFi QR code generator",
		Long: `wifiqr is a WiFi QR code generator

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
the command line, the user will be prompted for the information.`,
		Version: version,
	}

	rootCmd.Run = func(_ *cobra.Command, _ []string) {
		keySet = rootCmd.Flags().Changed(optionKey)

		exitVal = process(ssid, protocolIn, key, keySet, config, out)
	}

	rootCmd.Flags().StringVarP(&ssid, "ssid", "i", "", "Wireless network name")
	rootCmd.Flags().StringVarP(&key, optionKey, "k", "", "Wireless password (pre-shared key / PSK)")
	rootCmd.Flags().StringVarP(&protocolIn, "protocol", "p", wifiqr.WPA2.String(),
		"Wireless network encryption protocol ("+strings.Join(protocols, ", ")+").")
	rootCmd.Flags().BoolVarP(&config.Hidden, "hidden", "", false, "Hidden SSID")
	addWPA3Flags(rootCmd, &config)
	rootCmd.Flags().StringVarP(&out.filename, "output", "o", "", "PNG or SVG file for output (default stdout)")
	rootCmd.Flags().IntVarP(&out.size, "size", "s", 256, "Image width and height in pixels")
	addStyleFlags(rootCmd, &out.style)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		exitVal = 1
	}

	return exitVal
}

// addWPA3Flags adds the flags for the options of the WPA3 protocol.
func addWPA3Flags(cmd *cobra.Command, config *wifiqr.Config) {
	flags := cmd.Flags()
	flags.BoolVar(&config.WPA3Only, "wpa3-only", false,
		"WPA3: disable WPA3-Personal Transition Mode, so that devices use SAE only")
	flags.BoolVar(&config.SAEPKOnly, "sae-pk-only", false,
		"WPA3: use SAE-PK only (requires --sae-pk-key)")
	flags.StringVar(&config.PublicKey, "sae-pk-key", "",
		"WPA3: base64-encoded SAE-PK public key")
	flags.StringVar(&config.PasswordID, "password-id", "",
		"WPA3: SAE password identifier")
}

// addStyleFlags adds the flags that control the appearance of the image.
func addStyleFlags(cmd *cobra.Command, style *styleOptions) {
	flags := cmd.Flags()
	flags.StringVar(&style.style, "style", defaultStyle, "Module style (square, dots, rounded)")
	flags.StringVar(&style.finder, "finder", defaultFinder, "Corner finder pattern shape (square, rounded, circle)")
	flags.StringVar(&style.foreground, "fg", "", "Foreground color, for example #1a237e (default black)")
	flags.StringVar(&style.background, "bg", "", "Background color, or transparent (default white)")
	flags.StringVar(&style.gradient, "gradient", "",
		"Foreground gradient: two colors separated by a comma, for example #1a237e,#6a1b9a")
	flags.Float64Var(&style.gradientAngle, "gradient-angle", 0,
		"Gradient angle in degrees (0 is left to right, 90 is top to bottom)")
	flags.StringVar(&style.logo, "logo", "", "PNG or JPEG image to draw in the center of the code")
	flags.Float64Var(&style.logoRatio, "logo-ratio", defaultLogoRatio,
		"Logo width as a fraction of the code width")
}

func main() {
	os.Exit(run())
}
