package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// apiV1AuctionDeleteIncomingVariant удаляет входящий вариант аукциона по uuid из пути.
func (a *Api) apiV1AuctionDeleteIncomingVariant(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, responseError{Message: errAuctionIncomingIDInvalid.Error()})

		return
	}

	a.auctionService.DeleteIncomingVariant(id)

	ctx.JSON(http.StatusOK, nil)
}
