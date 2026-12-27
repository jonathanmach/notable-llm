// Package store is the repository layer: every database query lives here and
// nowhere else. Stores know GORM and SQL but no business rules; deciding what
// is allowed is the service layer's job.
package store

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// ErrNotFound is returned when a looked-up row doesn't exist.
var ErrNotFound = errors.New("not found")

// Store groups the per-table stores. All of them share one *gorm.DB, which is
// either the database itself or an open transaction (see InTx).
type Store struct {
	db *gorm.DB

	Folders   *FolderStore
	Groups    *GroupStore
	Sources   *SourceStore
	Topics    *TopicStore
	Questions *QuestionStore
	Attempts  *AttemptStore
	Stats     *StatsStore
}

// New returns a Store that runs queries on db.
func New(db *gorm.DB) *Store {
	return &Store{
		db:        db,
		Folders:   &FolderStore{db: db},
		Groups:    &GroupStore{db: db},
		Sources:   &SourceStore{db: db},
		Topics:    &TopicStore{db: db},
		Questions: &QuestionStore{db: db},
		Attempts:  &AttemptStore{db: db},
		Stats:     &StatsStore{db: db},
	}
}

// InTx runs fn inside one database transaction. fn receives a Store whose
// stores all use that transaction. If fn returns an error (or panics), every
// write made through tx is rolled back; otherwise they are committed together.
func (s *Store) InTx(ctx context.Context, fn func(tx *Store) error) error {
	return s.db.WithContext(ctx).Transaction(func(g *gorm.DB) error {
		return fn(New(g))
	})
}

// first loads one row by primary key into dst, mapping "no row" to ErrNotFound.
func first(ctx context.Context, db *gorm.DB, dst any, id uint) error {
	err := db.WithContext(ctx).First(dst, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("load %T %d: %w", dst, id, err)
	}
	return nil
}

// maxTreeDepth bounds tree walks so corrupted parent links can't loop forever.
const maxTreeDepth = 1000

// subtreeIDs returns root plus every descendant id in a table with a
// parent_id column.
func subtreeIDs(ctx context.Context, db *gorm.DB, model any, root uint) ([]uint, error) {
	all := []uint{root}
	frontier := []uint{root}
	for i := 0; len(frontier) > 0 && i < maxTreeDepth; i++ {
		var next []uint
		if err := db.WithContext(ctx).Model(model).Where("parent_id IN ?", frontier).Pluck("id", &next).Error; err != nil {
			return nil, err
		}
		all = append(all, next...)
		frontier = next
	}
	return all, nil
}

// ancestorIDs returns the chain of parent ids above id, nearest first, in a
// table with a parent_id column.
func ancestorIDs(ctx context.Context, db *gorm.DB, model any, id uint) ([]uint, error) {
	var out []uint
	seen := map[uint]bool{id: true}
	cur := id
	for i := 0; i < maxTreeDepth; i++ {
		var parent *uint
		row := db.WithContext(ctx).Model(model).Select("parent_id").Where("id = ?", cur).Row()
		if err := row.Scan(&parent); err != nil || parent == nil {
			return out, nil // no row or no parent: top of the tree
		}
		if seen[*parent] {
			return append(out, *parent), nil // corrupted data: already a loop
		}
		seen[*parent] = true
		out = append(out, *parent)
		cur = *parent
	}
	return out, nil
}
