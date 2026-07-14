package stringcalc

import (
	"strconv"
	"strings"
)

func Add(numbers string) int {
	sum := 0

	splitNumbers := strings.Split(numbers, ",")
	for _, number := range splitNumbers {
		transformedNumber, err := strconv.Atoi(number)

		if err != nil {
			continue
		}

		sum += transformedNumber
	}

	return sum
}
