package tevolution

import (
	"math"
	"math/rand"
)

type Individual struct {
	text  string
	Runes []rune

	fitness         float64
	fitnessAssigned bool

	// Death at 2
	Age int
}

func (i Individual) Text() string {
	if i.text == "" {
		i.text = string(i.Runes)
	}

	return i.text
}

func (i Individual) Fitness() float64 {
	if !i.fitnessAssigned {
		var avg float64

		for i, r := range i.Runes {
			var score, char, targetChar float64

			char = float64(r)
			targetChar = float64(target[i])

			if char == targetChar {
				score = 1114112.0
			} else {
				score = 1114112.0 - math.Abs(targetChar-char)
			}

			avg += score
		}

		avg /= float64(len(i.Runes))
		avg /= 100

		i.fitness = avg
		i.fitnessAssigned = true
	}

	return i.fitness
}

// to be called on only one parent
func (p1 Individual) Reproduce(partner Individual) (child Individual) {
	for i, gene := range p1.Runes {
		roll := rand.Float64()
		mutation := rand.Float64() > 0.8
		var chosen rune

		if roll > 0.5 {
			chosen = gene
		} else {
			chosen = partner.Runes[i]
		}

		if mutation {
			// mutation time!
			delta := rand.Int31n(2500)
		
			var sign rune = 1
			if rand.Float64() > 0.5 {
				sign = -1
			}
			chosen += delta * sign
		}

		child.Runes = append(child.Runes, chosen)
	}

	return
}

func New(slice *[]Individual, ind Individual) {
	if len(*slice) == 0 || (*slice)[len(*slice) - 1].Fitness() > ind.Fitness() {
		*slice = append(*slice, ind)
	}

	fitness := ind.Fitness()

	for i, v := range *slice {
		if fitness > v.Fitness() {
			*slice = append((*slice)[:i],
				append([]Individual{ind},
					(*slice)[i:]...,
				)...,
			)

			return
		}
	}

	*slice = append(*slice, ind)
}
