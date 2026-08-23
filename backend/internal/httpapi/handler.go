package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/BrandonMuro2/calculator/backend/internal/calculator"
)

const maxRequestBodySize = 1 << 20

type calculateRequest struct {
	Operation calculator.Operation `json:"operation"`
	OperandA  *float64             `json:"operandA"`
	OperandB  *float64             `json:"operandB"`
}

type calculateResponse struct {
	Result float64 `json:"result"`
}

type errorBody struct {
	Error apiError `json:"error"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// NewHandler returns the calculator API routes.
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("POST /api/v1/calculate", handleCalculate)

	return withCORS(mux)
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func handleCalculate(w http.ResponseWriter, r *http.Request) {
	var request calculateRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBodySize))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", "Request body must contain valid JSON with no unknown fields")
		return
	}

	if err := ensureSingleJSONValue(decoder); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", "Request body must contain a single JSON object")
		return
	}

	if request.Operation == "" {
		writeAPIError(w, http.StatusBadRequest, "missing_operation", "operation is required")
		return
	}
	if request.OperandA == nil {
		writeAPIError(w, http.StatusBadRequest, "missing_operand", "operandA is required")
		return
	}

	result, err := calculator.Calculate(request.Operation, *request.OperandA, request.OperandB)
	if err != nil {
		status, code := calculationErrorDetails(err)
		writeAPIError(w, status, code, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, calculateResponse{Result: result})
}

func ensureSingleJSONValue(decoder *json.Decoder) error {
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return errors.New("multiple JSON values")
	} else if !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

func calculationErrorDetails(err error) (int, string) {
	switch {
	case errors.Is(err, calculator.ErrUnknownOperation):
		return http.StatusBadRequest, "unsupported_operation"
	case errors.Is(err, calculator.ErrMissingOperand):
		return http.StatusBadRequest, "missing_operand"
	case errors.Is(err, calculator.ErrDivisionByZero):
		return http.StatusUnprocessableEntity, "division_by_zero"
	case errors.Is(err, calculator.ErrNegativeRoot):
		return http.StatusUnprocessableEntity, "negative_square_root"
	case errors.Is(err, calculator.ErrNonFiniteResult):
		return http.StatusUnprocessableEntity, "non_finite_result"
	default:
		return http.StatusInternalServerError, "internal_error"
	}
}

func writeAPIError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{Error: apiError{Code: code, Message: message}})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
