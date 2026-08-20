package httpapi

import "net/http"

func surveyActionMethod(action string) string {
	switch action {
	case "quality":
		return http.MethodGet
	case "observations", "complete":
		return http.MethodPost
	default:
		return ""
	}
}
