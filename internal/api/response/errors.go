package response

var (
	ErrBadRequest = APIError{
		Code:    "BAD_REQUEST",
		Message: "The request sent was invalid.",
	}
)

var (
	ErrKnoxIsSealed = APIError{
		Code:    "KNOX_IS_SEALED",
		Message: "The server is unable to process your request. Please try again later.",
	}
	ErrKnoxIsUnsealed = APIError{
		Code:    "KNOX_IS_UNSEALED",
		Message: "Knox is already unsealed.",
	}
	ErrKnoxInvalidToken = APIError{
		Code:    "KNOX_INVALID_TOKEN",
		Message: "The provided administrator token is not valid.",
	}
	ErrKnoxInvalidAESKey = APIError{
		Code:    "KNOX_INVALID_AES_KEY",
		Message: "The provided aes key is not valid.",
	}
	ErrKnoxInvalidHmacKey = APIError{
		Code:    "KNOX_INVALID_HMAC_KEY",
		Message: "The provided hmac key is not valid.",
	}
)
