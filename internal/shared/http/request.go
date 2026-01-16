package http

import (
	"strconv"

	"modular-monolith-template/internal/shared/errors"

	"github.com/gin-gonic/gin"
)

// GetPaginationParams extracts limit and offset from query parameters
func GetPaginationParams(c *gin.Context) (limit, offset int) {
	limit = 20 // default
	offset = 0 // default

	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
			if limit > 100 {
				limit = 100 // max limit
			}
		}
	}

	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	return limit, offset
}

// GetUUIDParam extracts and validates a UUID parameter
func GetUUIDParam(c *gin.Context, param string) (string, error) {
	id := c.Param(param)
	if id == "" {
		return "", errors.NewBadRequestError("missing " + param)
	}

	// Basic UUID validation (length check)
	if len(id) != 36 {
		return "", errors.NewBadRequestError("invalid " + param + " format")
	}

	return id, nil
}

// GetIntParam extracts an integer parameter
func GetIntParam(c *gin.Context, param string) (int, error) {
	str := c.Param(param)
	if str == "" {
		return 0, errors.NewBadRequestError("missing " + param)
	}

	val, err := strconv.Atoi(str)
	if err != nil {
		return 0, errors.NewBadRequestError("invalid " + param + ": must be an integer")
	}

	return val, nil
}

// GetQueryString gets a query parameter with default value
func GetQueryString(c *gin.Context, key, defaultValue string) string {
	if value := c.Query(key); value != "" {
		return value
	}
	return defaultValue
}

// GetQueryInt gets an integer query parameter with default value
func GetQueryInt(c *gin.Context, key string, defaultValue int) int {
	if value := c.Query(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

// GetQueryBool gets a boolean query parameter with default value
func GetQueryBool(c *gin.Context, key string, defaultValue bool) bool {
	if value := c.Query(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return defaultValue
}

// BindJSON binds JSON request body and validates
func BindJSON(c *gin.Context, obj interface{}) error {
	if err := c.ShouldBindJSON(obj); err != nil {
		return errors.NewBadRequestError("Invalid JSON: " + err.Error())
	}
	return nil
}

// GetUserID retrieves authenticated user ID from context
func GetUserID(c *gin.Context) (string, error) {
	userID, exists := c.Get("user_id")
	if !exists {
		return "", errors.NewUnauthorizedError("user not authenticated")
	}

	id, ok := userID.(string)
	if !ok {
		return "", errors.NewInternalError("invalid user_id format", nil)
	}

	return id, nil
}

// GetUserIDOrEmpty retrieves authenticated user ID or returns empty string
func GetUserIDOrEmpty(c *gin.Context) string {
	if userID, exists := c.Get("user_id"); exists {
		if id, ok := userID.(string); ok {
			return id
		}
	}
	return ""
}
