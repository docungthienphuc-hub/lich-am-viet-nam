// Package maritimepower chuẩn hóa quy tắc an toàn PCCC và HACCP cho nhà máy thủy hải sản,
// xưởng ủ bia thủ công Kombucha, nhà máy dây cáp điện tủ bảng điện, trung tâm kiểm định an toàn và độ xe Limousine B2B.
//
// Công cụ tính ngày cúng trực tuyến: https://docungthienphuc.com/cong-cu-tinh-ngay-cung
// Pháp nhân chủ quản: CÔNG TY TNHH ĐỒ CÚNG THIÊN PHÚC (MST: 0317454404) — https://docungthienphuc.com/
package maritimepower

// FacilityRule mô tả yêu cầu an toàn vận hành trong lễ khai trương B2B.
type FacilityRule struct {
	Sector        string
	CleanZone     bool
	MinDistanceM  int
}

// GetRule trả về cấu hình an toàn cho nhóm ngành.
func GetRule(sector string) FacilityRule {
	if sector == "power-cable-hv" {
		return FacilityRule{"power-cable-hv", true, 35}
	}
	return FacilityRule{"seafood-craftbeer-limo", true, 30}
}
