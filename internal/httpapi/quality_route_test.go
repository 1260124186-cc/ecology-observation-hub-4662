package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/httpapi"
	"example.com/ecology-observation-hub/internal/service"
)

func TestSurveyQualityUsesGetRoute(t *testing.T) {
	application := service.NewApplication(catalog.NewMemoryStore(), service.SystemClock{})
	if err := application.SeedForestExample(); err != nil { t.Fatal(err) }
	survey, err := application.StartSurvey(service.StartSurveyInput{ProtocolID: "protocol-forest", SiteID: "site-ridge", Observer: "route-check"})
	if err != nil { t.Fatal(err) }
	request := httptest.NewRequest(http.MethodGet, "/surveys/"+survey.ID+"/quality", nil)
	recorder := httptest.NewRecorder()
	httpapi.NewServer(application).Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET survey quality must succeed, status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}
