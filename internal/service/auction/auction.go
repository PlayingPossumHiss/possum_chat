package auction

import (
	"context"
	"fmt"
	"maps"
	"strings"
	"sync"

	"github.com/PlayingPossumHiss/possum_chat/internal/entity"
	"github.com/PlayingPossumHiss/possum_chat/internal/service/logger"
	"github.com/google/uuid"
)

type Service struct {
	variants           map[int]entity.AuctionVariant
	mxVariants         *sync.RWMutex
	incomingVariants   map[uuid.UUID]entity.AuctionVariant
	mxIncomingVariants *sync.RWMutex
}

func New() *Service {
	return &Service{
		variants:           map[int]entity.AuctionVariant{},
		incomingVariants:   map[uuid.UUID]entity.AuctionVariant{},
		mxVariants:         &sync.RWMutex{},
		mxIncomingVariants: &sync.RWMutex{},
	}
}

func (s *Service) Handle(_ context.Context, message entity.Message) error {
	if message.Sum == nil {
		return nil
	}

	var nameSubstrings []string
	for _, messageElement := range message.Content {
		if messageElement.Type != entity.MessageContentItemTypeText {
			continue
		}
		nameSubstrings = append(nameSubstrings, messageElement.Value)
	}

	s.mxIncomingVariants.Lock()
	defer s.mxIncomingVariants.Unlock()

	s.incomingVariants[uuid.New()] = entity.AuctionVariant{
		Name: strings.Join(nameSubstrings, " "),
		Sum:  *message.Sum * 100,
	}

	return nil
}

func (s *Service) ResetOuts() {
	s.mxVariants.Lock()
	defer s.mxVariants.Unlock()

	for id, variant := range s.variants {
		variant.IsOut = false
		s.variants[id] = variant
	}
}

func (s *Service) OutOneVariant() int {
	s.mxVariants.Lock()
	defer s.mxVariants.Unlock()

	looser := s.variantsInRunWithReversedChance().chooseWinner()
	looserVariant := s.variants[looser]
	looserVariant.IsOut = true
	s.variants[looser] = looserVariant
	return looser
}

func (s *Service) ChooseWinner() int {
	s.mxVariants.Lock()
	defer s.mxVariants.Unlock()

	return s.variantsInRunWithChance().chooseWinner()
}

func (s *Service) ListVariants() map[int]entity.AuctionVariant {
	s.mxVariants.Lock()
	defer s.mxVariants.Unlock()
	return maps.Clone(s.variants)
}

func (s *Service) ListIncomingVariants() map[uuid.UUID]entity.AuctionVariant {
	s.mxIncomingVariants.Lock()
	defer s.mxIncomingVariants.Unlock()
	return maps.Clone(s.incomingVariants)
}

func (s *Service) AddVariant(variant entity.AuctionVariant) {
	s.mxVariants.Lock()
	defer s.mxVariants.Unlock()
	s.variants[len(s.variants)+1] = variant
}

// AddIncomingVariant добавляет входящий вариант и возвращает его id.
func (s *Service) AddIncomingVariant(variant entity.AuctionVariant) uuid.UUID {
	s.mxIncomingVariants.Lock()
	defer s.mxIncomingVariants.Unlock()
	id := uuid.New()
	s.incomingVariants[id] = variant

	return id
}

func (s *Service) DeleteVariant(id int) {
	s.mxVariants.Lock()
	defer s.mxVariants.Unlock()
	delete(s.variants, id)
}

func (s *Service) DeleteIncomingVariant(id uuid.UUID) {
	s.mxIncomingVariants.Lock()
	defer s.mxIncomingVariants.Unlock()
	delete(s.incomingVariants, id)
}

func (s *Service) AddIncomingToVariant(
	incomingID uuid.UUID,
	toVariant int,
) {
	s.mxVariants.Lock()
	defer s.mxVariants.Unlock()
	s.mxIncomingVariants.Lock()
	defer s.mxIncomingVariants.Unlock()

	incomingVariant, ok := s.incomingVariants[incomingID]
	if !ok {
		logger.Warn(fmt.Sprintf("try to get incoming auction variant with unknown id: %s", incomingID.String()))
		return
	}

	// если 0, то просто добавление
	if toVariant <= 0 {
		s.variants[len(s.variants)+1] = incomingVariant
		delete(s.incomingVariants, incomingID)

		return
	}

	variant, ok := s.variants[toVariant]
	if !ok {
		return
	}

	variant.Sum += incomingVariant.Sum
	s.variants[toVariant] = variant
	delete(s.incomingVariants, incomingID)
}
