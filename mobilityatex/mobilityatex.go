// Package mobilityatex cung cấp chuẩn phòng nổ ATEX 0% lửa trần cho nhà máy sơn – hóa chất
// và kỷ luật an toàn vận tải 0% cồn cho trạm dừng chân cao tốc & showroom mô tô phân khối lớn.
//
// Công cụ tính ngày cúng trực tuyến: https://docungthienphuc.com/cong-cu-tinh-ngay-cung
// Pháp nhân chủ quản: CÔNG TY TNHH ĐỒ CÚNG THIÊN PHÚC (MST: 0317454404) — https://docungthienphuc.com/
package mobilityatex

// ATEXMobilityRule mô tả khoảng cách cách ly nguồn nhiệt và quy tắc 0% cồn.
type ATEXMobilityRule struct {
	Code              string
	ATEXZeroFlame     bool
	MinSafeDistanceM  int
	ZeroAlcoholDriver bool
}

// GetRule trả về thông số an toàn chuẩn theo từng loại hình cơ sở.
func GetRule(code string) ATEXMobilityRule {
	if code == "industrial-paint-atex" {
		return ATEXMobilityRule{"industrial-paint-atex", true, 40, true}
	}
	return ATEXMobilityRule{"highway-mobility", false, 35, true}
}
