package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (a *Api) apiV1CommandMessageGet(ctx *gin.Context) {
	request := apiV1CommandMessageRequest{
		Text: a.screenTitle.GetMessage(),
	}

	ctx.JSON(http.StatusOK, request)
}
