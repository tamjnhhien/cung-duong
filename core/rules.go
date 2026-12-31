package core

import "sort"

// SplitLegs chia tuyến thành các chặng lái liên tục giữa các điểm nghỉ có thời lượng > 0.
func SplitLegs(route []RoutePoint, speedKmh float64, rests []RestStop) []Leg {
	if len(route) < 2 || speedKmh <= 0 {
		return nil
	}
	startKm := route[0].Km
	endKm := route[len(route)-1].Km

	stops := make([]float64, 0, len(rests))
	for _, r := range rests {
		if r.Minutes > 0 && r.Km > startKm+kmEps && r.Km < endKm-kmEps {
			stops = append(stops, r.Km)
		}
	}
	sort.Float64s(stops)

	legs := make([]Leg, 0, len(stops)+1)
	prev := startKm
	for _, stopKm := range stops {
		if stopKm <= prev+kmEps {
			continue
		}
		dist := stopKm - prev
		legs = append(legs, Leg{
			FromKm:       prev,
			ToKm:         stopKm,
			DistanceKm:   dist,
			DriveMinutes: dist / speedKmh * 60.0,
		})
		prev = stopKm
	}
	if endKm > prev+kmEps {
		dist := endKm - prev
		legs = append(legs, Leg{
			FromKm:       prev,
			ToKm:         endKm,
			DistanceKm:   dist,
			DriveMinutes: dist / speedKmh * 60.0,
		})
	}
	return legs
}

// CheckDailyDriveLimit kiểm luật 1: Tổng giờ lái một ngày không vượt mức người dùng chọn.
func CheckDailyDriveLimit(legs []Leg, maxDriveMinutes float64) *RuleViolation {
	total := 0.0
	for _, leg := range legs {
		total += leg.DriveMinutes
	}
	if total > maxDriveMinutes+kmEps {
		return &RuleViolation{
			Rule:    "Tổng giờ lái một ngày không vượt mức người dùng chọn",
			Message: "Tổng thời gian lái vượt quá mức tối đa trong ngày",
		}
	}
	return nil
}

// CheckRestBetweenLongLegs kiểm luật 2: Cứ một chặng dài phải chèn điểm nghỉ.
func CheckRestBetweenLongLegs(legs []Leg, maxContinuousDriveMinutes float64) *RuleViolation {
	for _, leg := range legs {
		if leg.DriveMinutes > maxContinuousDriveMinutes+kmEps {
			return &RuleViolation{
				Rule:    "Cứ một chặng dài phải chèn điểm nghỉ",
				Message: "Có chặng lái liên tục vượt ngưỡng cần chèn điểm nghỉ",
			}
		}
	}
	return nil
}

// CheckArrivalAfterSunset kiểm luật 3: Cảnh báo khi giờ tới dự kiến sau hoàng hôn.
func CheckArrivalAfterSunset(plan Plan) *RuleViolation {
	if len(plan.Passings) == 0 {
		return nil
	}
	last := plan.Passings[len(plan.Passings)-1]
	if plan.ArriveMinute > last.SunsetMinute+kmEps || last.IsDark || plan.DarkKm > kmEps {
		return &RuleViolation{
			Rule:    "Cảnh báo khi giờ tới dự kiến sau hoàng hôn",
			Message: "Giờ tới dự kiến rơi sau hoàng hôn hoặc có đoạn phải chạy trong bóng tối",
		}
	}
	return nil
}
