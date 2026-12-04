package auction

import "math/rand"

type variantScale []variantScaleItem

type variantScaleItem struct {
	id          int
	chanceLevel float64
}

func (s *Service) variantsInRunWithChance() variantScale {
	result := variantScale{}
	var totalSum float64
	for _, variant := range s.variants {
		if variant.IsOut {
			continue
		}

		totalSum += float64(variant.Sum)
	}

	if totalSum == 0 {
		return result
	}

	var currentLevel float64
	for id, variant := range s.variants {
		if variant.Sum == 0 {
			continue
		}

		result = append(result, variantScaleItem{
			id:          id,
			chanceLevel: currentLevel,
		})

		currentLevel += float64(variant.Sum) / totalSum
	}

	return result
}

func (s *Service) variantsInRunWithReversedChance() variantScale {
	result := variantScale{}
	var totalSum float64
	var total float64
	for _, variant := range s.variants {
		if variant.Sum == 0 || variant.IsOut {
			continue
		}

		totalSum += float64(variant.Sum)
		total++
	}

	if totalSum == 0 {
		return result
	}

	var currentLevel float64
	for id, variant := range s.variants {
		if variant.Sum == 0 || variant.IsOut {
			continue
		}

		result = append(result, variantScaleItem{
			id:          id,
			chanceLevel: currentLevel,
		})

		currentLevel += (1 - float64(variant.Sum)/totalSum) / (total - 1)
	}

	return result
}

func (vs variantScale) chooseWinner() int {
	if len(vs) == 0 {
		return 0
	}

	diceRoll := rand.Float64()
	winner := vs[0].id
	for i := 1; i < len(vs); i++ {
		if vs[i].chanceLevel > diceRoll {
			break
		}

		winner = vs[i].id
	}

	return winner
}
