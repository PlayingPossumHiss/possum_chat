package api

import "errors"

// apiV1AuctionTimerResponse — состояние таймера: остаток в секундах и запущен ли отсчёт.
type apiV1AuctionTimerResponse struct {
	SecondsLeft int64 `json:"seconds_left"`
	IsRunning   bool  `json:"is_running"`
}

// apiV1AuctionTimerSetRequest — тело Set: новый остаток в секундах.
type apiV1AuctionTimerSetRequest struct {
	Seconds int64 `json:"seconds"`
}

// apiV1AuctionTimerAddSecondsRequest — тело AddSeconds: прибавка в секундах.
type apiV1AuctionTimerAddSecondsRequest struct {
	Delta int64 `json:"delta"`
}

var errAuctionTimerSecondsNegative = errors.New("seconds must not be negative")
