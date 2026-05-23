package employee_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/desap0/OrgStructureApi/internal/domain"
	service "github.com/desap0/OrgStructureApi/internal/service/employee"
	apiHTTP "github.com/desap0/OrgStructureApi/internal/api/http/handler/employee"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type fakeEmployeeService struct {
	createFunc func(ctx context.Context, input service.CreateEmployeeInput) (*domain.Employee, error)
}

func (f *fakeEmployeeService) Create(
	ctx context.Context,
	input service.CreateEmployeeInput,
) (*domain.Employee, error) {
	return f.createFunc(ctx, input)
}

func TestEmployeeHandler_Create_Success(t *testing.T) {
	t.Parallel()

	fakeSvc := &fakeEmployeeService{
		createFunc: func(ctx context.Context, input service.CreateEmployeeInput) (*domain.Employee, error) {
			require.Equal(t, int64(1), input.DepartmentID)
			require.Equal(t, "Ivan Ivanov", input.FullName)
			require.Equal(t, "Go Developer", input.Position)
			require.NotNil(t, input.HiredAt)

			return &domain.Employee{
				ID:           1,
				DepartmentID: input.DepartmentID,
				FullName:     input.FullName,
				Position:     input.Position,
				HiredAt:      input.HiredAt,
				CreatedAt:    time.Now(),
			}, nil
		},
	}

	handler := apiHTTP.NewEmployeeHandler(fakeSvc, zap.NewNop())

	router := http.NewServeMux()
	router.HandleFunc("POST /departments/{id}/employees/", handler.Create)

	req := httptest.NewRequest(
		http.MethodPost,
		"/departments/1/employees/",
		strings.NewReader(`{"full_name":"  Ivan Ivanov  ","position":"  Go Developer  ","hired_at":"2026-05-24"}`),
	)

	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code)

	var response domain.Employee
	err := json.NewDecoder(rec.Body).Decode(&response)
	require.NoError(t, err)

	require.Equal(t, int64(1), response.ID)
	require.Equal(t, int64(1), response.DepartmentID)
	require.Equal(t, "Ivan Ivanov", response.FullName)
	require.Equal(t, "Go Developer", response.Position)
}

func TestEmployeeHandler_Create_InvalidFullName(t *testing.T) {
	t.Parallel()

	serviceWasCalled := false

	fakeSvc := &fakeEmployeeService{
		createFunc: func(ctx context.Context, input service.CreateEmployeeInput) (*domain.Employee, error) {
			serviceWasCalled = true
			return nil, nil
		},
	}

	handler := apiHTTP.NewEmployeeHandler(fakeSvc, zap.NewNop())

	router := http.NewServeMux()
	router.HandleFunc("POST /departments/{id}/employees/", handler.Create)

	req := httptest.NewRequest(
		http.MethodPost,
		"/departments/1/employees/",
		strings.NewReader(`{"full_name":"   ","position":"Go Developer"}`),
	)

	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.False(t, serviceWasCalled)
}

func TestEmployeeHandler_Create_InvalidHiredAt(t *testing.T) {
	t.Parallel()

	serviceWasCalled := false

	fakeSvc := &fakeEmployeeService{
		createFunc: func(ctx context.Context, input service.CreateEmployeeInput) (*domain.Employee, error) {
			serviceWasCalled = true
			return nil, nil
		},
	}

	handler := apiHTTP.NewEmployeeHandler(fakeSvc, zap.NewNop())

	router := http.NewServeMux()
	router.HandleFunc("POST /departments/{id}/employees/", handler.Create)

	req := httptest.NewRequest(
		http.MethodPost,
		"/departments/1/employees/",
		strings.NewReader(`{"full_name":"Ivan Ivanov","position":"Go Developer","hired_at":"24.05.2026"}`),
	)

	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.False(t, serviceWasCalled)
}

func TestEmployeeHandler_Create_DepartmentNotFound(t *testing.T) {
	t.Parallel()

	fakeSvc := &fakeEmployeeService{
		createFunc: func(ctx context.Context, input service.CreateEmployeeInput) (*domain.Employee, error) {
			return nil, domain.ErrDepartmentNotFound
		},
	}

	handler := apiHTTP.NewEmployeeHandler(fakeSvc, zap.NewNop())

	router := http.NewServeMux()
	router.HandleFunc("POST /departments/{id}/employees/", handler.Create)

	req := httptest.NewRequest(
		http.MethodPost,
		"/departments/999/employees/",
		strings.NewReader(`{"full_name":"Ivan Ivanov","position":"Go Developer"}`),
	)

	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusNotFound, rec.Code)
}
