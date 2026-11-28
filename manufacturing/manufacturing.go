// Package manufacturing cung cấp bộ quy chuẩn an toàn PCCC, phòng đo CMM,
// tháp hút bụi mùn cưa Cyclone và PCCC cao ốc cho lễ khai trương – khánh thành nhà máy & cơ sở đào tạo B2B.
//
// Công cụ tính ngày cúng trực tuyến: https://docungthienphuc.com/cong-cu-tinh-ngay-cung
// Pháp nhân chủ quản: CÔNG TY TNHH ĐỒ CÚNG THIÊN PHÚC (MST: 0317454404) — https://docungthienphuc.com/
package manufacturing

// FacilityRule biểu diễn khoảng cách cách ly lửa trần và yêu cầu 0% cồn đứng máy cho từng mô hình nhà xưởng.
type FacilityRule struct {
	Code              string
	MinFireClearanceM int
	ZeroAlcoholShift  bool
	AncestorDeity     string
}

// GetFacilityRule trả về quy chuẩn an toàn nghi lễ tương ứng với mã ngành sản xuất B2B.
func GetFacilityRule(code string) FacilityRule {
	switch code {
	case "cnc-metalwork":
		return FacilityRule{"cnc-metalwork", 25, true, "Tổ nghề Rèn Đúc – Cơ khí Kim loại"}
	case "fsc-woodwork":
		return FacilityRule{"fsc-woodwork", 30, true, "Lỗ Ban Tiên Sư – Tổ nghề Mộc"}
	case "offset-carton":
		return FacilityRule{"offset-carton", 25, true, "Thám hoa Lương Nhữ Hộc – Tổ nghề In"}
	default:
		return FacilityRule{"commercial-hub", 15, false, "Bản Xứ Thổ Địa – Ngũ Phương Tài Thần"}
	}
}
