package httpapi

import (
	"errors"
	"io"
	"net/http"
	"os"
	"time"
)

const (
	requestReadLimit   = 15 * time.Second // request headers, then the body again from the received headers
	responseWriteLimit = 60 * time.Second // from the received request headers
	requestHeaderLimit = 5 * time.Second
	idleLimit          = 60 * time.Second
	// maxHeaderBytes is the "Header size limit" of API_SPECIFICATION.md: header blocks up to this size
	// (request line included) are always accepted. net/http reads 4096 bytes more before it refuses
	// with 431, so only blocks above about 36 KiB are refused.
	maxHeaderBytes = 32 << 10
)

// NewHTTPServer returns the server of PriceFollower for addr (production and development mode alike).
func NewHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           abortSlowBodies(handler),
		ReadTimeout:       requestReadLimit,
		ReadHeaderTimeout: requestHeaderLimit,
		WriteTimeout:      responseWriteLimit,
		IdleTimeout:       idleLimit,
		MaxHeaderBytes:    maxHeaderBytes,
	}
}

// abortSlowBodies ends a request whose body is not received within the request read limit: the
// body read fails with a deadline timeout and panics with http.ErrAbortHandler, so net/http closes
// that connection without a response and the handler never goes on. The request body must be read
// on the goroutine serving the request: net/http recovers http.ErrAbortHandler only there, and an
// abort raised on another goroutine would stop the whole server instead of closing one connection.
// Once the request is completely received, the read deadline is cleared so that net/http does not
// cancel the request context of a handler that runs longer than the request read limit.
func abortSlowBodies(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		controller := http.NewResponseController(w)
		if r.Body == nil || r.Body == http.NoBody {
			_ = controller.SetReadDeadline(time.Time{})
		} else {
			// net/http counts ReadTimeout from the accepted connection, which may precede the client's
			// request; counting again from the received headers never cuts a body before 15 s.
			_ = controller.SetReadDeadline(time.Now().Add(requestReadLimit))
			r.Body = &lateBody{body: r.Body, controller: controller}
		}
		next.ServeHTTP(w, r)
	})
}

// lateBody is a request body that aborts the handler when it arrives after the read deadline.
type lateBody struct {
	body       io.ReadCloser
	controller *http.ResponseController
	received   bool
}

func (b *lateBody) Read(p []byte) (int, error) {
	n, err := b.body.Read(p)
	if errors.Is(err, os.ErrDeadlineExceeded) {
		panic(http.ErrAbortHandler)
	}
	if err == io.EOF && !b.received {
		b.received = true
		_ = b.controller.SetReadDeadline(time.Time{})
	}
	return n, err
}

func (b *lateBody) Close() error {
	return b.body.Close()
}
