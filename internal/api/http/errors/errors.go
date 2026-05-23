package errors

import (
	"errors"
	stdhttp "net/http"

	"github.com/desap0/OrgStructureApi/internal/domain"
	"github.com/desap0/OrgStructureApi/pkg"
	"go.uber.org/zap"
)

func HandleServiceError(
	w stdhttp.ResponseWriter,
	log *zap.Logger,
	err error,
) {
	switch {
	case errors.Is(err, domain.ErrDepartmentNotFound):
		pkg.WriteError(w, stdhttp.StatusNotFound, err.Error())

	case errors.Is(err, domain.ErrEmployeeNotFound):
		pkg.WriteError(w, stdhttp.StatusNotFound, err.Error())

	case errors.Is(err, domain.ErrDepartmentAlreadyExists):
		pkg.WriteError(w, stdhttp.StatusConflict, err.Error())

	case errors.Is(err, domain.ErrDepartmentCycle):
		pkg.WriteError(w, stdhttp.StatusConflict, err.Error())

	case errors.Is(err, domain.ErrInvalidReassignTo):
		pkg.WriteError(w, stdhttp.StatusConflict, err.Error())

	case errors.Is(err, domain.ErrDepartmentParentSelf):
		pkg.WriteError(w, stdhttp.StatusBadRequest, err.Error())

	case errors.Is(err, domain.ErrInvalidDeleteMode):
		pkg.WriteError(w, stdhttp.StatusBadRequest, err.Error())

	case errors.Is(err, domain.ErrReassignTargetEmpty):
		pkg.WriteError(w, stdhttp.StatusBadRequest, err.Error())

	default:
		log.Error("internal server error", zap.Error(err))
		pkg.WriteError(w, stdhttp.StatusInternalServerError, "internal server error")
	}
}