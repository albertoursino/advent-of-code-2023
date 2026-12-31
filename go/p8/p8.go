package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func algorithm() {
	data, _ := os.ReadFile("p8.txt")
	str_data := string(data)
	rows := strings.Split(str_data, "\n")

	nodes := make(map[string][2]string)
	var starting_nodes []string
	instructions := strings.ReplaceAll(rows[0], "\r", "")
	for _, row := range rows[2:] {
		source := row[:3]
		left := row[7:10]
		right := row[12:15]
		nodes[source] = [2]string{left, right}
		if source[2] == 'A' {
			starting_nodes = append(starting_nodes, source)
		}
	}

	periods := []int{}

	var nn string
	for _, sn := range starting_nodes {
		actual_node := sn
		steps := 0
		found := false
		for !found {
			for _, i := range instructions {
				steps++
				if i == 'L' {
					nn = nodes[actual_node][0]
				} else {
					nn = nodes[actual_node][1]
				}

				if nn[2] == 'Z' {
					periods = append(periods, steps)
					found = true
					break
				}

				actual_node = nn
			}
		}
	}

	fmt.Println(periods)
	// Calculate the Least Common Multiple with the numbers inside periods
}

func main() {
	start := time.Now()
	algorithm()
	fmt.Println(time.Since(start))
}
