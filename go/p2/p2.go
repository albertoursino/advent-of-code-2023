package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// 12 red cubes, 13 green cubes, and 14 blue cubes

var LIMITS = map[string]int{
	"red":   12,
	"green": 13,
	"blue":  14,
}

func algorithm() {
	data, _ := os.ReadFile("p2.txt")
	str_data := string(data)
	var possible_games []int
	for game := range strings.SplitSeq(str_data, "\n") {
		// getting game ID
		splits := strings.Split(game, ":")
		game_id, _ := strconv.Atoi(strings.Split(splits[0], " ")[1])
		// getting reveals
		reveals := strings.Split(splits[1], ";")
		valid := true
		for _, r := range reveals {
			x := strings.Split(strings.Trim(strings.ReplaceAll(r, ",", ""), " "), " ")
			for i := 0; i < len(x); i += 2 {
				n, _ := strconv.Atoi(x[i])
				color := x[i+1]
				l, exists := LIMITS[color]
				if exists {
					if l < n {
						valid = false
						break
					}
				}
			}
			if !valid {
				break
			}
		}
		if valid {
			possible_games = append(possible_games, game_id)
		}
	}
	sum := 0
	for _, id := range possible_games {
		sum += id
	}
	fmt.Printf("Result: %d\n", sum)
}

func main() {
	start := time.Now()
	algorithm()
	fmt.Println(time.Since(start))
}
