package app

import (
	"errors"
	"fmt"
	"log"
	"net/url"
	"os/exec"
	"runtime"

	"github.com/dlemo-kun/dlemo-desktop/pkg/window"
	webview "github.com/webview/webview_go"
)

// Run initializes and runs the desktop webview window.
func Run(opts window.Options) error {
	w := webview.New(opts.Debug)
	if w == nil {
		return errors.New("failed to initialize webview")
	}
	defer w.Destroy()

	if err := w.Bind("openExternal", func(rawURL string) {
		if err := openBrowser(rawURL); err != nil {
			log.Printf("open external url %q: %v", rawURL, err)
		}
	}); err != nil {
		return fmt.Errorf("bind openExternal: %w", err)
	}

	w.Init(externalLinkInitScript(opts.URL))
	w.SetTitle(opts.Title)
	w.SetSize(opts.Width, opts.Height, opts.Hint)
	w.Navigate(opts.URL)
	w.Run()

	return nil
}

func externalLinkInitScript(baseURL string) string {
	origin := ""
	if u, err := url.Parse(baseURL); err == nil && u.Scheme != "" && u.Host != "" {
		origin = u.Scheme + "://" + u.Host
	}

	return fmt.Sprintf(`(function() {
	var appOrigin = %q;
	function isExternal(raw) {
		try {
			var parsed = new URL(raw, window.location.href);
			if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
				return false;
			}
			return appOrigin ? parsed.origin !== appOrigin : parsed.origin !== window.location.origin;
		} catch (e) {
			return false;
		}
	}

	document.addEventListener('click', function(e) {
		var el = e.target;
		while (el && el.tagName !== 'A') {
			el = el.parentElement;
		}
		if (!el || !el.href) return;
		if (isExternal(el.href)) {
			e.preventDefault();
			e.stopPropagation();
			window.openExternal(el.href);
		}
	}, true);

	var origOpen = window.open;
	window.open = function(url, target, features) {
		if (url && isExternal(url)) {
			window.openExternal(new URL(url, window.location.href).href);
			return null;
		}
		return origOpen ? origOpen.call(window, url, target, features) : null;
	};
})();`, origin)
}

func openBrowser(rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("unsupported url scheme: %s", parsed.Scheme)
	}

	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", parsed.String()).Start()
	case "darwin":
		return exec.Command("open", parsed.String()).Start()
	default:
		return exec.Command("xdg-open", parsed.String()).Start()
	}
}
