package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/httpapi"
	"example.com/ecology-observation-hub/internal/service"
)

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	application := service.NewApplication(catalog.NewMemoryStore(), service.SystemClock{})
	if err := application.SeedForestExample(); err != nil {
		t.Fatal(err)
	}
	return httptest.NewServer(httpapi.NewServer(application).Handler())
}

func postJSON(t *testing.T, server *httptest.Server, path string, body any) (*http.Response, []byte) {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.Post(server.URL+path, "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	return response, data
}

func TestCompleteSurveyRejectedWhenCanopyCoverExceedsProtocolRange(t *testing.T) {
	server := newServer(t)
	defer server.Close()

	_, data := postJSON(t, server, "/surveys", map[string]string{
		"protocol_id": "protocol-forest", "site_id": "site-ridge", "observer": "field-e2e",
	})
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(data, &created); err != nil || created.ID == "" {
		t.Fatalf("expected survey id, got %s: %v", data, err)
	}
	surveyID := created.ID

	// 树冠覆盖率 140 超出协议允许范围（0-100），读数应停留在待人工复核
	_, data = postJSON(t, server, "/surveys/"+surveyID+"/observations", map[string]any{
		"metric": "canopy_cover", "value": 140, "unit": "percent",
	})
	if !strings.Contains(string(data), "\"review\"") {
		t.Fatalf("expected out-of-range reading to be flagged for review, got %s", data)
	}

	_, _ = postJSON(t, server, "/surveys/"+surveyID+"/observations", map[string]any{
		"metric": "plant_count", "value": 20, "unit": "count",
	})

	// 完成会话应被拒绝（HTTP 400），不能放行为已完成样本
	response, data := postJSON(t, server, "/surveys/"+surveyID+"/complete", map[string]any{})
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected HTTP 400 when completing with an out-of-range reading, got %d: %s", response.StatusCode, data)
	}
}
