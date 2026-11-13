// Package opt provides Field, a value that remembers whether it was set.
//
// Partial updates need three states: "not sent" (keep the old value), "sent
// as null" (clear it) and "sent with a value". A plain Go pointer has only
// two, nil and non-nil, so {"parent_id": null} and {} would look the same.
package opt

import "encoding/json"

// Field holds an optional value. Set is true when the field appeared in the
// decoded JSON, even as null; Value is then the decoded value (nil for a null
// pointer).
type Field[T any] struct {
	Set   bool
	Value T
}

// Of returns a Field that is set to v.
func Of[T any](v T) Field[T] { return Field[T]{Set: true, Value: v} }

// UnmarshalJSON is only called when the key is present in the input, so being
// called at all means the field was sent.
func (f *Field[T]) UnmarshalJSON(b []byte) error {
	f.Set = true
	return json.Unmarshal(b, &f.Value)
}

// Apply copies the value into dst when the field was set and leaves dst alone
// otherwise.
func (f Field[T]) Apply(dst *T) {
	if f.Set {
		*dst = f.Value
	}
}
