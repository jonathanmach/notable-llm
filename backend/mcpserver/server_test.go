package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"notable-llm/backend/db"
	"notable-llm/backend/models"
	"notable-llm/backend/services"
	"notable-llm/backend/store"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// connect starts the MCP server on a fresh database and returns a client
// session talking to it over in-memory transports: the same protocol a host
// like Claude Code speaks, without a process or a network.
func connect(t *testing.T) (*mcp.ClientSession, *store.Store) {
	t.Helper()
	ctx := context.Background()
	gdb, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := gdb.DB(); err == nil {
			sqlDB.Close()
		}
	})
	st := store.New(gdb)
	server := New(Services{Library: services.NewLibrary(st)})

	serverT, clientT := mcp.NewInMemoryTransports()
	if _, err := server.Connect(ctx, serverT, nil); err != nil {
		t.Fatal(err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0"}, nil)
	session, err := client.Connect(ctx, clientT, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session, st
}

// seed creates: GCP (with group "Practice" holding "Exam 1", with topics
// "IAM" and, under "Containers", "GKE"; and source
// "Notes" directly in the notebook), its nested notebook "GCP Extra", and an
// empty notebook "English".
func seed(t *testing.T, st *store.Store) {
	t.Helper()
	ctx := context.Background()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	gcp := &models.Folder{Name: "GCP"}
	must(st.Folders.Create(ctx, gcp))
	must(st.Folders.Create(ctx, &models.Folder{Name: "GCP Extra", ParentID: &gcp.ID}))
	must(st.Folders.Create(ctx, &models.Folder{Name: "English"}))
	g := &models.DataSourceFolder{FolderID: gcp.ID, Name: "Practice"}
	must(st.Groups.Create(ctx, g))
	exam := &models.DataSource{FolderID: gcp.ID, DataSourceFolderID: &g.ID, Name: "Exam 1", QuestionCount: 3}
	must(st.Sources.Create(ctx, exam))
	must(st.Sources.Create(ctx, &models.DataSource{FolderID: gcp.ID, Name: "Notes"}))
	iam, err := st.Topics.FindOrCreate(ctx, nil, "IAM")
	must(err)
	containers, err := st.Topics.FindOrCreate(ctx, nil, "Containers")
	must(err)
	gke, err := st.Topics.FindOrCreate(ctx, &containers.ID, "GKE")
	must(err)
	for i, topic := range []*models.Topic{iam, iam, gke} {
		must(st.Questions.Create(ctx, &models.Question{DataSourceID: exam.ID, Content: fmt.Sprintf("Q%d?", i), TopicID: &topic.ID, Type: "mcq"}))
	}
}

func call(t *testing.T, s *mcp.ClientSession, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: "list_library", Arguments: args})
	if err != nil {
		t.Fatalf("protocol error: %v", err)
	}
	return res
}

func text(res *mcp.CallToolResult) string {
	return res.Content[0].(*mcp.TextContent).Text
}

func TestListLibrary_Advertised(t *testing.T) {
	s, _ := connect(t)
	res, err := s.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Tools) != 1 || res.Tools[0].Name != "list_library" {
		t.Fatalf("tools: %+v", res.Tools)
	}
	tool := res.Tools[0]
	if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint || tool.OutputSchema == nil {
		t.Errorf("list_library should be read-only with an output schema: %+v", tool)
	}
	if init := s.InitializeResult(); init == nil || !strings.Contains(init.Instructions, "list_library") {
		t.Errorf("server instructions missing: %+v", init)
	}
}

func TestListLibrary_WholeLibrary(t *testing.T) {
	s, st := connect(t)
	seed(t, st)
	res := call(t, s, nil)
	if res.IsError {
		t.Fatalf("error: %s", text(res))
	}
	want := `3 notebooks, 2 sources, 3 questions.

English (notebook 3): empty

GCP (notebook 1)
  Practice (group 1)
    Exam 1 (source 1): 3 questions
      topics: IAM, Containers > GKE
  Notes (source 2): 0 questions

  GCP Extra (notebook 2): empty
`
	if got := text(res); got != want {
		t.Errorf("outline:\n%s\nwant:\n%s", got, want)
	}

	// The structured result is the same data as flat lists.
	var v services.LibraryView
	b, _ := json.Marshal(res.StructuredContent)
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Notebooks) != 3 || len(v.Groups) != 1 || len(v.Sources) != 2 {
		t.Fatalf("structured: %+v", v)
	}
	exam := v.Sources[0]
	if exam.Name != "Exam 1" || exam.GroupID == nil || *exam.GroupID != 1 ||
		len(exam.Topics) != 2 || exam.Topics[0] != (services.TopicUsage{Topic: "IAM", Questions: 2}) ||
		exam.Topics[1] != (services.TopicUsage{Topic: "GKE", ParentTopic: "Containers", Questions: 1}) {
		t.Errorf("source: %+v", exam)
	}
}

func TestListLibrary_FilterByNameOrID(t *testing.T) {
	s, st := connect(t)
	seed(t, st)
	for _, ref := range []string{"gcp", " GCP ", "1"} {
		res := call(t, s, map[string]any{"notebook": ref})
		got := text(res)
		if res.IsError || !strings.HasPrefix(got, "2 notebooks, 2 sources") || !strings.Contains(got, "GCP Extra") || strings.Contains(got, "English") {
			t.Errorf("notebook %q:\n%s", ref, got)
		}
	}
	// A nested notebook on its own is drawn at the top level.
	if got := text(call(t, s, map[string]any{"notebook": "GCP Extra"})); !strings.HasPrefix(got, "1 notebook, 0 sources, 0 questions.\n\nGCP Extra (notebook 2): empty") {
		t.Errorf("nested notebook:\n%s", got)
	}
}

func TestListLibrary_UnknownNotebookIsAToolError(t *testing.T) {
	s, st := connect(t)
	seed(t, st)
	res := call(t, s, map[string]any{"notebook": "Englsh"})
	want := `no notebook is called "Englsh". Notebooks: English (id 3), GCP (id 1), GCP Extra (id 2)`
	if !res.IsError || text(res) != want {
		t.Errorf("isError=%v text=%q, want %q", res.IsError, text(res), want)
	}
}

func TestListLibrary_AmbiguousNameAsksForID(t *testing.T) {
	s, st := connect(t)
	ctx := context.Background()
	st.Folders.Create(ctx, &models.Folder{Name: "Notes"})
	st.Folders.Create(ctx, &models.Folder{Name: "notes"})
	res := call(t, s, map[string]any{"notebook": "NOTES"})
	if !res.IsError || !strings.Contains(text(res), "matches 2 notebooks") || !strings.Contains(text(res), "Use the id instead") {
		t.Errorf("isError=%v text=%q", res.IsError, text(res))
	}
}

func TestListLibrary_RejectsUnknownArguments(t *testing.T) {
	// The input schema has additionalProperties: false, so the SDK refuses a
	// misspelled argument instead of silently ignoring it.
	s, _ := connect(t)
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: "list_library", Arguments: map[string]any{"notbook": "GCP"}})
	if err == nil && (res == nil || !res.IsError) {
		t.Errorf("misspelled argument accepted: %+v", res)
	}
}
