package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
)

// Cấu trúc response danh sách
type MetaResponse struct {
	Count int `json:"count"`
	Blobs []struct {
		Height     uint64 `json:"height"`
		Commitment string `json:"commitment"`
		Signer     string `json:"signer"`
		Size       int    `json:"size"`
		Timestamp  string `json:"timestamp"`
	} `json:"blobs"`
}

// Cấu trúc response nội dung
type ContentResponse struct {
	Commitment string `json:"commitment"`
	Data       string `json:"data"` // Nội dung file
}

func main() {
	// 1. Nhận tham số
	apiURL := flag.String("url", "http://131.153.224.169:2999", "URL gốc của API")
	height := flag.Uint64("height", 9265511, "Chiều cao block (Bắt buộc)")
	namespace := flag.String("ns", "59205465", "Namespace Hex")
	commitment := flag.String("id", "", "Commitment ID (Nếu muốn tải file về)")
	saveFile := flag.String("save", "", "Tên file để lưu dữ liệu (VD: ketqua.txt)")

	flag.Parse()

	if *height == 0 {
		fmt.Println("❌ Lỗi: Phải nhập height. Ví dụ: -height 12345")
		return
	}

	// 2. Chế độ: Lấy danh sách hay Lấy nội dung?
	if *commitment == "" {
		// --- CHẾ ĐỘ 1: LẤY DANH SÁCH (META) ---
		url := fmt.Sprintf("%s/retrieve-meta?height=%d&namespace=%s", *apiURL, *height, *namespace)
		fmt.Printf("🔍 Đang tìm danh sách tại Height %d...\n", *height)

		body, err := callAPI(url)
		if err != nil {
			fmt.Printf("❌ Lỗi: %v\n", err)
			return
		}

		var resp MetaResponse
		if err := json.Unmarshal(body, &resp); err != nil {
			fmt.Println("❌ Lỗi đọc JSON:", err)
			return
		}

		fmt.Printf("\n✅ Tìm thấy %d file:\n", resp.Count)
		fmt.Println("---------------------------------------------------------------")
		fmt.Printf("%-20s | %-15s | %s\n", "Commitment (ID)", "Kích thước", "Thời gian")
		fmt.Println("---------------------------------------------------------------")
		for _, b := range resp.Blobs {
			// Cắt ngắn ID cho dễ nhìn
			shortID := b.Commitment
			if len(shortID) > 15 {
				shortID = shortID[:15] + "..."
			}
			fmt.Printf("%-20s | %-15d | %s\n", shortID, b.Size, b.Timestamp)
		}
		fmt.Println("---------------------------------------------------------------")
		fmt.Println("💡 Mẹo: Để tải file, chạy lại lệnh thêm: -id <Commitment_ID>")

	} else {
		// --- CHẾ ĐỘ 2: TẢI NỘI DUNG (CONTENT) ---
		url := fmt.Sprintf("%s/retrieve-content?height=%d&namespace=%s&commitment=%s", *apiURL, *height, *namespace, *commitment)
		fmt.Printf("⬇️  Đang tải dữ liệu ID: %s...\n", *commitment)

		body, err := callAPI(url)
		if err != nil {
			fmt.Printf("❌ Lỗi: %v\n", err)
			return
		}

		var resp ContentResponse
		if err := json.Unmarshal(body, &resp); err != nil {
			fmt.Println("❌ Lỗi đọc JSON:", err)
			return
		}

		// In ra màn hình hoặc lưu file
		if *saveFile != "" {
			err := os.WriteFile(*saveFile, []byte(resp.Data), 0644)
			if err != nil {
				fmt.Println("❌ Lỗi lưu file:", err)
				return
			}
			fmt.Printf("✅ Đã lưu nội dung vào file: %s\n", *saveFile)
		} else {
			fmt.Println("\n--- NỘI DUNG FILE ---")
			fmt.Println(resp.Data)
			fmt.Println("---------------------")
		}
	}
}

func callAPI(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Server lỗi (%d): %s", resp.StatusCode, string(body))
	}
	return body, err
}
