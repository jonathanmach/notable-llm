package services

import (
	"context"
	"slices"
)

// checkMove fails unless newParent can become the parent of id: a node can't
// be its own parent, nor sit under one of its own descendants. ancestors
// returns the parent chain above a node, as the store's AncestorIDs do.
func checkMove(ctx context.Context, id, newParent uint,
	ancestors func(context.Context, uint) ([]uint, error)) error {
	if newParent == id {
		return invalid("folder cannot be its own parent")
	}
	chain, err := ancestors(ctx, newParent)
	if err != nil {
		return err
	}
	if slices.Contains(chain, id) {
		return invalid("move would create a cycle")
	}
	return nil
}
