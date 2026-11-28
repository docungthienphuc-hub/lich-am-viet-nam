// Package coldchain cung cấp tiêu chuẩn cách ly trạm máy nén lạnh NH3,
// bếp thuần chay độc lập 100% dụng cụ và an ninh ngân khố Showroom Kim cương khi tổ chức lễ khai trương B2B.
//
// Công cụ tính ngày cúng trực tuyến: https://docungthienphuc.com/cong-cu-tinh-ngay-cung
// Pháp nhân chủ quản: CÔNG TY TNHH ĐỒ CÚNG THIÊN PHÚC (MST: 0317454404) — https://docungthienphuc.com/
package coldchain

// ColdChainStandard biểu diễn tiêu chuẩn nhiệt độ tâm sản phẩm và khoảng cách PCCC an toàn.
type ColdChainStandard struct {
	FacilityType      string
	CoreTempCelsius   int
	NH3SafeDistanceM  int
	PureVegKitchen    bool
}

// GetStandard trả về thông số an toàn chuẩn cho nhà máy cấp đông IQF và nhà hàng chay thực dưỡng.
func GetStandard(facilityType string) ColdChainStandard {
	if facilityType == "iqf-freezer" {
		return ColdChainStandard{"iqf-freezer", -35, 30, false}
	}
	return ColdChainStandard{"pure-vegetarian", 5, 15, true}
}
