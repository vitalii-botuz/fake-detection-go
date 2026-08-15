package service

import (
	"context"
	"errors"
	"testing"

	"FakeDetectionGo/core/models"
	"FakeDetectionGo/core/repositories"

	"github.com/stretchr/testify/require"
)

func TestCheckService_GetChecks(t *testing.T) {
	expected := []models.Check{
		{
			ID:          1,
			UserID:      10,
			UserInput:   "hello",
			CheckResult: "fake",
		},
		{
			ID:          2,
			UserID:      10,
			UserInput:   "world",
			CheckResult: "real",
		},
	}

	repo := &mockCheckRepository{
		getAllFunc: func(ctx context.Context) ([]models.Check, error) {
			return expected, nil
		},
	}

	service := NewCheckService(repo, &mockGenerator{})

	result, err := service.GetChecks(context.Background())

	require.NoError(t, err)
	require.Equal(t, expected, result)
}

func TestCheckService_GetChecks_Error(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &mockCheckRepository{
		getAllFunc: func(ctx context.Context) ([]models.Check, error) {
			return nil, expectedErr
		},
	}

	service := NewCheckService(repo, &mockGenerator{})

	result, err := service.GetChecks(context.Background())

	require.Nil(t, result)
	require.ErrorIs(t, err, expectedErr)
}

func TestCheckService_GetCheckByID(t *testing.T) {
	expected := &models.Check{
		ID:          1,
		UserID:      10,
		UserInput:   "hello",
		CheckResult: "fake",
	}

	repo := &mockCheckRepository{
		getByIDFunc: func(ctx context.Context, id int) (*models.Check, error) {
			require.Equal(t, 1, id)
			return expected, nil
		},
	}

	service := NewCheckService(repo, &mockGenerator{})

	result, err := service.GetCheckByID(context.Background(), 1)

	require.NoError(t, err)
	require.Equal(t, expected, result)
}

func TestCheckService_GetCheckByID_NotFound(t *testing.T) {
	repo := &mockCheckRepository{
		getByIDFunc: func(ctx context.Context, id int) (*models.Check, error) {
			return nil, repository.ErrCheckNotFound
		},
	}

	service := NewCheckService(repo, &mockGenerator{})

	result, err := service.GetCheckByID(context.Background(), 999)

	require.Nil(t, result)
	require.ErrorIs(t, err, ErrCheckNotFound)
}

func TestCheckService_GetCheckByID_Error(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &mockCheckRepository{
		getByIDFunc: func(ctx context.Context, id int) (*models.Check, error) {
			return nil, expectedErr
		},
	}

	service := NewCheckService(repo, &mockGenerator{})

	result, err := service.GetCheckByID(context.Background(), 1)

	require.Nil(t, result)
	require.ErrorIs(t, err, expectedErr)
}

func TestCheckService_GetChecksByUserID(t *testing.T) {
	expected := []models.Check{
		{
			ID:          1,
			UserID:      10,
			UserInput:   "hello",
			CheckResult: "fake",
		},
	}

	repo := &mockCheckRepository{
		getByUserIDFunc: func(ctx context.Context, userID int) ([]models.Check, error) {
			require.Equal(t, 10, userID)
			return expected, nil
		},
	}

	service := NewCheckService(repo, &mockGenerator{})

	result, err := service.GetChecksByUserID(context.Background(), 10)

	require.NoError(t, err)
	require.Equal(t, expected, result)
}

func TestCheckService_GetChecksByUserID_InvalidID(t *testing.T) {
	repo := &mockCheckRepository{}

	service := NewCheckService(repo, &mockGenerator{})

	result, err := service.GetChecksByUserID(context.Background(), 0)

	require.Nil(t, result)
	require.EqualError(t, err, "invalid user ID")
}

func TestCheckService_AddCheck(t *testing.T) {
	var received *models.Check

	repo := &mockCheckRepository{
		createFunc: func(ctx context.Context, check *models.Check) error {
			received = check
			return nil
		},
	}

	service := NewCheckService(repo, &mockGenerator{})

	check := &models.Check{
		UserID:      10,
		UserInput:   "This is a text",
		CheckResult: "fake",
	}

	err := service.AddCheck(context.Background(), check)

	require.NoError(t, err)
	require.Equal(t, check, received)
}

func TestCheckService_AddCheck_Invalid(t *testing.T) {
	repo := &mockCheckRepository{
		createFunc: func(ctx context.Context, check *models.Check) error {
			t.Fatal("repository should not be called")
			return nil
		},
	}

	service := NewCheckService(repo, &mockGenerator{})

	check := &models.Check{
		UserID:      0,
		UserInput:   "text",
		CheckResult: "fake",
	}

	err := service.AddCheck(context.Background(), check)

	require.Error(t, err)
}

func TestCheckService_AddCheck_RepositoryError(t *testing.T) {
	expectedErr := errors.New("create failed")

	repo := &mockCheckRepository{
		createFunc: func(ctx context.Context, check *models.Check) error {
			return expectedErr
		},
	}

	service := NewCheckService(repo, &mockGenerator{})

	check := &models.Check{
		UserID:      10,
		UserInput:   "text",
		CheckResult: "fake",
	}

	err := service.AddCheck(context.Background(), check)

	require.ErrorIs(t, err, expectedErr)
}

func TestCheckService_PassCheck(t *testing.T) {
	var created *models.Check

	generator := &mockGenerator{
		generateFunc: func(ctx context.Context, input string) (string, error) {
			require.Equal(t, "some text", input)

			return "[A] This text is fake\n[Q] Why?", nil
		},
	}

	repo := &mockCheckRepository{
		createFunc: func(ctx context.Context, check *models.Check) error {
			created = check
			return nil
		},
	}

	service := NewCheckService(repo, generator)

	result, err := service.PassCheck(
		context.Background(),
		10,
		"some text",
	)

	require.NoError(t, err)
	require.Equal(t, "This text is fake", result)

	require.NotNil(t, created)
	require.Equal(t, 10, created.UserID)
	require.Equal(t, "some text", created.UserInput)
	require.Equal(t, "This text is fake", created.CheckResult)
}

func TestCheckService_PassCheck_GeneratorError(t *testing.T) {
	expectedErr := errors.New("generator failed")

	generator := &mockGenerator{
		generateFunc: func(ctx context.Context, input string) (string, error) {
			return "", expectedErr
		},
	}

	repo := &mockCheckRepository{}

	service := NewCheckService(repo, generator)

	result, err := service.PassCheck(
		context.Background(),
		10,
		"text",
	)

	require.Empty(t, result)
	require.ErrorIs(t, err, expectedErr)
	require.EqualError(t, err, "generator: generator failed")
}

func TestCheckService_PassCheck_NoAnswer(t *testing.T) {
	var created *models.Check

	generator := &mockGenerator{
		generateFunc: func(ctx context.Context, input string) (string, error) {
			return "some unexpected response", nil
		},
	}

	repo := &mockCheckRepository{
		createFunc: func(ctx context.Context, check *models.Check) error {
			created = check
			return nil
		},
	}

	service := NewCheckService(repo, generator)

	result, err := service.PassCheck(
		context.Background(),
		10,
		"text",
	)

	require.NoError(t, err)
	require.Equal(t, "Could not process the answer.", result)

	require.NotNil(t, created)
	require.Equal(
		t,
		"Could not process the answer.",
		created.CheckResult,
	)
}

func TestCheckService_PassCheck_InvalidUserID(t *testing.T) {
	generator := &mockGenerator{
		generateFunc: func(ctx context.Context, input string) (string, error) {
			t.Fatal("generator should not be called")
			return "", nil
		},
	}

	repo := &mockCheckRepository{}

	service := NewCheckService(repo, generator)

	result, err := service.PassCheck(
		context.Background(),
		0,
		"text",
	)

	require.Empty(t, result)
	require.Error(t, err)
}

func TestCheckService_PassCheck_RepositoryError(t *testing.T) {
	expectedErr := errors.New("create failed")

	generator := &mockGenerator{
		generateFunc: func(ctx context.Context, input string) (string, error) {
			return "[A] fake\n[Q] reason", nil
		},
	}

	repo := &mockCheckRepository{
		createFunc: func(ctx context.Context, check *models.Check) error {
			return expectedErr
		},
	}

	service := NewCheckService(repo, generator)

	result, err := service.PassCheck(
		context.Background(),
		10,
		"text",
	)

	require.Empty(t, result)
	require.ErrorIs(t, err, expectedErr)
}

func TestCheckService_UpdateCheck(t *testing.T) {
	existing := &models.Check{
		ID:          1,
		UserID:      10,
		UserInput:   "old text",
		CheckResult: "fake",
	}

	var updated *models.Check

	repo := &mockCheckRepository{
		getByIDFunc: func(ctx context.Context, id int) (*models.Check, error) {
			return existing, nil
		},
		updateFunc: func(ctx context.Context, check *models.Check) error {
			updated = check
			return nil
		},
	}

	service := NewCheckService(repo, &mockGenerator{})

	check := &models.Check{
		ID:          1,
		UserID:      10,
		UserInput:   "new text",
		CheckResult: "real",
	}

	err := service.UpdateCheck(context.Background(), check)

	require.NoError(t, err)
	require.Equal(t, check, updated)
}

func TestCheckService_UpdateCheck_NotFound(t *testing.T) {
	repo := &mockCheckRepository{
		getByIDFunc: func(ctx context.Context, id int) (*models.Check, error) {
			return nil, repository.ErrCheckNotFound
		},
	}

	service := NewCheckService(repo, &mockGenerator{})

	check := &models.Check{
		ID:          1,
		UserInput:   "new text",
		CheckResult: "real",
	}

	err := service.UpdateCheck(context.Background(), check)

	require.ErrorIs(t, err, ErrCheckNotFound)
}

func TestCheckService_UpdateCheck_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &mockCheckRepository{
		getByIDFunc: func(ctx context.Context, id int) (*models.Check, error) {
			return nil, expectedErr
		},
	}

	service := NewCheckService(repo, &mockGenerator{})

	check := &models.Check{
		ID:          1,
		UserInput:   "new text",
		CheckResult: "real",
	}

	err := service.UpdateCheck(context.Background(), check)

	require.ErrorIs(t, err, expectedErr)
}

func TestCheckService_DeleteCheck(t *testing.T) {
	repo := &mockCheckRepository{
		getByIDFunc: func(ctx context.Context, id int) (*models.Check, error) {
			return &models.Check{ID: id}, nil
		},
		deleteFunc: func(ctx context.Context, id int) error {
			require.Equal(t, 1, id)
			return nil
		},
	}

	service := NewCheckService(repo, &mockGenerator{})

	err := service.DeleteCheck(context.Background(), 1)

	require.NoError(t, err)
}

func TestCheckService_DeleteCheck_NotFound(t *testing.T) {
	repo := &mockCheckRepository{
		getByIDFunc: func(ctx context.Context, id int) (*models.Check, error) {
			return nil, repository.ErrCheckNotFound
		},
	}

	service := NewCheckService(repo, &mockGenerator{})

	err := service.DeleteCheck(context.Background(), 999)

	require.ErrorIs(t, err, ErrCheckNotFound)
}

func TestCheckService_DeleteCheck_GetByIDError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &mockCheckRepository{
		getByIDFunc: func(ctx context.Context, id int) (*models.Check, error) {
			return nil, expectedErr
		},
	}

	service := NewCheckService(repo, &mockGenerator{})

	err := service.DeleteCheck(context.Background(), 1)

	require.ErrorIs(t, err, expectedErr)
}

func TestCheckService_DeleteCheck_DeleteError(t *testing.T) {
	expectedErr := errors.New("delete failed")

	repo := &mockCheckRepository{
		getByIDFunc: func(ctx context.Context, id int) (*models.Check, error) {
			return &models.Check{ID: id}, nil
		},
		deleteFunc: func(ctx context.Context, id int) error {
			return expectedErr
		},
	}

	service := NewCheckService(repo, &mockGenerator{})

	err := service.DeleteCheck(context.Background(), 1)

	require.ErrorIs(t, err, expectedErr)
}
