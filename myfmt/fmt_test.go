package myfmt

import (
	"errors"
	"fmt"
	"strconv"
	"testing"
)

func TestSprint(t *testing.T) {

	tests := []struct {
		Name  string
		Value any
		Want  string
	}{
		{"Nil", nil, "<nil>"},
		{"Error", fmt.Errorf("error"), errors.New("error").Error()},
		{"String", "Oracle", "Oracle"},
		{"Boolean (true)", true, "true"},
		{"Boolean (false)", false, "false"},
		{"Int", 9199, strconv.FormatInt(9199, 10)},
		{"Int64", int64(647912), strconv.FormatInt(647912, 10)},
		{"Uint64", uint64(192847847), strconv.FormatUint(192847847, 10)},
		{"Byte Slice", []byte("hello"), "hello"},
		{"Unsupported Type", float64(1.00), "%!(unsupported type)"},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			got := Sprint(tt.Value)

			if got != tt.Want {
				t.Errorf("Sprint() = %s; want %s", got, tt.Want)
			}
		})
	}
}
