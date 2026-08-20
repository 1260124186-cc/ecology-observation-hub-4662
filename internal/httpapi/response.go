package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"example.com/ecology-observation-hub/internal/catalog"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func WriteJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func WriteError(writer http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case catalog.IsNotFound(err):
		status = http.StatusNotFound
	case catalog.IsConflict(err):
		status = http.StatusConflict
	default:
		var validation catalog.ValidationError
		if errors.As(err, &validation) {
			status = http.StatusBadRequest
		}
	}
	WriteJSON(writer, status, ErrorResponse{Error: err.Error()})
}

func WriteMethodNotAllowed(writer http.ResponseWriter, allowed string) {
	writer.Header().Set("Allow", allowed)
	WriteJSON(writer, http.StatusMethodNotAllowed, ErrorResponse{Error: "method is not supported"})
}

func DecodeJSON(request *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, request.Body, 1024*1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return catalog.ValidationError{Message: "invalid JSON payload: " + err.Error()}
	}
	return nil
}

func DecodeAndWrite[Input any, Output any](writer http.ResponseWriter, request *http.Request, input *Input, create func(Input) (Output, error)) {
	if err := DecodeJSON(request, input); err != nil {
		WriteError(writer, err)
		return
	}
	output, err := create(*input)
	if err != nil {
		WriteError(writer, err)
		return
	}
	WriteJSON(writer, http.StatusCreated, output)
}

func WriteServiceResult(writer http.ResponseWriter, status int, action func() (any, error)) {
	output, err := action()
	if err != nil {
		WriteError(writer, err)
		return
	}
	WriteJSON(writer, status, output)
}
