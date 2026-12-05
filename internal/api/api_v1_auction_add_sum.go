package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/PlayingPossumHiss/possum_chat/internal/service/auction"
	"github.com/gin-gonic/gin"
)

// apiV1AuctionAddSum прибавляет delta к сумме варианта (delta < 0 — уменьшение).
// Сервер не даёт сумме уйти ниже нуля; в ответе — новая сумма.
func (a *Api) apiV1AuctionAddSum(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil || id <= 0 {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, responseError{Message: errAuctionVariantIDInvalid.Error()})

		return
	}

	request := apiV1AuctionAddSumRequest{}
	if err := ctx.ShouldBindBodyWithJSON(&request); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, responseError{Message: err.Error()})

		return
	}

	sum, err := a.auctionService.AddToVariant(id, request.Delta)
	if err != nil {
		status := http.StatusBadRequest
		if !errors.Is(err, auction.ErrSumBelowZero) {
			status = http.StatusNotFound
		}

		ctx.AbortWithStatusJSON(status, responseError{Message: err.Error()})

		return
	}

	ctx.JSON(http.StatusOK, apiV1AuctionAddSumResponse{Sum: sum})
}
