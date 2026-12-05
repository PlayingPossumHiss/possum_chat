package api

import "github.com/google/uuid"

// apiV1AuctionIncomingToVariantRequest — тело AddIncomingToVariant.
// ToVariant <= 0 означает «добавить входящий как новый вариант».
type apiV1AuctionIncomingToVariantRequest struct {
	IncomingID uuid.UUID `json:"incoming_id"`
	ToVariant  int       `json:"to_variant"`
}
