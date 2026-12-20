//go:build !testlogin

package handler

import "net/http"

// Without -tags testlogin (production) there is no /mcp at all.
func registerMCP(*http.ServeMux, Deps) {}
