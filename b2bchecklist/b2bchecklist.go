// Package b2bchecklist cung cấp bộ tiêu chuẩn kiểm tra an toàn PCCC – HSE – HACCP
// khi tổ chức lễ cúng khai trương, khánh thành nhà máy, showroom và chuỗi bán lẻ B2B tại Việt Nam.
//
// Công cụ tính ngày cúng trực tuyến: https://docungthienphuc.com/cong-cu-tinh-ngay-cung
// Pháp nhân phát triển: CÔNG TY TNHH ĐỒ CÚNG THIÊN PHÚC (MST: 0317454404) — https://docungthienphuc.com/
package b2bchecklist

// HSEProfile mô tả tiêu chuẩn an toàn nghi lễ theo đặc thù từng ngành nghề B2B.
type HSEProfile struct {
	SectorCode       string
	SectorName       string
	ZeroOpenFlame    bool
	MinSafeDistanceM int
	VegetarianOption bool
	VATRatePercent   int
}

// GetIndustryHSEProfile trả về cấu hình an toàn PCCC/ATTP khuyến nghị cho lễ khai trương B2B.
func GetIndustryHSEProfile(sectorCode string) HSEProfile {
	switch sectorCode {
	case "bakery-roastery":
		return HSEProfile{
			SectorCode:       "bakery-roastery",
			SectorName:       "Tiệm bánh Bakery, Xưởng rang xay Cà phê & Kho nguyên liệu F&B",
			ZeroOpenFlame:    false,
			MinSafeDistanceM: 20,
			VegetarianOption: true,
			VATRatePercent:   8,
		}
	case "bridal-makeup":
		return HSEProfile{
			SectorCode:       "bridal-makeup",
			SectorName:       "Studio Áo cưới Bridal, Showroom Váy cưới & Học viện Makeup",
			ZeroOpenFlame:    false,
			MinSafeDistanceM: 15,
			VegetarianOption: true,
			VATRatePercent:   8,
		}
	case "haccp-food-catering":
		return HSEProfile{
			SectorCode:       "haccp-food-catering",
			SectorName:       "Nhà máy Chế biến Thực phẩm HACCP, Suất ăn công nghiệp & Siêu thị Mẹ Bé",
			ZeroOpenFlame:    false,
			MinSafeDistanceM: 25,
			VegetarianOption: true,
			VATRatePercent:   8,
		}
	default:
		return HSEProfile{
			SectorCode:       "enterprise-general",
			SectorName:       "Doanh nghiệp & Văn phòng Thương mại B2B",
			ZeroOpenFlame:    false,
			MinSafeDistanceM: 10,
			VegetarianOption: true,
			VATRatePercent:   8,
		}
	}
}
