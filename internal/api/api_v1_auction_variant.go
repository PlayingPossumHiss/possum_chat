package api

import (
	"net/http"
	"strings"

	"github.com/PlayingPossumHiss/possum_chat/internal/entity"
	"github.com/gin-gonic/gin"
)

// apiV1AuctionVariant добавляет новый вариант аукциона.
func (a *Api) apiV1AuctionVariant(ctx *gin.Context) {
	request := apiV1AuctionVariantRequest{}
	if err := ctx.ShouldBindBodyWithJSON(&request); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, responseError{Message: err.Error()})

		return
	}

	if err := validateAuctionVariant(request); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, responseError{Message: err.Error()})

		return
	}

	a.auctionService.AddVariant(entity.AuctionVariant{
		Name: request.Name,
		Sum:  request.Sum,
	})

	ctx.JSON(http.StatusOK, nil)
}

func validateAuctionVariant(request apiV1AuctionVariantRequest) error {
	if strings.TrimSpace(request.Name) == "" {
		return errAuctionVariantNameEmpty
	}

	if request.Sum < 0 {
		return errAuctionVariantSumNegative
	}

	return nil
}
