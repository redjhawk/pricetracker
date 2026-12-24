package httpapi

import "net/http"

// maxHeaderBytes is the "Header size limit" of API_SPECIFICATION.md.
const maxHeaderBytes = 32 << 10

// NewHTTPServer returns the server of PriceFollower for addr (production and development mode alike).
// Stub of the tests stage (issue #411): the limits are not set yet.
func NewHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{Addr: addr, Handler: handler}
}
