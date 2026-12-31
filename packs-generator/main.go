package main

import (
	"flag"
	"fmt"
	"math/rand"
	"slices"
)

type CardColor int

const (
	CardColorWhite = iota
	CardColorBlue
	CardColorBlack
	CardColorRed
	CardColorGreen

	CardColorColorless
	CardColorGold
	CardColorLand

	CardColorUnknown
)

func deriveCardColor(card CubeCobraCard) CardColor {
	// First, check ColorCategory at root and use it if it exists
	// This maps to customized color values within CubeCobra
	if card.ColorCategory != nil {
		color := *card.ColorCategory
		switch color {
		case "White":
			return CardColorWhite
		case "Blue":
			return CardColorBlue
		case "Black":
			return CardColorBlack
		case "Red":
			return CardColorRed
		case "Green":
			return CardColorGreen
		case "Colorless":
			return CardColorColorless
		case "Multicolored", "Hybrid":
			return CardColorGold
		case "Lands":
			return CardColorLand
		}
	} else {
		// No root ColorCategory, go off card.Details.ColorCategory
		switch card.Details.ColorCategory {
		case "White":
			return CardColorWhite
		case "Blue":
			return CardColorBlue
		case "Black":
			return CardColorBlack
		case "Red":
			return CardColorRed
		case "Green":
			return CardColorGreen
		case "Colorless":
			return CardColorColorless
		case "Multicolored", "Hybrid":
			return CardColorGold
		case "Lands":
			return CardColorLand
		}
	}

	return CardColorUnknown
}

func splitCubeIntoColors(cube *CubeCobraCube) map[CardColor][]CubeCobraCard {
	cubeByColor := map[CardColor][]CubeCobraCard{
		CardColorWhite:     make([]CubeCobraCard, 0),
		CardColorBlue:      make([]CubeCobraCard, 0),
		CardColorBlack:     make([]CubeCobraCard, 0),
		CardColorRed:       make([]CubeCobraCard, 0),
		CardColorGreen:     make([]CubeCobraCard, 0),
		CardColorColorless: make([]CubeCobraCard, 0),
		CardColorGold:      make([]CubeCobraCard, 0),
		CardColorLand:      make([]CubeCobraCard, 0),
	}

	for _, card := range cube.Cards.Mainboard {
		cardColor := deriveCardColor(card)
		if cardColor != CardColorUnknown {
			cubeByColor[cardColor] = append(cubeByColor[cardColor], card)
		}
	}

	return cubeByColor
}

func pickRandomCard(cardList []CubeCobraCard) (CubeCobraCard, []CubeCobraCard) {
	cardIdx := rand.Intn(len(cardList))
	card := cardList[cardIdx]
	newCardList := slices.Delete(cardList, cardIdx, cardIdx+1)
	return card, newCardList
}

func generatePacks(cube *CubeCobraCube, packCount int) [][]CubeCobraCard {
	packs := make([][]CubeCobraCard, 0)

	cubeByColor := splitCubeIntoColors(cube)
	packIdx := 0
	// Fill seeded slots first
	for packIdx < packCount {
		pack := make([]CubeCobraCard, 0)

		// 2 white cards
		whiteCards := cubeByColor[CardColorWhite]
		var whiteCard1, whiteCard2 CubeCobraCard
		whiteCard1, whiteCards = pickRandomCard(whiteCards)
		whiteCard2, whiteCards = pickRandomCard(whiteCards)
		pack = append(pack, whiteCard1, whiteCard2)
		cubeByColor[CardColorWhite] = whiteCards

		// 2 blue cards
		blueCards := cubeByColor[CardColorBlue]
		var blueCard1, blueCard2 CubeCobraCard
		blueCard1, blueCards = pickRandomCard(blueCards)
		blueCard2, blueCards = pickRandomCard(blueCards)
		pack = append(pack, blueCard1, blueCard2)
		cubeByColor[CardColorBlue] = blueCards

		// 2 black cards
		blackCards := cubeByColor[CardColorBlack]
		var blackCard1, blackCard2 CubeCobraCard
		blackCard1, blackCards = pickRandomCard(blackCards)
		blackCard2, blackCards = pickRandomCard(blackCards)
		pack = append(pack, blackCard1, blackCard2)
		cubeByColor[CardColorBlack] = blackCards

		// 2 red cards
		redCards := cubeByColor[CardColorRed]
		var redCard1, redCard2 CubeCobraCard
		redCard1, redCards = pickRandomCard(redCards)
		redCard2, redCards = pickRandomCard(redCards)
		pack = append(pack, redCard1, redCard2)
		cubeByColor[CardColorRed] = redCards

		// 2 green cards
		greenCards := cubeByColor[CardColorGreen]
		var greenCard1, greenCard2 CubeCobraCard
		greenCard1, greenCards = pickRandomCard(greenCards)
		greenCard2, greenCards = pickRandomCard(greenCards)
		pack = append(pack, greenCard1, greenCard2)
		cubeByColor[CardColorGreen] = greenCards

		// 1 land card
		landCards := cubeByColor[CardColorLand]
		var landCard CubeCobraCard
		landCard, landCards = pickRandomCard(landCards)
		pack = append(pack, landCard)
		cubeByColor[CardColorLand] = landCards

		// 1 multicolor card
		goldCards := cubeByColor[CardColorGold]
		var goldCard CubeCobraCard
		goldCard, goldCards = pickRandomCard(goldCards)
		pack = append(pack, goldCard)
		cubeByColor[CardColorGold] = goldCards

		packs = append(packs, pack)
		packIdx = packIdx + 1
	}

	// Fill rest of slots with leftovers
	leftoverCards := make([]CubeCobraCard, 0)
	leftoverCards = append(leftoverCards, cubeByColor[CardColorWhite]...)
	leftoverCards = append(leftoverCards, cubeByColor[CardColorBlue]...)
	leftoverCards = append(leftoverCards, cubeByColor[CardColorBlack]...)
	leftoverCards = append(leftoverCards, cubeByColor[CardColorRed]...)
	leftoverCards = append(leftoverCards, cubeByColor[CardColorGreen]...)
	leftoverCards = append(leftoverCards, cubeByColor[CardColorColorless]...)
	leftoverCards = append(leftoverCards, cubeByColor[CardColorGold]...)
	leftoverCards = append(leftoverCards, cubeByColor[CardColorLand]...)
	packIdx = 0
	for packIdx < packCount {
		pack := packs[packIdx]

		var card1, card2, card3 CubeCobraCard
		card1, leftoverCards = pickRandomCard(leftoverCards)
		card2, leftoverCards = pickRandomCard(leftoverCards)
		card3, leftoverCards = pickRandomCard(leftoverCards)

		pack = append(pack, card1, card2, card3)
		packs[packIdx] = pack
		packIdx = packIdx + 1
	}
	return packs
}

func main() {
	var cubeID string
	var packCount int
	flag.StringVar(&cubeID, "cubeID", "", "CubeCobra ID of cube to generate packs for")
	flag.IntVar(&packCount, "packCount", 24, "number of packs to generate")

	flag.Parse()

	if cubeID == "" {
		panic(fmt.Errorf("cubeID is required"))
	}

	cube, err := GetCube(cubeID)
	if err != nil {
		panic(fmt.Errorf("error getting cube: %s", err))
	}

	packs := generatePacks(cube, packCount)

	// Print packs in format for Draftmancer, which is a single card name per line and a newline between each pack
	for packIdx, pack := range packs {
		for _, card := range pack {
			fmt.Println(card.Details.Name)
		}
		if packIdx < (packCount - 1) {
			fmt.Println()
		}
	}
}
