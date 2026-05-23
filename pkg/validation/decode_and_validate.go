package validation

import (
	"encoding/json"
	"net/http"

	"github.com/desap0/OrgStructureApi/pkg"
)

func DecodeAndValidate[TRequest any, TInput any](
	w http.ResponseWriter,
	r *http.Request,
	validate func(TRequest) (TInput, error),
) (TInput, bool) {
	var req TRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		var zero TInput
		pkg.WriteError(w, http.StatusBadRequest, "invalid json body")
		return zero, false
	}

	input, err := validate(req)
	if err != nil {
		var zero TInput
		pkg.WriteError(w, http.StatusBadRequest, err.Error())
		return zero, false
	}

	return input, true
}