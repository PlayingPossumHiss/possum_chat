package widget_bottom_text

import (
	"fmt"
	"math"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/PlayingPossumHiss/possum_chat/internal/entity"
)

type UseCase struct {
	configStorage        ConfigStorage
	screenTitle          ScreenTitle
	auctionService       AuctionService
	currentVariant       int
	currentVariantChange time.Time
	variantMx            *sync.Mutex
}

func New(
	configStorage ConfigStorage,
	screenTitle ScreenTitle,
	auctionService AuctionService,
) *UseCase {
	return &UseCase{
		configStorage:  configStorage,
		screenTitle:    screenTitle,
		auctionService: auctionService,
		currentVariant: 0,
		variantMx:      &sync.Mutex{},
	}
}

func (uc *UseCase) Text() string {
	userTitle := uc.screenTitle.GetMessage()
	if userTitle != "" {
		return userTitle
	}

	if !uc.configStorage.Config().Auction.ShowAuctionInWidget {
		return ""
	}

	auctionVariants := uc.auctionService.ListVariants()
	if len(auctionVariants) == 0 {
		return ""
	}

	variant := uc.chooseVariant(auctionVariants)

	var sum int64
	for _, variant := range auctionVariants {
		sum += variant.Sum
	}

	if sum == 0 {
		return ""
	}

	variantName := variant.Name
	lenLimit := 30
	if utf8.RuneCountInString(variantName) > lenLimit {
		variantName = truncateRunes(variantName, lenLimit) + "…"
	}

	return fmt.Sprintf("Аук: (%d%%) %s", 100*variant.Sum/sum, variantName)
}

func (uc *UseCase) chooseVariant(auctionVariants map[int]entity.AuctionVariant) entity.AuctionVariant {
	uc.variantMx.Lock()
	defer uc.variantMx.Unlock()

	currentVariant, has := auctionVariants[uc.currentVariant]
	secondsToChaneVariant := uc.configStorage.Config().Auction.SecondsToSwitchVariantsInWidget
	if time.Since(uc.currentVariantChange).Seconds() <= float64(secondsToChaneVariant) && has {
		return currentVariant
	}

	var nextID = math.MaxInt
	for id := range auctionVariants {
		if id > uc.currentVariant && id < nextID {
			nextID = id
		}
	}
	if nextID == math.MaxInt {
		nextID = 1
	}

	uc.currentVariant = nextID
	uc.currentVariantChange = time.Now()
	return auctionVariants[nextID]
}

func truncateRunes(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) < maxRunes {
		return string(r)
	}

	return string(r[:maxRunes])
}
