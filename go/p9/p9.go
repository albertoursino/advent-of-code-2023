package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func algorithm() {
	data, _ := os.ReadFile("p9.txt")
	str_data := string(data)
	rows := strings.Split(str_data, "\n")

	result := 0
	for _, row := range rows {
		var sequences [][]int
		sequences = append(sequences)

		// Converting the original sequence into a list of ints
		original_seq_str := strings.Fields(row)
		var original_seq []int
		for _, e := range original_seq_str {
			x, _ := strconv.Atoi(e)
			original_seq = append(original_seq, x)
		}

		sequences = append(sequences, original_seq)

		all_zeros := false
		// Building sequences
		for !all_zeros {
			latest_seq := sequences[len(sequences)-1]
			var new_seq []int
			all_zeros = true
			x := latest_seq[0]
			for i := range latest_seq {
				if i == len(latest_seq)-1 {
					break
				}
				y := latest_seq[i+1]
				diff := y - x
				if diff != 0 {
					all_zeros = false
				}
				new_seq = append(new_seq, diff)
				x = y
			}
			sequences = append(sequences, new_seq)
		}

		// Calculating the result
		var prev_num int
		for i, _ := range sequences {
			// Starting from the last sequence (made of zeros) and going up
			x := sequences[len(sequences)-1-i][0] - prev_num
			prev_num = x
		}
		result += prev_num
	}

	fmt.Println(result)
}

func main() {
	start := time.Now()
	algorithm()
	fmt.Println(time.Since(start))
}
