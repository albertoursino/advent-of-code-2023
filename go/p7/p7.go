package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

func is_five_of_a_kind(cards string) bool {
	jc := strings.Count(cards, "J")
	if jc == 4 || jc == 5 {
		return true
	} else {
		cards_without_jollies := strings.ReplaceAll(cards, "J", "")
		if strings.Count(cards_without_jollies, string(cards_without_jollies[0]))+jc == 5 {
			return true
		}
	}
	return false
}

func is_four_of_a_kind(cards string) bool {
	jc := strings.Count(cards, "J")
	if jc == 3 {
		return true
	} else {
		s := strings.ReplaceAll(cards, "J", "")
		if strings.Count(s, string(s[0]))+jc == 4 {
			return true
		} else if strings.Count(s, string(s[1]))+jc == 4 {
			return true
		}
	}
	return false
}

func is_full_house(cards string) bool {
	jc := strings.Count(cards, "J")
	cards_without_jollies := strings.ReplaceAll(cards, "J", "")
	letters := make(map[rune]int)

	for _, e := range cards_without_jollies {
		letters[e] = strings.Count(cards_without_jollies, string(e))
	}

	s := ""
	for _, value := range letters {
		s += strconv.Itoa(value)
	}

	if jc == 0 {
		if len(letters) == 2 && (s == "23" || s == "32") {
			return true
		}
	} else if jc == 1 { // AAKKJ, AAAKJ
		if len(letters) == 2 && (s == "22" || s == "31" || s == "13") {
			return true
		}
	} else if jc == 2 { // AAKJJ, AAAJJ
		if len(letters) == 2 && (s == "21" || s == "12" || s == "3") {
			return true
		}
	}
	return false
}

func is_three_of_a_kind(cards string) bool {
	jc := strings.Count(cards, "J")
	cards_without_jollies := strings.ReplaceAll(cards, "J", "")
	letters := make(map[rune]int)

	for _, e := range cards_without_jollies {
		letters[e] = strings.Count(cards_without_jollies, string(e))
	}

	s := ""
	for _, value := range letters {
		s += strconv.Itoa(value)
	}
	if jc == 0 {
		if len(letters) == 3 && strings.Count(s, "3") == 1 {
			return true
		}
	} else if jc == 1 {
		if len(letters) == 3 && strings.Count(s, "2") == 1 {
			return true
		}
	} else if jc == 2 && len(letters) == 3 { // 3JKJ4 -> 3K4
		return true
	}
	return false
}

func is_two_pair(cards string) bool {
	letters := make(map[rune]int)
	for _, e := range cards {
		letters[e] = strings.Count(cards, string(e))
	}
	s := ""
	for _, value := range letters {
		s += strconv.Itoa(value)
	}
	if len(letters) == 3 && strings.Count(s, "2") == 2 {
		return true
	}
	return false
}

func is_one_pair(cards string) bool {
	for _, e := range cards {
		if strings.Count(cards, string(e)) == 2 {
			return true
		}
	}
	if strings.Count(cards, "J") == 1 {
		return true
	}
	return false
}

func order_hands(hands []string, idx int) []string {
	var ordered_hands [13][]string
	for _, h := range hands {
		cards := strings.Split(h, " ")[0]
		if string(cards[idx]) == "A" {
			ordered_hands[0] = append(ordered_hands[0], h)
		} else if string(cards[idx]) == "K" {
			ordered_hands[1] = append(ordered_hands[1], h)
		} else if string(cards[idx]) == "Q" {
			ordered_hands[2] = append(ordered_hands[2], h)
		} else if string(cards[idx]) == "T" {
			ordered_hands[3] = append(ordered_hands[3], h)
		} else {
			n, _ := strconv.Atoi(string(cards[idx]))
			ordered_hands[12-n+1] = append(ordered_hands[12-n+1], h)
		}
	}
	var merged_lists [13][]string
	for i, list := range ordered_hands {
		if len(list) == 0 {
			continue
		}
		if len(list) == 1 {
			merged_lists[i] = append(merged_lists[i], list...)
			continue
		}
		merged_lists[i] = append(merged_lists[i], order_hands(list, idx+1)...)
	}
	return slices.Concat(merged_lists[:]...)
}

func algorithm() {
	data, _ := os.ReadFile("p7.txt")
	str_data := string(data)

	var ordered_hands [7][]string

	hands := strings.Split(strings.ReplaceAll(str_data, "\r", ""), "\n")
	for _, hand := range hands {
		cards := strings.Split(hand, " ")[0]
		if is_five_of_a_kind(cards) {
			ordered_hands[0] = append(ordered_hands[0], hand)
		} else if is_four_of_a_kind(cards) {
			ordered_hands[1] = append(ordered_hands[1], hand)
		} else if is_full_house(cards) {
			ordered_hands[2] = append(ordered_hands[2], hand)
		} else if is_three_of_a_kind(cards) {
			ordered_hands[3] = append(ordered_hands[3], hand)
		} else if is_two_pair(cards) {
			ordered_hands[4] = append(ordered_hands[4], hand)
		} else if is_one_pair(cards) {
			ordered_hands[5] = append(ordered_hands[5], hand)
		} else {
			ordered_hands[6] = append(ordered_hands[6], hand)
		}
	}

	for i, list := range ordered_hands {
		for j, cards := range list {
			ordered_hands[i][j] = strings.ReplaceAll(cards, "J", "1")
		}
	}

	result := 0
	idx := len(hands)
	for _, list := range ordered_hands {
		ordered_list := order_hands(list, 0)
		for _, hand := range ordered_list {
			value, _ := strconv.Atoi(strings.Split(hand, " ")[1])
			result += value * idx
			idx--
		}
	}

	fmt.Println(result)
}

func main() {
	start := time.Now()
	algorithm()
	// fmt.Println(is_three_of_a_kind("3JKJ4"))
	fmt.Println(time.Since(start))
}
