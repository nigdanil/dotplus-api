package dotplus

import (
	"strconv"
	"strings"

	"dotplus-api/internal/model"
)

func BuildArgs(bin string, o model.Options, csvPath, outDir, logoPath string) []string {
	args := []string{bin, "--mode", o.Mode, "--csv", csvPath, "--output", outDir}

	if strings.TrimSpace(logoPath) != "" {
		args = append(args, "--logo", logoPath)
	}

	args = append(args, "--cols", strconv.Itoa(o.Cols), "--rows", strconv.Itoa(o.Rows))

	if o.Mode == "qr" {
		if o.QRSize != nil {
			args = append(args, "--qr-size", strconv.Itoa(*o.QRSize))
		}
		if o.FontSize != nil {
			args = append(args, "--font-size", strconv.Itoa(*o.FontSize))
		}
		if strings.TrimSpace(o.FontColor) != "" {
			args = append(args, "--font-color", o.FontColor)
		}
		return args
	}

	// barcode
	if strings.TrimSpace(o.BarcodeType) != "" {
		args = append(args, "--barcode-type", o.BarcodeType)
	}
	if o.Width != nil {
		args = append(args, "--width", strconv.Itoa(*o.Width))
	}
	if o.Height != nil {
		args = append(args, "--height", strconv.Itoa(*o.Height))
	}
	if o.FontSize != nil {
		args = append(args, "--font-size", strconv.Itoa(*o.FontSize))
	}
	if o.LabelHeight != nil {
		args = append(args, "--label-height", strconv.Itoa(*o.LabelHeight))
	}
	if o.OffsetY != nil {
		args = append(args, "--offset-y", strconv.Itoa(*o.OffsetY))
	}
	if o.SpacingX != nil {
		args = append(args, "--spacing-x", strconv.Itoa(*o.SpacingX))
	}
	if o.SpacingY != nil {
		args = append(args, "--spacing-y", strconv.Itoa(*o.SpacingY))
	}
	return args
}
