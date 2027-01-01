//go:build testlogin

package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/httpx"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/tools"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/version"
)

type mcpSessionKey struct{}

// registerMCP serves the tools to Claude Code at /mcp/{tenant}, on staging and for test- tenants
// only (task 131). It sits outside the contract: the permission test sees the tools, not this route.
func registerMCP(mux *http.ServeMux, d Deps) {
	if d.TestLoginKey == "" {
		return
	}
	slog.Warn("MCP is on: /mcp/{tenant} (staging only)")
	serve := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		server := mcp.NewServer(&mcp.Implementation{Name: "tea-pos", Version: version.Version}, nil)
		if s, ok := r.Context().Value(mcpSessionKey{}).(*tools.Session); ok {
			tools.Register(server, s)
		}
		return server
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, PropagateRequestCancellation: true})

	mux.HandleFunc("/mcp/{tenant}", func(w http.ResponseWriter, r *http.Request) {
		tenant := r.PathValue("tenant")
		if !strings.HasPrefix(tenant, "test-") {
			httpx.Write(w, errRouteNotFound)
			return
		}
		s := &tools.Session{Handler: mux, Tenant: tenant, SigningKey: []byte(d.AssistantKey)}
		if c, err := r.Cookie(auth.CookieName); err == nil {
			s.Cookie = c
		} else {
			s.Cookie = &http.Cookie{Name: auth.CookieName}
		}
		// Signed in once per request, through /me, so shut out, inactive and levels apply as everywhere.
		if err := s.SignIn(r.Context()); err != nil {
			var re *tools.RouteError
			if !errors.As(err, &re) {
				re = &tools.RouteError{Status: http.StatusInternalServerError, Code: "error", Message: "Something went wrong"}
			}
			if re.Status == http.StatusUnauthorized {
				re.Message = "Not signed in: run scripts/mcp-staging.sh again"
			}
			httpx.Write(w, &httpx.Error{Status: re.Status, Code: re.Code, Message: re.Message})
			return
		}
		serve.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), mcpSessionKey{}, s)))
	})
}
