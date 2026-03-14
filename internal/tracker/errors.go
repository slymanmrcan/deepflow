package tracker

import "errors"

// ErrUnsupported indicates the tracker is not available on the current platform.
var ErrUnsupported = errors.New("active window tracking is not supported on this platform")
