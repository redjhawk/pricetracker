package renewal

import "context"

// ChromeDriver starts a headless Chromium over the DevTools pipe.
type ChromeDriver struct {
	Executable func() (string, error) // service passes amazon.FindBrowser
	NoSandbox  bool                   // PRICEFOLLOWER_BROWSER_NO_SANDBOX=true
	Origin     string                 // tests only: scheme+host replacing https://www.leboncoin.fr and accepted by AllowedURL
}

// Open is not implemented yet.
func (d ChromeDriver) Open(ctx context.Context, options OpenOptions) (Page, error) {
	return nil, ErrBrowserStart
}
