package auction_test

import (
	"sync"
	"testing"

	"github.com/PlayingPossumHiss/possum_chat/internal/entity"
	"github.com/PlayingPossumHiss/possum_chat/internal/service/auction"
)

func TestGetStatus(t *testing.T) {
	src := []entity.AuctionVariant{
		{
			Name: "changed",
			Sum:  50000,
		},
		{
			Name: "gruz 200",
			Sum:  20000,
		},
		{
			Name: "strem on PH",
			Sum:  17000,
		},
		{
			Name: "prove P = NP",
			Sum:  13000,
		},
	}

	wg := &sync.WaitGroup{}
	wg.Add(2)

	go func() {
		defer wg.Done()
		checkSimple(t, src)
	}()
	go func() {
		defer wg.Done()
		checkOut(t, src)
	}()
	wg.Wait()

	t.Fail()
}

func checkSimple(t *testing.T, src []entity.AuctionVariant) {
	result := map[string]float64{}
	for i := 0; i < 10_000_000; i++ {
		a := auction.New()
		for _, variant := range src {
			a.AddVariant(variant)
		}
		winner := a.ChooseWinner()
		result[a.ListVariants()[winner].Name] += 1.0 / 10_000_000.0
	}

	t.Log("simple ", result)
}

func checkOut(t *testing.T, src []entity.AuctionVariant) {
	result := map[string]float64{}
	for i := 0; i < 10_000_000; i++ {
		a := auction.New()
		for _, variant := range src {
			a.AddVariant(variant)
		}
		for range len(src) - 1 {
			a.OutOneVariant()
		}
		variants := a.ListVariants()
		for _, resultVariant := range variants {
			if !resultVariant.IsOut {
				result[resultVariant.Name] += 1.0 / 10_000_000.0
				break
			}
		}
	}

	t.Log("reversed ", result)
}
