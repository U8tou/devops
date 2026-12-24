package devflow

import "testing"

// 模拟 feiyu 流程：根 -> UAT/PROD 并行分支，每支再分启动前端/后端
func TestTopoOrderedNodes_depthFirstSiblingOrder(t *testing.T) {
	nodes := []FlowNode{
		{ID: "build", Position: struct {
			X float64 `json:"x"`
			Y float64 `json:"y"`
		}{X: 0, Y: 100}},
		{ID: "uat", Position: struct {
			X float64 `json:"x"`
			Y float64 `json:"y"`
		}{X: 200, Y: 0}},
		{ID: "uat-fe", Position: struct {
			X float64 `json:"x"`
			Y float64 `json:"y"`
		}{X: 400, Y: 0}},
		{ID: "uat-be", Position: struct {
			X float64 `json:"x"`
			Y float64 `json:"y"`
		}{X: 400, Y: 120}},
		{ID: "prod", Position: struct {
			X float64 `json:"x"`
			Y float64 `json:"y"`
		}{X: 200, Y: 200}},
		{ID: "prod-fe", Position: struct {
			X float64 `json:"x"`
			Y float64 `json:"y"`
		}{X: 400, Y: 200}},
		{ID: "prod-be", Position: struct {
			X float64 `json:"x"`
			Y float64 `json:"y"`
		}{X: 400, Y: 320}},
	}
	edges := []FlowEdge{
		{Source: "build", Target: "uat"},
		{Source: "build", Target: "prod"},
		{Source: "uat", Target: "uat-fe"},
		{Source: "uat", Target: "uat-be"},
		{Source: "prod", Target: "prod-fe"},
		{Source: "prod", Target: "prod-be"},
	}

	got := TopoOrderedNodes(nodes, edges)
	want := []string{"build", "uat", "uat-fe", "uat-be", "prod", "prod-fe", "prod-be"}
	if len(got) != len(want) {
		t.Fatalf("len=%d want=%d", len(got), len(want))
	}
	for i, id := range want {
		if got[i].ID != id {
			t.Fatalf("index %d: got %q want %q (full=%v)", i, got[i].ID, id, idsOf(got))
		}
	}
}

func idsOf(nodes []FlowNode) []string {
	out := make([]string, len(nodes))
	for i := range nodes {
		out[i] = nodes[i].ID
	}
	return out
}

// PROD 的 X 更小（更靠左）但 Y 更大（更靠下）时，仍应先执行上方的 UAT。
func TestTopoOrderedNodes_siblingYBeforeX(t *testing.T) {
	nodes := []FlowNode{
		{ID: "build", Position: struct {
			X float64 `json:"x"`
			Y float64 `json:"y"`
		}{X: 0, Y: 100}},
		{ID: "uat", Position: struct {
			X float64 `json:"x"`
			Y float64 `json:"y"`
		}{X: 260, Y: 40}},
		{ID: "prod", Position: struct {
			X float64 `json:"x"`
			Y float64 `json:"y"`
		}{X: 240, Y: 220}},
	}
	edges := []FlowEdge{
		{Source: "build", Target: "uat"},
		{Source: "build", Target: "prod"},
	}

	got := TopoOrderedNodes(nodes, edges)
	if len(got) != 3 {
		t.Fatalf("len=%d", len(got))
	}
	if got[1].ID != "uat" {
		t.Fatalf("second node got %q want uat (full=%v)", got[1].ID, idsOf(got))
	}
}
