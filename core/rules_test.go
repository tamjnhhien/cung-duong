package core

import (
	"math"
	"testing"
)

func sampleSGToDalatRoute() []RoutePoint {
	return []RoutePoint{
		{Km: 0, Lat: 10.7800, Lon: 106.7001, Elevation: 12},
		{Km: 65.7, Lat: 10.9450, Lon: 107.1360, Elevation: 145},
		{Km: 110.7, Lat: 11.1980, Lon: 107.3500, Elevation: 153},
		{Km: 145.2, Lat: 11.3900, Lon: 107.5500, Elevation: 196},
		{Km: 188.4, Lat: 11.5479, Lon: 107.8077, Elevation: 827},
		{Km: 222.9, Lat: 11.5840, Lon: 108.0700, Elevation: 944},
		{Km: 268.8, Lat: 11.7350, Lon: 108.3700, Elevation: 968},
		{Km: 300.0, Lat: 11.9404, Lon: 108.4583, Elevation: 1429},
	}
}

func TestLuat1_TongGioLaiMotNgayKhongVuotMucNguoiDungChon(t *testing.T) {
	route := sampleSGToDalatRoute()
	// 300 km với 38 km/h -> ~473.68 phút lái (~7 giờ 54 phút)
	legs := SplitLegs(route, 38, []RestStop{{Km: 188.4, Minutes: 60}})

	t.Run("hop le: tong gio lai trong gioi han 8 gio (480 phut)", func(t *testing.T) {
		if len(legs) != 2 {
			t.Fatalf("ky vong 2 chang lai khi co 1 diem nghi, nhan duoc %d", len(legs))
		}
		if v := CheckDailyDriveLimit(legs, 480); v != nil {
			t.Fatalf("khong duoc bao vi pham khi tong gio lai <= 480 phut, nhan duoc: %+v", v)
		}
	})

	t.Run("co tinh vi pham: tong gio lai vuot gioi han 6 gio (360 phut)", func(t *testing.T) {
		v := CheckDailyDriveLimit(legs, 360)
		if v == nil {
			t.Fatalf("phai bao vi pham khi tong gio lai (~474 phut) vuot 360 phut")
		}
	})
}

func TestLuat2_CuMotChangDaiPhaiChenDiemNghi(t *testing.T) {
	route := sampleSGToDalatRoute()

	t.Run("hop le: co diem nghi o Bao Loc nen moi chang <= 300 phut", func(t *testing.T) {
		legs := SplitLegs(route, 38, []RestStop{{Km: 188.4, Minutes: 60}})
		if len(legs) != 2 {
			t.Fatalf("ky vong 2 chang, nhan duoc %d", len(legs))
		}
		if v := CheckRestBetweenLongLegs(legs, 300); v != nil {
			t.Fatalf("khong duoc bao vi pham khi moi chang deu <= 300 phut, nhan duoc: %+v", v)
		}
	})

	t.Run("co tinh vi pham: khong nghi giua chang 300 km (~474 phut > 300 phut)", func(t *testing.T) {
		legs := SplitLegs(route, 38, nil)
		if len(legs) != 1 {
			t.Fatalf("ky vong 1 chang khi khong nghi, nhan duoc %d", len(legs))
		}
		v := CheckRestBetweenLongLegs(legs, 300)
		if v == nil {
			t.Fatalf("phai bao vi pham khi chang dai 474 phut khong co diem nghi")
		}
	})
}

func TestLuat3_CanhBaoKhiGioToiDuKienSauHoangHon(t *testing.T) {
	route := sampleSGToDalatRoute()

	t.Run("hop le: xuat phat 07:00, toi Da Lat truoc hoang hon, darkKm = 0", func(t *testing.T) {
		res := PlanDay(PlanInput{
			Date:         "2026-12-31",
			DepartMinute: 7 * 60,
			SpeedKmh:     38,
			Rests:        []RestStop{{Km: 188.4, Minutes: 60}},
			Route:        route,
		})
		if !res.OK || res.Plan == nil {
			t.Fatalf("ky vong OK, nhan duoc %+v", res)
		}
		if res.Plan.DarkKm > 0.1 {
			t.Fatalf("ky vong darkKm = 0 khi di 7:00, nhan duoc %.2f", res.Plan.DarkKm)
		}
		if v := CheckArrivalAfterSunset(*res.Plan); v != nil {
			t.Fatalf("khong duoc canh bao hoang hon khi toi som, nhan duoc: %+v", v)
		}
	})

	t.Run("co tinh vi pham: xuat phat 09:00, toi Da Lat sau hoang hon, darkKm > 0", func(t *testing.T) {
		res := PlanDay(PlanInput{
			Date:         "2026-12-31",
			DepartMinute: 9 * 60,
			SpeedKmh:     38,
			Rests:        []RestStop{{Km: 188.4, Minutes: 60}},
			Route:        route,
		})
		if !res.OK || res.Plan == nil {
			t.Fatalf("ky vong OK, nhan duoc %+v", res)
		}
		last := res.Plan.Passings[len(res.Plan.Passings)-1]
		if !last.IsDark {
			t.Fatalf("diem cuoi phai la isDark=true khi xuat phat 09:00, arrive=%.1f sunset=%.1f", res.Plan.ArriveMinute, last.SunsetMinute)
		}
		if res.Plan.DarkKm <= 0 {
			t.Fatalf("ky vong darkKm > 0 khi toi sau hoang hon, nhan duoc %.2f", res.Plan.DarkKm)
		}
		if v := CheckArrivalAfterSunset(*res.Plan); v == nil {
			t.Fatalf("phai co canh bao khi gio toi du kien sau hoang hon")
		}
		if res.Plan.LatestDepartMinute == nil {
			t.Fatalf("phai tinh duoc latestDepartMinute")
		}
		// Kiem tra nguoc: di luc latestDepartMinute thi toi truoc hoac dung hoang hon.
		check := PlanDay(PlanInput{
			Date:         "2026-12-31",
			DepartMinute: *res.Plan.LatestDepartMinute,
			SpeedKmh:     38,
			Rests:        []RestStop{{Km: 188.4, Minutes: 60}},
			Route:        route,
		})
		if !check.OK || check.Plan == nil {
			t.Fatalf("ky vong OK voi latestDepartMinute")
		}
		checkLast := check.Plan.Passings[len(check.Plan.Passings)-1]
		if check.Plan.ArriveMinute > checkLast.SunsetMinute+0.01 {
			t.Fatalf("di luc latestDepartMinute (%.1f) van toi sau hoang hon (%.1f > %.1f)",
				*res.Plan.LatestDepartMinute, check.Plan.ArriveMinute, checkLast.SunsetMinute)
		}
	})
}

func TestHopDongValidateInputs(t *testing.T) {
	route := sampleSGToDalatRoute()

	cases := []struct {
		name  string
		input PlanInput
		want  string
	}{
		{
			name:  "BAD_DATE",
			input: PlanInput{Date: "2026-13-40", DepartMinute: 480, SpeedKmh: 38, Route: route},
			want:  "BAD_DATE",
		},
		{
			name:  "BAD_SPEED",
			input: PlanInput{Date: "2026-12-31", DepartMinute: 480, SpeedKmh: 0, Route: route},
			want:  "BAD_SPEED",
		},
		{
			name:  "BAD_ROUTE_SHORT",
			input: PlanInput{Date: "2026-12-31", DepartMinute: 480, SpeedKmh: 38, Route: route[:1]},
			want:  "BAD_ROUTE",
		},
		{
			name: "BAD_ROUTE_NON_INCREASING",
			input: PlanInput{
				Date:         "2026-12-31",
				DepartMinute: 480,
				SpeedKmh:     38,
				Route: []RoutePoint{
					{Km: 10, Lat: 10.78, Lon: 106.7, Elevation: 12},
					{Km: 10, Lat: 10.80, Lon: 106.8, Elevation: 20},
				},
			},
			want: "BAD_ROUTE",
		},
		{
			name:  "BAD_REST_NEGATIVE",
			input: PlanInput{Date: "2026-12-31", DepartMinute: 480, SpeedKmh: 38, Rests: []RestStop{{Km: 100, Minutes: -5}}, Route: route},
			want:  "BAD_REST",
		},
		{
			name:  "BAD_REST_OUT_OF_RANGE",
			input: PlanInput{Date: "2026-12-31", DepartMinute: 480, SpeedKmh: 38, Rests: []RestStop{{Km: 350, Minutes: 30}}, Route: route},
			want:  "BAD_REST",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := PlanDay(tc.input)
			if res.OK || res.Error != tc.want {
				t.Fatalf("ky vong error=%s, nhan duoc %+v", tc.want, res)
			}
		})
	}
}

func TestShortestPathOnRoadGraph(t *testing.T) {
	graph := RoadGraph{
		Waypoints: []Waypoint{
			{ID: "sg", Name: "Sài Gòn", Km: 0},
			{ID: "dg", Name: "Dầu Giây", Km: 66},
			{ID: "bl", Name: "Bảo Lộc", Km: 188},
			{ID: "dl", Name: "Đà Lạt", Km: 300},
		},
		Edges: []RoadEdge{
			{From: "sg", To: "dg", DistanceKm: 66},
			{From: "dg", To: "bl", DistanceKm: 122},
			{From: "bl", To: "dl", DistanceKm: 112},
			// Duong vong dai hon
			{From: "sg", To: "dl", DistanceKm: 420},
		},
	}
	path, ok := ShortestPath(graph, "sg", "dl")
	if !ok {
		t.Fatalf("phai tim thay duong tu sg den dl")
	}
	if len(path) != 4 || path[0].ID != "sg" || path[3].ID != "dl" {
		t.Fatalf("ky vong duong ngan nhat 4 diem qua dg va bl, nhan duoc %+v", path)
	}
	if math.Abs(path[3].Km-300) > 0.01 {
		t.Fatalf("diem cuoi phai o km 300, nhan duoc %.2f", path[3].Km)
	}
}
