package mymaps

import (
	"maps"
	"testing"
)

func TestEqual(t *testing.T) {
	tests := []struct {
		Name string
		V1   map[string]int
		V2   map[string]int
	}{
		{"Nil Maps", nil, nil},
		{"Empty Maps", map[string]int{}, map[string]int{}},
		{"Different Lenghts", map[string]int{"A": 1}, map[string]int{"A": 1, "B": 2}},
		{"Same Key Value Pairs", map[string]int{"A": 1, "B": 2, "C": 3}, map[string]int{"A": 1, "B": 2, "C": 3}},
		{"Different Values", map[string]int{"A": 1, "B": 2, "C": 3}, map[string]int{"A": 3, "B": 2, "C": 1}},
		{"Different Keys", map[string]int{"A": 1}, map[string]int{"B": 1}},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			got := Equal(tt.V1, tt.V2)
			want := maps.Equal(tt.V1, tt.V2)

			if got != want {
				t.Errorf("Equal() = %t; want %t", got, want)
			}
		})
	}
}

func TestClone(t *testing.T) {
	tests := []struct {
		Name  string
		Value map[string]int
	}{
		{"Nil Map", nil},
		{"Empty Map", map[string]int{}},
		{"Clone Values", map[string]int{"1": 1, "2": 2, "3": 3, "4": 4, "5": 5}},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			got := Clone(tt.Value)
			want := maps.Clone(tt.Value)

			if len(tt.Value) != len(got) {
				t.Errorf("Different lenghts: got %d; want %d", len(got), len(tt.Value))
			}

			if (got == nil) != (tt.Value == nil) {
				t.Errorf("Clone() nilness mismatch: got %t; want %t", got == nil, tt.Value == nil)
			}

			if !maps.Equal(got, want) {
				t.Errorf("Equal() = %v; want %v", got, want)
			}
		})
	}
}

func TestCloneShallowCopy(t *testing.T) {
	original := map[string]int{"1": 1, "2": 2, "3": 3}
	want := maps.Clone(original)
	res := Clone(original)

	res["1"] = 99

	if original["1"] != 1 {
		t.Errorf("Equal() modified original: %#v; want %#v", original, want)
	}
}

func TestClear(t *testing.T) {
	tests := []struct {
		Name  string
		Value map[string]int
	}{
		{"Nil Map", nil},
		{"Empty Map", map[string]int{}},
		{"Clear Values", map[string]int{"1": 1, "2": 2, "3": 3, "4": 4, "5": 5}},
		{"Single Value", map[string]int{"A": 1}},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			Clear(tt.Value)
			if !maps.Equal(tt.Value, map[string]int{}) {
				t.Errorf("Clear() didn't delete all key/value pairs")
			}
		})
	}
}

func TestClearSharedMap(t *testing.T) {
	original := map[string]int{"A": 1, "B": 2, "C": 3}
	shared := original

	Clear(original)

	if len(shared) != 0 {
		t.Errorf("Clear() did not clear shared map: got %#v", shared)
	}
}
