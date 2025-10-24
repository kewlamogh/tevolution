package main

import (
	"fmt"
	"math/rand"
	"os"
	"slices"
	"time"
)

var generation int

// Edit this
// -------
var target = []rune("co0🎉") // any unicode string 
var people = []Individual{ // starting population
	{Runes: []rune("abcd")},
	{Runes: []rune("wxyz")},
	{Runes: []rune("lmno")},
	{Runes: []rune("qrst")},
}
// -------

func main() {
	target = []rune(os.Args[1])

	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Population died.")
		}
	}()

	var survivability float64
	events := map[string]float64{
		"typocalypse":       0.2,
		"glyphquake":        0.15,
		"emojifire":         0.175,
		"harvest!":          1.45,
		"lorem ipsum death": 0.25,
		"ascii attack":      0.364,
		"none":              0.4,
	}

	event_keys := make([]string, 0, len(events))
	for k := range events {
		event_keys = append(event_keys, k)
	}

	for {
		generation++

		event := rand.Intn(len(event_keys) * 2)
		event_name := "none"
		if len(event_keys) > event {
			event_name = event_keys[event]
			survivability = events[event_name]
			fmt.Println("EVENT:", event_name)
		} else {
			survivability = events["none"]
		}

		slices.SortFunc(people, func(a, b Individual) int {
			if a.Fitness() > b.Fitness() {
				return -1
			} else if a.Fitness() < b.Fitness() {
				return 1
			}
			return 0
		})

		if len(people) > 50 && event_name != "harvest!" {
			people = people[:int(float64(len(people))*survivability)]
		}

		fmt.Printf("Generation: %v, highest fitness: %v, lowest fitness: %v, pop.: %v\n", generation, people[0].Fitness(), people[len(people)-1].Fitness(), len(people))

		var newGen []Individual
		for i, counter := len(people)-1, 0; i >= 0; i-- {
			if people[i].Text() == string(target) {
				fmt.Println("YAYAY target reached in generation", generation)

				return
			}

			if people[i].Age > 2 {
				continue
			}

			people[i].Age++

			// New(&newGen, people[i])
			newGen = append(newGen, people[i])
			if counter%2 == 0 && i > 0 {
				numKids := rand.Intn(8)

				if survivability > 1 { // reprod increase
					numKids = rand.Intn(int(float64(numKids)*survivability) + 1)
				}

				for range numKids {
					child := people[i].Reproduce(people[i-1])
					// New(&newGen, child)
					newGen = append(newGen, child)
				}
			}

			counter++
		}

		people = newGen
		time.Sleep(10 * time.Millisecond)
	}
}
