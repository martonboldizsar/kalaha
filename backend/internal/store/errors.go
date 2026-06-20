package store

import (
	"errors"

	"github.com/jackc/pgx/v5"
)

// mapNoRows converts pgx's no-rows sentinel to the package-level ErrNotFound.
func mapNoRows(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
