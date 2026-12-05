package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// apiV1AuctionResetOuts снимает флаг «выбыл» со всех вариантов аукциона.
func (a *Api) apiV1AuctionResetOuts(ctx *gin.Context) {
	a.auctionService.ResetOuts()

	ctx.JSON(http.StatusOK, nil)
}
