package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/PlayingPossumHiss/possum_chat/internal/service/auction"
	"github.com/gin-gonic/gin"
)

// apiV1AuctionRename переименовывает вариант. Пустое имя → 400, неизвестный id → 404.
func (a *Api) apiV1AuctionRename(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil || id <= 0 {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, responseError{Message: errAuctionVariantIDInvalid.Error()})

		return
	}

	request := apiV1AuctionRenameRequest{}
	if err := ctx.ShouldBindBodyWithJSON(&request); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, responseError{Message: err.Error()})

		return
	}

	request.Name = strings.TrimSpace(request.Name)
	if request.Name == "" {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, responseError{Message: errAuctionVariantNameEmpty.Error()})

		return
	}

	if err := a.auctionService.RenameVariant(id, request.Name); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, auction.ErrVariantNotFound) {
			status = http.StatusNotFound
		}

		ctx.AbortWithStatusJSON(status, responseError{Message: err.Error()})

		return
	}

	ctx.JSON(http.StatusOK, nil)
}
