package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	file, err := os.Open("./Inputs/input4_1.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	var codes []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
		codes = append(codes, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	sum := 0
	for _, code := range codes {
		sum += altCountLowestInstructions(code)
	}
	fmt.Println(sum)
}

// this one is much better, I like this solution a lot :D, and I like that it works for both cases
func altCountLowestInstructions(barcode string) int {
	for i := 1; i < len(barcode); i++ {
		works := true
		for j := range i {
			if !checkIfRepeatWorks(barcode, j, i) {
				works = false
			}
		}
		if works {
			return i
		}
	}
	return len(barcode)
}

// old solution used for part 1, was way too slow for part 2
func countLowestInstructions(barcode string) int {
	question_count := 0
	used_colors := map[byte]int{}
	for _, v := range barcode {
		if v == '?' {
			question_count++
		} else {
			_, ok := used_colors[byte(v)]
			if ok {
				used_colors[byte(v)]++
			} else {
				used_colors[byte(v)] = 1
			}
		}
	}
	if question_count >= len(barcode)-1 || len(used_colors) == 1 {
		return 1
	}

	fmt.Println(barcode)
	for i := 1; i < len(barcode); i++ {
		fmt.Println("checking lengths of", i)
		all_seq := generateAllSequencesOfLength(used_colors, i, barcode)
		for _, v := range all_seq {
			if checkValidBarcodeSequence(barcode, v) {
				return len(v)
			}
		}
	}
	return len(barcode)
}

func checkIfRepeatWorks(barcode string, start int, step int) bool {
	cur_color := barcode[start]
	for i := start; i < len(barcode); i += step {
		if barcode[i] == '?' {
			continue
		}
		if barcode[i] != cur_color && cur_color == '?' {
			cur_color = barcode[i]
		}
		if barcode[i] != cur_color {
			return false
		}
	}
	return true
}

func generateAllSequencesOfLength(available_options map[byte]int, cur_length int, barcode string) []string {
	if cur_length == 1 {
		if barcode[0] != '?' {
			return []string{string(barcode[0])}
		}
		keys := make([]string, len(available_options))

		i := 0
		for k := range available_options {
			keys[i] = string(k)
			i++
		}
		return keys
	}
	new_list := make([]string, 0)
	starting_list := generateAllSequencesOfLength(available_options, cur_length-1, barcode)
	if barcode[cur_length-1] != '?' {
		for _, v := range starting_list {
			new_list = append(new_list, v+string(barcode[cur_length-1]))
		}
		return new_list
	}
	for k := range available_options {
		for _, v := range starting_list {
			new_list = append(new_list, v+string(k))
		}
	}
	return new_list
}

// Checks to see if a sequence would produce the correct barcode
func checkValidBarcodeSequence(base_barcode string, sequence string) bool {
	for i, v := range base_barcode {
		if v == '?' {
			continue
		}
		if sequence[i%len(sequence)] != byte(v) {
			return false
		}
	}
	return true
}
