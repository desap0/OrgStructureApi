package http

import (
	stdhttp "net/http"

	"github.com/desap0/OrgStructureApi/internal/api/http/handler/department"
	"github.com/desap0/OrgStructureApi/internal/api/http/handler/employee"
	"github.com/desap0/OrgStructureApi/internal/api/http/middleware"
	"go.uber.org/zap"
)

func NewRouter(
	departmentHandler *department.DepartmentHandler,
	employeeHandler *employee.EmployeeHandler,
	log *zap.Logger,
) stdhttp.Handler {
	mux := stdhttp.NewServeMux()

	mux.HandleFunc("POST /departments/", departmentHandler.Create)
	mux.HandleFunc("GET /departments/{id}", departmentHandler.GetByID)
	mux.HandleFunc("PATCH /departments/{id}", departmentHandler.Update)
	mux.HandleFunc("DELETE /departments/{id}", departmentHandler.Delete)

	mux.HandleFunc("POST /departments/{id}/employees/", employeeHandler.Create)

	return middleware.LoggingMiddleware(log, mux)
}