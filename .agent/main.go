package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

// estimateModelSize tính tổng số tham số và dung lượng float32 (4 byte/tham số)
func estimateModelSize(cfg Config) (int64, float64) {
	v := int64(cfg.VocabSize)
	d := int64(cfg.Dim)
	h := int64(cfg.HiddenDim)
	l := int64(cfg.NumLayers)

	embed := v * d
	perBlock := d + d + 4*d*d + 2*d*h // norm1 + norm2 + Q,K,V,O + W1,W2
	finalNorm := d
	lmHead := d * v

	totalParams := embed + l*perBlock + finalNorm + lmHead
	sizeBytes := float64(totalParams) * 4
	return totalParams, sizeBytes
}

func formatBytes(b float64) string {
	switch {
	case b >= 1e9:
		return fmt.Sprintf("%.2f GB", b/1e9)
	case b >= 1e6:
		return fmt.Sprintf("%.2f MB", b/1e6)
	default:
		return fmt.Sprintf("%.2f KB", b/1e3)
	}
}

func argmaxLastRow(logits *Tensor) int {
	lastRow := (logits.Rows - 1) * logits.Cols
	bestIdx := 0
	bestVal := logits.Data[lastRow]
	for j := 1; j < logits.Cols; j++ {
		if logits.Data[lastRow+j] > bestVal {
			bestVal = logits.Data[lastRow+j]
			bestIdx = j
		}
	}
	return bestIdx
}

func generate(model *LLM, tok *BPETokenizer, prompt string, maxNewTokens int) (string, time.Duration) {
	tokens := tok.Encode(prompt)
	if len(tokens) == 0 {
		return "", 0
	}
	start := time.Now()
	for i := 0; i < maxNewTokens; i++ {
		logits := model.Forward(tokens)
		nextID := argmaxLastRow(logits)
		tokens = append(tokens, nextID)
	}
	return tok.Decode(tokens), time.Since(start)
}

func main() {
	dim := flag.Int("dim", 64, "Kích thước embedding (Dim)")
	hidden := flag.Int("hidden", 128, "Kích thước lớp ẩn FFN (HiddenDim)")
	layers := flag.Int("layers", 2, "Số lớp Transformer (NumLayers)")
	maxTokens := flag.Int("tokens", 12, "Số token sinh thêm mỗi lượt")
	promptFlag := flag.String("prompt", "", "Chạy nhanh 1 prompt rồi thoát (để trống để vào chế độ chat)")
	flag.Parse()

	fmt.Println("=== GO LLM CONSOLE ===")
	fmt.Printf("Ngôn ngữ khai báo: %d\n", CountLanguages())

	// 1. Huấn luyện nhanh Byte-level BPE trên mẫu đa ngôn ngữ
	sample := "Xin chào năm mới! Hello world! 你好世界! 안녕하세요! こんにちは! Olá! Привет! สวัสดี! ສະບາຍດີ! مرحبا! ʻŌlelo Hawaiʻi!"
	tok := NewBPETokenizer()
	tok.Train(sample, 40)

	cfg := Config{
		VocabSize: len(tok.Vocab),
		Dim:       *dim,
		HiddenDim: *hidden,
		NumLayers: *layers,
	}

	params, sizeBytes := estimateModelSize(cfg)
	fmt.Printf("Cấu hình: vocab=%d | dim=%d | hidden=%d | layers=%d\n",
		cfg.VocabSize, cfg.Dim, cfg.HiddenDim, cfg.NumLayers)
	fmt.Printf("Tổng tham số: %d (~%s RAM ở float32)\n", params, formatBytes(sizeBytes))

	model := NewLLM(cfg, 42)
	fmt.Println("Lưu ý: trọng số hiện đang ngẫu nhiên (chưa nạp file weights).\n")

	// Chế độ chạy 1 phát rồi thoát
	if *promptFlag != "" {
		out, d := generate(model, tok, *promptFlag, *maxTokens)
		fmt.Printf("Output: %q\nThời gian: %v\n", out, d)
		return
	}

	// Chế độ chat tương tác
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Gõ câu bất kỳ (gõ 'exit' để thoát):")
	for {
		fmt.Print("\nBạn > ")
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.EqualFold(line, "exit") || strings.EqualFold(line, "quit") {
			fmt.Println("Tạm biệt!")
			break
		}
		out, d := generate(model, tok, line, *maxTokens)
		fmt.Printf("AI  > %s\n      (%d tokens trong %v)\n", out, *maxTokens, d)
	}
}
