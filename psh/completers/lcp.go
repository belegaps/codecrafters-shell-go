package completers

func LongestCommonPrefix(lines [][]rune) int {
	if len(lines) == 0 {
		return 0
	}

	if len(lines) > 1 {
		for i, ch := range lines[0] {
			for _, line := range lines[1:] {
				if line[i] != ch {
					return i
				}
			}
		}
	}

	return len(lines[0])
}
