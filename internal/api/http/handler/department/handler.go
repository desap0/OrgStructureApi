package department

import (
	"context"
	"fmt"
	stdhttp "net/http"
	"strconv"

	httpErrors "github.com/desap0/OrgStructureApi/internal/api/http/errors"
	"github.com/desap0/OrgStructureApi/internal/api/http/handler/department/types"
	"github.com/desap0/OrgStructureApi/internal/api/http/validation"
	"github.com/desap0/OrgStructureApi/internal/domain"
	service "github.com/desap0/OrgStructureApi/internal/service/department"
	"github.com/desap0/OrgStructureApi/pkg"
	validationPkg "github.com/desap0/OrgStructureApi/pkg/validation"
	"go.uber.org/zap"
)

type DepartmentHandler struct {
	service DepartmentService
	log     *zap.Logger
}

type DepartmentService interface {
	Create(ctx context.Context, input service.CreateDepartmentInput) (*domain.Department, error)
	GetTree(ctx context.Context, id int64, depth int, includeEmployees bool, sortEmployeesBy string) (*service.DepartmentTree, error)
	Update(ctx context.Context, id int64, input service.UpdateDepartmentInput) (*domain.Department, error)
	Delete(ctx context.Context, id int64, input service.DeleteDepartmentInput) error
}

func NewDepartmentHandler(
	service DepartmentService,
	log *zap.Logger,
) *DepartmentHandler {
	return &DepartmentHandler{
		service: service,
		log:     log,
	}
}

func (h *DepartmentHandler) Create(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	input, ok := validationPkg.DecodeAndValidate[
		types.CreateDepartmentRequest,
		service.CreateDepartmentInput,
	](
		w,
		r,
		validation.ValidateCreateDepartmentRequest,
	)
	if !ok {
		return
	}

	department, err := h.service.Create(r.Context(), input)
	if err != nil {
		httpErrors.HandleServiceError(w, h.log, err)
		return
	}

	pkg.WriteJSON(w, stdhttp.StatusCreated, department)
}

func (h *DepartmentHandler) GetByID(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	id, ok := parsePathID(w, r)
	if !ok {
		return
	}

	depth, ok := parseDepthQuery(w, r)
	if !ok {
		return
	}

	includeEmployees, ok := parseIncludeEmployeesQuery(w, r)
	if !ok {
		return
	}

	sortEmployeesBy, ok := parseEmployeesSortQuery(w, r)
	if !ok {
		return
	}

	if err := validation.ValidateGetDepartmentQuery(depth); err != nil {
		pkg.WriteError(w, stdhttp.StatusBadRequest, err.Error())
		return
	}

	tree, err := h.service.GetTree(
		r.Context(),
		id,
		depth,
		includeEmployees,
		sortEmployeesBy,
	)
	if err != nil {
		httpErrors.HandleServiceError(w, h.log, err)
		return
	}

	pkg.WriteJSON(w, stdhttp.StatusOK, tree)
}

func (h *DepartmentHandler) Update(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	id, ok := parsePathID(w, r)
	if !ok {
		return
	}

	input, ok := validationPkg.DecodeAndValidate[
		types.UpdateDepartmentRequest,
		service.UpdateDepartmentInput,
	](
		w,
		r,
		validation.ValidateUpdateDepartmentRequest,
	)
	if !ok {
		return
	}

	department, err := h.service.Update(r.Context(), id, input)
	if err != nil {
		httpErrors.HandleServiceError(w, h.log, err)
		return
	}

	pkg.WriteJSON(w, stdhttp.StatusOK, department)
}

func (h *DepartmentHandler) Delete(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	id, ok := parsePathID(w, r)
	if !ok {
		return
	}

	mode := r.URL.Query().Get("mode")

	reassignToDepartmentID, ok := parseOptionalInt64Query(
		w,
		r,
		"reassign_to_department_id",
	)
	if !ok {
		return
	}

	input, err := validation.ValidateDeleteDepartmentQuery(
		mode,
		reassignToDepartmentID,
	)
	if err != nil {
		pkg.WriteError(w, stdhttp.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.Delete(r.Context(), id, input); err != nil {
		httpErrors.HandleServiceError(w, h.log, err)
		return
	}

	w.WriteHeader(stdhttp.StatusNoContent)
}

func parsePathID(w stdhttp.ResponseWriter, r *stdhttp.Request) (int64, bool) {
	rawID := r.PathValue("id")
	if rawID == "" {
		pkg.WriteError(w, stdhttp.StatusBadRequest, "id is required")
		return 0, false
	}

	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		pkg.WriteError(w, stdhttp.StatusBadRequest, "id must be positive integer")
		return 0, false
	}

	return id, true
}

func parseDepthQuery(w stdhttp.ResponseWriter, r *stdhttp.Request) (int, bool) {
	rawDepth := r.URL.Query().Get("depth")
	if rawDepth == "" {
		return 1, true
	}

	depth, err := strconv.Atoi(rawDepth)
	if err != nil {
		pkg.WriteError(w, stdhttp.StatusBadRequest, "depth must be integer")
		return 0, false
	}

	return depth, true
}

func parseIncludeEmployeesQuery(
	w stdhttp.ResponseWriter,
	r *stdhttp.Request,
) (bool, bool) {
	rawIncludeEmployees := r.URL.Query().Get("include_employees")
	if rawIncludeEmployees == "" {
		return true, true
	}

	includeEmployees, err := strconv.ParseBool(rawIncludeEmployees)
	if err != nil {
		pkg.WriteError(w, stdhttp.StatusBadRequest, "include_employees must be boolean")
		return false, false
	}

	return includeEmployees, true
}

func parseEmployeesSortQuery(
	w stdhttp.ResponseWriter,
	r *stdhttp.Request,
) (string, bool) {
	sortBy := r.URL.Query().Get("sort_employees_by")
	if sortBy == "" {
		return "created_at", true
	}

	switch sortBy {
	case "created_at", "full_name":
		return sortBy, true
	default:
		pkg.WriteError(
			w,
			stdhttp.StatusBadRequest,
			"sort_employees_by must be created_at or full_name",
		)
		return "", false
	}
}

func parseOptionalInt64Query(
	w stdhttp.ResponseWriter,
	r *stdhttp.Request,
	key string,
) (*int64, bool) {
	rawValue := r.URL.Query().Get(key)
	if rawValue == "" {
		return nil, true
	}

	value, err := strconv.ParseInt(rawValue, 10, 64)
	if err != nil || value <= 0 {
		pkg.WriteError(
			w,
			stdhttp.StatusBadRequest,
			fmt.Sprintf("%s must be positive integer", key),
		)
		return nil, false
	}

	return &value, true
}