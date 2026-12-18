package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Point struct {
	i, j int
}

// Return the number if the there's a symbol in the neighborhood, otherwise 0
func check_num(n int, start_p, end_p Point, grid map[Point]string, width, height int) int {
	row_idx := start_p.i
	if start_p.j > 0 { // check to the left
		left_value := grid[Point{row_idx, start_p.j - 1}]
		if left_value != "." {
			return n
		}
	}
	if end_p.j < width-1 { // check to the right
		right_value := grid[Point{row_idx, end_p.j + 1}]
		if right_value != "." {
			return n
		}
	}
	k_min := max(0, start_p.j-1)
	k_max := min(width-1, end_p.j+1)
	if row_idx != 0 { // check above numbers
		for k := k_min; k <= k_max; k++ {
			up_value := grid[Point{row_idx - 1, k}]
			if up_value != "." {
				return n
			}
		}
	}
	if row_idx != height-1 { // check below numbers
		for k := k_min; k <= k_max; k++ {
			below_value := grid[Point{row_idx + 1, k}]
			if below_value != "." {
				return n
			}
		}
	}
	return 0
}

func algorithm() {
	data, _ := os.ReadFile("p3.txt")
	str_data := string(data)

	grid := make(map[Point]string)

	height := 0
	width := 0
	for i, row := range strings.Split(str_data, "\n") {
		width = 0
		for j, e := range strings.Split(row, "") {
			grid[Point{i, j}] = e
			width++
		}
		height++
	}
	sum := 0
	for i := range height {
		num_to_eval := ""
		start_idx := -1
		end_idx := -1
		for j := range width {
			e := grid[Point{i, j}]
			if string(e)[0] >= '0' && string(e)[0] <= '9' {
				num_to_eval += string(e)
				if start_idx == -1 {
					start_idx = j
				}
			} else {
				if num_to_eval != "" {
					end_idx = j - 1
					n, _ := strconv.Atoi(num_to_eval)
					sum += check_num(n, Point{i, start_idx}, Point{i, end_idx}, grid, width, height)
					start_idx = -1
					end_idx = -1
					num_to_eval = ""
				}
			}
			if j == width-1 && num_to_eval != "" { // numbers that end at the right edge
				end_idx = j
				n, _ := strconv.Atoi(num_to_eval)
				sum += check_num(n, Point{i, start_idx}, Point{i, end_idx}, grid, width, height)
			}
		}
	}

	fmt.Printf("Result: %d\n", sum)
}

func main() {
	start := time.Now()
	algorithm()
	fmt.Println(time.Since(start))
}
