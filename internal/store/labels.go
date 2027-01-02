package store

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"time"
	"uuid"
)

type Label struct {
	ID        string
	Name      string
	Color     string
	UpdatedAt time.Time
}

// Labels returns the live labels by name.
func (s *Store) Labels(ctx context.Context) ([]Label, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, name, color, updated_at FROM labels WHERE deleted_at IS NULL ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	labels := []Label{}
	for rows.Next() {
		var l Label
		var updated int64
		if err := rows.Scan(&l.ID, &l.Name, &l.Color, &updated); err != nil {
			return nil, err
		}
		l.UpdatedAt = time.UnixMilli(updated)
		labels = append(labels, l)
	}
	return labels, rows.Err()
}

// CreateLabel adds a label; name is trimmed and must pass checkName.
func (s *Store) CreateLabel(ctx context.Context, name, color string) (Label, error) {
	name = strings.TrimSpace(name)
	l := Label{ID: uuid.NewV4().String(), Name: name, Color: color, UpdatedAt: time.UnixMilli(s.nowMilli())}
	err := s.tx(ctx, func(tx *sql.Tx) error {
		if err := checkName(ctx, tx, name, ""); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO labels (id, name, color, updated_at) VALUES (?, ?, ?, ?)",
			l.ID, l.Name, l.Color, l.UpdatedAt.UnixMilli())
		return err
	})
	if err != nil {
		return Label{}, err
	}
	return l, nil
}

// RenameLabel renames a live label, under the same rules as CreateLabel.
func (s *Store) RenameLabel(ctx context.Context, id, name string) error {
	name = strings.TrimSpace(name)
	return s.tx(ctx, func(tx *sql.Tx) error {
		if err := checkName(ctx, tx, name, id); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx,
			"UPDATE labels SET name = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL",
			name, s.nowMilli(), id)
		if err != nil {
			return err
		}
		return requireRow(res, "label", id)
	})
}

// SetLabelColor recolours a live label.
func (s *Store) SetLabelColor(ctx context.Context, id, color string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			"UPDATE labels SET color = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL",
			color, s.nowMilli(), id)
		if err != nil {
			return err
		}
		return requireRow(res, "label", id)
	})
}

// DeleteLabel leaves a tombstone of the label and takes it off every item.
func (s *Store) DeleteLabel(ctx context.Context, id string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		now := s.nowMilli()
		res, err := tx.ExecContext(ctx,
			"UPDATE labels SET updated_at = ?, deleted_at = ? WHERE id = ? AND deleted_at IS NULL", now, now, id)
		if err != nil {
			return err
		}
		if err := requireRow(res, "label", id); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM item_labels WHERE label_id = ?", id)
		return err
	})
}

// Assign replaces an item's labels with labelIDs; an empty list removes them
// all. Every label must be live.
func (s *Store) Assign(ctx context.Context, itemID string, labelIDs []string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			"UPDATE items SET updated_at = ? WHERE id = ? AND deleted_at IS NULL", s.nowMilli(), itemID)
		if err != nil {
			return err
		}
		if err := requireRow(res, "item", itemID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM item_labels WHERE item_id = ?", itemID); err != nil {
			return err
		}
		for _, id := range slices.Compact(slices.Sorted(slices.Values(labelIDs))) {
			res, err := tx.ExecContext(ctx, `INSERT INTO item_labels (item_id, label_id)
				SELECT ?, id FROM labels WHERE id = ? AND deleted_at IS NULL`, itemID, id)
			if err != nil {
				return err
			}
			if err := requireRow(res, "label", id); err != nil {
				return err
			}
		}
		return nil
	})
}

// checkName rejects an empty name or one another live label has, ignoring case.
func checkName(ctx context.Context, tx *sql.Tx, name, except string) error {
	if name == "" {
		return ErrEmptyName
	}
	rows, err := tx.QueryContext(ctx,
		"SELECT name FROM labels WHERE deleted_at IS NULL AND id != ?", except)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var other string
		if err := rows.Scan(&other); err != nil {
			return err
		}
		if strings.EqualFold(other, name) {
			return fmt.Errorf("%q: %w", name, ErrNameTaken)
		}
	}
	return rows.Err()
}
