package config

import (
	"github.com/dlemo-kun/dlemo-desktop/pkg/window"
	webview "github.com/webview/webview_go"
)

const (
	AppTitle = "dlemo-kun"
	AppURL   = "https://dlemo-kun.github.io"
)

// Load returns the application window configuration.
func Load() window.Options {
	opts := window.DefaultOptions(AppTitle, AppURL)
	opts.Hint = webview.HintNone
	opts.Debug = false
	return opts
}
