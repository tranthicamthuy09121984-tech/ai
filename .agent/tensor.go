package main

import (
	"fmt"
	"math/rand"
	"sync"
)

type Tensor struct {
	Rows int
	Cols int
	Data []float32
}

func NewTensor(rows, cols int) *Tensor {
	return &Tensor{
		Rows: rows,
		Cols: cols,
		Data: make([]float32, rows*cols),
	}
}

func NewRandomTensor(rows, cols int, rng *rand.Rand) *Tensor {
	t := NewTensor(rows, cols)
	for i := range t.Data {
		t.Data[i] = (rng.Float32() - 0.5) * 0.2
	}
	return t
}

// MatMul nhân ma trận A (m x k) với B (k x n), chia hàng cho goroutine xử lý song song
func MatMul(a, b *Tensor) *Tensor {
	if a.Cols != b.Rows {
		panic(fmt.Sprintf("kích thước không khớp: (%d,%d) x (%d,%d)", a.Rows, a.Cols, b.Rows, b.Cols))
	}
	out := NewTensor(a.Rows, b.Cols)
	var wg sync.WaitGroup

	for i := 0; i < a.Rows; i++ {
		wg.Add(1)
		go func(row int) {
			defer wg.Done()
			for k := 0; k < a.Cols; k++ {
				valA := a.Data[row*a.Cols+k]
				rowB := k * b.Cols
				rowOut := row * b.Cols
				for j := 0; j < b.Cols; j++ {
					out.Data[rowOut+j] += valA * b.Data[rowB+j]
				}
			}
		}(i)
	}
	wg.Wait()
	return out
}
