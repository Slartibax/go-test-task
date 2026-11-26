package main

func intersection(first, second []int) (bool, []int) {
	inFirst := make(map[int]struct{}, len(first))
	for _, value := range first {
		inFirst[value] = struct{}{}
	}

	seen := make(map[int]struct{})
	result := make([]int, 0)
	for _, value := range second {
		if _, found := inFirst[value]; !found {
			continue
		}
		if _, found := seen[value]; found {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}

	return len(result) > 0, result
}
