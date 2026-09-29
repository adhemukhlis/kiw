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

// DrawResponsePanel displays a header (status + response type dropdown) above
// the loading state, error, or scrollable response body.
func DrawResponsePanel(gtx layout.Context, sh *text.Shaper, s *AppState) layout.Dimensions {
	defer clip.RRect{
		Rect: image.Rectangle{Max: gtx.Constraints.Max},
		NE:   config.CornerRadiusDp, NW: config.CornerRadiusDp,
		SE: config.CornerRadiusDp, SW: config.CornerRadiusDp,
	}.Push(gtx.Ops).Pop()
	paint.ColorOp{Color: config.SurfaceColor}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)

	return layout.UniformInset(unit.Dp(12)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return drawResponseHeader(gtx, sh, s)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(config.GapDp)}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return drawResponseBody(gtx, sh, s)
			}),
		)
	})
}

// drawResponseHeader renders the status line on the left and the response type dropdown on the right.
func drawResponseHeader(gtx layout.Context, sh *text.Shaper, s *AppState) layout.Dimensions {
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			if s.RespLoading || s.RespErr != "" || s.RespStatus == "" {
				// Fill the flexed space so the dropdown stays right-aligned.
				return layout.Dimensions{Size: gtx.Constraints.Min}
			}
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return DrawLabel(gtx, sh, s.RespStatus, config.LabelFontSize, config.TextColor, font.Bold)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if s.RespType.Selected != config.RespTypeJSON || s.RespJSON != "" || s.RespBody == "" {
						return layout.Dimensions{}
					}
					return layout.Inset{Left: unit.Dp(config.GapDp)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return DrawLabel(gtx, sh, config.TextInvalidJSON, config.LabelFontSize, config.SubtextColor, font.Normal)
					})
				}),
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return DrawDropdown(gtx, sh, &s.RespType, DropdownStyle{
				Options:   config.ResponseTypes,
				Width:     config.RespTypeWidthDp,
				Height:    config.RespTypeHeightDp,
				Bg:        config.BgColor,
				ItemColor: func(int) color.NRGBA { return config.TextColor },
			})
		}),
	)
}

// drawResponseBody renders the loading state, error, or the body in the selected response type.
func drawResponseBody(gtx layout.Context, sh *text.Shaper, s *AppState) layout.Dimensions {
	switch {
	case s.RespLoading:
		return DrawLabel(gtx, sh, config.TextSending, config.LabelFontSize, config.SubtextColor, font.Normal)

	case s.RespErr != "":
		return DrawLabel(gtx, sh, s.RespErr, config.LabelFontSize, config.ErrorColor, font.Normal)

	case s.RespStatus != "":
		body := s.RespBody
		if s.RespType.Selected == config.RespTypeJSON && s.RespJSON != "" {
			body = s.RespJSON
		}
		s.RespList.Axis = layout.Vertical
		return s.RespList.Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
			return DrawLabel(gtx, sh, body, config.ResponseFontSize, config.TextColor, font.Normal)
		})

	default:
		return DrawLabel(gtx, sh, config.TextResponseEmpty, config.LabelFontSize, config.SubtextColor, font.Normal)
	}
}
