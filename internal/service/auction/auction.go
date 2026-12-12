package auction

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strconv"
	"strings"
	"sync"

	"github.com/PlayingPossumHiss/possum_chat/internal/entity"
	"github.com/PlayingPossumHiss/possum_chat/internal/service/logger"
	"github.com/google/uuid"
)

var (
	// ErrVariantNotFound — вариант с таким id не существует.
	ErrVariantNotFound = errors.New("auction variant not found")
	// ErrSumBelowZero — операция уведёт сумму варианта ниже нуля.
	ErrSumBelowZero = errors.New("auction variant sum cannot go below zero")
)

type Service struct {
	variants           map[int]entity.AuctionVariant
	mxVariants         *sync.RWMutex
	incomingVariants   map[uuid.UUID]entity.AuctionVariant
	mxIncomingVariants *sync.RWMutex
	maxID              int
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

	if s.tryHandleAsVoteForExisted(message) {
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

func (s *Service) Reset() {
	s.mxVariants.Lock()
	defer s.mxVariants.Unlock()
	s.mxIncomingVariants.Lock()
	defer s.mxIncomingVariants.Unlock()

	s.variants = map[int]entity.AuctionVariant{}
	s.incomingVariants = map[uuid.UUID]entity.AuctionVariant{}
	s.maxID = 0
}

// пробуем обработать как голосование за существующий
func (s *Service) tryHandleAsVoteForExisted(message entity.Message) bool {
	var voteRaw string
	for _, messageElement := range message.Content {
		if messageElement.Type == entity.MessageContentItemTypeText {
			voteRaw = messageElement.Value
			break
		}
	}

	if voteRaw == "" {
		return false
	}

	voteRaw = strings.TrimSpace(strings.Trim(voteRaw, "#№"))
	vote, err := strconv.Atoi(voteRaw)
	if err != nil {
		return false
	}

	s.mxVariants.Lock()
	defer s.mxVariants.Unlock()
	variant, ok := s.variants[vote]
	if !ok {
		return false
	}
	variant.Sum += *message.Sum
	s.variants[vote] = variant

	return true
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
	s.mxVariants.RLock()
	defer s.mxVariants.RUnlock()
	return maps.Clone(s.variants)
}

func (s *Service) ListIncomingVariants() map[uuid.UUID]entity.AuctionVariant {
	s.mxIncomingVariants.RLock()
	defer s.mxIncomingVariants.RUnlock()
	return maps.Clone(s.incomingVariants)
}

func (s *Service) AddVariant(variant entity.AuctionVariant) {
	s.mxVariants.Lock()
	defer s.mxVariants.Unlock()
	s.variants[s.maxID+1] = variant
	s.maxID++
}

// AddToVariant прибавляет delta к сумме варианта (delta может быть отрицательной — уменьшение).
// Сумма не может уйти ниже нуля: если variant.Sum + delta < 0, ничего не меняется.
func (s *Service) AddToVariant(id int, delta int64) (int64, error) {
	s.mxVariants.Lock()
	defer s.mxVariants.Unlock()

	variant, ok := s.variants[id]
	if !ok {
		return 0, fmt.Errorf("%w: %d", ErrVariantNotFound, id)
	}

	if variant.Sum+delta < 0 {
		return variant.Sum, fmt.Errorf("%w: %d, current %d, delta %d", ErrSumBelowZero, id, variant.Sum, delta)
	}

	variant.Sum += delta
	s.variants[id] = variant

	return variant.Sum, nil
}

// RenameVariant задаёт новое имя варианта.
func (s *Service) RenameVariant(id int, name string) error {
	s.mxVariants.Lock()
	defer s.mxVariants.Unlock()

	variant, ok := s.variants[id]
	if !ok {
		return fmt.Errorf("%w: %d", ErrVariantNotFound, id)
	}

	variant.Name = name
	s.variants[id] = variant

	return nil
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
