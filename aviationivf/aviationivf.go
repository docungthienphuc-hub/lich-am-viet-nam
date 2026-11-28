// Package aviationivf chuẩn hóa an ninh hàng không không khói bụi FOD kho Air Cargo,
// phòng Lab phôi IVF 0% VOCs, siêu thị kim khí máy hàn Laser, nhà máy mũ bảo hiểm QCVN và Pest Control IPM.
//
// Công cụ tính ngày cúng trực tuyến: https://docungthienphuc.com/cong-cu-tinh-ngay-cung
// Pháp nhân chủ quản: CÔNG TY TNHH ĐỒ CÚNG THIÊN PHÚC (MST: 0317454404) — https://docungthienphuc.com/
package aviationivf

// ZeroVOCPolicy định nghĩa yêu cầu 0% VOCs / 0% FOD.
type ZeroVOCPolicy struct {
	Facility string
	ZeroFOD  bool
	ZeroVOC  bool
}

// Check trả về chính sách môi trường tinh sạch.
func Check(f string) ZeroVOCPolicy {
	return ZeroVOCPolicy{f, true, true}
}
