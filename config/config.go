// Package config holds kiw's constants: HTTP methods, theme colors, sizes, and timeouts.
package config

import (
	"image/color"
	"time"
)

// HTTPMethods is the ordered list of supported HTTP methods.
var HTTPMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE"}

// MethodColors maps each HTTP method to its display color.
var MethodColors = map[string]color.NRGBA{
	"GET":    {R: 0x2e, G: 0x7d, B: 0x32, A: 0xff}, // hijau
	"POST":   {R: 0x03, G: 0xa9, B: 0xf4, A: 0xff}, // biru muda
	"PUT":    {R: 0xe6, G: 0x51, B: 0x00, A: 0xff}, // orange
	"PATCH":  {R: 0x7b, G: 0x1f, B: 0xa2, A: 0xff}, // ungu
	"DELETE": {R: 0xc6, G: 0x28, B: 0x28, A: 0xff}, // merah
}

// Theme colors — light UI.
var (
	BgColor      = color.NRGBA{R: 0xf5, G: 0xf5, B: 0xf5, A: 0xff}
	SurfaceColor = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	AccentColor  = color.NRGBA{R: 0x7c, G: 0x3a, B: 0xed, A: 0xff}
	TextColor    = color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff}
	SubtextColor = color.NRGBA{R: 0x70, G: 0x70, B: 0x70, A: 0xff}
	ErrorColor   = color.NRGBA{R: 0xc6, G: 0x28, B: 0x28, A: 0xff}
	WhiteColor   = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	SelectColor  = color.NRGBA{R: 0x7c, G: 0x3a, B: 0xed, A: 0x44}
)

// UI sizing (in Dp).
const (
	DropdownWidthDp  = 110
	DropdownHeightDp = 44
	SendBtnWidthDp   = 90
	SendBtnHeightDp  = 44
	MenuItemHeightDp = 36
	InsetDp          = 24
	GapDp            = 8
	PaddingDp        = 10
	CornerRadiusDp   = 8

	URLFontSize      = 14
	LabelFontSize    = 14
	ResponseFontSize = 13
	URLHintText      = "https://api.example.com/endpoint"
)

// HTTPTimeout is the default timeout for outgoing requests.
const HTTPTimeout = 30 * time.Second
