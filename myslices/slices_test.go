package myslices

import (
	"math"
	"slices"
	"testing"
)

func TestIntsEqual(t *testing.T) {
	tests := []struct {
		Name string
		V1   []int
		V2   []int
	}{
		{"Nil Slices", nil, nil},
		{"Empty Slices", []int{}, []int{}},
		{"Nil And Empty Slices", nil, []int{}},
		{"Identical Values", []int{1, 2, 3}, []int{1, 2, 3}},
		{"Negative Values", []int{-1, -2, -3}, []int{-1, -2, -3}},
		{"Single Value", []int{99}, []int{99}},
		{"Reversed Elements", []int{3, 2, 1}, []int{1, 2, 3}},
		{"Different Length", []int{1, 2, 3}, []int{1, 2}},
		{"Different Values", []int{1, 2, 3}, []int{1, 2, 4}},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			got := IntsEqual(tt.V1, tt.V2)
			want := slices.Equal(tt.V1, tt.V2)
			if got != want {
				t.Errorf("IntsEqual() = %t; want %t", got, want)
			}
		})
	}
}

func TestIntsClone(t *testing.T) {
	tests := []struct {
		Name  string
		Value []int
	}{
		{"Nil Slice", nil},
		{"Empty Slice", []int{}},
		{"Single Value", []int{99}},
		{"Multiple Values", []int{99, 100, 101}},
		{"Multiple Negative Values", []int{-99, -100, -101}},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			got := IntsClone(tt.Value)
			want := slices.Clone(tt.Value)

			if (got == nil) != (tt.Value == nil) {
				t.Errorf("Nilness mismatch: got nil = %t; want nil = %t", got == nil, tt.Value == nil)
			}

			if !slices.Equal(got, want) {
				t.Errorf("IntsClone() = %v; want %v", got, want)
			}
		})
	}
}

func TestIntsCloneShallowCopy(t *testing.T) {
	original := []int{1, 2, 3}
	clone := IntsClone(original)

	clone[0] = 99

	if original[0] != 1 {
		t.Errorf("IntsClone modified original: %v; want [1, 2, 3]", original)
	}
}

func TestIntsInsert(t *testing.T) {
	tests := []struct {
		Name   string
		V1     []int
		Index  int
		V2     []int
		Want   []int
		WantOk bool
	}{
		{"Nil Slices", nil, 0, nil, nil, true},
		{"Empty Slices", []int{}, 0, []int{}, []int{}, true},
		{"Negative Index", []int{}, -10, []int{}, nil, false},
		{"Large Index", []int{1, 2, 3, 4, 5}, 100, []int{1, 2, 3, 4, 5}, nil, false},
		{"Insert After Last Element", []int{0, 1, 2, 3, 4}, 5, []int{5, 6, 7, 8, 9}, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, true},
		{"Insert In The Middle", []int{0, 1, 2, 4, 5}, 3, []int{3}, []int{0, 1, 2, 3, 4, 5}, true},
		{"Insert Negative Values", []int{0, 1, 2, 4, 5}, 3, []int{-10, -20, 30}, []int{0, 1, 2, -10, -20, 30, 4, 5}, true},
		{"Insert Into Empty Slices", []int{}, 0, []int{100, 200, 300}, []int{100, 200, 300}, true},
		{"Insert Nil", []int{0, 1, 2, 4, 5}, 0, nil, []int{0, 1, 2, 4, 5}, true},
		{"Insert Into Nil Slice", nil, 0, []int{1, 2, 4}, []int{1, 2, 4}, true},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			got, ok := IntsInsert(tt.V1, tt.Index, tt.V2)

			if (got == nil) != (tt.Want == nil) {
				t.Errorf("IntsInsert() nilness not preserved")
			}

			if !slices.Equal(got, tt.Want) || ok != tt.WantOk {
				t.Errorf("IntsInsert() = %v, %t; want %v, %t", got, ok, tt.Want, tt.WantOk)
			}
		})
	}
}

func TestIntsMax(t *testing.T) {
	tests := []struct {
		Name   string
		Value  []int
		Want   int
		WantOk bool
	}{
		{"Nil Slice", nil, 0, false},
		{"Empty Slice", []int{}, 0, false},
		{"Negative Value", []int{-100, 0, 1}, 1, true},
		{"Single Value", []int{99}, 99, true},
		{"Positive Values", []int{100, 200, 300}, 300, true},
		{"Negative Values", []int{-300, -200, -100}, -100, true},
		{"Equal Values", []int{404, 404, 404}, 404, true},
		{"Max At Beginning", []int{500, 1, 2}, 500, true},
		{"Max At Last", []int{1, 2, 500}, 500, true},
		{"Min Int", []int{math.MinInt, math.MinInt + 1}, math.MinInt + 1, true},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			got, ok := IntsMax(tt.Value)
			if got != tt.Want || ok != tt.WantOk {
				t.Errorf("IntsMax() = %d, %t; want %d, %t", got, ok, tt.Want, tt.WantOk)
			}
		})
	}
}

func TestIntsDeleteFunc(t *testing.T) {
	tests := []struct {
		Name    string
		Value   []int
		DelFunc func(int) bool
	}{
		{"Nil Slice", nil, func(int) bool { return true }},
		{"Empty Slice", []int{}, func(int) bool { return true }},
		{"Remove Even", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20}, func(v int) bool { return v%2 == 0 }},
		{"Remove Odd", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20}, func(v int) bool { return v%2 != 0 }},
		{"Remove Nothing", []int{1, 2, 3}, func(int) bool { return false }},
		{"Remove Everything", []int{1, 2, 3}, func(int) bool { return true }},
		{"Remove First", []int{1, 2, 3}, func(v int) bool { return v == 1 }},
		{"Remove Middle", []int{1, 2, 3}, func(v int) bool { return v == 2 }},
		{"Remove Last", []int{1, 2, 3}, func(v int) bool { return v == 3 }},
		{"Remove Duplicates", []int{1, 2, 2, 2, 2, 2, 2, 3}, func(v int) bool { return v == 2 }},
		{"Consecutive Removals", []int{1, 2, 3, 4, 5}, func(v int) bool { return v >= 2 && v <= 4 }},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			gotValue := slices.Clone(tt.Value)
			wantValue := slices.Clone(tt.Value)

			got := IntsDeleteFunc(gotValue, tt.DelFunc)
			want := slices.DeleteFunc(wantValue, tt.DelFunc)
			if !slices.Equal(got, want) {
				t.Errorf("IntsDeleteFunc() = %v; want %v", got, want)
			}
		})
	}
}

func TestIntsDeleteFuncZeroingElements(t *testing.T) {
	test := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 0}

	got := IntsDeleteFunc(test, func(v int) bool { return v%2 == 0 })

	want := []int{1, 3, 5, 7, 9}

	if !slices.Equal(got, want) {
		t.Fatalf("IntsDeleteFunc() = %v; want %v", got, want)
	}

	if !slices.Equal(test[len(got):], []int{0, 0, 0, 0, 0}) {
		t.Errorf("Elements Not Zeroing = %v, want [0, 0, 0, 0, 0]", test[len(got):])
	}
}

func TestIntsFilter(t *testing.T) {
	tests := []struct {
		Name     string
		Value    []int
		KeepFunc func(int) bool
		Want     []int
	}{
		{"Nil Slice", nil, func(int) bool { return true }, []int{}},
		{"Empty Slice", []int{}, func(int) bool { return true }, []int{}},
		{"Keep Nothing", []int{1, 2, 3, 4, 5}, func(int) bool { return false }, []int{}},
		{"Keep Everything", []int{1, 2, 3, 4, 5}, func(int) bool { return true }, []int{1, 2, 3, 4, 5}},
		{"Keep Even", []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, func(v int) bool { return v%2 == 0 }, []int{0, 2, 4, 6, 8}},
		{"Keep Odd", []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, func(v int) bool { return v%2 != 0 }, []int{1, 3, 5, 7, 9}},
		{"Keep Positives", []int{-9, -8, -7, -6, -5, -4, -3, -2, -1, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, func(v int) bool { return v >= 0 }, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}},
		{"Keep Negatives", []int{-9, -8, -7, -6, -5, -4, -3, -2, -1, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, func(v int) bool { return v < 0 }, []int{-9, -8, -7, -6, -5, -4, -3, -2, -1}},
		{"Keep Duplicates", []int{1, 2, 3, 4, 4, 4, 4, 4, 5}, func(v int) bool { return v == 4 }, []int{4, 4, 4, 4, 4}},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			got := IntsFilter(tt.Value, tt.KeepFunc)

			if got == nil {
				t.Errorf("IntsFilter() returned nil: want non-nil empty slice")
			}

			if !slices.Equal(got, tt.Want) {
				t.Errorf("IntsFilter() = %v; want %v", got, tt.Want)
			}
		})
	}
}

func TestIntsFilterDeepCopy(t *testing.T) {
	original := []int{1, 2, 3}

	res := IntsFilter(original, func(int) bool { return true })

	res[0] = 99

	if original[0] != 1 {
		t.Errorf("IntsFilter() modified original: %v; want [1, 2, 3]", original)
	}
}

func TestIntsMap(t *testing.T) {
	tests := []struct {
		Name  string
		Value []int
		Func  func(int) int
		Want  []int
	}{
		{"Nil Slice", nil, func(v int) int { return v * 2 }, []int{}},
		{"Empty Slice", []int{}, func(v int) int { return v * 2 }, []int{}},
		{"Keep Identical", []int{1, 2, 3}, func(v int) int { return v }, []int{1, 2, 3}},
		{"Negative Values", []int{-30, -20, -10}, func(v int) int { return v * 2 }, []int{-60, -40, -20}},
		{"Zeros", []int{0, 0, 0}, func(v int) int { return v + 10 }, []int{10, 10, 10}},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			got := IntsMap(tt.Value, tt.Func)
			if !slices.Equal(got, tt.Want) {
				t.Errorf("IntsMap() = %v; want %v", got, tt.Want)
			}
		})
	}
}

func TestIntsMapDeepCopy(t *testing.T) {
	original := []int{1, 2, 3}

	_ = IntsMap(original, func(v int) int { return v * 10 })

	if original[0] != 1 {
		t.Errorf("IntsMap() modified original: %v; want [1, 2, 3]", original)
	}
}
