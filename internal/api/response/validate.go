package response

import (
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func Validate(c *gin.Context, data interface{}, bind bool) bool {
	if bind {
		if err := c.ShouldBind(&data); err != nil {
			Error(c, http.StatusBadRequest, ErrBadRequest)
			return false
		}
	}

	validate := validator.New()

	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	err := validate.Struct(data)
	if err == nil {
		return true
	}

	var errors []ValidatorError

	for _, err := range err.(validator.ValidationErrors) {
		value := err.Value()

		if value == "" {
			value = "string"
		}

		errors = append(errors, ValidatorError{
			Field:    err.Field(),
			Error:    err.Tag(),
			Expected: value,
		})
	}

	if c != nil {
		ValidationError(c, http.StatusBadRequest, errors...)
		return false
	}

	return false
}
