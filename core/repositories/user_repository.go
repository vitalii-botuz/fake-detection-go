package repository

import (
	"context"
	"errors"
	"fmt"

	"FakeDetectionGo/core/database/queries"
	"FakeDetectionGo/core/models"

	"github.com/jackc/pgx/v5"
)

type UserRepository interface {
	GetAll(ctx context.Context) ([]models.User, error)
	GetByID(ctx context.Context, id int) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	Create(ctx context.Context, user *models.User) error
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, id int) error
}

type userRepository struct {
	db DB
}

func NewUserRepository(db DB) UserRepository {
	return &userRepository{
		db: db,
	}
}

func scanUser(row pgx.Row) (*models.User, error) {
	var user models.User

	err := row.Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.Password,
		&user.Avatar,
		&user.Status,
		&user.FirstName,
		&user.LastName,
		&user.Age,
		&user.Gender,
		&user.Address,
		&user.PhoneNumber,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) GetAll(
	ctx context.Context,
) ([]models.User, error) {

	rows, err := r.db.Query(
		ctx,
		queries.GetUsers,
	)

	if err != nil {
		return nil, fmt.Errorf("get users: %w", err)
	}

	defer rows.Close()

	users := make([]models.User, 0)

	for rows.Next() {
		var user models.User

		err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.Username,
			&user.Password,
			&user.Avatar,
			&user.Status,
			&user.FirstName,
			&user.LastName,
			&user.Age,
			&user.Gender,
			&user.Address,
			&user.PhoneNumber,
		)

		if err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	return users, nil
}

func (r *userRepository) GetByID(
	ctx context.Context,
	id int,
) (*models.User, error) {

	user, err := scanUser(
		r.db.QueryRow(
			ctx,
			queries.GetUserByID,
			id,
		),
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}

func (r *userRepository) GetByEmail(
	ctx context.Context,
	email string,
) (*models.User, error) {

	user, err := scanUser(
		r.db.QueryRow(
			ctx,
			queries.CheckEmailExists,
			email,
		),
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}

	return user, nil
}

func (r *userRepository) Create(
	ctx context.Context,
	user *models.User,
) error {

	err := r.db.QueryRow(
		ctx,
		queries.AddUser,
		user.Email,
		user.Username,
		user.Password,
		user.Avatar,
		user.Status,
		user.FirstName,
		user.LastName,
		user.Age,
		user.Gender,
		user.Address,
		user.PhoneNumber,
	).Scan(&user.ID)

	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	return nil
}

func (r *userRepository) Update(
	ctx context.Context,
	user *models.User,
) error {

	_, err := r.db.Exec(
		ctx,
		queries.UpdateUser,
		user.Email,
		user.Username,
		user.Password,
		user.Avatar,
		user.Status,
		user.FirstName,
		user.LastName,
		user.Age,
		user.Gender,
		user.Address,
		user.PhoneNumber,
		user.ID,
	)

	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}

	return nil
}

func (r *userRepository) Delete(
	ctx context.Context,
	id int,
) error {

	_, err := r.db.Exec(
		ctx,
		queries.RemoveUser,
		id,
	)

	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}

	return nil
}
