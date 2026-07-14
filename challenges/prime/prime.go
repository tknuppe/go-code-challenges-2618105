package prime

func FindPrimeNumbersInInterval(start, end int) []int {
	var primeNumbers []int
	isPrime := true
	for i := start; i <= end; i++ {
		isPrime = true
		if i == 1 || i > 2 && i%2 == 0 {
			continue
		}
		for j := i / 3; j > 1; j-- {
			if i%j == 0 {
				isPrime = false
				break
			}
		}
		if isPrime {
			primeNumbers = append(primeNumbers, i)
		}
	}

	return primeNumbers
}
