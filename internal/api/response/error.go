package response

import "github.com/gin-gonic/gin"

// APIError represents a standardized error response
// @Description.markdown errors.md
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ValidatorAPIError struct {
	Code    string           `json:"code"`
	Message string           `json:"message"`
	Errors  []ValidatorError `json:"errors,omitempty"`
}

type ValidatorError struct {
	Field    string `json:"field"`
	Error    string `json:"error"`
	Expected any    `json:"expected,omitempty"`
}

func Error(c *gin.Context, code int, error APIError) {
	c.AbortWithStatusJSON(code, error)
	return
}

func ValidationError(c *gin.Context, code int, fields ...ValidatorError) {
	c.AbortWithStatusJSON(code, ValidatorAPIError{
		Code:    "VALIDATION_ERROR",
		Message: "The provided fields are not valid.",
		Errors:  fields,
	})
}
