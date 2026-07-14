package fizzbuzz

import "fmt"

func RenderFizzBuzzUntil(max int) string {
	output := ""

	for i := 1; i <= max; i++ {
		if i%3 == 0 && i%5 == 0 {
			output += "FizzBuzz\n"
		} else if i%3 == 0 {
			output += "Fizz\n"
		} else if i%5 == 0 {
			output += "Buzz\n"
		} else {
			output += fmt.Sprintf("%d\n", i)
		}
	}

	return output
}
