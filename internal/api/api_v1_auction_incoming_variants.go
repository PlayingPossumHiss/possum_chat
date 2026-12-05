package api

import (
	"bytes"
	"maps"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// apiV1AuctionIncomingVariants возвращает список входящих вариантов аукциона.
// Сервис отдаёт map[uuid.UUID]AuctionVariant, в ответе это массив,
// где ключ map добавлен в поле id; сортировка по id.
func (a *Api) apiV1AuctionIncomingVariants(ctx *gin.Context) {
	variants := a.auctionService.ListIncomingVariants()

	resp := make([]auctionIncomingVariantResponse, 0, len(variants))
	for _, id := range slices.SortedFunc(maps.Keys(variants), func(a, b uuid.UUID) int {
		return bytes.Compare(a[:], b[:])
	}) {
		variant := variants[id]
		resp = append(resp, auctionIncomingVariantResponse{
			ID:    id,
			Name:  variant.Name,
			Sum:   variant.Sum,
			IsOut: variant.IsOut,
		})
	}

	ctx.JSON(http.StatusOK, resp)
}
