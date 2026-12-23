package renewal

// AllowedURL reports whether the browser may load raw as a page: https, host leboncoin.fr or a subdomain
// of it, port empty or 443, no user information. origin is the tests' replacement host (scheme and host).
// Not implemented yet.
func AllowedURL(raw, origin string) bool { return false }
