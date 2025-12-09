package response

import (
	"encoding/json"
	"net/http"
)

// Response represents a standard API response
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

// ErrorInfo contains detailed error information
type ErrorInfo struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// Meta contains response metadata
type Meta struct {
	Page       int    `json:"page,omitempty"`
	PerPage    int    `json:"per_page,omitempty"`
	Total      int    `json:"total,omitempty"`
	TotalPages int    `json:"total_pages,omitempty"`
	RequestID  string `json:"request_id,omitempty"`
}

// PaginationParams represents pagination parameters
type PaginationParams struct {
	Page    int    `query:"page" validate:"min=1"`
	PerPage int    `query:"per_page" validate:"min=1,max=100"`
	Sort    string `query:"sort" validate:"omitempty,max=50"`
	Order   string `query:"order" validate:"omitempty,oneof=asc desc"`
}

// SetDefaults sets default values for pagination
func (p *PaginationParams) SetDefaults() {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PerPage < 1 || p.PerPage > 100 {
		p.PerPage = 20
	}
	if p.Order == "" {
		p.Order = "desc"
	}
}

// Offset calculates the offset for pagination
func (p *PaginationParams) Offset() int {
	return (p.Page - 1) * p.PerPage
}

// CalculateTotalPages calculates total pages
func (p *PaginationParams) CalculateTotalPages(total int) int {
	if total == 0 || p.PerPage == 0 {
		return 0
	}
	return (total + p.PerPage - 1) / p.PerPage
}

// JSON sends a JSON response
func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	
	response := Response{
		Success: status < 400,
		Data:    data,
	}
	
	json.NewEncoder(w).Encode(response)
}

// JSONWithMeta sends a JSON response with metadata
func JSONWithMeta(w http.ResponseWriter, status int, data interface{}, meta *Meta) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	
	// Add request ID if available
	if requestID := w.Header().Get("X-Request-ID"); requestID != "" && meta != nil {
		meta.RequestID = requestID
	}
	
	response := Response{
		Success: status < 400,
		Data:    data,
		Meta:    meta,
	}
	
	json.NewEncoder(w).Encode(response)
}

// Error sends an error response
func Error(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	
	response := Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
		},
	}
	
	if requestID := w.Header().Get("X-Request-ID"); requestID != "" {
		response.Meta = &Meta{RequestID: requestID}
	}
	
	json.NewEncoder(w).Encode(response)
}

// ErrorWithDetails sends an error response with additional details
func ErrorWithDetails(w http.ResponseWriter, status int, code, message string, details map[string]interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	
	response := Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
			Details: details,
		},
	}
	
	if requestID := w.Header().Get("X-Request-ID"); requestID != "" {
		response.Meta = &Meta{RequestID: requestID}
	}
	
	json.NewEncoder(w).Encode(response)
}

// NoContent sends a 204 No Content response
func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}