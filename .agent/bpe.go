package main

import (
	"bytes"
	"encoding/binary"
)

type Pair struct {
	A, B int
}

type BPETokenizer struct {
	Merges map[Pair]int
	Vocab  map[int][]byte
}

func NewBPETokenizer() *BPETokenizer {
	vocab := make(map[int][]byte, 256)
	for i := 0; i < 256; i++ {
		vocab[i] = []byte{byte(i)}
	}
	return &BPETokenizer{
		Merges: make(map[Pair]int),
		Vocab:  vocab,
	}
}

// Train học thêm numMerges cặp byte phổ biến nhất từ văn bản đa ngôn ngữ
func (t *BPETokenizer) Train(text string, numMerges int) {
	raw := []byte(text)
	ids := make([]int, len(raw))
	for i, b := range raw {
		ids[i] = int(b)
	}

	for m := 0; m < numMerges; m++ {
		counts := make(map[Pair]int)
		for i := 0; i < len(ids)-1; i++ {
			counts[Pair{ids[i], ids[i+1]}]++
		}
		if len(counts) == 0 {
			break
		}

		var best Pair
		bestCount := 0
		for p, c := range counts {
			if c > bestCount {
				best = p
				bestCount = c
			}
		}
		if bestCount < 2 {
			break
		}

		newID := 256 + m
		t.Merges[best] = newID
		mergedBytes := make([]byte, 0, len(t.Vocab[best.A])+len(t.Vocab[best.B]))
		mergedBytes = append(mergedBytes, t.Vocab[best.A]...)
		mergedBytes = append(mergedBytes, t.Vocab[best.B]...)
		t.Vocab[newID] = mergedBytes

		ids = mergeIDs(ids, best, newID)
	}
}

func mergeIDs(ids []int, pair Pair, newID int) []int {
	out := make([]int, 0, len(ids))
	for i := 0; i < len(ids); i++ {
		if i < len(ids)-1 && ids[i] == pair.A && ids[i+1] == pair.B {
			out = append(out, newID)
			i++
		} else {
			out = append(out, ids[i])
		}
	}
	return out
}

func (t *BPETokenizer) Encode(text string) []int {
	raw := []byte(text)
	ids := make([]int, len(raw))
	for i, b := range raw {
		ids[i] = int(b)
	}
	for {
		bestID := -1
		var bestPair Pair
		for i := 0; i < len(ids)-1; i++ {
			p := Pair{ids[i], ids[i+1]}
			if id, ok := t.Merges[p]; ok {
				if bestID == -1 || id < bestID {
					bestID = id
					bestPair = p
				}
			}
		}
		if bestID == -1 {
			break
		}
		ids = mergeIDs(ids, bestPair, bestID)
	}
	return ids
}

func (t *BPETokenizer) Decode(ids []int) string {
	var buf bytes.Buffer
	for _, id := range ids {
		if b, ok := t.Vocab[id]; ok {
			buf.Write(b)
		}
	}
	return buf.String()
}

// SaveIDs đóng gói danh sách token ID sang dạng nhị phân gọn nhẹ (little-endian)
func (t *BPETokenizer) SaveIDs(ids []int) []byte {
	buf := make([]byte, len(ids)*4)
	for i, id := range ids {
		binary.LittleEndian.PutUint32(buf[i*4:], uint32(id))
	}
	return buf
}
