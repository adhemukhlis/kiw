package ui

import (
	"image/color"

	"gioui.org/font"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
)

// ColorMaterial records a paint.ColorOp as a reusable op.CallOp.
func ColorMaterial(ops *op.Ops, c color.NRGBA) op.CallOp {
	m := op.Record(ops)
	paint.ColorOp{Color: c}.Add(ops)
	return m.Stop()
}

// DrawLabel renders text with the given shaper, size, color, and weight.
func DrawLabel(gtx layout.Context, sh *text.Shaper, str string, size unit.Sp, col color.NRGBA, weight font.Weight) layout.Dimensions {
	mat := ColorMaterial(gtx.Ops, col)
	return widget.Label{}.Layout(gtx, sh, font.Font{Weight: weight}, size, str, mat)
}

// Clickable wraps a widget in a clickable area.
// The mouse cursor becomes a pointer (hand) while hovering, and a
// semi-transparent black overlay is painted while the button is pressed.
func Clickable(gtx layout.Context, btn *widget.Clickable, w layout.Widget) layout.Dimensions {
	return btn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		dims := w(gtx)
		defer clip.Rect{Max: dims.Size}.Push(gtx.Ops).Pop()
		pointer.CursorPointer.Add(gtx.Ops)
		if btn.Pressed() {
			paint.ColorOp{Color: color.NRGBA{A: 0x28}}.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
		}
		return dims
	})
}

// DrawBackground fills the entire window with a solid color.
func DrawBackground(gtx layout.Context, c color.NRGBA) {
	defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
	paint.ColorOp{Color: c}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}
