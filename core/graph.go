package core

import (
	"container/heap"
	"math"
)

type pqItem struct {
	id   string
	dist float64
}

// minHeap cài đặt container/heap.Interface để Dijkstra luôn rút đỉnh có khoảng cách nhỏ nhất O(log V).
type minHeap []pqItem

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].dist < h[j].dist }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(pqItem)) }
func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

// ShortestPath tìm tuyến ngắn nhất giữa hai điểm trên đồ thị đường bộ dựng sẵn bằng Dijkstra.
func ShortestPath(graph RoadGraph, startID, goalID string) ([]Waypoint, bool) {
	nodes := make(map[string]Waypoint, len(graph.Waypoints))
	for _, wp := range graph.Waypoints {
		nodes[wp.ID] = wp
	}
	if _, ok := nodes[startID]; !ok {
		return nil, false
	}
	if _, ok := nodes[goalID]; !ok {
		return nil, false
	}

	adj := make(map[string][]RoadEdge, len(graph.Waypoints))
	for _, e := range graph.Edges {
		if e.DistanceKm < 0 {
			continue
		}
		adj[e.From] = append(adj[e.From], e)
	}

	dist := make(map[string]float64, len(graph.Waypoints))
	prev := make(map[string]string, len(graph.Waypoints))
	for id := range nodes {
		dist[id] = math.Inf(1)
	}
	dist[startID] = 0

	pq := &minHeap{{id: startID, dist: 0}}
	heap.Init(pq)

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(pqItem)
		// Bỏ qua bản ghi cũ trong heap khi đã tìm được đường ngắn hơn tới cur.id.
		if cur.dist > dist[cur.id] {
			continue
		}
		if cur.id == goalID {
			break
		}
		for _, edge := range adj[cur.id] {
			nd := cur.dist + edge.DistanceKm
			if nd < dist[edge.To] {
				dist[edge.To] = nd
				prev[edge.To] = cur.id
				heap.Push(pq, pqItem{id: edge.To, dist: nd})
			}
		}
	}

	if math.IsInf(dist[goalID], 1) {
		return nil, false
	}

	rev := make([]Waypoint, 0, len(nodes))
	for cur := goalID; ; {
		rev = append(rev, nodes[cur])
		if cur == startID {
			break
		}
		p, ok := prev[cur]
		if !ok {
			return nil, false
		}
		cur = p
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev, true
}
