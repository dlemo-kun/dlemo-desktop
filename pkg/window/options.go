package window

import webview "github.com/webview/webview_go"

// Options defines the configuration for a desktop webview window.
type Options struct {
	Title  string
	URL    string
	Width  int
	Height int
	Debug  bool
	Hint   webview.Hint
}

// DefaultOptions returns sensible defaults for a desktop window.
func DefaultOptions(title, url string) Options {
	return Options{
		Title:  title,
		URL:    url,
		Width:  1280,
		Height: 800,
		Debug:  false,
		Hint:   webview.HintNone,
	}
}
