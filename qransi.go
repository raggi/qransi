// Package qransi provides functionality to render QR code bitmaps
// using ANSI escape codes for portable terminal display.
//
// The second argument for the Render function is a 2D slice of booleans
// representing the QR code bitmap as produced by the go-qrcode library.
package qransi

import (
	"bytes"
	"fmt"
	"io"
)

// Render writes the QR code bitmap to the provided writer using ANSI escape
// codes and the upper half block character for maximum compatibility.
//
// The bitmap is a 2D slice where false represents a dark module, as returned by
// go-qrcode's Bitmap() method.
func Render(w io.Writer, bitmap [][]bool) error {
	if len(bitmap) == 0 {
		return fmt.Errorf("empty bitmap")
	}

	size := len(bitmap)
	var buf bytes.Buffer

	for row := 0; row+1 < size; row += 2 {
		for col := 0; col < size; col++ {
			topDark := isModuleDark(bitmap, row, col)
			bottomDark := isModuleDark(bitmap, row+1, col)

			buf.WriteString(blockCode(topDark, bottomDark))
		}
		buf.WriteString("\x1b[0m\n")
	}

	if size%2 == 1 {
		for col := 0; col < size; col++ {
			topDark := isModuleDark(bitmap, size-1, col)
			if topDark {
				buf.WriteString("\x1b[30m▀")
			} else {
				buf.WriteString("▀")
			}
		}
		buf.WriteString("\x1b[0m\n")
	}

	_, err := w.Write(buf.Bytes())
	return err
}

// isModuleDark returns true if the module at the given position is dark.
// Returns false for positions outside the bitmap bounds.
// Note: go-qrcode uses false for dark modules, true for light modules.
func isModuleDark(bitmap [][]bool, row, col int) bool {
	if row < 0 || row >= len(bitmap) || col < 0 || col >= len(bitmap) {
		return false
	}
	return !bitmap[row][col]
}

// blockCode returns the ANSI escape sequence for rendering a pair of modules.
func blockCode(top, bottom bool) string {
	switch {
	case !top && !bottom:
		return "\x1b[37;47m▀" // white on white
	case top && !bottom:
		return "\x1b[30;47m▀" // black on white
	case !top && bottom:
		return "\x1b[37;40m▀" // white on black
	default:
		return "\x1b[30;40m▀" // black on black
	}
}
