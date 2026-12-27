package db

import (
	"path/filepath"
	"notable-llm/backend/models"
	"slices"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func openTemp(t *testing.T) *gorm.DB {
	t.Helper()
	gdb, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeDB(gdb) })
	return gdb
}

func closeDB(gdb *gorm.DB) {
	if sqlDB, err := gdb.DB(); err == nil {
		sqlDB.Close()
	}
}

// tables returns the names of the app's tables (not SQLite's or goose's).
func tables(t *testing.T, gdb *gorm.DB) []string {
	t.Helper()
	var names []string
	err := gdb.Raw(`SELECT name FROM sqlite_master WHERE type = 'table'
		AND name NOT IN ('sqlite_sequence', 'goose_db_version') ORDER BY name`).Scan(&names).Error
	if err != nil {
		t.Fatal(err)
	}
	return names
}

// TestSchemaMatchesModels builds a database from the migrations alone and
// checks it has exactly the tables, columns and indexes the GORM models
// describe. If you change a model, add a migration; if you add a migration,
// update the model. This test fails until both agree.
func TestSchemaMatchesModels(t *testing.T) {
	checkSchema(t, openTemp(t))
}

// checkSchema reports every difference between gdb's schema and the models.
func checkSchema(t *testing.T, gdb *gorm.DB) {
	t.Helper()
	m := gdb.Migrator()

	var want []string
	for _, model := range models.All() {
		stmt := &gorm.Statement{DB: gdb}
		if err := stmt.Parse(model); err != nil {
			t.Fatal(err)
		}
		table := stmt.Schema.Table
		want = append(want, table)
		if !m.HasTable(table) {
			t.Errorf("table %s: missing (add a migration that creates it)", table)
			continue
		}

		cols, err := m.ColumnTypes(model)
		if err != nil {
			t.Fatal(err)
		}
		inDB := map[string]bool{}
		for _, c := range cols {
			inDB[c.Name()] = true
		}
		inModel := map[string]bool{}
		for _, f := range stmt.Schema.Fields {
			if f.DBName == "" || f.IgnoreMigration {
				continue // relation or worked out by a query, not a column
			}
			inModel[f.DBName] = true
			if !inDB[f.DBName] {
				t.Errorf("%s.%s: in the model but not the database (add a migration)", table, f.DBName)
			}
		}
		for name := range inDB {
			if !inModel[name] {
				t.Errorf("%s.%s: in the database but not the model (drop it in a migration, or add it to the model)", table, name)
			}
		}

		for _, idx := range stmt.Schema.ParseIndexes() {
			if !m.HasIndex(model, idx.Name) {
				t.Errorf("%s: index %s from the model is missing", table, idx.Name)
			}
		}
	}

	slices.Sort(want)
	if got := tables(t, gdb); !slices.Equal(got, want) {
		t.Errorf("tables = %v, want exactly the models' tables %v", got, want)
	}
}

// TestOpenAdoptsPreGooseDatabase opens a database created before goose (by
// AutoMigrate, with data in it) and checks the baseline leaves it alone and
// later migrations apply: this is what happens to the live database.
func TestOpenAdoptsPreGooseDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")

	// Recreate the pre-goose schema and some data, without goose.
	old, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := migrationFiles.ReadFile("migrations/00001_baseline.sql")
	if err != nil {
		t.Fatal(err)
	}
	var stmts []string
	for _, line := range strings.Split(string(baseline), "\n") {
		if !strings.HasPrefix(line, "--") {
			stmts = append(stmts, line)
		}
	}
	for _, sql := range []string{
		strings.Join(stmts, "\n"),
		"INSERT INTO folders (id, name) VALUES (1, 'nb')",
		"INSERT INTO quizzes (id, folder_id, name) VALUES (1, 1, 'saved')",
		"INSERT INTO attempts (id, folder_id, quiz_id, mode, score, total) VALUES (1, 1, 1, 'exam', 3, 5)",
		"INSERT INTO questions (id, content, topic) VALUES (1, 'a', 'IAM'), (2, 'b', 'GKE'), (3, 'c', 'IAM'), (4, 'd', ''), (5, 'e', NULL)",
	} {
		if err := old.Exec(sql).Error; err != nil {
			t.Fatalf("set up old database: %v", err)
		}
	}
	closeDB(old)

	gdb, err := Open(path)
	if err != nil {
		t.Fatalf("open pre-goose database: %v", err)
	}
	defer closeDB(gdb)

	files, err := migrationFiles.ReadDir("migrations")
	if err != nil {
		t.Fatal(err)
	}
	var version int64
	gdb.Raw("SELECT MAX(version_id) FROM goose_db_version").Scan(&version)
	if want := int64(len(files)); version != want {
		t.Errorf("goose version = %d, want %d (every migration applied)", version, want)
	}
	if got := tables(t, gdb); slices.Contains(got, "quizzes") || slices.Contains(got, "quiz_questions") {
		t.Errorf("saved-quiz tables still there: %v", got)
	}
	if gdb.Migrator().HasColumn(&models.Attempt{}, "quiz_id") {
		t.Error("attempts.quiz_id still there")
	}
	var a models.Attempt
	if err := gdb.First(&a, 1).Error; err != nil || a.Score != 3 || a.Total != 5 || a.Mode != "exam" {
		t.Errorf("attempt not kept: %+v, %v", a, err)
	}

	// Topic texts became topics, one per distinct text, and questions point at them.
	var topics []models.Topic
	gdb.Order("id").Find(&topics)
	if len(topics) != 2 || topics[0].Name != "GKE" || topics[1].Name != "IAM" || topics[0].ParentID != nil {
		t.Errorf("topics: %+v", topics)
	}
	var qs []models.Question
	gdb.Preload("Topic").Order("id").Find(&qs)
	var got []string
	for _, q := range qs {
		if q.Topic == nil {
			got = append(got, "-")
		} else {
			got = append(got, q.Topic.Name)
		}
	}
	if want := []string{"IAM", "GKE", "IAM", "-", "-"}; !slices.Equal(got, want) {
		t.Errorf("question topics = %v, want %v", got, want)
	}
}

// TestTopicNamesAreUniqueUnderTheirParent checks the database refuses a
// repeated name, at the top level too, where parent_id is NULL.
func TestTopicNamesAreUniqueUnderTheirParent(t *testing.T) {
	gdb := openTemp(t)
	sd, be := models.Topic{Name: "System Design"}, models.Topic{Name: "Back-end"}
	for _, topic := range []*models.Topic{&sd, &be} {
		if err := gdb.Create(topic).Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, topic := range []models.Topic{{Name: "Caching", ParentID: &sd.ID}, {Name: "Caching", ParentID: &be.ID}, {Name: "Caching"}} {
		if err := gdb.Create(&topic).Error; err != nil {
			t.Errorf("same name under another parent refused: %v", err)
		}
	}
	for _, topic := range []models.Topic{{Name: "Caching", ParentID: &sd.ID}, {Name: "Caching"}} {
		if err := gdb.Create(&topic).Error; err == nil {
			t.Errorf("repeated name accepted: %+v", topic)
		}
	}
}

// TestLatestMigrationReverses runs the newest migration's Down and then Up
// again, so a broken Down is found now rather than during a rollback.
func TestLatestMigrationReverses(t *testing.T) {
	gdb := openTemp(t)
	sqlDB, err := gdb.DB()
	if err != nil {
		t.Fatal(err)
	}
	p, err := newProvider(sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	if _, err := p.Down(ctx); err != nil {
		t.Fatalf("down: %v", err)
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
	checkSchema(t, gdb) // back to exactly what the models expect
}
