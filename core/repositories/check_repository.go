package repository

import (
	"context"
	"errors"

	"FakeDetectionGo/core/database/queries"
	"FakeDetectionGo/core/models"

	"github.com/jackc/pgx/v5"
)

var (
	ErrCheckNotFound = errors.New("check not found")
)

type CheckRepository interface {
	GetAll(ctx context.Context) ([]models.Check, error)
	GetByID(ctx context.Context, id int) (*models.Check, error)
	GetByUserID(ctx context.Context, userID int) ([]models.Check, error)

	Create(
		ctx context.Context,
		check *models.Check,
	) error

	Update(
		ctx context.Context,
		check *models.Check,
	) error

	Delete(
		ctx context.Context,
		id int,
	) error
}

type checkRepository struct {
	db DB
}

func NewCheckRepository(db DB) CheckRepository {
	return &checkRepository{
		db: db,
	}
}

func (r *checkRepository) GetAll(
	ctx context.Context,
) ([]models.Check, error) {
	rows, err := r.db.Query(
		ctx,
		queries.GetChecks,
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	checks := make([]models.Check, 0)

	for rows.Next() {
		var check models.Check

		if err := rows.Scan(
			&check.ID,
			&check.UserID,
			&check.UserInput,
			&check.CheckResult,
		); err != nil {
			return nil, err
		}

		checks = append(checks, check)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return checks, nil
}

func (r *checkRepository) GetByID(
	ctx context.Context,
	id int,
) (*models.Check, error) {
	var check models.Check

	err := r.db.QueryRow(
		ctx,
		queries.GetCheckByID,
		id,
	).Scan(
		&check.ID,
		&check.UserID,
		&check.UserInput,
		&check.CheckResult,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrCheckNotFound
	}

	if err != nil {
		return nil, err
	}

	return &check, nil
}

func (r *checkRepository) GetByUserID(
	ctx context.Context,
	userID int,
) ([]models.Check, error) {
	rows, err := r.db.Query(
		ctx,
		queries.GetChecksByUserID,
		userID,
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	checks := make([]models.Check, 0)

	for rows.Next() {
		var check models.Check

		if err := rows.Scan(
			&check.ID,
			&check.UserID,
			&check.UserInput,
			&check.CheckResult,
		); err != nil {
			return nil, err
		}

		checks = append(checks, check)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return checks, nil
}

func (r *checkRepository) Create(
	ctx context.Context,
	check *models.Check,
) error {
	_, err := r.db.Exec(
		ctx,
		queries.AddCheck,
		check.UserID,
		check.UserInput,
		check.CheckResult,
	)

	return err
}

func (r *checkRepository) Update(
	ctx context.Context,
	check *models.Check,
) error {
	_, err := r.db.Exec(
		ctx,
		queries.UpdateCheck,
		check.UserInput,
		check.CheckResult,
		check.ID,
	)

	return err
}

func (r *checkRepository) Delete(
	ctx context.Context,
	id int,
) error {
	result, err := r.db.Exec(
		ctx,
		queries.RemoveCheck,
		id,
	)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrCheckNotFound
	}

	return nil
}
