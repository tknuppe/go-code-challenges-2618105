package bubblesort

func BubbleSort(sl []int) []int {
	for {
		sorted := true
		for i, pc := range sl {
			if i < len(sl)-1 {
				if pc > sl[i+1] {
					sl[i], sl[i+1] = sl[i+1], sl[i]
					sorted = false
					break
				}
			}
		}
		if sorted {
			break
		}
	}

	return sl
}
