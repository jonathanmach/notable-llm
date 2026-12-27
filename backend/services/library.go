package services

import (
	"cmp"
	"context"
	"fmt"
	"notable-llm/backend/models"
	"notable-llm/backend/store"
	"slices"
	"strconv"
	"strings"
)

// Library describes how the question bank is organised: notebooks, the
// groups and sources inside them, and what each source covers. It is the map
// an assistant reads before adding anything.
type Library struct {
	store *store.Store
}

func NewLibrary(s *store.Store) *Library { return &Library{store: s} }

// LibraryView is the library as flat lists, each item pointing at its parent
// by id (like database rows). Flat lists keep the JSON schema simple; callers
// that want a tree build it from the parent ids. Lists are sorted by name.
type LibraryView struct {
	NotebookCount int               `json:"notebook_count"`
	SourceCount   int               `json:"source_count"`
	QuestionCount int               `json:"question_count"`
	Notebooks     []LibraryNotebook `json:"notebooks"`
	Groups        []LibraryGroup    `json:"groups"`
	Sources       []LibrarySource   `json:"sources"`
}

type LibraryNotebook struct {
	ID          uint   `json:"id"`
	ParentID    *uint  `json:"parent_id" jsonschema:"the notebook this one is nested in, or null at the top level"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type LibraryGroup struct {
	ID         uint   `json:"id"`
	NotebookID uint   `json:"notebook_id"`
	ParentID   *uint  `json:"parent_id" jsonschema:"the group this one is nested in, or null at the top of the notebook"`
	Name       string `json:"name"`
}

type LibrarySource struct {
	ID            uint         `json:"id"`
	NotebookID    uint         `json:"notebook_id"`
	GroupID       *uint        `json:"group_id" jsonschema:"the group the source is in, or null if it sits directly in the notebook"`
	Name          string       `json:"name"`
	Description   string       `json:"description,omitempty"`
	QuestionCount int          `json:"question_count"`
	Topics        []TopicUsage `json:"topics" jsonschema:"topics in this source, most questions first"`
}

type TopicUsage struct {
	Topic       string `json:"topic"`
	ParentTopic string `json:"parent_topic,omitempty" jsonschema:"the topic this one sits under, if any"`
	Questions   int    `json:"questions"`
}

// View returns the whole library, or with notebookRef (a notebook's name or
// id) just that notebook and the notebooks nested in it.
func (l *Library) View(ctx context.Context, notebookRef string) (*LibraryView, error) {
	folders, err := l.store.Folders.List(ctx)
	if err != nil {
		return nil, err
	}
	groups, err := l.store.Groups.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	sources, err := l.store.Sources.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	counts, err := l.store.Questions.TopicCounts(ctx)
	if err != nil {
		return nil, err
	}

	include := func(uint) bool { return true }
	if notebookRef != "" {
		root, err := findNotebook(folders, notebookRef)
		if err != nil {
			return nil, err
		}
		subtree, err := l.store.Folders.SubtreeIDs(ctx, root.ID)
		if err != nil {
			return nil, err
		}
		include = func(id uint) bool { return slices.Contains(subtree, id) }
	}

	topics := map[uint][]TopicUsage{}
	for _, t := range counts {
		topics[t.SourceID] = append(topics[t.SourceID], TopicUsage{Topic: t.Topic, ParentTopic: t.ParentTopic, Questions: t.Count})
	}

	v := &LibraryView{Notebooks: []LibraryNotebook{}, Groups: []LibraryGroup{}, Sources: []LibrarySource{}}
	for _, f := range folders {
		if include(f.ID) {
			v.Notebooks = append(v.Notebooks, LibraryNotebook{ID: f.ID, ParentID: f.ParentID, Name: f.Name, Description: f.Description})
		}
	}
	for _, g := range groups {
		if include(g.FolderID) {
			v.Groups = append(v.Groups, LibraryGroup{ID: g.ID, NotebookID: g.FolderID, ParentID: g.ParentID, Name: g.Name})
		}
	}
	for _, ds := range sources {
		if !include(ds.FolderID) {
			continue
		}
		t := topics[ds.ID]
		if t == nil {
			t = []TopicUsage{}
		}
		v.Sources = append(v.Sources, LibrarySource{
			ID: ds.ID, NotebookID: ds.FolderID, GroupID: ds.DataSourceFolderID,
			Name: ds.Name, Description: ds.Description, QuestionCount: ds.QuestionCount, Topics: t,
		})
		v.QuestionCount += ds.QuestionCount
	}
	v.NotebookCount, v.SourceCount = len(v.Notebooks), len(v.Sources)
	slices.SortFunc(v.Notebooks, func(a, b LibraryNotebook) int { return cmp.Compare(a.Name, b.Name) })
	slices.SortFunc(v.Groups, func(a, b LibraryGroup) int { return cmp.Compare(a.Name, b.Name) })
	slices.SortFunc(v.Sources, func(a, b LibrarySource) int { return cmp.Compare(a.Name, b.Name) })
	return v, nil
}

// findNotebook matches ref against notebook names (ignoring case), then ids.
// The errors list the notebooks that exist, so the caller can correct itself.
func findNotebook(folders []models.Folder, ref string) (*models.Folder, error) {
	ref = strings.TrimSpace(ref)
	var matches []models.Folder
	for _, f := range folders {
		if strings.EqualFold(strings.TrimSpace(f.Name), ref) {
			matches = append(matches, f)
		}
	}
	if len(matches) == 0 {
		if id, err := strconv.ParseUint(ref, 10, 0); err == nil {
			for _, f := range folders {
				if f.ID == uint(id) {
					matches = append(matches, f)
				}
			}
		}
	}
	switch len(matches) {
	case 1:
		return &matches[0], nil
	case 0:
		return nil, notFound("no notebook is called %q. Notebooks: %s", ref, listNotebooks(folders))
	default:
		return nil, invalid("%q matches %d notebooks: %s. Use the id instead.", ref, len(matches), listNotebooks(matches))
	}
}

func listNotebooks(folders []models.Folder) string {
	if len(folders) == 0 {
		return "(none yet)"
	}
	sorted := slices.Clone(folders)
	slices.SortFunc(sorted, func(a, b models.Folder) int { return cmp.Compare(a.Name, b.Name) })
	parts := make([]string, len(sorted))
	for i, f := range sorted {
		parts[i] = fmt.Sprintf("%s (id %d)", f.Name, f.ID)
	}
	return strings.Join(parts, ", ")
}
