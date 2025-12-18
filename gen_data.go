// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"math/rand"
// 	"os"
// 	"time"
// )

// func main() {
// 	rand.Seed(time.Now().UnixNano())

// 	fmt.Println("🚀 Bat dau tao 5 file du lieu (Co field Signer - TV Khong Dau)...")
// 	fmt.Println("-------------------------------------------------------------")

// 	// --- 1. DU LIEU GIAO DUC (2 FILE) ---

// 	// File 1.1: Bang diem Dai hoc
// 	genFile("data_giao_duc_bang_diem.json", func(i int) string {
// 		return fmt.Sprintf(`  {
//     "type": "TRANSCRIPT",
//     "signer": "Phong Dao Tao - DH Bach Khoa HN",
//     "id": "UNI-SV-%d",
//     "student": "Nguyen Van Sinh Vien %d",
//     "school": "Dai hoc Bach Khoa Ha Noi",
//     "gpa": 3.85,
//     "status": "Da Tot Nghiep"
//   }`, i, i)
// 	})

// 	// File 1.2: Chung chi nghe
// 	genFile("data_giao_duc_chung_chi.json", func(i int) string {
// 		return fmt.Sprintf(`  {
//     "type": "CERTIFICATE",
//     "signer": "Trung tam Dao tao Blockchain Viet Nam",
//     "cert_id": "CERT-VBA-%d",
//     "recipient": "Hoc Vien Tran Van %d",
//     "course": "Lap trinh Golang Nang Cao",
//     "issued_date": "2025-12-18",
//     "valid_until": "Vinh vien"
//   }`, i, i)
// 	})

// 	// --- 2. DU LIEU Y TE (2 FILE) ---

// 	// File 2.1: Ho so benh an
// 	genFile("data_y_te_benh_an.json", func(i int) string {
// 		return fmt.Sprintf(`  {
//     "type": "MEDICAL_RECORD",
//     "signer": "BS Chuyen Khoa Pham Minh %d",
//     "patient_id": "PATIENT-%d",
//     "name": "Benh nhan Le Thi %d",
//     "diagnosis": "Sot virus / Viem hong hat",
//     "hospital": "Benh vien Bach Mai",
//     "doctor_note": "Benh nhan tinh tao, tiep xuc tot. Huyet ap on dinh."
//   }`, i, i, i)
// 	})

// 	// File 2.2: Ket qua xet nghiem mau
// 	genFile("data_y_te_xet_nghiem.json", func(i int) string {
// 		rbc := 4.0 + rand.Float64()
// 		return fmt.Sprintf(`  {
//     "type": "LAB_RESULT",
//     "signer": "Khoa Xet Nghiem - BV Viet Duc",
//     "test_id": "LAB-%d",
//     "patient_ref": "PATIENT-%d",
//     "metrics": {
//       "RBC": "%.2f M/uL",
//       "WBC": "10.5 K/uL",
//       "HGB": "13.5 g/dL"
//     },
//     "conclusion": "Chi so binh thuong"
//   }`, i, i, rbc)
// 	})

// 	// --- 3. DU LIEU GIAO THONG (1 FILE) ---

// 	// File 3.1: Phat nguoi
// 	genFile("data_giao_thong_phat_nguoi.json", func(i int) string {
// 		speed := 100 + rand.Intn(50)
// 		return fmt.Sprintf(`  {
//     "type": "TRAFFIC_TICKET",
//     "signer": "Camera Giam Sat Tu Dong So %d",
//     "ticket_id": "FINE-%d",
//     "plate": "30H-%d.99",
//     "location": "Cao toc Phap Van - Cau Gie",
//     "violation": "Chay qua toc do quy dinh",
//     "detected_speed": "%d km/h",
//     "limit": "100 km/h",
//     "evidence": "https://camera-gt.vn/video/ev_%d.mp4"
//   }`, i, i, i, speed, i)
// 	})

// 	fmt.Println("\n✅ HOAN TAT! Da tao xong 5 file voi truong 'signer'.")
// }

// // Ham sinh file voi kich thuoc ngau nhien (4MB - 5MB)
// func genFile(filename string, generator func(int) string) {
// 	// Random size tu 4MB den 5MB
// 	minSize := 4 * 1024 * 1024
// 	maxSize := 5 * 1024 * 1024
// 	targetSize := minSize + rand.Intn(maxSize-minSize)

// 	file, err := os.Create(filename)
// 	if err != nil {
// 		fmt.Printf("❌ Loi tao file %s: %v\n", filename, err)
// 		return
// 	}
// 	defer file.Close()

// 	writer := bufio.NewWriter(file)
// 	writer.WriteString("[\n")

// 	currentSize := 0
// 	i := 1

// 	for currentSize < targetSize {
// 		prefix := ""
// 		if i > 1 {
// 			prefix = ",\n"
// 		}

// 		record := generator(i)

// 		fullStr := prefix + record
// 		n, _ := writer.WriteString(fullStr)

// 		currentSize += n
// 		i++
// 	}

// 	writer.WriteString("\n]")
// 	writer.Flush()

// 	sizeMB := float64(currentSize) / 1024 / 1024
// 	fmt.Printf("📦 Da tao: %-30s | Size: %.2f MB | Records: %d\n", filename, sizeMB, i)
// }
