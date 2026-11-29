package ui

import (
	"context"
	"slices"

	"github.com/tallica/wklejam/internal/store"
)

// palette is the colours new labels take, in turn.
var palette = []string{"#4c9bff", "#34c759", "#ff9f0a", "#ff453a", "#bf5af2", "#30d0c6", "#ff6482", "#a2845e"}

// LabelStore is the part of *store.Store the label services use.
type LabelStore interface {
	Labels(ctx context.Context) ([]store.Label, error)
	CreateLabel(ctx context.Context, name, color string) (store.Label, error)
	RenameLabel(ctx context.Context, id, name string) error
	DeleteLabel(ctx context.Context, id string) error
	Assign(ctx context.Context, itemID string, labelIDs []string) error
}

// Label is a label as the panel shows it.
type Label struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// Labels is the frontend's service for labels.
type Labels struct{ store LabelStore }

func NewLabels(s LabelStore) *Labels { return &Labels{store: s} }

// List returns the labels by name; the slice is empty, never nil.
func (l *Labels) List(ctx context.Context) ([]Label, error) {
	all, err := l.store.Labels(ctx)
	if err != nil {
		return nil, err
	}
	return labels(all), nil
}

// Create adds a label with the first palette colour no label has, or, when
// all are taken, the next in turn.
func (l *Labels) Create(ctx context.Context, name string) (Label, error) {
	all, err := l.store.Labels(ctx)
	if err != nil {
		return Label{}, err
	}
	made, err := l.store.CreateLabel(ctx, name, nextColor(all))
	if err != nil {
		return Label{}, err
	}
	return label(made), nil
}

func (l *Labels) Rename(ctx context.Context, id, name string) error {
	return l.store.RenameLabel(ctx, id, name)
}

// Delete removes the label from every card.
func (l *Labels) Delete(ctx context.Context, id string) error {
	return l.store.DeleteLabel(ctx, id)
}

// Assign replaces a card's labels with labelIDs.
func (l *Labels) Assign(ctx context.Context, itemID string, labelIDs []string) error {
	return l.store.Assign(ctx, itemID, labelIDs)
}

func nextColor(all []store.Label) string {
	for _, c := range palette {
		if !slices.ContainsFunc(all, func(l store.Label) bool { return l.Color == c }) {
			return c
		}
	}
	return palette[len(all)%len(palette)]
}

func labels(all []store.Label) []Label {
	out := make([]Label, 0, len(all))
	for _, l := range all {
		out = append(out, label(l))
	}
	return out
}

func label(l store.Label) Label { return Label{ID: l.ID, Name: l.Name, Color: l.Color} }
