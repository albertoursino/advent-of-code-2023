package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func next_node(node string, istr rune, nodes map[string][2]string, channel chan string) {
	var nn string
	if istr == 'L' {
		nn = nodes[node][0]
	} else {
		nn = nodes[node][1]
	}
	channel <- nn
}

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
			next_nodes := make([]chan string, len(starting_nodes))
			for e := range starting_nodes {
				next_nodes[e] = make(chan string)
			}
			steps++
			fmt.Printf("\rSteps: %d", steps)
			for k, sn := range starting_nodes {
				go next_node(sn, i, nodes, next_nodes[k])
			}

			for j, e := range next_nodes {
				starting_nodes[j] = <-e
			}

			end = true
			for _, e := range starting_nodes {
				if e[2] != 'Z' {
					end = false
					break
				}
			}
		}
	}
	fmt.Printf("\rSteps: %d", steps)
	fmt.Println()
}

func main() {
	start := time.Now()
	algorithm()
	fmt.Println(time.Since(start))
}
