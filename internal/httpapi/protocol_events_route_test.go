package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/httpapi"
	"example.com/ecology-observation-hub/internal/service"
)

func TestProtocolEventsUsesGetRoute(t *testing.T) {
	application := service.NewApplication(catalog.NewMemoryStore(), service.SystemClock{})
	if _, err := application.CreateProtocol(service.CreateProtocolInput{Name: "forest watch", Theme: "forest", Metrics: []string{"canopy"}}); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/protocol-events?protocol_id=protocol-1", nil)
	recorder := httptest.NewRecorder()
	httpapi.NewServer(application).Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET protocol events must succeed, status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}
