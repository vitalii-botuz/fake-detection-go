package service

import (
	"context"
	"errors"
	"testing"

	"FakeDetectionGo/core/models"
	repository "FakeDetectionGo/core/repositories"

	"golang.org/x/crypto/bcrypt"
)

type mockUserRepository struct {
	getAllFunc     func(context.Context) ([]models.User, error)
	getByIDFunc    func(context.Context, int) (*models.User, error)
	getByEmailFunc func(context.Context, string) (*models.User, error)
	createFunc     func(context.Context, *models.User) error
	updateFunc     func(context.Context, *models.User) error
	deleteFunc     func(context.Context, int) error
}

func (m *mockUserRepository) GetAll(
	ctx context.Context,
) ([]models.User, error) {
	if m.getAllFunc != nil {
		return m.getAllFunc(ctx)
	}

	return nil, nil
}

func (m *mockUserRepository) GetByID(
	ctx context.Context,
	id int,
) (*models.User, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, id)
	}

	return nil, nil
}

func (m *mockUserRepository) GetByEmail(
	ctx context.Context,
	email string,
) (*models.User, error) {
	if m.getByEmailFunc != nil {
		return m.getByEmailFunc(ctx, email)
	}

	return nil, nil
}

func (m *mockUserRepository) Create(
	ctx context.Context,
	user *models.User,
) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, user)
	}

	return nil
}

func (m *mockUserRepository) Update(
	ctx context.Context,
	user *models.User,
) error {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, user)
	}

	return nil
}

func (m *mockUserRepository) Delete(
	ctx context.Context,
	id int,
) error {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, id)
	}

	return nil
}

var _ repository.UserRepository = (*mockUserRepository)(nil)

func validUser() *models.User {
	return &models.User{
		ID:          1,
		Email:       "test@example.com",
		Username:    "testuser",
		Password:    "Password123!",
		Status:      "basic",
		FirstName:   "Test",
		LastName:    "User",
		Age:         25,
		Gender:      "M",
		Address:     "Test address",
		PhoneNumber: "1234567890",
	}
}

func TestUserServiceGetUsers(t *testing.T) {
	expected := []models.User{
		*validUser(),
	}

	repo := &mockUserRepository{
		getAllFunc: func(ctx context.Context) ([]models.User, error) {
			return expected, nil
		},
	}

	svc := NewUserService(repo)

	users, err := svc.GetUsers(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(users) != 1 {
		t.Fatalf("expected 1 user, got %d", len(users))
	}

	if users[0].Email != "test@example.com" {
		t.Fatalf(
			"expected email test@example.com, got %s",
			users[0].Email,
		)
	}
}

func TestUserServiceGetUsersRepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &mockUserRepository{
		getAllFunc: func(ctx context.Context) ([]models.User, error) {
			return nil, expectedErr
		},
	}

	svc := NewUserService(repo)

	_, err := svc.GetUsers(context.Background())

	if !errors.Is(err, expectedErr) {
		t.Fatalf(
			"expected repository error %v, got %v",
			expectedErr,
			err,
		)
	}
}

func TestUserServiceGetUserByIDSuccess(t *testing.T) {
	expected := validUser()

	repo := &mockUserRepository{
		getByIDFunc: func(
			ctx context.Context,
			id int,
		) (*models.User, error) {
			if id != expected.ID {
				t.Fatalf("unexpected ID: %d", id)
			}

			return expected, nil
		},
	}

	svc := NewUserService(repo)

	user, err := svc.GetUserByID(
		context.Background(),
		expected.ID,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if user == nil {
		t.Fatal("expected user, got nil")
	}

	if user.ID != expected.ID {
		t.Fatalf(
			"expected ID %d, got %d",
			expected.ID,
			user.ID,
		)
	}
}

func TestUserServiceGetUserByIDNotFound(t *testing.T) {
	repo := &mockUserRepository{
		getByIDFunc: func(
			ctx context.Context,
			id int,
		) (*models.User, error) {
			return nil, nil
		},
	}

	svc := NewUserService(repo)

	user, err := svc.GetUserByID(
		context.Background(),
		123,
	)

	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf(
			"expected ErrUserNotFound, got %v",
			err,
		)
	}

	if user != nil {
		t.Fatal("expected nil user")
	}
}

func TestUserServiceGetUserByEmailNotFound(t *testing.T) {
	repo := &mockUserRepository{
		getByEmailFunc: func(
			ctx context.Context,
			email string,
		) (*models.User, error) {
			return nil, nil
		},
	}

	svc := NewUserService(repo)

	user, err := svc.GetUserByEmail(
		context.Background(),
		"missing@example.com",
	)

	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf(
			"expected ErrUserNotFound, got %v",
			err,
		)
	}

	if user != nil {
		t.Fatal("expected nil user")
	}
}

func TestUserServiceRegisterHashesPassword(t *testing.T) {
	user := validUser()

	var createdUser *models.User

	repo := &mockUserRepository{
		getByEmailFunc: func(
			ctx context.Context,
			email string,
		) (*models.User, error) {
			return nil, nil
		},
		createFunc: func(
			ctx context.Context,
			u *models.User,
		) error {
			createdUser = u
			u.ID = 10
			return nil
		},
	}

	svc := NewUserService(repo)

	result, err := svc.Register(
		context.Background(),
		user,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result == nil {
		t.Fatal("expected user, got nil")
	}

	if createdUser == nil {
		t.Fatal("repository Create was not called")
	}

	if createdUser.Password == "Password123!" {
		t.Fatal("password was not hashed")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(createdUser.Password),
		[]byte("Password123!"),
	)

	if err != nil {
		t.Fatalf(
			"hashed password does not match original password: %v",
			err,
		)
	}
}

func TestUserServiceRegisterDuplicateEmail(t *testing.T) {
	user := validUser()

	repo := &mockUserRepository{
		getByEmailFunc: func(
			ctx context.Context,
			email string,
		) (*models.User, error) {
			return validUser(), nil
		},
	}

	svc := NewUserService(repo)

	result, err := svc.Register(
		context.Background(),
		user,
	)

	if !errors.Is(err, ErrEmailAlreadyExist) {
		t.Fatalf(
			"expected ErrEmailAlreadyExist, got %v",
			err,
		)
	}

	if result != nil {
		t.Fatal("expected nil result")
	}
}

func TestUserServiceRegisterRepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	user := validUser()

	repo := &mockUserRepository{
		getByEmailFunc: func(
			ctx context.Context,
			email string,
		) (*models.User, error) {
			return nil, expectedErr
		},
	}

	svc := NewUserService(repo)

	_, err := svc.Register(
		context.Background(),
		user,
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf(
			"expected repository error %v, got %v",
			expectedErr,
			err,
		)
	}
}

func TestUserServiceLoginSuccess(t *testing.T) {
	password := "Password123!"

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	user := validUser()
	user.Password = string(hash)

	repo := &mockUserRepository{
		getByEmailFunc: func(
			ctx context.Context,
			email string,
		) (*models.User, error) {
			return user, nil
		},
	}

	svc := NewUserService(repo)

	result, err := svc.Login(
		context.Background(),
		user.Email,
		password,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result == nil {
		t.Fatal("expected user, got nil")
	}

	if result.ID != user.ID {
		t.Fatalf(
			"expected ID %d, got %d",
			user.ID,
			result.ID,
		)
	}
}

func TestUserServiceLoginWrongPassword(t *testing.T) {
	password := "Password123!"

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	user := validUser()
	user.Password = string(hash)

	repo := &mockUserRepository{
		getByEmailFunc: func(
			ctx context.Context,
			email string,
		) (*models.User, error) {
			return user, nil
		},
	}

	svc := NewUserService(repo)

	result, err := svc.Login(
		context.Background(),
		user.Email,
		"WrongPassword123!",
	)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf(
			"expected ErrInvalidCredentials, got %v",
			err,
		)
	}

	if result != nil {
		t.Fatal("expected nil user")
	}
}

func TestUserServiceLoginUnknownUser(t *testing.T) {
	repo := &mockUserRepository{
		getByEmailFunc: func(
			ctx context.Context,
			email string,
		) (*models.User, error) {
			return nil, nil
		},
	}

	svc := NewUserService(repo)

	result, err := svc.Login(
		context.Background(),
		"unknown@example.com",
		"Password123!",
	)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf(
			"expected ErrInvalidCredentials, got %v",
			err,
		)
	}

	if result != nil {
		t.Fatal("expected nil user")
	}
}

func TestUserServiceUpdateHashesPassword(t *testing.T) {
	existing := validUser()

	user := validUser()
	user.Password = "NewPassword123!"

	var updatedUser *models.User

	repo := &mockUserRepository{
		getByIDFunc: func(
			ctx context.Context,
			id int,
		) (*models.User, error) {
			return existing, nil
		},
		updateFunc: func(
			ctx context.Context,
			u *models.User,
		) error {
			updatedUser = u
			return nil
		},
	}

	svc := NewUserService(repo)

	err := svc.Update(
		context.Background(),
		user,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if updatedUser == nil {
		t.Fatal("repository Update was not called")
	}

	if updatedUser.Password == "NewPassword123!" {
		t.Fatal("password was not hashed")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(updatedUser.Password),
		[]byte("NewPassword123!"),
	)

	if err != nil {
		t.Fatalf(
			"updated password hash is invalid: %v",
			err,
		)
	}
}

func TestUserServiceUpdateUserNotFound(t *testing.T) {
	repo := &mockUserRepository{
		getByIDFunc: func(
			ctx context.Context,
			id int,
		) (*models.User, error) {
			return nil, nil
		},
	}

	svc := NewUserService(repo)

	err := svc.Update(
		context.Background(),
		validUser(),
	)

	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf(
			"expected ErrUserNotFound, got %v",
			err,
		)
	}
}

func TestUserServiceDeleteSuccess(t *testing.T) {
	var deletedID int

	repo := &mockUserRepository{
		getByIDFunc: func(
			ctx context.Context,
			id int,
		) (*models.User, error) {
			return validUser(), nil
		},
		deleteFunc: func(
			ctx context.Context,
			id int,
		) error {
			deletedID = id
			return nil
		},
	}

	svc := NewUserService(repo)

	err := svc.Delete(
		context.Background(),
		1,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if deletedID != 1 {
		t.Fatalf(
			"expected deleted ID 1, got %d",
			deletedID,
		)
	}
}

func TestUserServiceDeleteNotFound(t *testing.T) {
	repo := &mockUserRepository{
		getByIDFunc: func(
			ctx context.Context,
			id int,
		) (*models.User, error) {
			return nil, nil
		},
	}

	svc := NewUserService(repo)

	err := svc.Delete(
		context.Background(),
		999,
	)

	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf(
			"expected ErrUserNotFound, got %v",
			err,
		)
	}
}
