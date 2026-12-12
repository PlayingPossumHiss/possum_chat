package widget_bottom_text

import "github.com/PlayingPossumHiss/possum_chat/internal/entity"

type ScreenTitle interface {
	GetMessage() string
}

type AuctionService interface {
	ListVariants() map[int]entity.AuctionVariant
}

type ConfigStorage interface {
	Config() entity.Config
}

type Timer interface {
	GetTimerInSeconds() int64
}
