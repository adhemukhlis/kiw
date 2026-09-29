// Package ui provides the reusable Gio widgets and application state for kiw.
package ui

import (
	"image"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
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

// drawMethodDropdown renders the HTTP method selector button and optional dropdown list.
func drawMethodDropdown(gtx layout.Context, sh *text.Shaper, s *AppState) layout.Dimensions {
	method := config.HTTPMethods[s.SelectedIdx]
	mc := config.MethodColors[method]

	btnW := gtx.Dp(unit.Dp(config.DropdownWidthDp))
	btnH := gtx.Dp(unit.Dp(config.DropdownHeightDp))

	gtx.Constraints.Min.X = btnW
	gtx.Constraints.Max.X = btnW
	gtx.Constraints.Min.Y = btnH
	gtx.Constraints.Max.Y = btnH

	layout.Stack{Alignment: layout.Center}.Layout(gtx,
		// Layer 1: rounded background
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			defer clip.RRect{
				Rect: image.Rectangle{Max: image.Point{X: btnW, Y: btnH}},
				NE:   config.CornerRadiusDp, NW: config.CornerRadiusDp,
				SE: config.CornerRadiusDp, SW: config.CornerRadiusDp,
			}.Push(gtx.Ops).Pop()
			paint.ColorOp{Color: config.SurfaceColor}.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			return layout.Dimensions{Size: image.Point{X: btnW, Y: btnH}}
		}),
		// Layer 2: method label + arrow
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(config.PaddingDp)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return DrawLabel(gtx, sh, method, config.LabelFontSize, mc, font.Bold)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(4)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						arrow := "▼"
						if s.DropdownOpen {
							arrow = "▲"
						}
						return DrawLabel(gtx, sh, arrow, config.LabelFontSize, config.SubtextColor, font.Normal)
					}),
				)
			})
		}),
		// Layer 3: full-size clickable overlay
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			return Clickable(gtx, &s.DropdownBtn, func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: gtx.Constraints.Max}
			})
		}),
	)

	// Render dropdown menu below the button using op.Defer (always on top).
	if s.DropdownOpen {
		macro := op.Record(gtx.Ops)
		offset := op.Offset(image.Point{Y: btnH}).Push(gtx.Ops)
		drawDropdownMenu(gtx, sh, s)
		offset.Pop()
		call := macro.Stop()
		op.Defer(gtx.Ops, call)
	}

	return layout.Dimensions{Size: image.Point{X: btnW, Y: btnH}}
}

// drawDropdownMenu renders the list of HTTP method options.
func drawDropdownMenu(gtx layout.Context, sh *text.Shaper, s *AppState) {
	itemH := gtx.Dp(unit.Dp(config.MenuItemHeightDp))
	menuW := gtx.Dp(unit.Dp(config.DropdownWidthDp))
	menuH := itemH * len(config.HTTPMethods)

	// Menu background.
	defer clip.RRect{
		Rect: image.Rectangle{Max: image.Point{X: menuW, Y: menuH}},
		NE:   config.CornerRadiusDp - 2, NW: config.CornerRadiusDp - 2,
		SE: config.CornerRadiusDp - 2, SW: config.CornerRadiusDp - 2,
	}.Push(gtx.Ops).Pop()
	paint.ColorOp{Color: config.SurfaceColor}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)

	for i, m := range config.HTTPMethods {
		mc := config.MethodColors[m]
		func(idx int, method string) {
			off := op.Offset(image.Point{Y: idx * itemH}).Push(gtx.Ops)

			gtx2 := gtx
			gtx2.Constraints.Min.X = menuW
			gtx2.Constraints.Max.X = menuW
			gtx2.Constraints.Min.Y = itemH
			gtx2.Constraints.Max.Y = itemH

			Clickable(gtx2, &s.EnumItems[idx], func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					w := font.Normal
					if idx == s.SelectedIdx {
						w = font.Bold
					}
					return DrawLabel(gtx, sh, method, config.LabelFontSize, mc, w)
				})
			})

			off.Pop()
		}(i, m)
	}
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
					DrawLabel(gtx, sh, config.URLHintText, config.URLFontSize, config.SubtextColor, font.Normal)
				}
				return dims
			})
		}),
	)
}

// drawSendButton renders the Send button.
func drawSendButton(gtx layout.Context, sh *text.Shaper, s *AppState) layout.Dimensions {
	btnW := gtx.Dp(unit.Dp(config.SendBtnWidthDp))
	btnH := gtx.Dp(unit.Dp(config.SendBtnHeightDp))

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
			paint.ColorOp{Color: config.AccentColor}.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)

			return layout.Dimensions{Size: image.Point{X: btnW, Y: btnH}}
		}),
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			return Clickable(gtx, &s.SendBtn, func(gtx layout.Context) layout.Dimensions {
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return DrawLabel(gtx, sh, "Send", config.LabelFontSize, config.WhiteColor, font.Bold)
				})
			})
		}),
	)
}
