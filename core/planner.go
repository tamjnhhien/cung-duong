package core

import (
	"math"
	"sort"
)

const kmEps = 1e-9

// PlanDay tính lịch trình đi đường theo đúng hợp đồng contract/core.d.ts.
func PlanDay(input PlanInput) PlanResult {
	year, month, day, ok := ParseDate(input.Date)
	if !ok {
		return PlanResult{OK: false, Error: "BAD_DATE"}
	}
	if math.IsNaN(input.SpeedKmh) || math.IsInf(input.SpeedKmh, 0) || input.SpeedKmh <= 0 {
		return PlanResult{OK: false, Error: "BAD_SPEED"}
	}
	if math.IsNaN(input.DepartMinute) || math.IsInf(input.DepartMinute, 0) {
		return PlanResult{OK: false, Error: "BAD_DATE"}
	}
	if len(input.Route) < 2 {
		return PlanResult{OK: false, Error: "BAD_ROUTE"}
	}
	for i, pt := range input.Route {
		if isBadFloat(pt.Km) || isBadFloat(pt.Lat) || isBadFloat(pt.Lon) || isBadFloat(pt.Elevation) {
			return PlanResult{OK: false, Error: "BAD_ROUTE"}
		}
		if pt.Lat < -90 || pt.Lat > 90 || pt.Lon < -180 || pt.Lon > 180 {
			return PlanResult{OK: false, Error: "BAD_ROUTE"}
		}
		if i == 0 && pt.Km < 0 {
			return PlanResult{OK: false, Error: "BAD_ROUTE"}
		}
		if i > 0 && pt.Km <= input.Route[i-1].Km {
			return PlanResult{OK: false, Error: "BAD_ROUTE"}
		}
	}

	startKm := input.Route[0].Km
	endKm := input.Route[len(input.Route)-1].Km
	rests := make([]RestStop, len(input.Rests))
	for i, r := range input.Rests {
		if isBadFloat(r.Km) || isBadFloat(r.Minutes) || r.Minutes < 0 {
			return PlanResult{OK: false, Error: "BAD_REST"}
		}
		if r.Km < startKm-kmEps || r.Km > endKm+kmEps {
			return PlanResult{OK: false, Error: "BAD_REST"}
		}
		rests[i] = r
	}
	sort.Slice(rests, func(i, j int) bool {
		return rests[i].Km < rests[j].Km
	})

	n := len(input.Route)
	passings := make([]Passing, n)
	for i, pt := range input.Route {
		driveMin := (pt.Km - startKm) / input.SpeedKmh * 60.0
		// Theo hợp đồng: ở chính chỗ nghỉ là lúc tới, chưa cộng giờ nghỉ.
		restBefore := sumRestsStrictlyBefore(rests, pt.Km)
		t := input.DepartMinute + driveMin + restBefore
		dl := ComputeDaylight(year, month, day, pt.Lat, pt.Lon)
		passings[i] = Passing{
			Km:            pt.Km,
			Minute:        t,
			SunriseMinute: dl.SunriseMinute,
			SunsetMinute:  dl.SunsetMinute,
			IsDark:        isTimeDark(t, dl),
		}
	}

	darkKm := computeDarkKm(input.Route, passings, rests, input.SpeedKmh)
	arriveMinute := passings[n-1].Minute
	totalTripMin := arriveMinute - input.DepartMinute
	destSunset := passings[n-1].SunsetMinute

	var latestPtr *float64
	if candidate := destSunset - totalTripMin; candidate >= 0 {
		val := candidate
		latestPtr = &val
	}

	return PlanResult{
		OK: true,
		Plan: &Plan{
			Passings:           passings,
			ArriveMinute:       arriveMinute,
			DarkKm:             darkKm,
			LatestDepartMinute: latestPtr,
		},
	}
}

func isBadFloat(v float64) bool {
	return math.IsNaN(v) || math.IsInf(v, 0)
}

func sumRestsStrictlyBefore(rests []RestStop, km float64) float64 {
	total := 0.0
	for _, r := range rests {
		if r.Km < km-kmEps {
			total += r.Minutes
		}
	}
	return total
}

func sumRestsUpTo(rests []RestStop, km float64) float64 {
	total := 0.0
	for _, r := range rests {
		if r.Km <= km+kmEps {
			total += r.Minutes
		}
	}
	return total
}

func mod1440(m float64) float64 {
	r := math.Mod(m, 1440.0)
	if r < 0 {
		r += 1440.0
	}
	return r
}

func isTimeDark(minute float64, dl Daylight) bool {
	t := mod1440(minute)
	return t < dl.SunriseMinute || t > dl.SunsetMinute
}

// computeDarkKm tách từng đoạn giữa hai điểm tuyến tại các điểm nghỉ bên trong
// rồi tính chính xác phần giao với khung tối (trước bình minh hoặc sau hoàng hôn).
func computeDarkKm(route []RoutePoint, passings []Passing, rests []RestStop, speedKmh float64) float64 {
	darkMinTotal := 0.0
	startKm := route[0].Km
	departMin := passings[0].Minute

	for i := 0; i < len(route)-1; i++ {
		a := route[i]
		b := route[i+1]
		// Trung bình bình minh/hoàng hôn của đoạn nhỏ (~4 km) đủ chính xác dưới 1 giây.
		dl := Daylight{
			SunriseMinute: 0.5 * (passings[i].SunriseMinute + passings[i+1].SunriseMinute),
			SunsetMinute:  0.5 * (passings[i].SunsetMinute + passings[i+1].SunsetMinute),
		}

		curKm := a.Km
		for _, r := range rests {
			if r.Km > curKm+kmEps && r.Km < b.Km-kmEps {
				t0 := departMin + (curKm-startKm)/speedKmh*60.0 + sumRestsUpTo(rests, curKm)
				t1 := t0 + (r.Km-curKm)/speedKmh*60.0
				darkMinTotal += darkOverlapMinutes(t0, t1, dl)
				curKm = r.Km
			}
		}
		t0 := departMin + (curKm-startKm)/speedKmh*60.0 + sumRestsUpTo(rests, curKm)
		t1 := t0 + (b.Km-curKm)/speedKmh*60.0
		darkMinTotal += darkOverlapMinutes(t0, t1, dl)
	}

	return darkMinTotal * speedKmh / 60.0
}

// darkOverlapMinutes tính tổng số phút trong khoảng [t0, t1] rơi vào ban đêm,
// xử lý đúng cả trường hợp hành trình vắt qua nửa đêm (t >= 1440).
func darkOverlapMinutes(t0, t1 float64, dl Daylight) float64 {
	if t1 <= t0 {
		return 0
	}
	dayStart := int(math.Floor(t0 / 1440.0))
	dayEnd := int(math.Floor(t1 / 1440.0))
	dark := 0.0
	for d := dayStart; d <= dayEnd; d++ {
		base := float64(d) * 1440.0
		dark += overlap(t0, t1, base, base+dl.SunriseMinute)
		dark += overlap(t0, t1, base+dl.SunsetMinute, base+1440.0)
	}
	return dark
}

func overlap(a0, a1, b0, b1 float64) float64 {
	lo := math.Max(a0, b0)
	hi := math.Min(a1, b1)
	if hi <= lo {
		return 0
	}
	return hi - lo
}
