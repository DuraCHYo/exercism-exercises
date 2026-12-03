package anagram

import (
	"strings"
	"sort"
	)

func Detect(subject string, candidates []string) []string {
	result := []string{}
	subjectLower := strings.ToLower(subject)
	subjectSorted := sortedRunes(subjectLower)

	for _, candidate := range candidates {
		candLower := strings.ToLower(candidate)
		if len([]rune(candLower)) != len([]rune(subjectLower)) {
			continue
		}
		if candLower == subjectLower {
			continue
		}
		if sortedRunes(candLower) == subjectSorted {
			result = append(result, candidate)
		}
	}
	return result
}

func sortedRunes(s string) string {
	r := []rune(s)
	sort.Slice(r, func(i, j int) bool { 
		return r[i] < r[j] 
	})
	return string(r)
}
