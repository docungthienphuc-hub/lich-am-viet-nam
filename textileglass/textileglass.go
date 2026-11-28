// Package textileglass cung cấp tiêu chuẩn cách ly bụi xơ bông dệt nhuộm,
// lò tôi kính cường lực 700 độ C và không gian 0% khói kích ứng giác quan cho cơ sở tâm lý – can thiệp sớm.
//
// Công cụ tính ngày cúng trực tuyến: https://docungthienphuc.com/cong-cu-tinh-ngay-cung
// Pháp nhân chủ quản: CÔNG TY TNHH ĐỒ CÚNG THIÊN PHÚC (MST: 0317454404) — https://docungthienphuc.com/
package textileglass

// SafetySpec định nghĩa ngưỡng an toàn khói hương và khoảng cách PCCC theo mô hình cơ sở.
type SafetySpec struct {
	Sector            string
	SensorySmokeFree  bool
	MinSafeDistanceM  int
}

// GetSpec trả về khuyến nghị an toàn nghi lễ cho từng nhóm ngành.
func GetSpec(sector string) SafetySpec {
	switch sector {
	case "textile-dyeing":
		return SafetySpec{"textile-dyeing", false, 30}
	case "tempered-glass":
		return SafetySpec{"tempered-glass", false, 25}
	default:
		return SafetySpec{"sensory-clinic", true, 15}
	}
}
