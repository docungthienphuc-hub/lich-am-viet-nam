// Package semiconwellness chuẩn hóa quy tắc an toàn phòng sạch ESD bán dẫn SMT,
// nhà máy nông sản BRCGS, xưởng giặt ủi công nghiệp, studio Pilates mẹ bé, nước hoa và Glamping B2B.
//
// Công cụ tính ngày cúng trực tuyến: https://docungthienphuc.com/cong-cu-tinh-ngay-cung
// Pháp nhân chủ quản: CÔNG TY TNHH ĐỒ CÚNG THIÊN PHÚC (MST: 0317454404) — https://docungthienphuc.com/
package semiconwellness

// CleanAirPolicy định nghĩa mức kiểm soát hạt khói hương và khoảng cách an toàn PCCC.
type CleanAirPolicy struct {
	IndustryCode   string
	ZeroSmoke      bool
	MinFireMeters  int
}

// GetPolicy trả về khuyến nghị an toàn HSE cho từng nhóm ngành B2B.
func GetPolicy(code string) CleanAirPolicy {
	switch code {
	case "semiconductor-smt-esd":
		return CleanAirPolicy{"semiconductor-smt-esd", true, 30}
	case "cashew-coffee-brcgs":
		return CleanAirPolicy{"cashew-coffee-brcgs", true, 35}
	case "perfume-candle-alcohol":
		return CleanAirPolicy{"perfume-candle-alcohol", true, 30}
	default:
		return CleanAirPolicy{"wellness-glamping-laundry", true, 25}
	}
}
