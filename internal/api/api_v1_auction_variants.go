package api

import (
	"maps"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
)

// apiV1AuctionVariants возвращает список вариантов аукциона.
// Сервис отдаёт map[int]AuctionVariant, в ответе это массив,
// где ключ map добавлен в поле id; сортировка по id.
func (a *Api) apiV1AuctionVariants(ctx *gin.Context) {
	variants := a.auctionService.ListVariants()

	resp := make([]auctionVariantResponse, 0, len(variants))
	for _, id := range slices.Sorted(maps.Keys(variants)) {
		variant := variants[id]
		resp = append(resp, auctionVariantResponse{
			ID:    id,
			Name:  variant.Name,
			Sum:   variant.Sum,
			IsOut: variant.IsOut,
		})
	}

	ctx.JSON(http.StatusOK, resp)
}
