package ui

import (
	"context"
	"fmt"
	"slices"

	"github.com/tallica/wklejam/internal/store"
)

type swatch struct{ name, hex string }

// palette is the colours a label can have; new labels take them in turn.
var palette = []swatch{
	{"Blue", "#4c9bff"},
	{"Green", "#34c759"},
	{"Orange", "#ff9f0a"},
	{"Red", "#ff453a"},
	{"Purple", "#bf5af2"},
	{"Teal", "#30d0c6"},
	{"Pink", "#ff6482"},
	{"Brown", "#a2845e"},
}

// LabelStore is the part of *store.Store the label services use.
type LabelStore interface {
	Labels(ctx context.Context) ([]store.Label, error)
	CreateLabel(ctx context.Context, name, color string) (store.Label, error)
	RenameLabel(ctx context.Context, id, name string) error
	SetLabelColor(ctx context.Context, id, color string) error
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

// SetColor recolours a label; color must be in the palette.
func (l *Labels) SetColor(ctx context.Context, id, color string) error {
	if !slices.ContainsFunc(palette, func(s swatch) bool { return s.hex == color }) {
		return fmt.Errorf("%q is not a label colour", color)
	}
	return l.store.SetLabelColor(ctx, id, color)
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
		if !slices.ContainsFunc(all, func(l store.Label) bool { return l.Color == c.hex }) {
			return c.hex
		}
	}
	return palette[len(all)%len(palette)].hex
}

func labels(all []store.Label) []Label {
	out := make([]Label, 0, len(all))
	for _, l := range all {
		out = append(out, label(l))
	}
	return out
}

func label(l store.Label) Label { return Label{ID: l.ID, Name: l.Name, Color: l.Color} }
