package httpapi

import "net/http"

func RequireQueryMethod(writer http.ResponseWriter, request *http.Request, action func()) {
	if request.Method != http.MethodGet {
		WriteMethodNotAllowed(writer, http.MethodGet)
		return
	}
	action()
}
