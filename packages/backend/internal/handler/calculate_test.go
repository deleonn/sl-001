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
	v1.POST("/calculate", CalculateHandler)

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

func TestCalculateHandler_Success(t *testing.T) {
	tests := []struct {
		name       string
		body       map[string]interface{}
		wantCode   int
		wantResult float64
	}{
		{
			name:       "add",
			body:       map[string]interface{}{"operation": "add", "operands": []float64{10, 5}},
			wantCode:   http.StatusOK,
			wantResult: 15,
		},
		{
			name:       "subtract",
			body:       map[string]interface{}{"operation": "subtract", "operands": []float64{10, 5}},
			wantCode:   http.StatusOK,
			wantResult: 5,
		},
		{
			name:       "multiply",
			body:       map[string]interface{}{"operation": "multiply", "operands": []float64{10, 5}},
			wantCode:   http.StatusOK,
			wantResult: 50,
		},
		{
			name:       "divide",
			body:       map[string]interface{}{"operation": "divide", "operands": []float64{10, 5}},
			wantCode:   http.StatusOK,
			wantResult: 2,
		},
		{
			name:       "power",
			body:       map[string]interface{}{"operation": "power", "operands": []float64{2, 10}},
			wantCode:   http.StatusOK,
			wantResult: 1024,
		},
		{
			name:       "sqrt",
			body:       map[string]interface{}{"operation": "sqrt", "operands": []float64{144}},
			wantCode:   http.StatusOK,
			wantResult: 12,
		},
		{
			name:       "percentage",
			body:       map[string]interface{}{"operation": "percentage", "operands": []float64{50, 20}},
			wantCode:   http.StatusOK,
			wantResult: 10,
		},
		{
			name:       "with precision",
			body:       map[string]interface{}{"operation": "divide", "operands": []float64{1, 3}, "precision": 4},
			wantCode:   http.StatusOK,
			wantResult: 0.3333,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := setupRouter()
			body, _ := json.Marshal(tt.body)
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodPost, "/api/v1/calculate", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(w, req)

			if w.Code != tt.wantCode {
				t.Errorf("CalculateHandler(%s) status = %d, want %d. body: %s", tt.name, w.Code, tt.wantCode, w.Body.String())
			}

			var resp model.CalculateResponse
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("failed to parse response: %v", err)
			}
			if resp.Result != tt.wantResult {
				t.Errorf("CalculateHandler(%s) Result = %v, want %v", tt.name, resp.Result, tt.wantResult)
			}
			if resp.Operation != tt.body["operation"] {
				t.Errorf("CalculateHandler(%s) Operation = %q, want %q", tt.name, resp.Operation, tt.body["operation"])
			}
		})
	}
}

func TestCalculateHandler_InvalidOperation(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operation": "mod", "operands": []float64{10, 5}})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/calculate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CalculateHandler(invalid op) status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	var resp model.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse error response: %v", err)
	}
	if resp.Code != "INVALID_OPERATION" {
		t.Errorf("ErrorResponse.Code = %q, want %q", resp.Code, "INVALID_OPERATION")
	}
}

func TestCalculateHandler_WrongOperandCount(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operation": "add", "operands": []float64{10}})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/calculate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CalculateHandler(wrong operands) status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestCalculateHandler_DivisionByZero(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operation": "divide", "operands": []float64{10, 0}})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/calculate", bytes.NewBuffer(body))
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

func TestCalculateHandler_InvalidJSON(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/calculate", bytes.NewBuffer([]byte("not json")))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CalculateHandler(invalid JSON) status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestCalculateHandler_MissingBody(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/calculate", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CalculateHandler(missing body) status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestCalculateHandler_NegativeSqrt(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operation": "sqrt", "operands": []float64{-1}})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/calculate", bytes.NewBuffer(body))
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

func TestCalculateHandler_ZeroPrecision(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operation": "divide", "operands": []float64{10, 3}, "precision": 0})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/calculate", bytes.NewBuffer(body))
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

func TestCalculateHandler_ResponseIncludesOperands(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operation": "add", "operands": []float64{10, 5}})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/calculate", bytes.NewBuffer(body))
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

func TestCalculateHandler_ResponseIncludesOperation(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operation": "power", "operands": []float64{2, 8}})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/calculate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	var resp model.CalculateResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp.Operation != "power" {
		t.Errorf("Operation = %q, want %q", resp.Operation, "power")
	}
}

func TestCalculateHandler_EmptyOperands(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operation": "add", "operands": []float64{}})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/calculate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CalculateHandler(empty operands) status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestCalculateHandler_UnknownOperation(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operation": "logarithm", "operands": []float64{10, 5}})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/calculate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CalculateHandler(unknown op) status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	var resp model.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse error response: %v", err)
	}
	if resp.Code != "INVALID_OPERATION" {
		t.Errorf("ErrorResponse.Code = %q, want %q", resp.Code, "INVALID_OPERATION")
	}
}

func TestCalculateHandler_NaNOperand(t *testing.T) {
	router := setupRouter()
	// NaN cannot be marshaled from JSON as a number, so test via missing field
	body, _ := json.Marshal(map[string]interface{}{"operation": "add"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/calculate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CalculateHandler(missing operands) status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestCalculateHandler_PrecisionNegative(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operation": "add", "operands": []float64{10, 5}, "precision": -1})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/calculate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CalculateHandler(negative precision) status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestCalculateHandler_LargePrecision(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operation": "divide", "operands": []float64{1, 7}, "precision": 10})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/calculate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("CalculateHandler(large precision) status = %d, want %d", w.Code, http.StatusOK)
	}

	var resp model.CalculateResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp.Result != 0.1428571429 {
		t.Errorf("Result = %v, want 0.1428571429", resp.Result)
	}
}

func TestCalculateHandler_FloatOperands(t *testing.T) {
	router := setupRouter()
	body, _ := json.Marshal(map[string]interface{}{"operation": "add", "operands": []float64{0.1, 0.2}, "precision": 1})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/calculate", bytes.NewBuffer(body))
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
