package mcpserver

import (
	"context"
	"fmt"
	"notable-llm/backend/services"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type listLibraryInput struct {
	Notebook string `json:"notebook,omitempty" jsonschema:"Optional notebook name or id. Limits the result to that notebook and the notebooks nested in it. Leave empty for the whole library."`
}

func addListLibrary(server *mcp.Server, library *services.Library) {
	mcp.AddTool(server, &mcp.Tool{
		Name:  "list_library",
		Title: "List the library",
		Description: `Shows how the question bank is organised: notebooks, the groups inside them, and each source (a bank of questions) with its question count and topics. Ids are shown in parentheses for use with other tools.
Call this before adding content, to find the right notebook and source and to see which topics a source already covers.`,
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: ptr(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listLibraryInput) (*mcp.CallToolResult, *services.LibraryView, error) {
		view, err := library.View(ctx, in.Notebook)
		if err != nil {
			// Returned errors become tool results with isError set, which the
			// model reads (the message lists the notebooks that do exist).
			return nil, nil, err
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: outline(view)}},
		}, view, nil
	})
}

// maxTopicsShown limits the topics listed per source in the text outline;
// the structured result always has all of them.
const maxTopicsShown = 8

// outline renders the flat lists as an indented tree: compact for the model,
// with ids inline so it can refer to things in its next call. Notebooks whose
// parent isn't in the view (the root of a filtered view) start at the top.
func outline(v *services.LibraryView) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s, %s, %s.\n", plural(v.NotebookCount, "notebook"), plural(v.SourceCount, "source"), plural(v.QuestionCount, "question"))

	inView := map[uint]bool{}
	for _, nb := range v.Notebooks {
		inView[nb.ID] = true
	}
	isChild := func(parent *uint, id uint) bool { return parent != nil && *parent == id }

	var source func(s services.LibrarySource, depth int)
	source = func(s services.LibrarySource, depth int) {
		pad := strings.Repeat("  ", depth)
		fmt.Fprintf(&b, "%s%s (source %d): %s\n", pad, s.Name, s.ID, plural(s.QuestionCount, "question"))
		if len(s.Topics) == 0 {
			return
		}
		names := make([]string, 0, maxTopicsShown)
		for i, t := range s.Topics {
			if i == maxTopicsShown {
				break
			}
			if t.ParentTopic != "" {
				names = append(names, t.ParentTopic+" > "+t.Topic)
			} else {
				names = append(names, t.Topic)
			}
		}
		more := ""
		if extra := len(s.Topics) - maxTopicsShown; extra > 0 {
			more = fmt.Sprintf(", … (+%d more)", extra)
		}
		fmt.Fprintf(&b, "%s  topics: %s%s\n", pad, strings.Join(names, ", "), more)
	}
	var group func(g services.LibraryGroup, depth int)
	group = func(g services.LibraryGroup, depth int) {
		fmt.Fprintf(&b, "%s%s (group %d)\n", strings.Repeat("  ", depth), g.Name, g.ID)
		for _, c := range v.Groups {
			if isChild(c.ParentID, g.ID) {
				group(c, depth+1)
			}
		}
		for _, s := range v.Sources {
			if isChild(s.GroupID, g.ID) {
				source(s, depth+1)
			}
		}
	}
	var notebook func(nb services.LibraryNotebook, depth int)
	notebook = func(nb services.LibraryNotebook, depth int) {
		fmt.Fprintf(&b, "\n%s%s (notebook %d)\n", strings.Repeat("  ", depth), nb.Name, nb.ID)
		header := b.Len()
		for _, g := range v.Groups {
			if g.NotebookID == nb.ID && g.ParentID == nil {
				group(g, depth+1)
			}
		}
		for _, s := range v.Sources {
			if s.NotebookID == nb.ID && s.GroupID == nil {
				source(s, depth+1)
			}
		}
		for _, c := range v.Notebooks {
			if isChild(c.ParentID, nb.ID) {
				notebook(c, depth+1)
			}
		}
		if b.Len() == header { // nothing inside: say so on the header line
			text := b.String()[:header-1] + ": empty\n"
			b.Reset()
			b.WriteString(text)
		}
	}
	for _, nb := range v.Notebooks {
		if nb.ParentID == nil || !inView[*nb.ParentID] {
			notebook(nb, 0)
		}
	}
	return b.String()
}

func plural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}

func ptr[T any](v T) *T { return &v }
