package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"backend/internal/model"

	"github.com/gin-gonic/gin"
)

func setupRouter() *gin.Engine {
	r := gin.Default()

	v1 := r.Group("/api/v1")
	v1.GET("/health", HealthHandler)
	RegisterOperations(v1)

	return r
}

func TestHealthHandler(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/health", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("HealthHandler status = %d, want %d", w.Code, http.StatusOK)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp["status"] != "ok" {
		t.Errorf("HealthHandler status = %q, want %q", resp["status"], "ok")
	}
}

func TestPerOperationEndpoints_Success(t *testing.T) {
	tests := []struct {
		path       string
		body       map[string]interface{}
		wantCode   int
		wantResult float64
	}{
		{
			path:       "/api/v1/add",
			body:       map[string]interface{}{"operands": []float64{10, 5}},
			wantCode:   http.StatusOK,
			wantResult: 15,
		},
		{
			path:       "/api/v1/subtract",
			body:       map[string]interface{}{"operands": []float64{10, 5}},
			wantCode:   http.StatusOK,
			wantResult: 5,
		},
		{
			path:       "/api/v1/multiply",
			body:       map[string]interface{}{"operands": []float64{10, 5}},
			wantCode:   http.StatusOK,
			wantResult: 50,
		},
		{
			path:       "/api/v1/divide",
			body:       map[string]interface{}{"operands": []float64{10, 5}},
			wantCode:   http.StatusOK,
			wantResult: 2,
		},
		{
			path:       "/api/v1/power",
			body:       map[string]interface{}{"operands": []float64{2, 10}},
			wantCode:   http.StatusOK,
			wantResult: 1024,
		},
		{
			path:       "/api/v1/sqrt",
			body:       map[string]interface{}{"operands": []float64{144}},
			wantCode:   http.StatusOK,
			wantResult: 12,
		},
		{
			path:       "/api/v1/percentage",
			body:       map[string]interface{}{"operands": []float64{50, 20}},
			wantCode:   http.StatusOK,
			wantResult: 10,
		},
		{
			path:       "/api/v1/divide",
			body:       map[string]interface{}{"operands": []float64{1, 3}, "precision": 4},
			wantCode:   http.StatusOK,
			wantResult: 0.3333,
		},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			router := setupRouter()
			body, _ := json.Marshal(tt.body)
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodPost, tt.path, bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(w, req)

			if w.Code != tt.wantCode {
				t.Errorf("CalculateHandler(%s) status = %d, want %d. body: %s", tt.path, w.Code, tt.wantCode, w.Body.String())
			}

			var resp model.CalculateResponse
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("failed to parse response: %v", err)
			}
	if resp.Result != tt.wantResult {
			t.Errorf("CalculateHandler(%s) Result = %v, want %v", tt.path, resp.Result, tt.wantResult)
		}
		})
	}
}

func TestPerOperationEndpoints_InvalidOperationInBody(t *testing.T) {
	// The operation from the URL path overrides the body. Sending an
	// operation in the body should not affect the result — the endpoint
	// defines the operation.
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operation": "mod", "operands": []float64{10, 5}})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	// Should succeed because the URL path defines the operation.
	if w.Code != http.StatusOK {
		t.Errorf("Expected success (operation overridden by URL), got %d: %s", w.Code, w.Body.String())
	}
}

func TestPerOperationEndpoints_WrongOperandCount(t *testing.T) {
	tests := []struct {
		path string
		body map[string]interface{}
	}{
		{"/api/v1/add", map[string]interface{}{"operands": []float64{10}}},
		{"/api/v1/sqrt", map[string]interface{}{"operands": []float64{144, 0}}},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			router := setupRouter()
			body, _ := json.Marshal(tt.body)
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodPost, tt.path, bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("Expected 400 for %s, got %d", tt.path, w.Code)
			}

			var resp model.ErrorResponse
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("failed to parse error response: %v", err)
			}
			if resp.Code != "WRONG_OPERAND_COUNT" {
				t.Errorf("ErrorResponse.Code = %q, want %q", resp.Code, "WRONG_OPERAND_COUNT")
			}
		})
	}
}

func TestPerOperationEndpoints_DivisionByZero(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operands": []float64{10, 0}})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/divide", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CalculateHandler(div/0) status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	var resp model.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse error response: %v", err)
	}
	if !strings.Contains(resp.Error, "division by zero") {
		t.Errorf("error = %q, want to contain 'division by zero'", resp.Error)
	}
}

func TestPerOperationEndpoints_InvalidJSON(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/add", bytes.NewBuffer([]byte("not json")))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CalculateHandler(invalid JSON) status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestPerOperationEndpoints_MissingBody(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/add", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CalculateHandler(missing body) status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestPerOperationEndpoints_NegativeSqrt(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operands": []float64{-1}})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/sqrt", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CalculateHandler(negative sqrt) status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	var resp model.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse error response: %v", err)
	}
	if !strings.Contains(resp.Error, "square root of negative") {
		t.Errorf("error = %q, want to contain 'square root of negative'", resp.Error)
	}
}

func TestPerOperationEndpoints_ZeroPrecision(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operands": []float64{10, 3}, "precision": 0})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/divide", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("CalculateHandler(precision=0) status = %d, want %d", w.Code, http.StatusOK)
	}

	var resp model.CalculateResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp.Result != 3 {
		t.Errorf("Result = %v, want 3", resp.Result)
	}
}

func TestPerOperationEndpoints_ResponseIncludesOperands(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operands": []float64{10, 5}})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	var resp model.CalculateResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if len(resp.Operands) != 2 {
		t.Errorf("Operands length = %d, want 2", len(resp.Operands))
	}
}

func TestPerOperationEndpoints_EmptyOperands(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operands": []float64{}})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CalculateHandler(empty operands) status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestPerOperationEndpoints_PrecisionNegative(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operands": []float64{10, 5}, "precision": -1})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CalculateHandler(negative precision) status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestPerOperationEndpoints_PrecisionExceedsMaximum(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operands": []float64{10, 5}, "precision": 20})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CalculateHandler(precision>15) status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	var resp model.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse error response: %v", err)
	}
	if resp.Code != "INVALID_PRECISION" {
		t.Errorf("ErrorResponse.Code = %q, want %q", resp.Code, "INVALID_PRECISION")
	}
}

func TestPerOperationEndpoints_FloatOperands(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operands": []float64{0.1, 0.2}, "precision": 1})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("CalculateHandler(float) status = %d, want %d", w.Code, http.StatusOK)
	}

	var resp model.CalculateResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp.Result != 0.3 {
		t.Errorf("Result = %v, want 0.3", resp.Result)
	}
}

func TestPerOperationEndpoints_UnknownEndpoint(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/mod", bytes.NewBuffer([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	// Unknown operation endpoint should return 404 (no route matches).
	if w.Code != http.StatusNotFound {
		t.Errorf("CalculateHandler(unknown endpoint) status = %d, want %d", w.Code, http.StatusNotFound)
	}
}
