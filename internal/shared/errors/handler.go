package errors

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ErrorResponse represents the JSON error response structure
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail contains error details
type ErrorDetail struct {
	Code      string                 `json:"code"`
	Message   string                 `json:"message"`
	Details   map[string]interface{} `json:"details,omitempty"`
	RequestID string                 `json:"request_id,omitempty"`
}

// HandleError handles errors and sends appropriate HTTP response
func HandleError(c *gin.Context, err error, logger *zap.Logger) {
	if err == nil {
		return
	}

	// Get request ID from context if available
	requestID := c.GetString("request_id")

	// Convert to AppError if not already
	var appErr *AppError
	var ok bool
	if appErr, ok = err.(*AppError); !ok {
		appErr = NewInternalError("An unexpected error occurred", err)
	}

	// Get HTTP status code
	statusCode := appErr.Code.HTTPStatusCode()

	// Log error (don't log client errors at error level)
	if statusCode >= 500 {
		logger.Error("Request error",
			zap.String("request_id", requestID),
			zap.String("error_code", appErr.Code.String()),
			zap.String("message", appErr.Message),
			zap.Error(appErr.Err),
			zap.Int("status_code", statusCode),
			zap.String("path", c.Request.URL.Path),
			zap.String("method", c.Request.Method),
		)
	} else {
		logger.Warn("Client error",
			zap.String("request_id", requestID),
			zap.String("error_code", appErr.Code.String()),
			zap.String("message", appErr.Message),
			zap.Int("status_code", statusCode),
			zap.String("path", c.Request.URL.Path),
		)
	}

	// Build error response
	errorResponse := ErrorResponse{
		Error: ErrorDetail{
			Code:      appErr.Code.String(),
			Message:   appErr.Message,
			Details:   appErr.Details,
			RequestID: requestID,
		},
	}

	c.JSON(statusCode, errorResponse)
}

// AbortWithError aborts the request with an error
func AbortWithError(c *gin.Context, err error, logger *zap.Logger) {
	HandleError(c, err, logger)
	c.Abort()
}

// ValidationErrorResponse creates a validation error response with field details
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// NewValidationErrorWithFields creates a validation error with field-level details
func NewValidationErrorWithFields(fields []ValidationError) *AppError {
	details := make(map[string]interface{})
	details["fields"] = fields
	
	return &AppError{
		Code:    ErrValidation,
		Message: "Validation failed",
		Details: details,
	}
}
