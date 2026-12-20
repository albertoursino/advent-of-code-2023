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

	cards := []string{}
	for card := range strings.SplitSeq(str_data, "\n") {
		cards = append(cards, card)
	}

	to_visit := []int{}
	matches := make(map[int]int)
	for _, card := range cards { // pre compute matches for each card
		winning_nums := strings.Fields(strings.Split(strings.Split(card, "|")[0], ":")[1])
		set_winning_nums := make(map[string]struct{})
		for _, n := range winning_nums {
			set_winning_nums[n] = struct{}{}
		}
		my_nums := strings.Fields(strings.Split(card, "|")[1])
		card_idx, _ := strconv.Atoi(strings.Fields(strings.Split(strings.Split(card, "|")[0], ":")[0])[1])
		card_idx-- // make it 0-index
		m := 0
		for _, n := range my_nums {
			_, exists := set_winning_nums[n]
			if exists {
				m++
			}
		}
		matches[card_idx] = m
		to_visit = append(to_visit, card_idx)
	}

	result := len(cards)

	for len(to_visit) > 0 {
		card_idx := to_visit[0] // pop first item
		to_visit = to_visit[1:]

		m := matches[card_idx]

		if m > 0 {
			for i := range m {
				to_visit = append(to_visit, card_idx+i+1)
				result += 1
			}
		}
	}

	fmt.Printf("Result: %d\n", result)
}

func main() {
	start := time.Now()
	algorithm()
	fmt.Println(time.Since(start))
}
