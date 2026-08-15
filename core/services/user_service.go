package service

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"FakeDetectionGo/core/functions"
	userValidation "FakeDetectionGo/core/functions/validation/users"
	"FakeDetectionGo/core/models"
	"FakeDetectionGo/core/repositories"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrEmailAlreadyExist  = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type UserService interface {
	GetUsers(ctx context.Context) ([]models.User, error)
	GetUserByID(ctx context.Context, id int) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)

	Register(
		ctx context.Context,
		user *models.User,
	) (*models.User, error)

	Login(
		ctx context.Context,
		email string,
		password string,
	) (*models.User, error)

	Update(
		ctx context.Context,
		user *models.User,
	) error

	Delete(
		ctx context.Context,
		id int,
	) error
}

type userService struct {
	repository repository.UserRepository
}

func NewUserService(
	repository repository.UserRepository,
) UserService {

	return &userService{
		repository: repository,
	}
}

func (s *userService) GetUsers(
	ctx context.Context,
) ([]models.User, error) {
	return s.repository.GetAll(ctx)
}

func (s *userService) GetUserByID(
	ctx context.Context,
	id int,
) (*models.User, error) {

	user, err := s.repository.GetByID(
		ctx,
		id,
	)

	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, ErrUserNotFound
	}

	return user, nil
}

func (s *userService) GetUserByEmail(
	ctx context.Context,
	email string,
) (*models.User, error) {

	user, err := s.repository.GetByEmail(
		ctx,
		email,
	)

	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, ErrUserNotFound
	}

	return user, nil
}

func (s *userService) Register(
	ctx context.Context,
	user *models.User,
) (*models.User, error) {

	if err := userValidation.ValidateAddUser(
		user.Username,
		user.Password,
		user.Status,
		user.FirstName,
		user.LastName,
		user.Age,
		user.Gender,
		user.Address,
	); err != nil {
		return nil, err
	}

	if !functions.ValidatePhoneNumber(
		user.PhoneNumber,
	) {
		return nil, errors.New(
			"phone number is not valid",
		)
	}

	if !functions.ValidateEmail(user.Email) {
		return nil, errors.New(
			"email is not valid",
		)
	}

	existing, err := s.repository.GetByEmail(
		ctx,
		user.Email,
	)

	if err != nil {
		return nil, err
	}

	if existing != nil {
		return nil, ErrEmailAlreadyExist
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(user.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"hash password: %w",
			err,
		)
	}

	user.Password = string(hashedPassword)

	if err := s.repository.Create(
		ctx,
		user,
	); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *userService) Login(
	ctx context.Context,
	email string,
	password string,
) (*models.User, error) {

	if !functions.ValidateEmail(email) {
		return nil, errors.New(
			"invalid email",
		)
	}

	user, err := s.repository.GetByEmail(
		ctx,
		email,
	)

	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, ErrInvalidCredentials
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(password),
	)

	if err != nil {
		return nil, ErrInvalidCredentials
	}

	return user, nil
}

func (s *userService) Update(
	ctx context.Context,
	user *models.User,
) error {

	existing, err := s.repository.GetByID(
		ctx,
		user.ID,
	)

	if err != nil {
		return err
	}

	if existing == nil {
		return ErrUserNotFound
	}

	if err := userValidation.ValidateUpdateUser(
		user.Username,
		user.Password,
		user.Status,
		user.FirstName,
		user.LastName,
		user.Age,
		user.Gender,
		user.Address,
	); err != nil {
		return err
	}

	if user.PhoneNumber != "" &&
		!functions.ValidatePhoneNumber(
			user.PhoneNumber,
		) {
		return errors.New(
			"phone number is not valid",
		)
	}

	if user.Email != "" &&
		!functions.ValidateEmail(
			user.Email,
		) {
		return errors.New(
			"email is not valid",
		)
	}

	if user.Password != "" {

		hashedPassword, err := bcrypt.GenerateFromPassword(
			[]byte(user.Password),
			bcrypt.DefaultCost,
		)

		if err != nil {
			return fmt.Errorf(
				"hash password: %w",
				err,
			)
		}

		user.Password = string(hashedPassword)
	}

	return s.repository.Update(
		ctx,
		user,
	)
}

func (s *userService) Delete(
	ctx context.Context,
	id int,
) error {

	existing, err := s.repository.GetByID(
		ctx,
		id,
	)

	if err != nil {
		return err
	}

	if existing == nil {
		return ErrUserNotFound
	}

	return s.repository.Delete(
		ctx,
		id,
	)
}
