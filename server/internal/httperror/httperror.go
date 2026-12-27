package httperror

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/wording"
)

func WriteFor(response http.ResponseWriter, request *http.Request, status int, detail string) {
	reader := wording.Nearest(request.Header.Get("Accept-Language"))
	Write(response, status, wording.Known(detail).In(reader))
}

func Write(response http.ResponseWriter, status int, detail string) {
	WriteAs(response, "", status, BeginLarge(detail))
}

func WriteAs(response http.ResponseWriter, kind string, status int, detail string) {
	response.Header().Set("Content-Type", "application/problem+json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(huma.ErrorModel{Type: kind, Title: http.StatusText(status), Status: status, Detail: detail})
}

func Report(response http.ResponseWriter, request *http.Request, err error) {
	var problem huma.StatusError
	if !errors.As(err, &problem) {
		problem = huma.Error500InternalServerError("something went wrong")
	}
	WriteFor(response, request, problem.GetStatus(), problem.Error())
}
