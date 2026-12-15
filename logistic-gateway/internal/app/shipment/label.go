package shipment

import (
	"fmt"
	"html"
	"strings"

	"github.com/boombuler/barcode/code128"
)

func label(value string) ([]byte, error) {
	bars, err := code128.Encode(value)
	if err != nil {
		return nil, err
	}
	var svg strings.Builder
	width := bars.Bounds().Dx() + 24
	fmt.Fprintf(&svg, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="180" viewBox="0 0 %d 90"><rect width="100%%" height="100%%" fill="white"/><g fill="black">`, width*2, width)
	for x := 0; x < bars.Bounds().Dx(); x++ {
		red, _, _, _ := bars.At(x, 0).RGBA()
		if red == 0 {
			fmt.Fprintf(&svg, `<rect x="%d" y="6" width="1" height="60"/>`, x+12)
		}
	}
	fmt.Fprintf(&svg, `<text x="50%%" y="82" font-family="monospace" font-size="12" text-anchor="middle">%s</text></g></svg>`, html.EscapeString(value))
	return []byte(svg.String()), nil
}
