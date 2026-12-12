package api

import (
	"time"

	"github.com/PlayingPossumHiss/possum_chat/internal/entity"
	"github.com/google/uuid"
)

type GetStyleUC interface {
	GetCustomStyle() string
	GetMainStyle() (string, error)
}

type ScreenTitle interface {
	SetMessage(src string)
	GetMessage() string
}

type Voter interface {
	ElectionResult() []entity.VoteResult
	Vote(vote int, user string, source entity.Source)
	StartElection(variants []string)
	StopElection()
}

type ListMessagesUC interface {
	ListMessages(forLast *time.Duration) []entity.Message
}

type OnlineGetter interface {
	GetOnline() map[entity.Source]int64
}

type AuctionService interface {
	ListVariants() map[int]entity.AuctionVariant
	ListIncomingVariants() map[uuid.UUID]entity.AuctionVariant
	AddVariant(variant entity.AuctionVariant)
	AddIncomingVariant(variant entity.AuctionVariant) uuid.UUID
	DeleteVariant(id int)
	DeleteIncomingVariant(id uuid.UUID)
	AddIncomingToVariant(
		incomingID uuid.UUID,
		toVariant int,
	)
	OutOneVariant() int
	ChooseWinner() int
	ResetOuts()
	AddToVariant(id int, delta int64) (int64, error)
	RenameVariant(id int, name string) error
	Reset()
}

type Timer interface {
	SetTimerInSeconds(seconds int64)
	GetTimerInSeconds() int64
	ResetTimer()
	AddSeconds(seconds int64)
	Start()
	Stop()
	IsRunning() bool
}

type BottomTextWidgetUC interface {
	Text() string
}
