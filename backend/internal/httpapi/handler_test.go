package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCalculateEndpoint(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/calculate", strings.NewReader(`{"operation":"add","operandA":7,"operandB":5}`))
	response := httptest.NewRecorder()

	NewHandler().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusOK, response.Body.String())
	}
	if got, want := response.Body.String(), "{\"result\":12}\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestCalculateEndpointErrors(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
	}{
		{name: "invalid JSON", body: `{`, wantStatus: http.StatusBadRequest, wantCode: "invalid_request"},
		{name: "unknown field", body: `{"operation":"add","operandA":1,"operandB":2,"extra":true}`, wantStatus: http.StatusBadRequest, wantCode: "invalid_request"},
		{name: "missing operand A", body: `{"operation":"add","operandB":2}`, wantStatus: http.StatusBadRequest, wantCode: "missing_operand"},
		{name: "missing operand B", body: `{"operation":"add","operandA":1}`, wantStatus: http.StatusBadRequest, wantCode: "missing_operand"},
		{name: "division by zero", body: `{"operation":"divide","operandA":1,"operandB":0}`, wantStatus: http.StatusUnprocessableEntity, wantCode: "division_by_zero"},
		{name: "negative root", body: `{"operation":"sqrt","operandA":-1}`, wantStatus: http.StatusUnprocessableEntity, wantCode: "negative_square_root"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/v1/calculate", strings.NewReader(test.body))
			response := httptest.NewRecorder()
			NewHandler().ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", response.Code, test.wantStatus, response.Body.String())
			}
			if !strings.Contains(response.Body.String(), `"code":"`+test.wantCode+`"`) {
				t.Fatalf("body = %s, want error code %q", response.Body.String(), test.wantCode)
			}
		})
	}
}

func TestHealthEndpoint(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()

	NewHandler().ServeHTTP(response, request)

	if response.Code != http.StatusOK || response.Body.String() != "{\"status\":\"ok\"}\n" {
		t.Fatalf("unexpected health response: status=%d body=%s", response.Code, response.Body.String())
	}
}
