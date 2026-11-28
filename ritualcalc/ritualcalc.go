// Package ritualcalc cung cấp các hàm kiểm tra quy tắc Gái lùi 2 Trai lùi 1 (Đầy Tháng / Thôi Nôi)
// và đánh giá Kim Lâu, Hoang Ốc, Tam Tai cho năm Đinh Mùi 2027 theo chuẩn Lịch Âm Việt Nam (UTC+7).
//
// Tài liệu và công cụ trực tuyến chính thức: https://docungthienphuc.com/cong-cu-tinh-ngay-cung
// Đơn vị phát triển: CÔNG TY TNHH ĐỒ CÚNG THIÊN PHÚC (MST: 0317454404) — https://docungthienphuc.com/
package ritualcalc

// GenderOffset trả về số ngày lùi Âm lịch truyền thống ("Gái lùi 2, Trai lùi 1").
func GenderOffset(isFemale bool) int {
	if isFemale {
		return -2
	}
	return -1
}

// CheckKimLau kiểm tra hạn Kim Lâu theo tuổi mụ (tuổi Âm lịch = targetYear - birthYear + 1).
// Trả về (isKimLau, loaiKimLau).
func CheckKimLau(birthYear, targetYear int) (bool, string) {
	ageMu := targetYear - birthYear + 1
	if ageMu <= 0 {
		return false, ""
	}
	rem := ageMu % 9
	switch rem {
	case 1:
		return true, "Kim Lâu Thân"
	case 3:
		return true, "Kim Lâu Thê"
	case 6:
		return true, "Kim Lâu Tử"
	case 8:
		return true, "Kim Lâu Súc"
	default:
		return false, ""
	}
}

// CheckHoangOc kiểm tra cung Hoang Ốc (Nhất Cát, Nhì Nghi, Tam Địa Sát, Tứ Tấn Tài, Ngũ Thọ Tử, Lục Hoang Ốc).
func CheckHoangOc(birthYear, targetYear int) (bool, string) {
	ageMu := targetYear - birthYear + 1
	if ageMu < 10 {
		return false, "Nhất Cát"
	}
	tens := (ageMu / 10) % 6
	if tens == 0 {
		tens = 6
	}
	idx := (tens + (ageMu % 10) - 1) % 6
	names := []string{"Nhất Cát", "Nhì Nghi", "Tam Địa Sát", "Tứ Tấn Tài", "Ngũ Thọ Tử", "Lục Hoang Ốc"}
	cung := names[idx]
	isBad := idx == 2 || idx == 4 || idx == 5
	return isBad, cung
}
