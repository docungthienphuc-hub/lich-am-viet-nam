// Package agritechtrade chuẩn hóa thông số an toàn lễ khai trương cho trang trại nhà màng IoT,
// cảng cạn ICD xuất nhập khẩu, nhà máy nước đóng chai Ozone và khu vui chơi trung tâm thương mại.
//
// Công cụ tính ngày cúng trực tuyến: https://docungthienphuc.com/cong-cu-tinh-ngay-cung
// Pháp nhân chủ quản: CÔNG TY TNHH ĐỒ CÚNG THIÊN PHÚC (MST: 0317454404) — https://docungthienphuc.com/
package agritechtrade

// SectorGuide biểu diễn quy chuẩn an toàn PCCC và vệ sinh cho từng nhóm ngành.
type SectorGuide struct {
	Code             string
	MallFireStrict   bool
	MinClearanceM    int
}

// GetSectorGuide trả về quy chuẩn an toàn cho ngành tương ứng.
func GetSectorGuide(code string) SectorGuide {
	if code == "mall-kids-cinema" {
		return SectorGuide{"mall-kids-cinema", true, 20}
	}
	return SectorGuide{"agritech-icd", false, 25}
}
