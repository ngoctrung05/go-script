package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/cosmos/cosmos-sdk/types/bech32"
)

// --- CẤU HÌNH ---
const (
	NS_GiaoDuc   = "4769616F20447563"     // Hex: Giao Duc
	NS_YTe       = "59205465"             // Hex: Y Te
	NS_GiaoThong = "4769616F2054686F6E67" // Hex: Giao Thong

	API_URL = "http://131.153.224.169:2999/submit"

	// Địa chỉ ví của bạn
	MY_WALLET_ADDR = "celestia106tpv3jqz553ef5yljyp0geptmwf557udygv0x"
)

type UploadTask struct {
	FilePath    string
	Namespace   string
	Description string
}

func main() {
	tasks := []UploadTask{
		{FilePath: "data_giao_duc_bang_diem.json", Namespace: NS_GiaoDuc, Description: "Bảng điểm ĐH"},
		{FilePath: "data_giao_duc_chung_chi.json", Namespace: NS_GiaoDuc, Description: "Chứng chỉ nghề"},
		{FilePath: "data_y_te_benh_an.json", Namespace: NS_YTe, Description: "Hồ sơ bệnh án"},
		{FilePath: "data_y_te_xet_nghiem.json", Namespace: NS_YTe, Description: "Xét nghiệm máu"},
		{FilePath: "data_giao_thong_phat_nguoi.json", Namespace: NS_GiaoThong, Description: "Phạt nguội"},
	}

	// 1. Chuyển đổi địa chỉ ví sang 0x ngay từ đầu
	hexAddress, err := convertAddrToHex(MY_WALLET_ADDR)
	if err != nil {
		fmt.Printf("❌ Lỗi format địa chỉ ví: %v\n", err)
		return
	}
	fmt.Println("🚀 Bắt đầu quy trình Submit 5 file (Delay 5s/file)...")
	fmt.Printf("👤 Signer (0x): %s\n", hexAddress) // In ra để kiểm tra
	fmt.Printf("🎯 Target API: %s\n", API_URL)
	fmt.Println("----------------------------------------------------------------")

	for i, task := range tasks {
		fmt.Printf("running: [%d/5] Đang xử lý: %s (%s)...\n", i+1, task.Description, task.FilePath)

		// Truyền thêm hexAddress vào hàm submit
		err := submitFile(task.FilePath, task.Namespace, hexAddress)

		if err != nil {
			fmt.Printf("❌ Thất bại: %v\n", err)
		} else {
			fmt.Println("✅ Đã gửi xong.")
		}

		if i < len(tasks)-1 {
			fmt.Print("⏳ Đang nghỉ 5 giây...")
			for j := 5; j > 0; j-- {
				fmt.Printf(" %d", j)
				time.Sleep(1 * time.Second)
			}
			fmt.Println()
			fmt.Println("----------------------------------------------------------------")
		}
	}

	fmt.Println("\n🏁 Hoàn tất toàn bộ quy trình.")
}

func submitFile(filePath string, namespace string, newSignerHex string) error {
	// A. Đọc file gốc
	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("lỗi đọc file: %v", err)
	}

	// B. XỬ LÝ JSON: Thay thế Signer cũ bằng Signer Hex mới
	// Vì file gen_data tạo ra mảng []map[string]interface{}
	var dataList []map[string]interface{}
	if err := json.Unmarshal(content, &dataList); err != nil {
		return fmt.Errorf("lỗi parse json file gốc: %v", err)
	}

	// Cập nhật trường signer cho tất cả phần tử trong mảng
	for _, item := range dataList {
		item["signer"] = newSignerHex
	}

	// Đóng gói lại thành JSON mới
	modifiedContent, err := json.Marshal(dataList)
	if err != nil {
		return fmt.Errorf("lỗi đóng gói json mới: %v", err)
	}

	fileSizeMB := float64(len(modifiedContent)) / 1024 / 1024
	shortNS := namespace
	if len(namespace) > 8 {
		shortNS = "..." + namespace[len(namespace)-8:]
	}
	fmt.Printf("   📦 Kích thước: %.2f MB | Namespace: %s\n", fileSizeMB, shortNS)

	// C. Gửi đi (Dùng modifiedContent thay vì content gốc)
	payload := map[string]string{
		"namespace": namespace,
		"data":      string(modifiedContent),
	}
	jsonBody, _ := json.Marshal(payload)

	resp, err := http.Post(API_URL, "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("lỗi kết nối API: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		return fmt.Errorf("server trả lỗi (%d): %s", resp.StatusCode, string(body))
	}

	fmt.Printf("   📩 Phản hồi: %s\n", string(body))
	return nil
}

// Hàm chuyển đổi Celestia Address -> Hex (0x...)
func convertAddrToHex(celestiaAddr string) (string, error) {
	_, bytes, err := bech32.DecodeAndConvert(celestiaAddr)
	if err != nil {
		return "", err
	}
	// Thêm tiền tố 0x
	return "0x" + hex.EncodeToString(bytes), nil
}
