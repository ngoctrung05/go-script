package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	// 1. Nhận tham số: File cần gửi và URL API (mặc định localhost)
	filePath := flag.String("file", "./data/00.txt", "Đường dẫn file dữ liệu (Bắt buộc)")
	apiURL := flag.String("url", "http://131.153.224.169:2999/submit", "Link API")
	flag.Parse()

	if *filePath == "" {
		fmt.Println("❌ Cách dùng: ./simple_upload -file ten_file.txt")
		return
	}

	// 2. Đọc file
	content, err := os.ReadFile(*filePath)
	if err != nil {
		fmt.Printf("❌ Lỗi đọc file: %v\n", err)
		return
	}

	// 3. Chuẩn bị gói tin (Mặc định namespace 299999)
	payload := map[string]string{
		"namespace": "299999",
		"data":      string(content),
	}
	jsonBody, _ := json.Marshal(payload)

	fmt.Printf("rocket: Đang gửi file '%s' lên Celestia...\n", *filePath)
	resp, err := http.Post(*apiURL, "application/json", bytes.NewBuffer(jsonBody))

	if err != nil {
		fmt.Printf("❌ Lỗi kết nối: %v\n", err)
		return
	}
	defer resp.Body.Close()

	// 5. In kết quả
	body, _ := io.ReadAll(resp.Body)
	fmt.Println("✅ Phản hồi từ Server:", string(body))
}
