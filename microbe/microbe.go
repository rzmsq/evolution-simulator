package microbe

import (
	"evolution/consts"
	"math"
	"math/rand"
)

type Microbe struct {
	ID     int
	X, Y   int
	Energy int
}

func (m *Microbe) Move() {
	m.X = m.X + generateNumber(m.Energy)
	m.Y = m.Y + generateNumber(m.Energy)
	if m.X < 0 {
		m.X = 1
	}
	if m.Y < 0 {
		m.Y = 1
	}
	if m.X >= consts.MAXWIDTH {
		m.X = consts.MAXWIDTH - 1
	}
	if m.Y >= consts.MAXHEIGHT {
		m.Y = consts.MAXHEIGHT - 1
	}
	m.Energy -= 2
}

// Generating a number from [-3;3] taking into account
// the energy coefficient
func generateNumber(energy int) int {

	numbers := []int{-3, -2, -1, 0, 1, 2, 3}

	weights := make([]float64, len(numbers))
	for i, num := range numbers {
		weights[i] = 1.0 + (100.0-float64(energy))/100.0*math.Abs(float64(num))
	}

	totalWeight := 0.0
	for _, w := range weights {
		totalWeight += w
	}

	r := rand.Float64() * totalWeight

	currentWeight := 0.0
	for i, w := range weights {
		currentWeight += w
		if r < currentWeight {
			return numbers[i]
		}
	}

	return 0
}
