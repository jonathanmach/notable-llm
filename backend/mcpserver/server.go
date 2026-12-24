// Package mcpserver exposes the quiz app's content to AI assistants over the
// Model Context Protocol. Like handlers for HTTP, it is an adapter: each tool
// translates an MCP call into one service call and the result into text for
// the model plus structured JSON. Rules and queries stay in services/store.
package mcpserver

import (
	"notable-llm/backend/services"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Services are the dependencies of the MCP server.
type Services struct {
	Library *services.Library
}

// instructions are sent to every client when it connects. Hosts such as
// Claude Code add them to the model's context, so keep them short.
const instructions = `This server manages the content of a personal quiz app: notebooks (one per subject), groups that organise sources inside a notebook, and sources, which are banks of multiple-choice questions.
Call list_library first to see what exists and where new content belongs.
The app builds and runs the quizzes itself; this server only manages content.`

// New returns an MCP server with every tool registered. It isn't tied to a
// transport: run it over stdio or mount it on HTTP.
func New(s Services) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "notable-llm", Title: "Notable LLM", Version: "0.1.0"},
		&mcp.ServerOptions{Instructions: instructions})
	addListLibrary(server, s.Library)
	return server
}
