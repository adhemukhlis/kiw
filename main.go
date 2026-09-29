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
			app.Title(config.TextWindowTitle),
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
	// rootCtx aborts any in-flight request when the window closes.
	rootCtx, cancelRoot := context.WithCancel(context.Background())
	defer cancelRoot()
	cancelReq := context.CancelFunc(func() {})

	startRequest := func() {
		rawURL := strings.TrimSpace(state.URLEditor.Text())
		if rawURL == "" {
			state.SetResponse("", "", config.TextURLRequired)
			return
		}
		method := config.HTTPMethods[state.Method.Selected]

		state.SetResponse("", "", "")
		state.RespLoading = true

		ctx, cancel := context.WithCancel(rootCtx)
		cancelReq = cancel
		go func() {
			defer cancel()
			resultCh <- client.Do(ctx, httpClient, method, rawURL)
			w.Invalidate()
		}()
	}

	var ops op.Ops
	for {
		// Drain fetch result (non-blocking) before rendering.
		select {
		case res := <-resultCh:
			state.SetResponse(res.Status, res.Body, res.Err)
			w.Invalidate()
		default:
		}

		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err

		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)

			// Handle dropdown interactions.
			state.Method.Update(gtx)
			state.RespType.Update(gtx)

			// Handle Send / Cancel action.
			if state.SendBtn.Clicked(gtx) {
				if state.RespLoading {
					// Abort the in-flight request; the goroutine reports the cancellation.
					cancelReq()
				} else {
					startRequest()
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
