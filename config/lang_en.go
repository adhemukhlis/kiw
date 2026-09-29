package config

// UI text — English.
const (
	TextWindowTitle = "kiw – API Client"
	TextURLHint     = "https://api.example.com/endpoint"

	TextSend   = "Send"
	TextCancel = "Cancel"

	TextSending         = "Sending request…"
	TextResponseEmpty   = "Response will appear here."
	TextURLRequired     = "URL cannot be empty."
	TextRequestCanceled = "Request canceled."
	TextInvalidJSON     = "Not valid JSON, showing raw."

	// Error prefixes; the underlying error message is appended.
	TextErrBuildRequest = "Request error: "
	TextErrRequestFail  = "Request failed: "
	TextErrReadBody     = "Failed to read response: "
	TextErrCloseBody    = "Failed to close response: "
)
