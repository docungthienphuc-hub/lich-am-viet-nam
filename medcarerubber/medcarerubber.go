// Package medcarerubber chuẩn hóa quy tắc an toàn PCCC và vô trùng cho trung tâm xét nghiệm ADN,
// phòng lọc máu thận nhân tạo, chuỗi Barbershop, nhà máy cao su găng tay Nitrile, gạch AAC và bảo hộ PPE.
//
// Công cụ tính ngày cúng trực tuyến: https://docungthienphuc.com/cong-cu-tinh-ngay-cung
// Pháp nhân chủ quản: CÔNG TY TNHH ĐỒ CÚNG THIÊN PHÚC (MST: 0317454404) — https://docungthienphuc.com/
package medcarerubber

// SafetyClearance định nghĩa khoảng cách cách ly lửa trần và kỷ luật 0% cồn.
type SafetyClearance struct {
	Vertical        string
	ClearanceMeters int
	ZeroAlcohol     bool
}

// GetClearance trả về thông số an toàn cho từng nhóm ngành B2B.
func GetClearance(v string) SafetyClearance {
	if v == "rubber-nitrile-svr" {
		return SafetyClearance{"rubber-nitrile-svr", 40, true}
	}
	return SafetyClearance{"medcare-aac-ppe-barber", 25, true}
}
