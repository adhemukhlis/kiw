// Package config holds kiw's constants: HTTP methods, sizes, and timeouts.
// Colors live in colors.go and UI text in lang_en.go.
package config

import "time"

// HTTPMethods is the ordered list of supported HTTP methods.
var HTTPMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE"}

// ResponseTypes is the ordered list of response body views.
var ResponseTypes = []string{"Raw", "JSON"}

// Indexes into ResponseTypes.
const (
	RespTypeRaw = iota
	RespTypeJSON
)

// UI sizing (in Dp).
const (
	DropdownWidthDp  = 110
	DropdownHeightDp = 44
	SendBtnWidthDp   = 90
	SendBtnHeightDp  = 44
	MenuItemHeightDp = 36
	RespTypeWidthDp  = 90
	RespTypeHeightDp = 36
	InsetDp          = 24
	GapDp            = 8
	PaddingDp        = 10
	CornerRadiusDp   = 8

	URLFontSize      = 14
	LabelFontSize    = 14
	ResponseFontSize = 13
)

// HTTPTimeout is the default timeout for outgoing requests.
const HTTPTimeout = 30 * time.Second
