package api

import "github.com/google/uuid"

// Общие структуры запросов/ответов для хендлеров аукциона.

// auctionVariantResponse — элемент списка ListVariants, ключ map добавлен как id.
type auctionVariantResponse struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Sum   int64  `json:"sum"`
	IsOut bool   `json:"is_out"`
}

// auctionIncomingVariantResponse — элемент списка ListIncomingVariants, ключ map добавлен как id.
type auctionIncomingVariantResponse struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Sum   int64     `json:"sum"`
	IsOut bool      `json:"is_out"`
}

// apiV1AuctionVariantRequest — тело AddVariant / AddIncomingVariant.
type apiV1AuctionVariantRequest struct {
	Name string `json:"name"`
	Sum  int64  `json:"sum"`
}

// apiV1AuctionIDResponse — ответ OutOneVariant / ChooseWinner (id варианта).
type apiV1AuctionIDResponse struct {
	ID int `json:"id"`
}

// apiV1AuctionIncomingIDResponse — ответ AddIncomingVariant (id созданного входящего).
type apiV1AuctionIncomingIDResponse struct {
	ID uuid.UUID `json:"id"`
}
