package capture

import (
	"fmt"
	"runtime/debug"
)

// ErrorOptions provides optional metadata when capturing an error.
type ErrorOptions struct {
	Handled    bool
	Request    *RequestContext
	StackTrace string
	Tags       map[string]string
}

// CapturedError is the normalized error ready for transport.
type CapturedError struct {
	Message    string
	Type       string
	StackTrace string
	Handled    bool
}

// NormalizeError converts any recovered value into a CapturedError.
func NormalizeError(v interface{}, opts ErrorOptions) CapturedError {
	var msg string
	switch e := v.(type) {
	case error:
		msg = e.Error()
	case string:
		msg = e
	default:
		msg = fmt.Sprintf("%v", v)
	}

	stack := opts.StackTrace
	if stack == "" {
		stack = string(debug.Stack())
	}

	return CapturedError{
		Message:    msg,
		Type:       fmt.Sprintf("%T", v),
		StackTrace: stack,
		Handled:    opts.Handled,
	}
}
