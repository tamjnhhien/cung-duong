package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"cung-duong/core"
)

type rawRoute struct {
	Note   string     `json:"note"`
	Points []rawPoint `json:"points"`
}

type rawPoint struct {
	Km        float64 `json:"km"`
	Lat       float64 `json:"lat"`
	Lon       float64 `json:"lon"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	Elevation float64 `json:"elevation"`
}

type milestoneSpec struct {
	ID   string
	Name string
	Frac float64
	X    float64
	Y    float64
}

type milestoneOut struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Frac      float64 `json:"frac"`
	Km        float64 `json:"km"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	Elevation float64 `json:"elevation"`
	PointIdx  int     `json:"pointIdx"`
}

type bundleOut struct {
	Note       string         `json:"note"`
	TotalKm    float64        `json:"totalKm"`
	Graph      core.RoadGraph `json:"graph"`
	Milestones []milestoneOut `json:"milestones"`
}

var sgDalatMilestones = []milestoneSpec{
	{ID: "sai-gon", Name: "Sài Gòn", Frac: 0.0, X: 296, Y: 531},
	{ID: "dau-giay", Name: "Dầu Giây", Frac: 0.219, X: 469, Y: 467},
	{ID: "dinh-quan", Name: "Định Quán", Frac: 0.369, X: 552, Y: 366},
	{ID: "madaguoi", Name: "Madaguôi", Frac: 0.484, X: 623, Y: 290},
	{ID: "bao-loc", Name: "Bảo Lộc", Frac: 0.628, X: 733, Y: 222},
	{ID: "di-linh", Name: "Di Linh", Frac: 0.743, X: 836, Y: 209},
	{ID: "duc-trong", Name: "Đức Trọng", Frac: 0.896, X: 954, Y: 145},
	{ID: "da-lat", Name: "Đà Lạt", Frac: 1.0, X: 982, Y: 64},
}

// builddata cắt dữ liệu tuyến từ docs/design/route.json thành đồ thị đường bộ dựng sẵn lúc build.
func main() {
	inPath := "docs/design/route.json"
	outPath := "web/public/graph.json"
	if len(os.Args) >= 3 {
		inPath = os.Args[1]
		outPath = os.Args[2]
	}

	rawBytes, err := os.ReadFile(inPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "lỗi đọc %s: %v\n", inPath, err)
		os.Exit(1)
	}
	var raw rawRoute
	if err := json.Unmarshal(rawBytes, &raw); err != nil {
		fmt.Fprintf(os.Stderr, "lỗi giải mã JSON: %v\n", err)
		os.Exit(1)
	}
	if len(raw.Points) < 2 {
		fmt.Fprintln(os.Stderr, "route.json cần ít nhất 2 điểm")
		os.Exit(1)
	}

	waypoints := make([]core.Waypoint, len(raw.Points))
	edges := make([]core.RoadEdge, 0, len(raw.Points)-1)
	for i, p := range raw.Points {
		waypoints[i] = core.Waypoint{
			ID:        fmt.Sprintf("p%02d", i),
			Km:        p.Km,
			Lat:       p.Lat,
			Lon:       p.Lon,
			X:         p.X,
			Y:         p.Y,
			Elevation: p.Elevation,
		}
		if i > 0 {
			prev := raw.Points[i-1]
			gain := p.Elevation - prev.Elevation
			if gain < 0 {
				gain = 0
			}
			edges = append(edges, core.RoadEdge{
				From:       fmt.Sprintf("p%02d", i-1),
				To:         fmt.Sprintf("p%02d", i),
				DistanceKm: math.Round((p.Km-prev.Km)*100) / 100,
				GainM:      gain,
			})
		}
	}

	totalKm := raw.Points[len(raw.Points)-1].Km
	n := len(raw.Points) - 1
	milestones := make([]milestoneOut, 0, len(sgDalatMilestones))
	for _, ms := range sgDalatMilestones {
		idx := int(math.Round(ms.Frac * float64(n)))
		if idx < 0 {
			idx = 0
		}
		if idx > n {
			idx = n
		}
		waypoints[idx].Name = ms.Name
		milestones = append(milestones, milestoneOut{
			ID:        ms.ID,
			Name:      ms.Name,
			Frac:      ms.Frac,
			Km:        raw.Points[idx].Km,
			X:         ms.X,
			Y:         ms.Y,
			Elevation: raw.Points[idx].Elevation,
			PointIdx:  idx,
		})
	}

	graph := core.RoadGraph{Waypoints: waypoints, Edges: edges}
	// Tự kiểm đồ thị dựng sẵn bằng Dijkstra ngay lúc build.
	path, ok := core.ShortestPath(graph, waypoints[0].ID, waypoints[n].ID)
	if !ok || len(path) != len(waypoints) {
		fmt.Fprintln(os.Stderr, "đồ thị đường bộ không liên thông từ đầu đến cuối")
		os.Exit(1)
	}

	bundle := bundleOut{
		Note:       raw.Note,
		TotalKm:    totalKm,
		Graph:      graph,
		Milestones: milestones,
	}

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "lỗi tạo thư mục %s: %v\n", filepath.Dir(outPath), err)
		os.Exit(1)
	}
	encoded, err := json.Marshal(bundle)
	if err != nil {
		fmt.Fprintf(os.Stderr, "lỗi mã hóa JSON: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(outPath, encoded, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "lỗi ghi %s: %v\n", outPath, err)
		os.Exit(1)
	}
	fmt.Printf("Đã dựng đồ thị đường bộ: %d điểm, %d cạnh -> %s (%d bytes)\n",
		len(waypoints), len(edges), outPath, len(encoded))
}
