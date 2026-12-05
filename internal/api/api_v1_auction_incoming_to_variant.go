package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// apiV1AuctionIncomingToVariant добавляет входящий вариант к существующему
// (to_variant > 0) либо как новый вариант (to_variant <= 0).
func (a *Api) apiV1AuctionIncomingToVariant(ctx *gin.Context) {
	request := apiV1AuctionIncomingToVariantRequest{}
	if err := ctx.ShouldBindBodyWithJSON(&request); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, responseError{Message: err.Error()})

		return
	}

	if request.IncomingID == uuid.Nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, responseError{Message: errAuctionIncomingIDInvalid.Error()})

		return
	}

	if request.ToVariant < 0 {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, responseError{Message: errAuctionToVariantInvalid.Error()})

		return
	}

	a.auctionService.AddIncomingToVariant(request.IncomingID, request.ToVariant)

	ctx.JSON(http.StatusOK, nil)
}
