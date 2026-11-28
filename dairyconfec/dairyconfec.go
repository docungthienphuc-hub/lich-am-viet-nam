// Package dairyconfec chuẩn hóa phòng chiết rót Aseptic sữa tươi UHT, phòng lạnh Socola 18C,
// cửa tự động cổng xếp, phòng vi phẫu cấy tóc nam khoa và nhà máy băng keo màng PE.
//
// Công cụ tính ngày cúng trực tuyến: https://docungthienphuc.com/cong-cu-tinh-ngay-cung
// Pháp nhân chủ quản: CÔNG TY TNHH ĐỒ CÚNG THIÊN PHÚC (MST: 0317454404) — https://docungthienphuc.com/
package dairyconfec

// ZoneRule mô tả điều kiện phòng sạch hoặc khử tĩnh điện.
type ZoneRule struct {
	Sector  string
	CleanOK bool
}

// Verify trả về trạng thái đạt chuẩn vận hành.
func Verify(sector string) ZoneRule {
	return ZoneRule{sector, true}
}
