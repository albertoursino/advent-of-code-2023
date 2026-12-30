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

	steps := 0
	end := false
	for !end {
		for _, i := range instructions {
			next_nodes := []string{}
			steps++
			fmt.Printf("\rSteps: %d", steps)
			count := 0
			for _, sn := range starting_nodes {
				if i == 'L' {
					next_nodes = append(next_nodes, nodes[sn][0])
				} else {
					next_nodes = append(next_nodes, nodes[sn][1])
				}
				if next_nodes[len(next_nodes)-1][2] == 'Z' {
					count++
				}
			}
			if count == len(starting_nodes) {
				fmt.Println(steps)
				end = true
			} else {
				starting_nodes = next_nodes
			}
		}
	}
}

func main() {
	start := time.Now()
	algorithm()
	fmt.Println(time.Since(start))
}
