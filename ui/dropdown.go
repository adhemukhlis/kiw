package ui

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	"kiw/config"
)

// Dropdown holds the interaction state of a single-select dropdown.
type Dropdown struct {
	Btn      widget.Clickable
	Items    []widget.Clickable
	Selected int
	Open     bool
}

// NewDropdown returns a Dropdown with n selectable items.
func NewDropdown(n int) Dropdown {
	return Dropdown{Items: make([]widget.Clickable, n)}
}

// Update processes clicks on the toggle button and items.
func (d *Dropdown) Update(gtx layout.Context) {
	for i := range d.Items {
		if d.Items[i].Clicked(gtx) {
			d.Selected = i
			d.Open = false
		}
	}
	if d.Btn.Clicked(gtx) {
		d.Open = !d.Open
	}
}

// DropdownStyle describes how a Dropdown is drawn.
type DropdownStyle struct {
	Options []string
	Width   unit.Dp
	Height  unit.Dp
	Bg      color.NRGBA
	// ItemColor returns the label color for option i.
	ItemColor func(i int) color.NRGBA
}

// DrawDropdown renders the toggle button and, when open, the option list below it.
func DrawDropdown(gtx layout.Context, sh *text.Shaper, d *Dropdown, st DropdownStyle) layout.Dimensions {
	btnW := gtx.Dp(st.Width)
	btnH := gtx.Dp(st.Height)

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
			paint.ColorOp{Color: st.Bg}.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			return layout.Dimensions{Size: image.Point{X: btnW, Y: btnH}}
		}),
		// Layer 2: selected label + arrow
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(config.PaddingDp)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return DrawLabel(gtx, sh, st.Options[d.Selected], config.LabelFontSize, st.ItemColor(d.Selected), font.Bold)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(4)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						arrow := "▼"
						if d.Open {
							arrow = "▲"
						}
						return DrawLabel(gtx, sh, arrow, config.LabelFontSize, config.SubtextColor, font.Normal)
					}),
				)
			})
		}),
		// Layer 3: full-size clickable overlay
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			return Clickable(gtx, &d.Btn, func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: gtx.Constraints.Max}
			})
		}),
	)

	// Render the menu below the button using op.Defer (always on top).
	if d.Open {
		macro := op.Record(gtx.Ops)
		offset := op.Offset(image.Point{Y: btnH}).Push(gtx.Ops)
		drawDropdownMenu(gtx, sh, d, st)
		offset.Pop()
		op.Defer(gtx.Ops, macro.Stop())
	}

	return layout.Dimensions{Size: image.Point{X: btnW, Y: btnH}}
}

// drawDropdownMenu renders the list of options.
func drawDropdownMenu(gtx layout.Context, sh *text.Shaper, d *Dropdown, st DropdownStyle) {
	itemH := gtx.Dp(unit.Dp(config.MenuItemHeightDp))
	menuW := gtx.Dp(st.Width)
	menuH := itemH * len(st.Options)

	// Menu background.
	defer clip.RRect{
		Rect: image.Rectangle{Max: image.Point{X: menuW, Y: menuH}},
		NE:   config.CornerRadiusDp - 2, NW: config.CornerRadiusDp - 2,
		SE: config.CornerRadiusDp - 2, SW: config.CornerRadiusDp - 2,
	}.Push(gtx.Ops).Pop()
	paint.ColorOp{Color: st.Bg}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)

	for i, opt := range st.Options {
		off := op.Offset(image.Point{Y: i * itemH}).Push(gtx.Ops)

		gtx2 := gtx
		gtx2.Constraints.Min.X = menuW
		gtx2.Constraints.Max.X = menuW
		gtx2.Constraints.Min.Y = itemH
		gtx2.Constraints.Max.Y = itemH

		Clickable(gtx2, &d.Items[i], func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				w := font.Normal
				if i == d.Selected {
					w = font.Bold
				}
				return DrawLabel(gtx, sh, opt, config.LabelFontSize, st.ItemColor(i), w)
			})
		})

		off.Pop()
	}
}
