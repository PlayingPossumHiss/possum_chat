package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// apiV1AuctionChooseWinner выбирает победителя, в ответе его id.
func (a *Api) apiV1AuctionChooseWinner(ctx *gin.Context) {
	id := a.auctionService.ChooseWinner()

	ctx.JSON(http.StatusOK, apiV1AuctionIDResponse{ID: id})
}
