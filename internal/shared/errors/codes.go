package errors

// ErrorCode represents standardized error codes
type ErrorCode string

const (
	// Client errors (4xx)
	ErrBadRequest   ErrorCode = "BAD_REQUEST"
	ErrUnauthorized ErrorCode = "UNAUTHORIZED"
	ErrForbidden    ErrorCode = "FORBIDDEN"
	ErrNotFound     ErrorCode = "NOT_FOUND"
	ErrConflict     ErrorCode = "CONFLICT"
	ErrValidation   ErrorCode = "VALIDATION_ERROR"
	ErrRateLimit    ErrorCode = "RATE_LIMIT_EXCEEDED"

	// Server errors (5xx)
	ErrInternal       ErrorCode = "INTERNAL_ERROR"
	ErrDatabaseError  ErrorCode = "DATABASE_ERROR"
	ErrExternalAPI    ErrorCode = "EXTERNAL_API_ERROR"
	ErrServiceUnavail ErrorCode = "SERVICE_UNAVAILABLE"

	// Business logic errors
	ErrCustomerNotApproved ErrorCode = "CUSTOMER_NOT_APPROVED"
	ErrContractInactive    ErrorCode = "CONTRACT_INACTIVE"
	ErrInvoiceAlready      ErrorCode = "INVOICE_ALREADY_EXISTS"
	ErrPaymentFailed       ErrorCode = "PAYMENT_FAILED"
	ErrInsufficientPermission ErrorCode = "INSUFFICIENT_PERMISSION"
)

// HTTPStatusCode returns the HTTP status code for the error code
func (e ErrorCode) HTTPStatusCode() int {
	switch e {
	case ErrBadRequest, ErrValidation:
		return 400
	case ErrUnauthorized:
		return 401
	case ErrForbidden, ErrInsufficientPermission:
		return 403
	case ErrNotFound:
		return 404
	case ErrConflict, ErrInvoiceAlready:
		return 409
	case ErrRateLimit:
		return 429
	case ErrServiceUnavail:
		return 503
	case ErrCustomerNotApproved, ErrContractInactive, ErrPaymentFailed:
		return 422 // Unprocessable Entity
	default:
		return 500 // Internal Server Error
	}
}

// String returns the string representation of the error code
func (e ErrorCode) String() string {
	return string(e)
}
