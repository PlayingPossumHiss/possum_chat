package api

import (
	"net/http"

	"github.com/PlayingPossumHiss/possum_chat/internal/entity"
	"github.com/gin-gonic/gin"
)

// apiV1AuctionIncomingVariant добавляет новый входящий вариант аукциона.
func (a *Api) apiV1AuctionIncomingVariant(ctx *gin.Context) {
	request := apiV1AuctionVariantRequest{}
	if err := ctx.ShouldBindBodyWithJSON(&request); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, responseError{Message: err.Error()})

		return
	}

	if err := validateAuctionVariant(request); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, responseError{Message: err.Error()})

		return
	}

	id := a.auctionService.AddIncomingVariant(entity.AuctionVariant{
		Name: request.Name,
		Sum:  request.Sum,
	})

	ctx.JSON(http.StatusOK, apiV1AuctionIncomingIDResponse{ID: id})
}
