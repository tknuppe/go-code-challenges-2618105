package wordwrapper

import (
	"strings"
)

func Wrap(text string, length int) string {
	wrappedText := ""
	lineWidth := 0

	for _, word := range strings.Split(text, " ") {
		if lineWidth+len(word) > length {
			wrappedText += "\n"
			lineWidth = 0
		} else if lineWidth > 0 {
			wrappedText += " "
			lineWidth += 1
		}

		wrappedText += word
		lineWidth += len(word)
	}

	return wrappedText
}
