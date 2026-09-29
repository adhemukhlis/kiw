package ui

import (
	"bytes"
	"encoding/json"

	"gioui.org/widget"

	"kiw/config"
)

// AppState holds all mutable UI and response state for the application.
// A single pointer is passed to every draw function, eliminating global variables.
type AppState struct {
	// Request bar
	URLEditor widget.Editor
	SendBtn   widget.Clickable
	Method    Dropdown

	// Response
	RespType    Dropdown
	RespStatus  string
	RespBody    string
	RespJSON    string // pretty-printed body; empty when the body is not valid JSON
	RespErr     string
	RespLoading bool
	RespList    widget.List
}

// NewAppState returns an initialized AppState.
func NewAppState() *AppState {
	s := &AppState{
		Method:   NewDropdown(len(config.HTTPMethods)),
		RespType: NewDropdown(len(config.ResponseTypes)),
	}
	s.URLEditor.SingleLine = true
	s.URLEditor.Submit = true
	return s
}

// SetResponse stores a finished response and precomputes its JSON view.
func (s *AppState) SetResponse(status, body, errMsg string) {
	s.RespLoading = false
	s.RespStatus = status
	s.RespBody = body
	s.RespErr = errMsg
	s.RespJSON = ""

	var buf bytes.Buffer
	if json.Indent(&buf, []byte(body), "", "  ") == nil {
		s.RespJSON = buf.String()
	}
}
