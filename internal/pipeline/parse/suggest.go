package parse

// Suggest returns the candidate closest to word (edit distance ≤ 2), or "".
func Suggest(word string, candidates []string) string {
	best, bd := "", 3
	for _, c := range candidates {
		if d := lev(word, c); d < bd && d < len([]rune(word)) {
			best, bd = c, d
		}
	}
	return best
}

func lev(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}
