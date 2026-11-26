package main

func onlyInFirst(first, second []string) []string {
	excluded := make(map[string]struct{}, len(second))
	for _, value := range second {
		excluded[value] = struct{}{}
	}

	result := make([]string, 0)
	for _, value := range first {
		if _, found := excluded[value]; found {
			continue
		}
		result = append(result, value)
	}

	return result
}
