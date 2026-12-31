package core

// Waypoint là một điểm mốc trên cung đường (mô hình dữ liệu trong brief).
type Waypoint struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Km        float64 `json:"km"`
	Lat       float64 `json:"lat"`
	Lon       float64 `json:"lon"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	Elevation float64 `json:"elevation"`
}

// RoadEdge là một cạnh đường bộ nối hai Waypoint trong đồ thị dựng sẵn lúc build.
type RoadEdge struct {
	From       string  `json:"from"`
	To         string  `json:"to"`
	DistanceKm float64 `json:"distanceKm"`
	GainM      float64 `json:"gainM"`
}

// RoadGraph chứa đồ thị đường bộ dựng sẵn khi build.
type RoadGraph struct {
	Waypoints []Waypoint `json:"waypoints"`
	Edges     []RoadEdge `json:"edges"`
}

// Leg biểu diễn một chặng chạy liên tục giữa hai điểm dừng/nghỉ.
type Leg struct {
	FromKm       float64
	ToKm         float64
	DistanceKm   float64
	DriveMinutes float64
}

// RestStop là điểm nghỉ dọc đường.
type RestStop struct {
	Km      float64 `json:"km"`
	Minutes float64 `json:"minutes"`
}

// Daylight là giờ mặt trời mọc và lặn (phút từ 0:00 giờ Việt Nam UTC+7) tại một toạ độ.
type Daylight struct {
	SunriseMinute float64
	SunsetMinute  float64
}

// RoutePoint khớp chính xác với contract/core.d.ts.
type RoutePoint struct {
	Km        float64 `json:"km"`
	Lat       float64 `json:"lat"`
	Lon       float64 `json:"lon"`
	Elevation float64 `json:"elevation"`
}

// PlanInput khớp chính xác với contract/core.d.ts.
type PlanInput struct {
	Date         string       `json:"date"`
	DepartMinute float64      `json:"departMinute"`
	SpeedKmh     float64      `json:"speedKmh"`
	Rests        []RestStop   `json:"rests"`
	Route        []RoutePoint `json:"route"`
}

// Passing khớp chính xác với contract/core.d.ts.
type Passing struct {
	Km            float64 `json:"km"`
	Minute        float64 `json:"minute"`
	SunriseMinute float64 `json:"sunriseMinute"`
	SunsetMinute  float64 `json:"sunsetMinute"`
	IsDark        bool    `json:"isDark"`
}

// Plan khớp chính xác với contract/core.d.ts.
type Plan struct {
	Passings           []Passing `json:"passings"`
	ArriveMinute       float64   `json:"arriveMinute"`
	DarkKm             float64   `json:"darkKm"`
	LatestDepartMinute *float64  `json:"latestDepartMinute"`
}

// PlanResult khớp chính xác với contract/core.d.ts.
type PlanResult struct {
	OK    bool   `json:"ok"`
	Plan  *Plan  `json:"plan,omitempty"`
	Error string `json:"error,omitempty"`
}

// RuleViolation mô tả một vi phạm luật nghiệp vụ.
type RuleViolation struct {
	Rule    string
	Message string
}

// PlanDay tính lịch trình ngày đi đường theo hợp đồng contract/core.d.ts.
func PlanDay(input PlanInput) PlanResult {
	return PlanResult{OK: false, Error: "BAD_ROUTE"}
}

// SplitLegs chia tuyến thành các chặng lái liên tục giữa các điểm nghỉ.
func SplitLegs(route []RoutePoint, speedKmh float64, rests []RestStop) []Leg {
	return nil
}

// CheckDailyDriveLimit kiểm luật 1: Tổng giờ lái một ngày không vượt mức người dùng chọn.
func CheckDailyDriveLimit(legs []Leg, maxDriveMinutes float64) *RuleViolation {
	return nil
}

// CheckRestBetweenLongLegs kiểm luật 2: Cứ một chặng dài phải chèn điểm nghỉ.
func CheckRestBetweenLongLegs(legs []Leg, maxContinuousDriveMinutes float64) *RuleViolation {
	return nil
}

// CheckArrivalAfterSunset kiểm luật 3: Cảnh báo khi giờ tới dự kiến sau hoàng hôn.
func CheckArrivalAfterSunset(plan Plan) *RuleViolation {
	return nil
}

// ShortestPath tìm đường ngắn nhất giữa hai điểm trên đồ thị đường bộ dựng sẵn (Dijkstra).
func ShortestPath(graph RoadGraph, startID, goalID string) ([]Waypoint, bool) {
	return nil, false
}
