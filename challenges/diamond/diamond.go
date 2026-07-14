package diamond

import (
	"fmt"
)

func Diamond(target rune) string {
	output := ""

	spacing := 1
	indent := int(target - 'A')

	for i := 'A'; i <= target; i++ {
		output += createSpaces(indent)

		output += fmt.Sprintf("%c", i)

		if i > 'A' {
			output += createSpaces(spacing)
			output += fmt.Sprintf("%c", i)
			spacing += 2
		}

		output += createSpaces(indent)

		output += "\n"
		indent--
	}

	spacing -= 4
	indent += 2

	for i := target - 1; i >= 'A'; i-- {
		output += createSpaces(indent)
		output += fmt.Sprintf("%c", i)

		if i > 'A' {
			output += createSpaces(spacing)
			output += fmt.Sprintf("%c", i)
			spacing -= 2
		}

		output += createSpaces(indent)

		if i > 'A' {
			output += "\n"
		}

		indent++
	}

	return output
}

func createSpaces(spacing int) string {
	output := ""
	for i := 0; i < spacing; i++ {
		output += " "
	}

	return output
}
