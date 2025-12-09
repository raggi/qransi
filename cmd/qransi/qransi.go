package main

import (
	"fmt"
	"os"

	"github.com/raggi/qransi"
	"github.com/skip2/go-qrcode"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <text>\n", os.Args[0])
		os.Exit(1)
	}

	text := os.Args[1]

	qr, err := qrcode.New(text, qrcode.Medium)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating QR code: %v\n", err)
		os.Exit(1)
	}
	qr.DisableBorder = true

	if err := qransi.Render(os.Stdout, qr.Bitmap()); err != nil {
		fmt.Fprintf(os.Stderr, "Error rendering: %v\n", err)
		os.Exit(1)
	}
}
