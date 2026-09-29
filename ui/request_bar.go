// Package ui provides the reusable Gio widgets and application state for kiw.
package ui

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"

	"kiw/config"
)

// DrawRequestBar renders the HTTP method dropdown, URL input, and Send button in one row.
func DrawRequestBar(gtx layout.Context, sh *text.Shaper, s *AppState) layout.Dimensions {
	return layout.Flex{
		Axis:      layout.Horizontal,
		Alignment: layout.Middle,
	}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return drawMethodDropdown(gtx, sh, s)
		}),
		layout.Rigid(layout.Spacer{Width: unit.Dp(config.GapDp)}.Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return drawURLInput(gtx, sh, s)
		}),
		layout.Rigid(layout.Spacer{Width: unit.Dp(config.GapDp)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return drawSendButton(gtx, sh, s)
		}),
	)
}

// drawMethodDropdown renders the HTTP method selector.
func drawMethodDropdown(gtx layout.Context, sh *text.Shaper, s *AppState) layout.Dimensions {
	return DrawDropdown(gtx, sh, &s.Method, DropdownStyle{
		Options: config.HTTPMethods,
		Width:   config.DropdownWidthDp,
		Height:  config.DropdownHeightDp,
		Bg:      config.SurfaceColor,
		ItemColor: func(i int) color.NRGBA {
			return config.MethodColors[config.HTTPMethods[i]]
		},
	})
}

// drawURLInput renders a styled text input for the URL.
func drawURLInput(gtx layout.Context, sh *text.Shaper, s *AppState) layout.Dimensions {
	height := gtx.Dp(unit.Dp(config.DropdownHeightDp))

	return layout.Stack{}.Layout(gtx,
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y = height
			gtx.Constraints.Max.Y = height

			defer clip.RRect{
				Rect: image.Rectangle{Max: image.Point{X: gtx.Constraints.Max.X, Y: height}},
				NE:   config.CornerRadiusDp, NW: config.CornerRadiusDp,
				SE: config.CornerRadiusDp, SW: config.CornerRadiusDp,
			}.Push(gtx.Ops).Pop()
			paint.ColorOp{Color: config.SurfaceColor}.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)

			return layout.UniformInset(unit.Dp(config.PaddingDp)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = gtx.Constraints.Max

				textMat := ColorMaterial(gtx.Ops, config.TextColor)
				selectMat := ColorMaterial(gtx.Ops, config.SelectColor)
				dims := s.URLEditor.Layout(gtx, sh, font.Font{}, config.URLFontSize, textMat, selectMat)

				if s.URLEditor.Len() == 0 {
					DrawLabel(gtx, sh, config.TextURLHint, config.URLFontSize, config.SubtextColor, font.Normal)
				}
				return dims
			})
		}),
	)
}

// drawSendButton renders the Send button, or a Cancel button while a request is in flight.
func drawSendButton(gtx layout.Context, sh *text.Shaper, s *AppState) layout.Dimensions {
	btnW := gtx.Dp(unit.Dp(config.SendBtnWidthDp))
	btnH := gtx.Dp(unit.Dp(config.SendBtnHeightDp))

	label, bg := config.TextSend, config.AccentColor
	if s.RespLoading {
		label, bg = config.TextCancel, config.ErrorColor
	}

	return layout.Stack{Alignment: layout.Center}.Layout(gtx,
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = btnW
			gtx.Constraints.Min.Y = btnH
			gtx.Constraints.Max.X = btnW
			gtx.Constraints.Max.Y = btnH

			defer clip.RRect{
				Rect: image.Rectangle{Max: image.Point{X: btnW, Y: btnH}},
				NE:   config.CornerRadiusDp, NW: config.CornerRadiusDp,
				SE: config.CornerRadiusDp, SW: config.CornerRadiusDp,
			}.Push(gtx.Ops).Pop()
			paint.ColorOp{Color: bg}.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)

			return layout.Dimensions{Size: image.Point{X: btnW, Y: btnH}}
		}),
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			return Clickable(gtx, &s.SendBtn, func(gtx layout.Context) layout.Dimensions {
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return DrawLabel(gtx, sh, label, config.LabelFontSize, config.WhiteColor, font.Bold)
				})
			})
		}),
	)
}
