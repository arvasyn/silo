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

// Seal godoc
// @Summary      Seal knox
// @Description  Unseal knox
// @Tags         knox
// @Produce      json
// @Param        request  body      model.ActionKnoxUnseal  true  "The request to tell the server to seal knox"
// @Success      200  {object}  model.SuccessResponse
// @Failure      400  {object}  response.APIError "Possible codes: BAD_REQUEST (The request sent was invalid)"
// @Failure      400  {object}  response.ValidatorAPIError "Validation failed for input fields"
// @Failure      403  {object}  response.APIError "Possible codes: INVALID_TOKEN, KNOX_IS_SEALED"
// @Failure      429  {object}  response.APIError "Possible codes: RATELIMIT_EXCEEDED"
// @Router       /knox/seal [post]
func Seal(c *gin.Context) {
	var seal model.ActionKnoxSeal

	if ok := response.Validate(c, &seal, true); !ok {
		return
	}

	admin, err := administrator.Get(seal.Name)
	if err != nil {
		response.Error(c, http.StatusForbidden, response.ErrKnoxInvalidToken)
		return
	}

	hash := sha256.Sum256([]byte(seal.Token))
	encoded := base64.StdEncoding.EncodeToString(hash[:])

	if admin.Hash != encoded {
		response.Error(c, http.StatusForbidden, response.ErrKnoxInvalidToken)
		return
	}

	if knox.IsSealed() {
		response.Error(c, http.StatusForbidden, response.ErrKnoxIsSealed)
		return
	}

	knox.Seal()

	response.Success(c)
	return
}
