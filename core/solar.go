package core

import (
	"math"
)

const (
	degToRad        = math.Pi / 180.0
	radToDeg        = 180.0 / math.Pi
	vietnamUTCOffHr = 7.0
	// Góc thiên đỉnh chuẩn cho bình minh/hoàng hôn (tính cả khúc xạ khí quyển 0.833°).
	officialZenithDeg = 90.833
)

// ParseDate kiểm tra chuỗi YYYY-MM-DD hợp lệ mà không đụng đồng hồ hệ thống.
func ParseDate(s string) (year, month, day int, ok bool) {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return 0, 0, 0, false
	}
	y, ok1 := parseDigits(s[0:4])
	m, ok2 := parseDigits(s[5:7])
	d, ok3 := parseDigits(s[8:10])
	if !ok1 || !ok2 || !ok3 || y < 1900 || y > 2200 || m < 1 || m > 12 {
		return 0, 0, 0, false
	}
	maxDay := daysInMonth(y, m)
	if d < 1 || d > maxDay {
		return 0, 0, 0, false
	}
	return y, m, d, true
}

func parseDigits(s string) (int, bool) {
	val := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		val = val*10 + int(c-'0')
	}
	return val, true
}

func isLeapYear(y int) bool {
	return (y%4 == 0 && y%100 != 0) || (y%400 == 0)
}

func daysInMonth(y, m int) int {
	switch m {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if isLeapYear(y) {
			return 29
		}
		return 28
	default:
		return 0
	}
}

func dayOfYear(y, m, d int) int {
	n := d
	for mm := 1; mm < m; mm++ {
		n += daysInMonth(y, mm)
	}
	return n
}

// ComputeDaylight tính giờ mặt trời mọc và lặn (phút từ 0:00, UTC+7) theo công thức NOAA.
// Dùng công thức thiên văn thuần toán để lõi chạy độc lập, không cần mạng hay API ngoài.
func ComputeDaylight(year, month, day int, lat, lon float64) Daylight {
	n := float64(dayOfYear(year, month, day))
	// Góc năm tính theo trưa địa phương (gamma, radian).
	gamma := 2.0 * math.Pi / 365.0 * (n - 1.0)

	// Phương trình thời gian (phút) và độ lệch xích vĩ mặt trời (radian).
	eqTime := 229.18 * (0.000075 +
		0.001868*math.Cos(gamma) -
		0.032077*math.Sin(gamma) -
		0.014615*math.Cos(2*gamma) -
		0.040849*math.Sin(2*gamma))

	decl := 0.006918 -
		0.399912*math.Cos(gamma) +
		0.070257*math.Sin(gamma) -
		0.006758*math.Cos(2*gamma) +
		0.000907*math.Sin(2*gamma) -
		0.002697*math.Cos(3*gamma) +
		0.00148*math.Sin(3*gamma)

	latRad := lat * degToRad
	zenithRad := officialZenithDeg * degToRad

	cosHA := (math.Cos(zenithRad) / (math.Cos(latRad) * math.Cos(decl))) - math.Tan(latRad)*math.Tan(decl)
	if cosHA > 1.0 {
		// Vùng cực không có mặt trời mọc.
		return Daylight{SunriseMinute: 720, SunsetMinute: 720}
	}
	if cosHA < -1.0 {
		// Vùng cực mặt trời không lặn.
		return Daylight{SunriseMinute: 0, SunsetMinute: 1440}
	}

	haDeg := math.Acos(cosHA) * radToDeg
	tzOffsetMin := vietnamUTCOffHr * 60.0

	sunrise := 720.0 - 4.0*(lon+haDeg) - eqTime + tzOffsetMin
	sunset := 720.0 - 4.0*(lon-haDeg) - eqTime + tzOffsetMin

	return Daylight{
		SunriseMinute: sunrise,
		SunsetMinute:  sunset,
	}
}
