package mean

func Mean(values []int) float64 {
	var sum float64

	for _, value := range values {
		sum += float64(value)
	}

	return sum / float64(len(values))
}
