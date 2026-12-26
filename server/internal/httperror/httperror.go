package httperror

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func Write(response http.ResponseWriter, status int, detail string) {
	response.Header().Set("Content-Type", "application/problem+json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(huma.ErrorModel{
		Title:  http.StatusText(status),
		Status: status,
		Detail: BeginLarge(detail),
	})
}

func Report(response http.ResponseWriter, err error) {
	var problem huma.StatusError
	if !errors.As(err, &problem) {
		problem = huma.Error500InternalServerError("something went wrong")
	}
	Write(response, problem.GetStatus(), problem.Error())
}
