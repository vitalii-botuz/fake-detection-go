package repository

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"

	"FakeDetectionGo/core/database/queries"
	"FakeDetectionGo/core/models"
)

func TestUserRepository_GetAll(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewUserRepository(db)

	avatar1 := "avatar.jpg"
	avatar2 := "avatar2.jpg"

	rows := pgxmock.NewRows([]string{
		"id",
		"email",
		"username",
		"password",
		"avatar",
		"status",
		"first_name",
		"last_name",
		"age",
		"gender",
		"address",
		"phone_number",
	}).
		AddRow(
			1,
			"john@example.com",
			"john",
			"password",
			&avatar1,
			"active",
			"John",
			"Doe",
			25,
			"M",
			"New York",
			"1234567890",
		).
		AddRow(
			2,
			"jane@example.com",
			"jane",
			"password2",
			&avatar2,
			"active",
			"Jane",
			"Doe",
			30,
			"F",
			"London",
			"0987654321",
		)

	db.ExpectQuery(regexpQuote(queries.GetUsers)).
		WillReturnRows(rows)

	users, err := repo.GetAll(context.Background())

	require.NoError(t, err)
	require.Len(t, users, 2)

	require.Equal(t, 1, users[0].ID)
	require.Equal(t, "john@example.com", users[0].Email)
	require.Equal(t, "john", users[0].Username)
	require.Equal(t, "John", users[0].FirstName)
	require.Equal(t, "Doe", users[0].LastName)

	require.Equal(t, 2, users[1].ID)
	require.Equal(t, "jane@example.com", users[1].Email)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestUserRepository_GetAll_QueryError(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewUserRepository(db)

	expectedErr := errors.New("database error")

	db.ExpectQuery(regexpQuote(queries.GetUsers)).
		WillReturnError(expectedErr)

	users, err := repo.GetAll(context.Background())

	require.Nil(t, users)
	require.Error(t, err)
	require.ErrorIs(t, err, expectedErr)
	require.EqualError(t, err, "get users: database error")

	require.NoError(t, db.ExpectationsWereMet())
}

func TestUserRepository_GetAll_ScanError(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewUserRepository(db)
	avatar := "avatar.jpg"

	rows := pgxmock.NewRows([]string{
		"id",
		"email",
		"username",
		"password",
		"avatar",
		"status",
		"first_name",
		"last_name",
		"age",
		"gender",
		"address",
		"phone_number",
	}).AddRow(
		"invalid-id",
		"john@example.com",
		"john",
		"password",
		&avatar,
		"active",
		"John",
		"Doe",
		25,
		"M",
		"New York",
		"1234567890",
	)

	db.ExpectQuery(regexpQuote(queries.GetUsers)).
		WillReturnRows(rows)

	users, err := repo.GetAll(context.Background())

	require.Nil(t, users)
	require.Error(t, err)
	require.Contains(t, err.Error(), "scan user")

	require.NoError(t, db.ExpectationsWereMet())
}

func TestUserRepository_GetByID(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewUserRepository(db)
	avatar := "avatar.jpg"

	rows := pgxmock.NewRows([]string{
		"id",
		"email",
		"username",
		"password",
		"avatar",
		"status",
		"first_name",
		"last_name",
		"age",
		"gender",
		"address",
		"phone_number",
	}).AddRow(
		1,
		"john@example.com",
		"john",
		"password",
		&avatar,
		"active",
		"John",
		"Doe",
		25,
		"M",
		"New York",
		"1234567890",
	)

	db.ExpectQuery(regexpQuote(queries.GetUserByID)).
		WithArgs(1).
		WillReturnRows(rows)

	user, err := repo.GetByID(context.Background(), 1)

	require.NoError(t, err)
	require.NotNil(t, user)

	require.Equal(t, 1, user.ID)
	require.Equal(t, "john@example.com", user.Email)
	require.Equal(t, "john", user.Username)
	require.Equal(t, "John", user.FirstName)
	require.Equal(t, "Doe", user.LastName)
	require.Equal(t, 25, user.Age)
	require.Equal(t, "M", user.Gender)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestUserRepository_GetByID_NotFound(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewUserRepository(db)

	db.ExpectQuery(regexpQuote(queries.GetUserByID)).
		WithArgs(999).
		WillReturnError(pgx.ErrNoRows)

	user, err := repo.GetByID(context.Background(), 999)

	require.NoError(t, err)
	require.Nil(t, user)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestUserRepository_GetByID_NoRows(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewUserRepository(db)

	db.ExpectQuery(regexpQuote(queries.GetUserByID)).
		WithArgs(999).
		WillReturnError(errors.New("no rows"))

	user, err := repo.GetByID(context.Background(), 999)

	require.Nil(t, user)
	require.Error(t, err)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestUserRepository_GetByEmail(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewUserRepository(db)
	avatar := "avatar.jpg"

	rows := pgxmock.NewRows([]string{
		"id",
		"email",
		"username",
		"password",
		"avatar",
		"status",
		"first_name",
		"last_name",
		"age",
		"gender",
		"address",
		"phone_number",
	}).AddRow(
		1,
		"john@example.com",
		"john",
		"password",
		&avatar,
		"active",
		"John",
		"Doe",
		25,
		"M",
		"New York",
		"1234567890",
	)

	db.ExpectQuery(regexpQuote(queries.CheckEmailExists)).
		WithArgs("john@example.com").
		WillReturnRows(rows)

	user, err := repo.GetByEmail(
		context.Background(),
		"john@example.com",
	)

	require.NoError(t, err)
	require.NotNil(t, user)
	require.Equal(t, "john@example.com", user.Email)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestUserRepository_Create(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewUserRepository(db)
	avatar := "avatar.jpg"
	user := &models.User{
		Email:       "john@example.com",
		Username:    "john",
		Password:    "password",
		Avatar:      &avatar,
		Status:      "active",
		FirstName:   "John",
		LastName:    "Doe",
		Age:         25,
		Gender:      "M",
		Address:     "New York",
		PhoneNumber: "1234567890",
	}

	db.ExpectQuery(regexpQuote(queries.AddUser)).
		WithArgs(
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
		).
		WillReturnRows(
			pgxmock.NewRows([]string{"id"}).
				AddRow(10),
		)

	err = repo.Create(context.Background(), user)

	require.NoError(t, err)
	require.Equal(t, 10, user.ID)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestUserRepository_Create_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewUserRepository(db)

	user := &models.User{
		Email:       "john@example.com",
		Username:    "john",
		Password:    "password",
		Status:      "active",
		FirstName:   "John",
		LastName:    "Doe",
		Age:         25,
		Gender:      "M",
		Address:     "New York",
		PhoneNumber: "1234567890",
	}

	expectedErr := errors.New("insert failed")

	db.ExpectQuery(regexpQuote(queries.AddUser)).
		WithArgs(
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
		).
		WillReturnError(expectedErr)

	err = repo.Create(context.Background(), user)

	require.Error(t, err)
	require.ErrorIs(t, err, expectedErr)
	require.EqualError(t, err, "create user: insert failed")

	require.NoError(t, db.ExpectationsWereMet())
}

func TestUserRepository_Update(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewUserRepository(db)
	avatar := "avatar.jpg"

	user := &models.User{
		ID:          10,
		Email:       "john@example.com",
		Username:    "john",
		Password:    "password",
		Avatar:      &avatar,
		Status:      "active",
		FirstName:   "John",
		LastName:    "Doe",
		Age:         25,
		Gender:      "M",
		Address:     "New York",
		PhoneNumber: "1234567890",
	}

	db.ExpectExec(regexpQuote(queries.UpdateUser)).
		WithArgs(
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
		).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	err = repo.Update(context.Background(), user)

	require.NoError(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestUserRepository_Update_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewUserRepository(db)

	user := &models.User{
		ID: 10,
	}

	expectedErr := errors.New("update failed")

	db.ExpectExec(regexpQuote(queries.UpdateUser)).
		WithArgs(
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
		).
		WillReturnError(expectedErr)

	err = repo.Update(context.Background(), user)

	require.Error(t, err)
	require.ErrorIs(t, err, expectedErr)
	require.EqualError(t, err, "update user: update failed")

	require.NoError(t, db.ExpectationsWereMet())
}

func TestUserRepository_Delete(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewUserRepository(db)

	db.ExpectExec(regexpQuote(queries.RemoveUser)).
		WithArgs(10).
		WillReturnResult(pgxmock.NewResult("DELETE", 1))

	err = repo.Delete(context.Background(), 10)

	require.NoError(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestUserRepository_Delete_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewUserRepository(db)

	expectedErr := errors.New("delete failed")

	db.ExpectExec(regexpQuote(queries.RemoveUser)).
		WithArgs(10).
		WillReturnError(expectedErr)

	err = repo.Delete(context.Background(), 10)

	require.Error(t, err)
	require.ErrorIs(t, err, expectedErr)
	require.EqualError(t, err, "delete user: delete failed")

	require.NoError(t, db.ExpectationsWereMet())
}

func regexpQuote(query string) string {
	return regexp.QuoteMeta(query)
}
