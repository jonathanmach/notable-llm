package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"notable-llm/backend/db"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestMCPOverHTTP runs the real HTTP stack (router + /mcp) and talks to it
// with the SDK's Streamable HTTP client, as Claude Code would.
func TestMCPOverHTTP(t *testing.T) {
	gdb, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	svc := newServices(gdb)
	srv := httptest.NewServer(newRouter(svc.api(), svc.mcpHTTP(), t.TempDir(), false))
	defer srv.Close()

	ctx := context.Background()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: srv.URL + "/mcp"}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer session.Close()

	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_library"})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Content[0].(*mcp.TextContent).Text; res.IsError || !strings.HasPrefix(got, "0 notebooks, 0 sources, 0 questions.") {
		t.Errorf("list_library over HTTP: isError=%v %q", res.IsError, got)
	}

	// The REST API still works next to it.
	resp, err := http.Get(srv.URL + "/api/folders")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("/api/folders: %v %v", resp, err)
	}
}

// TestMCPHasNoCORS checks /mcp doesn't get the app's allow-everything CORS
// headers, so web pages can't read MCP responses through a browser.
func TestMCPHasNoCORS(t *testing.T) {
	gdb, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	svc := newServices(gdb)
	h := newRouter(svc.api(), svc.mcpHTTP(), t.TempDir(), false)

	for path, wantCORS := range map[string]bool{"/api/folders": true, "/mcp": false} {
		req := httptest.NewRequest("OPTIONS", path, nil)
		req.Header.Set("Origin", "https://evil.example")
		req.Header.Set("Access-Control-Request-Method", "POST")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		got := rec.Header().Get("Access-Control-Allow-Origin") != ""
		if got != wantCORS {
			t.Errorf("%s: CORS allowed = %v, want %v", path, got, wantCORS)
		}
	}
}
