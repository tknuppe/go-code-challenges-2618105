package happynumbers

import (
	"strconv"
)

func IsHappy(n int) bool {
	numberStr := strconv.Itoa(n)

	var result int

	for {
		result, numberStr = CalcHappy(numberStr)

		if result == 1 {
			return true
		} else if result == 4 {
			break
		}
	}

	return false
}

func CalcHappy(numberStr string) (int, string) {
	var result int

	for _, chr := range numberStr {
		digitInt, err := strconv.Atoi(string(chr))

		if err != nil {
			panic("error converting a digit. How did you do that?")
		}

		result += digitInt * digitInt
	}

	newNumberStr := strconv.Itoa(int(result))

	return result, newNumberStr
}
