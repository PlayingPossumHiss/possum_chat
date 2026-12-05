package widget_bottom_text

import (
	"fmt"
	"unicode/utf8"

	"github.com/PlayingPossumHiss/possum_chat/internal/entity"
)

type UseCase struct {
	screenTitle    ScreenTitle
	auctionService AuctionService
}

func New(
	screenTitle ScreenTitle,
	auctionService AuctionService,
) *UseCase {
	return &UseCase{
		screenTitle:    screenTitle,
		auctionService: auctionService,
	}
}

func (uc *UseCase) Text() string {
	userTitle := uc.screenTitle.GetMessage()
	if userTitle != "" {
		return userTitle
	}

	auctionVariants := uc.auctionService.ListVariants()
	if len(auctionVariants) == 0 {
		return ""
	}

	var sum int64
	var topVariant entity.AuctionVariant
	for _, variant := range auctionVariants {
		sum += variant.Sum
		if topVariant.Sum < variant.Sum {
			topVariant = variant
		}
	}

	if sum == 0 {
		return ""
	}

	variantName := topVariant.Name
	lenLimit := 30
	if utf8.RuneCountInString(variantName) > lenLimit {
		variantName = truncateRunes(variantName, lenLimit) + "…"
	}

	return fmt.Sprintf("Топ аука (%d%%): %s", 100*topVariant.Sum/sum, variantName)
}

func truncateRunes(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) < maxRunes {
		return string(r)
	}

	return string(r[:maxRunes])
}
