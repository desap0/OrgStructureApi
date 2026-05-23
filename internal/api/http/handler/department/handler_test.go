package department_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	apiHTTP "github.com/desap0/OrgStructureApi/internal/api/http/handler/department"
	"github.com/desap0/OrgStructureApi/internal/domain"
	service "github.com/desap0/OrgStructureApi/internal/service/department"
	"github.com/desap0/OrgStructureApi/pkg"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type fakeDepartmentService struct {
	createFunc  func(ctx context.Context, input service.CreateDepartmentInput) (*domain.Department, error)
	getTreeFunc func(ctx context.Context, id int64, depth int, includeEmployees bool, sortEmployeesBy string) (*service.DepartmentTree, error)
	updateFunc  func(ctx context.Context, id int64, input service.UpdateDepartmentInput) (*domain.Department, error)
	deleteFunc  func(ctx context.Context, id int64, input service.DeleteDepartmentInput) error
}

func (f *fakeDepartmentService) Create(
	ctx context.Context,
	input service.CreateDepartmentInput,
) (*domain.Department, error) {
	return f.createFunc(ctx, input)
}

func (f *fakeDepartmentService) GetTree(
	ctx context.Context,
	id int64,
	depth int,
	includeEmployees bool,
	sortEmployeesBy string,
) (*service.DepartmentTree, error) {
	return f.getTreeFunc(ctx, id, depth, includeEmployees, sortEmployeesBy)
}

func (f *fakeDepartmentService) Update(
	ctx context.Context,
	id int64,
	input service.UpdateDepartmentInput,
) (*domain.Department, error) {
	return f.updateFunc(ctx, id, input)
}

func (f *fakeDepartmentService) Delete(
	ctx context.Context,
	id int64,
	input service.DeleteDepartmentInput,
) error {
	return f.deleteFunc(ctx, id, input)
}

func TestDepartmentHandler_Create_Success(t *testing.T) {
	t.Parallel()

	fakeSvc := &fakeDepartmentService{
		createFunc: func(ctx context.Context, input service.CreateDepartmentInput) (*domain.Department, error) {
			require.Equal(t, "Backend", input.Name)
			require.Nil(t, input.ParentID)

			return &domain.Department{
				ID:        1,
				Name:      input.Name,
				ParentID:  input.ParentID,
				CreatedAt: time.Now(),
			}, nil
		},
	}

	handler := apiHTTP.NewDepartmentHandler(fakeSvc, zap.NewNop())

	router := http.NewServeMux()
	router.HandleFunc("POST /departments/", handler.Create)

	req := httptest.NewRequest(
		http.MethodPost,
		"/departments/",
		strings.NewReader(`{"name":"  Backend  ","parent_id":null}`),
	)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code)

	var response domain.Department
	err := json.NewDecoder(rec.Body).Decode(&response)
	require.NoError(t, err)

	require.Equal(t, int64(1), response.ID)
	require.Equal(t, "Backend", response.Name)
}

func TestDepartmentHandler_Create_InvalidName(t *testing.T) {
	t.Parallel()

	serviceWasCalled := false

	fakeSvc := &fakeDepartmentService{
		createFunc: func(ctx context.Context, input service.CreateDepartmentInput) (*domain.Department, error) {
			serviceWasCalled = true
			return nil, nil
		},
	}

	handler := apiHTTP.NewDepartmentHandler(fakeSvc, zap.NewNop())

	router := http.NewServeMux()
	router.HandleFunc("POST /departments/", handler.Create)

	req := httptest.NewRequest(
		http.MethodPost,
		"/departments/",
		strings.NewReader(`{"name":"   "}`),
	)

	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.False(t, serviceWasCalled)

	var response pkg.ErrorResponse
	err := json.NewDecoder(rec.Body).Decode(&response)
	require.NoError(t, err)

	require.Equal(t, "name is required", response.Error)
}

func TestDepartmentHandler_Create_AlreadyExists(t *testing.T) {
	t.Parallel()

	fakeSvc := &fakeDepartmentService{
		createFunc: func(ctx context.Context, input service.CreateDepartmentInput) (*domain.Department, error) {
			return nil, domain.ErrDepartmentAlreadyExists
		},
	}

	handler := apiHTTP.NewDepartmentHandler(fakeSvc, zap.NewNop())

	router := http.NewServeMux()
	router.HandleFunc("POST /departments/", handler.Create)

	req := httptest.NewRequest(
		http.MethodPost,
		"/departments/",
		strings.NewReader(`{"name":"Backend"}`),
	)

	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusConflict, rec.Code)
}

func TestDepartmentHandler_GetByID_Success(t *testing.T) {
	t.Parallel()

	fakeSvc := &fakeDepartmentService{
		getTreeFunc: func(
			ctx context.Context,
			id int64,
			depth int,
			includeEmployees bool,
			sortEmployeesBy string,
		) (*service.DepartmentTree, error) {
			require.Equal(t, int64(1), id)
			require.Equal(t, 2, depth)
			require.True(t, includeEmployees)
			require.Equal(t, "full_name", sortEmployeesBy)

			return &service.DepartmentTree{
				Department: domain.Department{
					ID:   1,
					Name: "Backend",
				},
				Employees: []domain.Employee{
					{
						ID:           1,
						DepartmentID: 1,
						FullName:     "Ivan Ivanov",
						Position:     "Go Developer",
					},
				},
				Children: []service.DepartmentTree{},
			}, nil
		},
	}

	handler := apiHTTP.NewDepartmentHandler(fakeSvc, zap.NewNop())

	router := http.NewServeMux()
	router.HandleFunc("GET /departments/{id}", handler.GetByID)

	req := httptest.NewRequest(
		http.MethodGet,
		"/departments/1?depth=2&include_employees=true&sort_employees_by=full_name",
		nil,
	)

	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var response service.DepartmentTree
	err := json.NewDecoder(rec.Body).Decode(&response)
	require.NoError(t, err)

	require.Equal(t, int64(1), response.Department.ID)
	require.Equal(t, "Backend", response.Department.Name)
	require.Len(t, response.Employees, 1)
}

func TestDepartmentHandler_GetByID_InvalidDepth(t *testing.T) {
	t.Parallel()

	serviceWasCalled := false

	fakeSvc := &fakeDepartmentService{
		getTreeFunc: func(
			ctx context.Context,
			id int64,
			depth int,
			includeEmployees bool,
			sortEmployeesBy string,
		) (*service.DepartmentTree, error) {
			serviceWasCalled = true
			return nil, nil
		},
	}

	handler := apiHTTP.NewDepartmentHandler(fakeSvc, zap.NewNop())

	router := http.NewServeMux()
	router.HandleFunc("GET /departments/{id}", handler.GetByID)

	req := httptest.NewRequest(
		http.MethodGet,
		"/departments/1?depth=10",
		nil,
	)

	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.False(t, serviceWasCalled)
}

func TestDepartmentHandler_Update_ParentNull(t *testing.T) {
	t.Parallel()

	fakeSvc := &fakeDepartmentService{
		updateFunc: func(ctx context.Context, id int64, input service.UpdateDepartmentInput) (*domain.Department, error) {
			require.Equal(t, int64(1), id)
			require.True(t, input.ParentIDSet)
			require.Nil(t, input.ParentID)

			return &domain.Department{
				ID:       id,
				Name:     "Backend",
				ParentID: nil,
			}, nil
		},
	}

	handler := apiHTTP.NewDepartmentHandler(fakeSvc, zap.NewNop())

	router := http.NewServeMux()
	router.HandleFunc("PATCH /departments/{id}", handler.Update)

	req := httptest.NewRequest(
		http.MethodPatch,
		"/departments/1",
		strings.NewReader(`{"parent_id":null}`),
	)

	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
}

func TestDepartmentHandler_Delete_ReassignSuccess(t *testing.T) {
	t.Parallel()

	fakeSvc := &fakeDepartmentService{
		deleteFunc: func(ctx context.Context, id int64, input service.DeleteDepartmentInput) error {
			require.Equal(t, int64(1), id)
			require.Equal(t, service.DeleteModeReassign, input.Mode)
			require.NotNil(t, input.ReassignToDepartmentID)
			require.Equal(t, int64(2), *input.ReassignToDepartmentID)

			return nil
		},
	}

	handler := apiHTTP.NewDepartmentHandler(fakeSvc, zap.NewNop())

	router := http.NewServeMux()
	router.HandleFunc("DELETE /departments/{id}", handler.Delete)

	req := httptest.NewRequest(
		http.MethodDelete,
		"/departments/1?mode=reassign&reassign_to_department_id=2",
		nil,
	)

	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusNoContent, rec.Code)
}

func TestDepartmentHandler_Delete_ReassignWithoutTarget(t *testing.T) {
	t.Parallel()

	serviceWasCalled := false

	fakeSvc := &fakeDepartmentService{
		deleteFunc: func(ctx context.Context, id int64, input service.DeleteDepartmentInput) error {
			serviceWasCalled = true
			return nil
		},
	}

	handler := apiHTTP.NewDepartmentHandler(fakeSvc, zap.NewNop())

	router := http.NewServeMux()
	router.HandleFunc("DELETE /departments/{id}", handler.Delete)

	req := httptest.NewRequest(
		http.MethodDelete,
		"/departments/1?mode=reassign",
		nil,
	)

	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.False(t, serviceWasCalled)
}