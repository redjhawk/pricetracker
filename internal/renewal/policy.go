package renewal

import (
	"net/url"
	"strings"
)

// AllowedURL reports whether the browser may load raw as a page: https, host leboncoin.fr or a subdomain
// of it, port empty or 443, no user information. origin is the tests' replacement host (scheme and host).
func AllowedURL(raw, origin string) bool {
	address, err := url.Parse(raw)
	if err != nil || address.User != nil {
		return false
	}
	if origin != "" && address.Scheme+"://"+address.Host == origin {
		return true
	}
	if address.Scheme != "https" || (address.Port() != "" && address.Port() != "443") {
		return false
	}
	host := strings.ToLower(address.Hostname())
	return host == "leboncoin.fr" || strings.HasSuffix(host, ".leboncoin.fr")
}
