package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// apiV1AuctionOutOneVariant выбивает один случайный вариант, в ответе его id.
func (a *Api) apiV1AuctionOutOneVariant(ctx *gin.Context) {
	id := a.auctionService.OutOneVariant()

	ctx.JSON(http.StatusOK, apiV1AuctionIDResponse{ID: id})
}
