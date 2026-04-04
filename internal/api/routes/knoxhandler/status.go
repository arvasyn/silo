package knoxhandler

import (
	"github.com/arvasyn/silo/api/model"
	"github.com/arvasyn/silo/internal/pkg/timeutil"
	"github.com/arvasyn/silo/internal/services/knox"
	"github.com/gin-gonic/gin"
)

// Status godoc
// @Summary      Get KnoxResponse status on if AES or HMAC is available
// @Description  get knox status
// @Tags         knox
// @Produce      json
// @Success      200  {object}  model.KnoxResponse
// @Failure      429  {object}  response.APIError "Possible codes: RATELIMIT_EXCEEDED"
// @Router       /knox/status [get]
func Status(c *gin.Context) {
	c.JSON(200, model.KnoxResponse{
		Version: "1",
		AES: model.SealStatus{
			IsSealed:        knox.IsAesSealed(),
			SealedTimestamp: timeutil.NullableTime(knox.KnoxSeal),
			UnsealTimestamp: timeutil.NullableTime(knox.KnoxUnseal),
		},
		HMAC: model.SealStatus{
			IsSealed:        knox.IsHmacSealed(),
			SealedTimestamp: timeutil.NullableTime(knox.HmacSeal),
			UnsealTimestamp: timeutil.NullableTime(knox.HmacUnseal),
		},
	})
}
