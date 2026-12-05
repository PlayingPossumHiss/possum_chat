package api

// apiV1AuctionAddSumRequest — тело AddToVariant: на сколько изменить сумму (в копейках, может быть отрицательным).
type apiV1AuctionAddSumRequest struct {
	Delta int64 `json:"delta"`
}

// apiV1AuctionAddSumResponse — новая сумма варианта в копейках.
type apiV1AuctionAddSumResponse struct {
	Sum int64 `json:"sum"`
}
