package csvparser

import (
	"encoding/csv"
	"log"
	"os"
	"strconv"
)

func Parse(filename string) map[int]string {
	winners := make(map[int]string)

	file, err := os.Open(filename)
	if err != nil {
		log.Printf("Error while opening file %v", filename)
		return nil
	}

	reader := csv.NewReader(file)
	reader.Comma = ','
	line := 1

	for {
		record, err := reader.Read()
		if err != nil {
			if err.Error() != "EOF" {
				log.Printf("Error reading line %d: %v", line, err)
			}
			break
		}

		if len(record) < 2 {
			log.Printf("Error in line %d: invalid record length", line)
			continue
		}

		year, err := strconv.Atoi(record[0])
		if err != nil {
			log.Printf("Error in line %d: %v", line, err)
			continue
		}

		if winners[year] == "" {
			winners[year] = record[1]
		} else {
			winners[year] = winners[year] + "," + record[1]
		}

		line++
	}

	return winners
}
