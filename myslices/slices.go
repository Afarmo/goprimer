package myslices

func IntsEqual(s1, s2 []int) bool {
	if s1 == nil && s2 == nil || len(s1) == 0 && len(s2) == 0 {
		return true
	}
	if len(s1) != len(s2) {
		return false
	}
	for i := range len(s1) {
		if s1[i] != s2[i] {
			return false
		}
	}
	return true
}

func IntsClone(s []int) []int {
	if s == nil {
		return nil
	}

	var res = make([]int, len(s))
	copy(res, s)

	return res
}

func IntsInsert(s []int, i int, v []int) ([]int, bool) {
	if i < 0 || i > len(s) {
		return nil, false
	}

	if len(v) == 0 || s == nil {
		return s, true
	}

	s = append(s, make([]int, len(v))...)

	// Shift s[i:len(s)-len(v)] to the right by len(v)
	copy(s[i+len(v):], s[i:len(s)-len(v)])
	copy(s[i:], v)

	return s, true
}

func IntsMax(s []int) (int, bool) {
	if len(s) == 0 {
		return 0, false
	}

	var max = s[0]
	for i := range s {
		if s[i] > max {
			max = s[i]
		}
	}

	return max, true
}

func IntsDeleteFunc(s []int, del func(int) bool) []int {
	if len(s) == 0 {
		return s
	}

	var index int
	for _, v := range s {
		if !del(v) {
			s[index] = v
			index++
		}
	}

	clear(s[index:])
	return s[:index]
}

func IntsFilter(s []int, keep func(int) bool) []int {
	if len(s) == 0 {
		return []int{}
	}

	var res = make([]int, 0, len(s))
	for _, v := range s {
		if keep(v) {
			res = append(res, v)
		}
	}

	return res
}

func IntsMap(s []int, f func(int) int) []int {
	if len(s) == 0 {
		return []int{}
	}

	var res = make([]int, len(s))
	for i, v := range s {
		res[i] = f(v)
	}

	return res
}
