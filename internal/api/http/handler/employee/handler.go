package employee

import (
	"context"
	stdhttp "net/http"
	"strconv"

	httpErrors "github.com/desap0/OrgStructureApi/internal/api/http/errors"
	"github.com/desap0/OrgStructureApi/internal/api/http/handler/employee/types"
	validation "github.com/desap0/OrgStructureApi/internal/api/http/validation"
	"github.com/desap0/OrgStructureApi/internal/domain"
	service "github.com/desap0/OrgStructureApi/internal/service/employee"
	"github.com/desap0/OrgStructureApi/pkg"
	validationPkg "github.com/desap0/OrgStructureApi/pkg/validation"
	"go.uber.org/zap"
)

type EmployeeService interface {
	Create(ctx context.Context, input service.CreateEmployeeInput) (*domain.Employee, error)
}

type EmployeeHandler struct {
	service EmployeeService
	log     *zap.Logger
}

func NewEmployeeHandler(
	service EmployeeService,
	log *zap.Logger,
) *EmployeeHandler {
	return &EmployeeHandler{
		service: service,
		log:     log,
	}
}

func (h *EmployeeHandler) Create(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	departmentID, ok := parsePathID(w, r)
	if !ok {
		return
	}

	input, ok := validationPkg.DecodeAndValidate[
		types.CreateEmployeeRequest,
		service.CreateEmployeeInput,
	](
		w,
		r,
		func(req types.CreateEmployeeRequest) (service.CreateEmployeeInput, error) {
			return validation.ValidateCreateEmployeeRequest(departmentID, req)
		},
	)
	if !ok {
		return
	}

	employee, err := h.service.Create(r.Context(), input)
	if err != nil {
		httpErrors.HandleServiceError(w, h.log, err)
		return
	}

	pkg.WriteJSON(w, stdhttp.StatusCreated, employee)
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