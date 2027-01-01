package main

import (
	"math"
	"math/rand"
)

// Config quyết định quy mô mô hình:
// Mini: Dim=64, HiddenDim=128, NumLayers=2
// Lớn hơn: chỉ cần tăng Dim, HiddenDim, NumLayers và VocabSize
type Config struct {
	VocabSize int
	Dim       int
	HiddenDim int
	NumLayers int
}

// Add cộng 2 ma trận cùng kích thước (Residual connection)
func Add(a, b *Tensor) *Tensor {
	out := NewTensor(a.Rows, a.Cols)
	for i := range a.Data {
		out.Data[i] = a.Data[i] + b.Data[i]
	}
	return out
}

// Transpose chuyển vị ma trận (m x n) -> (n x m)
func Transpose(a *Tensor) *Tensor {
	out := NewTensor(a.Cols, a.Rows)
	for i := 0; i < a.Rows; i++ {
		for j := 0; j < a.Cols; j++ {
			out.Data[j*a.Rows+i] = a.Data[i*a.Cols+j]
		}
	}
	return out
}

// RMSNorm chuẩn hóa theo chuẩn các LLM hiện đại (nhanh hơn LayerNorm)
func RMSNorm(x *Tensor, weight []float32, eps float32) *Tensor {
	out := NewTensor(x.Rows, x.Cols)
	for i := 0; i < x.Rows; i++ {
		row := i * x.Cols
		var sumSq float64
		for j := 0; j < x.Cols; j++ {
			v := float64(x.Data[row+j])
			sumSq += v * v
		}
		rms := float32(math.Sqrt(sumSq/float64(x.Cols) + float64(eps)))
		for j := 0; j < x.Cols; j++ {
			out.Data[row+j] = (x.Data[row+j] / rms) * weight[j]
		}
	}
	return out
}

// SoftmaxRows tính softmax ổn định số học theo từng hàng
func SoftmaxRows(x *Tensor) *Tensor {
	out := NewTensor(x.Rows, x.Cols)
	for i := 0; i < x.Rows; i++ {
		row := i * x.Cols
		maxVal := x.Data[row]
		for j := 1; j < x.Cols; j++ {
			if x.Data[row+j] > maxVal {
				maxVal = x.Data[row+j]
			}
		}
		var sum float64
		for j := 0; j < x.Cols; j++ {
			e := math.Exp(float64(x.Data[row+j] - maxVal))
			out.Data[row+j] = float32(e)
			sum += e
		}
		invSum := float32(1.0 / sum)
		for j := 0; j < x.Cols; j++ {
			out.Data[row+j] *= invSum
		}
	}
	return out
}

// SiLU hàm kích hoạt phổ biến trong các mô hình lớn
func SiLU(x *Tensor) *Tensor {
	out := NewTensor(x.Rows, x.Cols)
	for i, v := range x.Data {
		sig := float32(1.0 / (1.0 + math.Exp(-float64(v))))
		out.Data[i] = v * sig
	}
	return out
}

// TransformerBlock gồm RMSNorm -> Causal Self-Attention -> Residual -> RMSNorm -> FFN -> Residual
type TransformerBlock struct {
	Norm1 []float32
	Norm2 []float32
	Wq    *Tensor
	Wk    *Tensor
	Wv    *Tensor
	Wo    *Tensor
	W1    *Tensor
	W2    *Tensor
}

func ones(n int) []float32 {
	out := make([]float32, n)
	for i := range out {
		out[i] = 1.0
	}
	return out
}

func NewTransformerBlock(cfg Config, rng *rand.Rand) *TransformerBlock {
	return &TransformerBlock{
		Norm1: ones(cfg.Dim),
		Norm2: ones(cfg.Dim),
		Wq:    NewRandomTensor(cfg.Dim, cfg.Dim, rng),
		Wk:    NewRandomTensor(cfg.Dim, cfg.Dim, rng),
		Wv:    NewRandomTensor(cfg.Dim, cfg.Dim, rng),
		Wo:    NewRandomTensor(cfg.Dim, cfg.Dim, rng),
		W1:    NewRandomTensor(cfg.Dim, cfg.HiddenDim, rng),
		W2:    NewRandomTensor(cfg.HiddenDim, cfg.Dim, rng),
	}
}

func (b *TransformerBlock) Forward(x *Tensor) *Tensor {
	// 1. Pre-Norm + Causal Self-Attention
	n1 := RMSNorm(x, b.Norm1, 1e-5)
	q := MatMul(n1, b.Wq)
	k := MatMul(n1, b.Wk)
	v := MatMul(n1, b.Wv)

	scores := MatMul(q, Transpose(k))
	scale := float32(1.0 / math.Sqrt(float64(k.Cols)))
	for i := 0; i < scores.Rows; i++ {
		for j := 0; j < scores.Cols; j++ {
			if j > i {
				// Causal mask: không cho token nhìn trước tương lai
				scores.Data[i*scores.Cols+j] = -1e9
			} else {
				scores.Data[i*scores.Cols+j] *= scale
			}
		}
	}

	attn := SoftmaxRows(scores)
	ctx := MatMul(attn, v)
	attnOut := MatMul(ctx, b.Wo)
	x = Add(x, attnOut)

	// 2. Pre-Norm + Feed-Forward Network (FFN)
	n2 := RMSNorm(x, b.Norm2, 1e-5)
	hidden := SiLU(MatMul(n2, b.W1))
	ffnOut := MatMul(hidden, b.W2)
	return Add(x, ffnOut)
}

// LLM kiến trúc Decoder-only hoàn chỉnh chạy xuôi (forward pass)
type LLM struct {
	Cfg       Config
	Embedding *Tensor // VocabSize x Dim
	Blocks    []*TransformerBlock
	FinalNorm []float32
	LMHead    *Tensor // Dim x VocabSize
}

func NewLLM(cfg Config, seed int64) *LLM {
	rng := rand.New(rand.NewSource(seed))
	blocks := make([]*TransformerBlock, cfg.NumLayers)
	for i := range blocks {
		blocks[i] = NewTransformerBlock(cfg, rng)
	}
	return &LLM{
		Cfg:       cfg,
		Embedding: NewRandomTensor(cfg.VocabSize, cfg.Dim, rng),
		Blocks:    blocks,
		FinalNorm: ones(cfg.Dim),
		LMHead:    NewRandomTensor(cfg.Dim, cfg.VocabSize, rng),
	}
}

// Forward nhận mảng token ID -> trả về ma trận logits (seqLen x VocabSize)
func (m *LLM) Forward(tokens []int) *Tensor {
	x := NewTensor(len(tokens), m.Cfg.Dim)
	for i, tok := range tokens {
		if tok >= 0 && tok < m.Cfg.VocabSize {
			src := tok * m.Cfg.Dim
			dst := i * m.Cfg.Dim
			copy(x.Data[dst:dst+m.Cfg.Dim], m.Embedding.Data[src:src+m.Cfg.Dim])
		}
	}
	for _, blk := range m.Blocks {
		x = blk.Forward(x)
	}
	x = RMSNorm(x, m.FinalNorm, 1e-5)
	return MatMul(x, m.LMHead)
}
