package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	// Проверяем обычную генерацию.
	data := generateRandomElements(10)

	if len(data) != 10 {
		t.Errorf("expected length 10, got %d", len(data))
	}

	for _, value := range data {
		if value <= 0 {
			t.Errorf("expected positive number, got %d", value)
		}

		if value > 100 {
			t.Errorf("value exceeds maximum, got %d", value)
		}
	}

	// Проверяем генерацию пустого массива.
	emptyData := generateRandomElements(0)
	if len(emptyData) != 0 {
		t.Errorf("expected empty slice, got length %d", len(emptyData))
	}

	// Проверяем отрицательный размер.
	negativeData := generateRandomElements(-5)
	if len(negativeData) != 0 {
		t.Errorf("expected empty slice for negative size, got length %d", len(negativeData))
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "regular slice",
			data: []int{4, 12, 7, 25, 3},
			want: 25,
		},
		{
			name: "single element",
			data: []int{42},
			want: 42,
		},
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "negative numbers",
			data: []int{-10, -3, -25, -1},
			want: -1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := maximum(test.data)

			if got != test.want {
				t.Errorf("expected %d, got %d", test.want, got)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "regular slice",
			data: []int{4, 12, 7, 25, 3},
			want: 25,
		},
		{
			name: "single element",
			data: []int{42},
			want: 42,
		},
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "negative numbers",
			data: []int{-10, -3, -25, -1},
			want: -1,
		},
		{
			name: "parallel search",
			data: []int{4, 12, 7, 25, 3, 18, 30, 2},
			want: 30,
		},
		{
			name: "non-divisible length",
			data: []int{1, 5, 3, 9, 2, 7, 4, 6, 8, 11},
			want: 11,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := maxChunks(test.data)

			if got != test.want {
				t.Errorf("expected %d, got %d", test.want, got)
			}
		})
	}
}
