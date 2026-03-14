package tracker

// ActiveWindow captures the active application's identity and window title.
type ActiveWindow struct {
	AppName          string
	BundleID         string
	WindowTitle      string
	URL              string
	URLCaptureStatus string
	URLCaptureReason string
}
