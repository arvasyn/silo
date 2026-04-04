package knoxhandler

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"

	"github.com/arvasyn/silo/api/model"
	"github.com/arvasyn/silo/internal/api/response"
	"github.com/arvasyn/silo/internal/pkg/administrator"
	"github.com/arvasyn/silo/internal/services/knox"
	"github.com/gin-gonic/gin"
)

// Unseal godoc
// @Summary      Unseal knox with specific keys
// @Description  Unseal knox using provided keys and tokens.
// @Tags         knox
// @Accept       json
// @Produce      json
// @Param        request  body      model.ActionKnoxUnseal  true  "The request to tell the server to unseal knox"
// @Success      200  {object}  model.SuccessResponse
// @Failure      400  {object}  response.APIError "Possible codes: BAD_REQUEST (The request sent was invalid)"
// @Failure      400  {object}  response.ValidatorAPIError "Validation failed for input fields"
// @Failure      403  {object}  response.APIError "Possible codes: INVALID_TOKEN, KNOX_IS_UNSEALED, INVALID_AES_KEY, INVALID_HMAC_KEY"
// @Failure      429  {object}  response.APIError "Possible codes: RATELIMIT_EXCEEDED"
// @Router       /knox/unseal [post]
func Unseal(c *gin.Context) {
	var unseal model.ActionKnoxUnseal

	if ok := response.Validate(c, &unseal, true); !ok {
		return
	}

	admin, err := administrator.Get(unseal.Name)
	if err != nil {
		response.Error(c, http.StatusForbidden, response.ErrKnoxInvalidToken)
		return
	}

	hash := sha256.Sum256([]byte(unseal.Token))
	encoded := base64.StdEncoding.EncodeToString(hash[:])

	if admin.Hash != encoded {
		response.Error(c, http.StatusForbidden, response.ErrKnoxInvalidToken)
		return
	}

	if !knox.IsSealed() {
		response.Error(c, http.StatusForbidden, response.ErrKnoxIsUnsealed)
		return
	}

	ok, err := knox.Unseal([]byte(unseal.AESKey), "aes")
	if ok == false || err != nil {
		response.Error(c, http.StatusForbidden, response.ErrKnoxInvalidAESKey)
		return
	}

	ok, err = knox.Unseal([]byte(unseal.HMACKey), "hmac")
	if ok == false || err != nil {
		response.Error(c, http.StatusForbidden, response.ErrKnoxInvalidHmacKey)
		return
	}

	response.Success(c)
	return
}
