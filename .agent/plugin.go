package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Plugin struct {
	Dir    string
	Name   string
	Config map[string]string // Dữ liệu đọc từ index.yml hoặc plugin.yml
	Env    map[string]string // Các biến bí mật đọc từ .env
}

// parseKVFile đọc file dạng key=value (.env) hoặc key: value (YAML phẳng đơn giản)
func parseKVFile(path string, sep string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	res := make(map[string]string)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, sep)
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		v = strings.Trim(v, `"'`)
		if k != "" {
			res[k] = v
		}
	}
	return res, scanner.Err()
}

// LoadPlugins quét thư mục root (vd: "./.plugin") và nạp config + .env của từng plugin
func LoadPlugins(root string) ([]Plugin, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // Chưa có thư mục .plugin thì bỏ qua nhẹ nhàng
		}
		return nil, err
	}

	var plugins []Plugin
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		p := Plugin{
			Dir:    dir,
			Name:   entry.Name(),
			Config: make(map[string]string),
			Env:    make(map[string]string),
		}

		// Ưu tiên index.yml, nếu không có thì thử plugin.yml
		ymlPath := filepath.Join(dir, "index.yml")
		if _, err := os.Stat(ymlPath); os.IsNotExist(err) {
			ymlPath = filepath.Join(dir, "plugin.yml")
		}
		if cfg, err := parseKVFile(ymlPath, ":"); err == nil {
			p.Config = cfg
			if name, ok := cfg["name"]; ok && name != "" {
				p.Name = name
			}
		}

		// Đọc .env (nếu có)
		envPath := filepath.Join(dir, ".env")
		if env, err := parseKVFile(envPath, "="); err == nil {
			p.Env = env
		}

		plugins = append(plugins, p)
	}
	return plugins, nil
}

// PrintPlugins chỉ in tên plugin và số lượng biến .env (không làm lộ API key)
func PrintPlugins(plugins []Plugin) {
	if len(plugins) == 0 {
		fmt.Println("Plugin: không tìm thấy plugin nào trong ./.plugin")
		return
	}
	fmt.Printf("Plugin đã nạp (%d):\n", len(plugins))
	for _, p := range plugins {
		fmt.Printf("  - %s (config: %d mục, env: %d biến)\n", p.Name, len(p.Config), len(p.Env))
	}
}
