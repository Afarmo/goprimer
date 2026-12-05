package mysort

type Interface interface {
	Len() int
	Less(i, j int) bool
	Swap(i, j int)
}

func Sort(data Interface) {
	for i := 1; i < data.Len(); i++ {
		for j := 0; j < i; j++ {
			if data.Less(i, j) {
				data.Swap(i, j)
			}
		}
	}
}

type IntSlice []int

func (x IntSlice) Len() int {
	return len(x)
}

func (x IntSlice) Less(i, j int) bool {
	return x[i] < x[j]
}

func (x IntSlice) Swap(i, j int) {
	x[i], x[j] = x[j], x[i]
}

type Float64Slice []float64

func (x Float64Slice) Len() int {
	return len(x)
}

func (x Float64Slice) Less(i, j int) bool {
	var isNaN = func(v float64) bool { return v != v } // NaN is not equal to itself

	return x[i] < x[j] || isNaN(x[i]) && !isNaN(x[j])
}

func (x Float64Slice) Swap(i, j int) {
	x[i], x[j] = x[j], x[i]
}

func Ints(x []int) {
	Sort(IntSlice(x))
}

func Float64s(x []float64) {
	Sort(Float64Slice(x))
}
