package wordcountreader

import (
	"os"
	"strings"
)

type FileContentInfo struct {
	Words                     int
	Characters                int
	CharactersExcludingSpaces int
}

func ReadFileContent(filename string) FileContentInfo {
	content, err := os.ReadFile(filename)
	if err != nil {
		return FileContentInfo{}
	}

	trimmedContent := strings.TrimSpace(string(content))

	removedLinefeeds := strings.ReplaceAll(trimmedContent, "\n", "")
	numberOfCharacters := len(removedLinefeeds)

	linefeedsToSpaces := strings.ReplaceAll(trimmedContent, "\n", " ")
	numberOfWords := len(strings.Split(linefeedsToSpaces, " "))

	removedSpaces := strings.ReplaceAll(linefeedsToSpaces, " ", "")
	numberOfCharactersExcludingSpaces := len(removedSpaces)

	fileInfo := FileContentInfo{
		Words:                     numberOfWords,
		Characters:                numberOfCharacters,
		CharactersExcludingSpaces: numberOfCharactersExcludingSpaces,
	}

	return fileInfo
}
