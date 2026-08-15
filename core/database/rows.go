package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func QueryRows(
	ctx context.Context,
	query string,
	args ...any,
) ([]map[string]any, error) {

	rows, err := Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	fieldDescriptions := rows.FieldDescriptions()

	result := make([]map[string]any, 0)

	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, fmt.Errorf("failed to read row: %w", err)
		}

		row := make(map[string]any)

		for i, field := range fieldDescriptions {
			row[field.Name] = values[i]
		}

		result = append(result, row)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func QueryRowExists(
	ctx context.Context,
	query string,
	args ...any,
) (bool, error) {

	rows, err := Pool.Query(ctx, query, args...)
	if err != nil {
		return false, err
	}

	defer rows.Close()

	return rows.Next(), nil
}

func Exec(
	ctx context.Context,
	query string,
	args ...any,
) error {
	_, err := Pool.Exec(ctx, query, args...)
	return err
}

func IsNoRows(err error) bool {
	return err == pgx.ErrNoRows
}
