package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

var NUMBERS = map[string]int{
	"one":   1,
	"two":   2,
	"three": 3,
	"four":  4,
	"five":  5,
	"six":   6,
	"seven": 7,
	"eight": 8,
	"nine":  9,
}

func algorithm() {
	data, _ := os.ReadFile("../inputs/p1.txt")
	str_data := string(data)
	var result int
	for b := range strings.SplitSeq(str_data, "\n") {
		l := 0
		r := len(b) - 1
		var ln, rn int
		for l < len(b) {
			n, err := strconv.Atoi(string(b[l]))
			if err == nil {
				ln = n
			} else if l >= 2 { // minimum substring length that represents a number is 3
				for s := range NUMBERS {
					if strings.Contains(b[:l+1], s) {
						ln = NUMBERS[s]
						break
					}
				}
			}
			if ln != 0 {
				break
			}
			l++
		}
		for r >= l {
			n, err := strconv.Atoi(string(b[r]))
			if err == nil {
				rn = n
			} else if len(b)-1-r >= 2 {
				for s := range NUMBERS {
					if strings.Contains(b[r:], s) {
						rn = NUMBERS[s]
						break
					}
				}
			}
			if rn != 0 {
				break
			}
			r--
		}

		value := strconv.Itoa(ln) + strconv.Itoa(rn)
		final_v, _ := strconv.Atoi(value)
		// fmt.Printf("%s: %d\n", b, final_v)
		result += final_v
	}

	fmt.Println(result)
}

func main() {
	start := time.Now()
	algorithm()
	fmt.Printf("Execution time: %s\n", time.Since(start))
}
