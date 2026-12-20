package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func algorithm() {
	data, _ := os.ReadFile("p4.txt")
	str_data := string(data)

	to_visit := []string{}
	processed := make(map[int]int) // card_idx: count
	cards := []string{}
	for card := range strings.SplitSeq(str_data, "\n") {
		cards = append(cards, card)
		to_visit = append(to_visit, card) // inserting all originals
	}
	for len(to_visit) > 0 {
		card := to_visit[0] // pop first item
		to_visit = to_visit[1:]

		winning_nums := strings.Fields(strings.Split(strings.Split(card, "|")[0], ":")[1])
		set_winning_nums := make(map[string]struct{})
		for _, n := range winning_nums {
			set_winning_nums[n] = struct{}{}
		}
		my_nums := strings.Fields(strings.Split(card, "|")[1])
		card_idx, _ := strconv.Atoi(strings.Fields(strings.Split(strings.Split(card, "|")[0], ":")[0])[1])
		card_idx-- // make it 0-index

		processed[card_idx]++

		matches := 0
		for _, n := range my_nums {
			_, exists := set_winning_nums[n]
			if exists {
				matches++
			}
		}

		if matches > 0 {
			for i := range matches {
				to_visit = append(to_visit, cards[card_idx+i+1])
			}
		}
	}

	result := 0
	for _, p := range processed {
		result += p
	}
	fmt.Printf("Result: %d\n", result)
}

func main() {
	start := time.Now()
	algorithm()
	fmt.Println(time.Since(start))
}
