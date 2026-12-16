package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func algorithm() {
	data, _ := os.ReadFile("p2.txt")
	str_data := string(data)
	var pows []int
	for game := range strings.SplitSeq(str_data, "\n") {
		reveals := strings.Split(strings.Split(game, ":")[1], ";")
		max_counts := map[string]int{
			"red":   0,
			"blue":  0,
			"green": 0,
		}
		for _, r := range reveals {
			parts := strings.Fields(strings.ReplaceAll(r, ",", ""))
			for i := 0; i < len(parts); i += 2 {
				n, _ := strconv.Atoi(parts[i])
				color := parts[i+1]
				max_counts[color] = max(max_counts[color], n)
			}
		}
		power := 1
		for _, e := range max_counts {
			power *= e
		}
		pows = append(pows, power)
	}
	sum := 0
	for _, p := range pows {
		sum += p
	}
	fmt.Printf("Result: %d\n", sum)
}

func main() {
	start := time.Now()
	algorithm()
	fmt.Println(time.Since(start))
}
