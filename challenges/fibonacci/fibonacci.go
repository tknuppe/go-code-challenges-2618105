package fibonacci

func Fibonacci(n int) int {
	number := 1
	oldNumber := 0
	prevNumber := 0

	// Die 12. Fibonacci Zahl ist eigentlich die 89, denn nach moderner Schreibweise wird die 0
	// vorangestellt (F 0 = 0). Daher rechne ich eine Zahl weiter und beginne bei 0 an zu zählen
	// Man kann sich sicher streiten, ob man bei 0 oder 1 anfängt die Stellen zu zählen.
	n++

	if n <= 1 {
		return 0
	} else if n == 2 {
		return 1
	}

	// weiterhin interessieren mich alle bisherigen Zqhlen nicht, daher merke ich nur die vorherige,
	// da ich diese zur Berechnung benötige.
	for i := 3; i <= n; i++ {
		oldNumber = number
		number += prevNumber
		prevNumber = oldNumber
	}

	return number
}
