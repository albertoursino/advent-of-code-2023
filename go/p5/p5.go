package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

func algorithm() {
	data, _ := os.ReadFile("p5.txt")
	str_data := string(data)

	var seeds_line []string
	ranges := [][][3]int{}
	lines := strings.Split(strings.ReplaceAll(str_data, "\r", ""), "\n")
	i := 0
	for i < len(lines) {
		line := lines[i]
		if line == "" {
			i++
			continue
		} else if strings.Contains(line, "seeds") {
			seeds_line = strings.Fields(strings.Split(line, ":")[1])
		} else if strings.Contains(line, "map") {
			current_ranges := [][3]int{}
			for i < len(lines)-1 {
				i++
				new_line := lines[i]
				if new_line == "" {
					break
				}
				fields := strings.Fields(new_line)
				var row [3]int
				for i, e := range fields {
					e, _ := strconv.Atoi(e)
					row[i] = e
				}
				current_ranges = append(current_ranges, row)
			}
			ranges = append(ranges, current_ranges)
		}
		i++
	}

	lowest_loc := math.MaxInt
	j := 0
	for j < len(seeds_line)-1 {
		fmt.Printf("Gathering seeds from pair %d...\n", j/2)
		starting_seed, _ := strconv.Atoi(seeds_line[j])
		total_seeds, _ := strconv.Atoi(seeds_line[j+1])
		const bar_width = 30
		processed, last_percent := 0, -1
		for k := starting_seed; k < starting_seed+total_seeds; k++ {
			latest_mapping := k
			for _, r := range ranges {
				for _, tuple := range r {
					dest_range, source_range, range_len := tuple[0], tuple[1], tuple[2]
					if latest_mapping >= source_range && latest_mapping <= source_range+range_len {
						offset := latest_mapping - source_range
						latest_mapping = dest_range + offset
						break
					}
				}
			}
			if latest_mapping < lowest_loc {
				lowest_loc = latest_mapping
			}

			processed++
			percent := int(int64(processed) * 100 / int64(total_seeds))
			if percent != last_percent {
				filled := percent * bar_width / 100
				fmt.Fprintf(os.Stderr, "\rProcessing seeds [%s%s] %3d%% (%d/%d)",
					strings.Repeat("#", filled), strings.Repeat("-", bar_width-filled), percent,
					processed, total_seeds)
				last_percent = percent
			}
		}
		if processed > 0 {
			fmt.Fprintln(os.Stderr)
		}
		j += 2
	}

	fmt.Println(lowest_loc)
}

func main() {
	start := time.Now()
	algorithm()
	fmt.Println(time.Since(start))
}
