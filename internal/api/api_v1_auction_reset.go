package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// apiV1AuctionReset сбрасывает аукцион
func (a *Api) apiV1AuctionReset(ctx *gin.Context) {
	a.auctionService.Reset()

	ctx.JSON(http.StatusOK, nil)
}
