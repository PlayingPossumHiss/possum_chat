package auction_test

import (
	"math"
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

	checkSimple(t, src)
	checkOut(t, src)
}

func checkSimple(t *testing.T, src []entity.AuctionVariant) {
	result := map[string]float64{}
	wg := &sync.WaitGroup{}
	mx := &sync.Mutex{}
	wg.Add(1_000_000)
	for i := 0; i < 1_000_000; i++ {
		go func() {
			defer wg.Done()
			a := auction.New()
			for _, variant := range src {
				a.AddVariant(variant)
			}
			winner := a.ChooseWinner()
			mx.Lock()
			result[a.ListVariants()[winner].Name] += 1.0 / 1_000_000.0
			mx.Unlock()
		}()
	}
	wg.Wait()

	t.Log("simple ", result)
	checkReult(t, src, result)
}

func checkOut(t *testing.T, src []entity.AuctionVariant) {
	result := map[string]float64{}
	wg := &sync.WaitGroup{}
	mx := &sync.Mutex{}
	wg.Add(1_000_000)
	for i := 0; i < 1_000_000; i++ {
		go func() {
			defer wg.Done()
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
					mx.Lock()
					result[resultVariant.Name] += 1.0 / 1_000_000.0
					mx.Unlock()
					break
				}
			}
		}()
	}
	wg.Wait()

	t.Log("reversed ", result)
	checkReult(t, src, result)
}

func checkReult(t *testing.T, src []entity.AuctionVariant, result map[string]float64) {
	var totalSum int64
	for _, variant := range src {
		totalSum += variant.Sum
	}
	must := make(map[string]float64, len(src))
	for _, variant := range src {
		must[variant.Name] = float64(variant.Sum) / float64(totalSum)
	}

	if len(must) != len(result) {
		t.Fail()
	}

	for key, want := range must {
		got := result[key]
		// О, Омниссия, молю тебя, чтобы этот тест не флакал
		if math.Abs(got-want) > 0.05 {
			t.Fail()
		}
	}
}
