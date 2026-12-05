package api

import "errors"

var (
	errAuctionVariantNameEmpty   = errors.New("name must be not empty")
	errAuctionVariantSumNegative = errors.New("sum must be greater than or equal to 0")
	errAuctionVariantIDInvalid   = errors.New("variant id must be a positive integer")
	errAuctionIncomingIDInvalid  = errors.New("incoming variant id must be a valid uuid")
	errAuctionToVariantInvalid   = errors.New("to_variant must be an existing variant id or 0 to add as a new one")
)
