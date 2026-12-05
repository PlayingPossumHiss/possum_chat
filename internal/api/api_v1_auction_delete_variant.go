package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// apiV1AuctionDeleteVariant удаляет вариант аукциона по id из пути.
func (a *Api) apiV1AuctionDeleteVariant(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil || id <= 0 {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, responseError{Message: errAuctionVariantIDInvalid.Error()})

		return
	}

	a.auctionService.DeleteVariant(id)

	ctx.JSON(http.StatusOK, nil)
}
