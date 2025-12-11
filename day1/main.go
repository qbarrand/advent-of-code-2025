package main

import (
	"bufio"
	"log"
	"os"
	"strconv"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	var (
		dial       int64 = 50
		zero_times       = 0
		i                = 1
	)

	for scanner.Scan() {
		line := scanner.Text()

		if line == "" {
			continue
		}

		direction := line[0]

		shift, err := strconv.ParseInt(line[1:], 10, 64)
		if err != nil {
			log.Fatalf("Line %d: could not parse number: %v", i, err)
		}

		switch direction {
		case 'L':
			dial -= shift
		case 'R':
			dial += shift
		}

		dial %= 100

		if dial < 0 {
			dial = 100 + dial
		}

		log.Printf("Line %d: %s: dial is now at %d", i, line, dial)

		if dial == 0 {
			zero_times++
		}

		i++
	}

	log.Printf("Zeroed the dial %d times", zero_times)
}
