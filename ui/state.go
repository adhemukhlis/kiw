package ui

import (
	"gioui.org/widget"

	"kiw/config"
)

// AppState holds all mutable UI and response state for the application.
// A single pointer is passed to every draw function, eliminating global variables.
type AppState struct {
	// Request bar
	URLEditor    widget.Editor
	SendBtn      widget.Clickable
	DropdownBtn  widget.Clickable
	EnumItems    []widget.Clickable
	SelectedIdx  int
	DropdownOpen bool

	// Response
	RespBody    string
	RespErr     string
	RespLoading bool
	RespList    widget.List
}

// NewAppState returns an initialized AppState.
func NewAppState() *AppState {
	s := &AppState{
		EnumItems: make([]widget.Clickable, len(config.HTTPMethods)),
	}
	s.URLEditor.SingleLine = true
	s.URLEditor.Submit = true
	return s
}
