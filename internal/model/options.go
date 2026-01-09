package model

type Options struct {
	Mode   string `json:"mode"`   // qr|barcode
	Output string `json:"output"` // file|zip
	Format string `json:"format"` // png|pdf

	Cols int `json:"cols"`
	Rows int `json:"rows"`

	QRSize    *int   `json:"qrSize"`
	FontSize  *int   `json:"fontSize"`
	FontColor string `json:"fontColor"`

	BarcodeType string `json:"barcodeType"`
	Width       *int   `json:"width"`
	Height      *int   `json:"height"`
	LabelHeight *int   `json:"labelHeight"`
	OffsetY     *int   `json:"offsetY"`
	SpacingX    *int   `json:"spacingX"`
	SpacingY    *int   `json:"spacingY"`

	TimeoutSec *int `json:"timeoutSec"`
}
