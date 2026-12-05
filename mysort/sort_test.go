package mysort

import (
	"math"
	"slices"
	"sort"
	"testing"
)

func TestInts(t *testing.T) {
	tests := []struct {
		Name  string
		Value []int
	}{
		{"Nil", nil},
		{"Empty", []int{}},
		{"Single Element", []int{1}},
		{"Already Sorted", []int{1, 2, 3, 4, 5}},
		{"Reverse Sorted", []int{5, 4, 3, 2, 1}},
		{"Duplicates", []int{5, 5, 4, 4, 3, 3, 2, 2, 1, 1}},
		{"Negative Numbers", []int{-10, 7, -30, 0, -99, 43, -4, -34}},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			got := tt.Value
			want := slices.Clone(tt.Value)

			Ints(got)
			sort.Ints(want)

			if (got == nil) != (tt.Value == nil) {
				t.Errorf("Ints() changed nilness")
			}

			if !slices.Equal(got, want) {
				t.Errorf("Ints() = %v; want %v", got, want)
			}
		})
	}
}

func TestFloat64s(t *testing.T) {
	tests := []struct {
		Name  string
		Value []float64
	}{
		{"Nil", nil},
		{"Empty", []float64{}},
		{"Single Element", []float64{1.00}},
		{"Already Sorted", []float64{1.00, 2.00, 3.00, 4.00, 5.00}},
		{"Reverse Sorted", []float64{5.00, 4.00, 3.00, 2.00, 1.00}},
		{"Duplicates", []float64{5.37, 5.37, 4.21, 4.21, 3.93, 3.93, 2.83, 2.83, 1.99, 1.99}},
		{"Negative Numbers", []float64{-10.21, 7.13, -30.13, 0, -99.12, 43.03, -4.39, -34.31}},
		{"NaN's And Numbers", []float64{1, math.NaN(), 0, math.NaN(), -43}},
		{"Infinity", []float64{math.Inf(1), 0, math.Inf(-1)}},
		{"Decimals Numbers", []float64{1.93, 1.62, 1.54, 1.43, 1.04}},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			got := tt.Value
			want := slices.Clone(tt.Value)

			Float64s(got)
			sort.Float64s(want)

			if (got == nil) != (tt.Value == nil) {
				t.Errorf("Float64s() changed nilness")
			}

			if len(got) != len(want) {
				t.Fatalf("Mismatched lenghts: got %d; want %d", len(got), len(want))
			}

			for i := range got {
				if got[i] != want[i] && !(math.IsNaN(got[i]) && math.IsNaN(want[i])) {
					t.Errorf("Float64s() = %v; want %v", got, want)
					break
				}
			}
		})
	}
}

type StringSlice []string

func (x StringSlice) Len() int {
	return len(x)
}

func (x StringSlice) Less(i, j int) bool {
	return len(x[i]) < len(x[j])
}

func (x StringSlice) Swap(i, j int) {
	x[i], x[j] = x[j], x[i]
}

func TestSortCustomType(t *testing.T) {
	tests := []struct {
		Name  string
		Value StringSlice
		Want  StringSlice
	}{
		{"Empty", StringSlice{}, StringSlice{}},
		{"Single Element", StringSlice{"Vesper"}, StringSlice{"Vesper"}},
		{"Different Lengths", StringSlice{"Vesper", "Famas", "Hemlock", "MSMC", "VMP"},
			StringSlice{"VMP", "MSMC", "Famas", "Vesper", "Hemlock"}},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			got := slices.Clone(tt.Value)

			Sort(got)

			if !slices.Equal(got, tt.Want) {
				t.Errorf("Sort() = %v; want %v", got, tt.Want)
			}

		})
	}

}
