package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"FakeDetectionGo/core/clients"
	checkValidation "FakeDetectionGo/core/functions/validation/checks"
	"FakeDetectionGo/core/models"
	"FakeDetectionGo/core/repositories"
)

var (
	ErrCheckNotFound = errors.New("check not found")
)

type CheckService interface {
	GetChecks(
		ctx context.Context,
	) ([]models.Check, error)

	GetCheckByID(
		ctx context.Context,
		id int,
	) (*models.Check, error)

	GetChecksByUserID(
		ctx context.Context,
		userID int,
	) ([]models.Check, error)

	AddCheck(
		ctx context.Context,
		check *models.Check,
	) error

	PassCheck(
		ctx context.Context,
		userID int,
		userInput string,
	) (string, error)

	UpdateCheck(
		ctx context.Context,
		check *models.Check,
	) error

	DeleteCheck(
		ctx context.Context,
		id int,
	) error
}

type checkService struct {
	repository repository.CheckRepository
	generator  clients.GeneratorClient
}

func NewCheckService(
	repository repository.CheckRepository,
	generator clients.GeneratorClient,
) CheckService {
	return &checkService{
		repository: repository,
		generator:  generator,
	}
}

var checkResultPattern = regexp.MustCompile(
	`(?s)\[A\]\s*(.*?)(?:\n|\[Q\])`,
)

func (s *checkService) GetChecks(
	ctx context.Context,
) ([]models.Check, error) {
	return s.repository.GetAll(ctx)
}

func (s *checkService) GetCheckByID(
	ctx context.Context,
	id int,
) (*models.Check, error) {
	check, err := s.repository.GetByID(
		ctx,
		id,
	)

	if errors.Is(err, repository.ErrCheckNotFound) {
		return nil, ErrCheckNotFound
	}

	if err != nil {
		return nil, err
	}

	return check, nil
}

func (s *checkService) GetChecksByUserID(
	ctx context.Context,
	userID int,
) ([]models.Check, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user ID")
	}

	return s.repository.GetByUserID(
		ctx,
		userID,
	)
}

func (s *checkService) AddCheck(
	ctx context.Context,
	check *models.Check,
) error {
	if err := checkValidation.ValidateAddCheck(
		int(float64(check.UserID)),
		check.UserInput,
		check.CheckResult,
	); err != nil {
		return err
	}

	if err := s.repository.Create(
		ctx,
		check,
	); err != nil {
		return err
	}

	return nil
}

func (s *checkService) PassCheck(
	ctx context.Context,
	userID int,
	userInput string,
) (string, error) {
	if err := checkValidation.ValidateAddCheck(
		int(float64(userID)),
		userInput,
		"pending",
	); err != nil {
		return "", err
	}

	generatedText, err := s.generator.Generate(
		ctx,
		userInput,
	)
	if err != nil {
		return "", fmt.Errorf(
			"generator: %w",
			err,
		)
	}

	processedResult := "Could not process the answer."

	match := checkResultPattern.FindStringSubmatch(
		generatedText,
	)

	if len(match) > 1 {
		processedResult = strings.TrimSpace(match[1])
	}

	check := &models.Check{
		UserID:      userID,
		UserInput:   userInput,
		CheckResult: processedResult,
	}

	if err := checkValidation.ValidateAddCheck(
		int(float64(check.UserID)),
		check.UserInput,
		check.CheckResult,
	); err != nil {
		return "", err
	}

	if err := s.repository.Create(
		ctx,
		check,
	); err != nil {
		return "", err
	}

	return processedResult, nil
}

func (s *checkService) UpdateCheck(
	ctx context.Context,
	check *models.Check,
) error {
	if err := checkValidation.ValidateUpdateCheck(
		&check.UserInput,
		&check.CheckResult,
	); err != nil {
		return err
	}

	if _, err := s.repository.GetByID(
		ctx,
		check.ID,
	); errors.Is(err, repository.ErrCheckNotFound) {
		return ErrCheckNotFound
	} else if err != nil {
		return err
	}

	return s.repository.Update(
		ctx,
		check,
	)
}

func (s *checkService) DeleteCheck(
	ctx context.Context,
	id int,
) error {
	if _, err := s.repository.GetByID(
		ctx,
		id,
	); errors.Is(err, repository.ErrCheckNotFound) {
		return ErrCheckNotFound
	} else if err != nil {
		return err
	}

	return s.repository.Delete(
		ctx,
		id,
	)
}
