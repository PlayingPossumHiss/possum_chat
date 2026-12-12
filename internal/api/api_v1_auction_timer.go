package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// apiV1AuctionTimer отдаёт текущее состояние таймера аукциона.
func (a *Api) apiV1AuctionTimer(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, apiV1AuctionTimerResponse{
		SecondsLeft: a.timer.GetTimerInSeconds(),
		IsRunning:   a.timer.IsRunning(),
	})
}

// apiV1AuctionTimerStart запускает отсчёт.
func (a *Api) apiV1AuctionTimerStart(ctx *gin.Context) {
	a.timer.Start()

	ctx.JSON(http.StatusOK, nil)
}

// apiV1AuctionTimerStop останавливает отсчёт, остаток сохраняется.
func (a *Api) apiV1AuctionTimerStop(ctx *gin.Context) {
	a.timer.Stop()

	ctx.JSON(http.StatusOK, nil)
}

// apiV1AuctionTimerSet устанавливает остаток в секундах (0 — сбросить).
func (a *Api) apiV1AuctionTimerSet(ctx *gin.Context) {
	request := apiV1AuctionTimerSetRequest{}
	if err := ctx.ShouldBindBodyWithJSON(&request); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, responseError{Message: err.Error()})

		return
	}

	if request.Seconds < 0 {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, responseError{Message: errAuctionTimerSecondsNegative.Error()})

		return
	}

	a.timer.SetTimerInSeconds(request.Seconds)

	ctx.JSON(http.StatusOK, nil)
}

// apiV1AuctionTimerAddSeconds прибавляет секунды к остатку (delta может быть отрицательной).
func (a *Api) apiV1AuctionTimerAddSeconds(ctx *gin.Context) {
	request := apiV1AuctionTimerAddSecondsRequest{}
	if err := ctx.ShouldBindBodyWithJSON(&request); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, responseError{Message: err.Error()})

		return
	}

	a.timer.AddSeconds(request.Delta)

	ctx.JSON(http.StatusOK, nil)
}
