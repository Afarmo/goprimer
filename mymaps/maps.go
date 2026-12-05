package mymaps

func Equal(m1, m2 map[string]int) bool {
	if len(m1) != len(m2) {
		return false
	}

	for key, value := range m1 {
		if val, ok := m2[key]; val != value || !ok {
			return false

		}
	}

	return true
}

func Clone(m map[string]int) map[string]int {
	if m == nil {
		return nil
	}

	var res = make(map[string]int, len(m))
	for key, value := range m {
		res[key] = value
	}

	return res
}

func Clear(m map[string]int) {
	for key := range m {
		delete(m, key)
	}
}
