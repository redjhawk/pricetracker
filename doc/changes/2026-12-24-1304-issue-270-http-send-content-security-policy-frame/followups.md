# Follow-ups of #270

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-01 Build the CSP in `internal/httpapi/server.go` (~line 300) from a slice of directives joine

Build the CSP in `internal/httpapi/server.go` (~line 300) from a slice of directives joined with `"; "`, keeping the test literal unchanged.

## R1-02 In `internal/httpapi/http_security_headers_test.go` (~line 188) TC007, check script-src di

In `internal/httpapi/http_security_headers_test.go` (~line 188) TC007, check script-src directly and drop the default-src fallback.
