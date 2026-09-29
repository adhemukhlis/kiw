package ui

import (
	"image"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"

	"kiw/config"
)

// DrawResponsePanel displays loading state, error, or scrollable response body.
func DrawResponsePanel(gtx layout.Context, sh *text.Shaper, s *AppState) layout.Dimensions {
	defer clip.RRect{
		Rect: image.Rectangle{Max: gtx.Constraints.Max},
		NE:   config.CornerRadiusDp, NW: config.CornerRadiusDp,
		SE: config.CornerRadiusDp, SW: config.CornerRadiusDp,
	}.Push(gtx.Ops).Pop()
	paint.ColorOp{Color: config.SurfaceColor}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)

	return layout.UniformInset(unit.Dp(12)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		switch {
		case s.RespLoading:
			return DrawLabel(gtx, sh, "Mengirim request…", config.LabelFontSize, config.SubtextColor, font.Normal)

		case s.RespErr != "":
			return DrawLabel(gtx, sh, s.RespErr, config.LabelFontSize, config.ErrorColor, font.Normal)

		case s.RespBody != "":
			s.RespList.Axis = layout.Vertical
			return s.RespList.Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
				return DrawLabel(gtx, sh, s.RespBody, config.ResponseFontSize, config.TextColor, font.Normal)
			})

		default:
			return DrawLabel(gtx, sh, "Response akan tampil di sini.", config.LabelFontSize, config.SubtextColor, font.Normal)
		}
	})
}
