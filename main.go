// Command kiw is a minimalist desktop API client built with Gio.
package main

import (
	"context"
	"log"
	"os"
	"strings"

	"gioui.org/app"
	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"

	"kiw/client"
	"kiw/config"
	"kiw/ui"
)

func main() {
	go func() {
		w := new(app.Window)
		w.Option(
			app.Title("kiw – API Client"),
			app.Size(unit.Dp(900), unit.Dp(600)),
		)
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	sh := text.NewShaper(text.WithCollection(gofont.Collection()))
	state := ui.NewAppState()
	httpClient := client.New()

	type fetchResult = client.FetchResult
	resultCh := make(chan fetchResult, 1)

	var ops op.Ops
	for {
		// Drain fetch result (non-blocking) before rendering.
		select {
		case res := <-resultCh:
			state.RespLoading = false
			state.RespBody = res.Body
			state.RespErr = res.Err
			w.Invalidate()
		default:
		}

		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err

		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)

			// Handle dropdown interactions.
			for i := range state.EnumItems {
				if state.EnumItems[i].Clicked(gtx) {
					state.SelectedIdx = i
					state.DropdownOpen = false
				}
			}
			if state.DropdownBtn.Clicked(gtx) {
				state.DropdownOpen = !state.DropdownOpen
			}

			// Handle Send action.
			if state.SendBtn.Clicked(gtx) && !state.RespLoading {
				rawURL := strings.TrimSpace(state.URLEditor.Text())
				method := config.HTTPMethods[state.SelectedIdx]

				if rawURL == "" {
					state.RespErr = "URL tidak boleh kosong."
					state.RespBody = ""
				} else {
					state.RespLoading = true
					state.RespErr = ""
					state.RespBody = ""

					go func(m, u string) {
						res := client.Do(context.Background(), httpClient, m, u)
						resultCh <- res
						w.Invalidate()
					}(method, rawURL)
				}
			}

			// Render frame.
			ui.DrawBackground(gtx, config.BgColor)
			layout.UniformInset(unit.Dp(config.InsetDp)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return ui.DrawRequestBar(gtx, sh, state)
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return ui.DrawResponsePanel(gtx, sh, state)
					}),
				)
			})

			e.Frame(gtx.Ops)
		}
	}
}
