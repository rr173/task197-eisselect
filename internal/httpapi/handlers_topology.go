package httpapi

import (
	"net/http"
	"strconv"

	"task197-eisselect/internal/model"
)

// handleCreateTopology 登记候选电路拓扑。
func (s *Server) handleCreateTopology(w http.ResponseWriter, r *http.Request) {
	var req model.CreateTopologyRequest
	if !readJSON(w, r, &req) {
		return
	}
	top, nodes, err := s.App.CreateTopology(req)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"topology": top,
		"nodes":    nodes,
	})
}

// handleListTopologies 列出拓扑。
func (s *Server) handleListTopologies(w http.ResponseWriter, _ *http.Request) {
	list, err := s.App.ListTopologies()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handleGetTopology 查询拓扑。
func (s *Server) handleGetTopology(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	top, err := s.App.GetTopology(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, top)
}

// handleGetTopologyNodes 查询拓扑节点序列。
func (s *Server) handleGetTopologyNodes(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	nodes, err := s.App.GetTopologyNodes(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, nodes)
}

// handleUpdateTopology 更新拓扑描述与元件边界。
func (s *Server) handleUpdateTopology(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var req model.UpdateTopologyRequest
	if !readJSON(w, r, &req) {
		return
	}
	top, nodes, err := s.App.UpdateTopology(id, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"topology": top, "nodes": nodes})
}

// handleDisableTopology 停用拓扑。
func (s *Server) handleDisableTopology(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	top, err := s.App.DisableTopology(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, top)
}

// handleRecoverTopology 恢复 failed 拓扑为可运行。
func (s *Server) handleRecoverTopology(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	top, err := s.App.RecoverTopology(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, top)
}

// handleEvaluateImpedance 按参数预览拓扑在指定频率的阻抗。
// 查询参数：freq=<Hz>&values=1,2,3...
func (s *Server) handleEvaluateImpedance(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	freqStr := r.URL.Query().Get("freq")
	freq, err := strconv.ParseFloat(freqStr, 64)
	if err != nil || freq <= 0 {
		writeErr(w, model.NewError(model.ErrInvalidInput, "freq 参数非法"))
		return
	}
	values, err := parseFloatList(r.URL.Query().Get("values"))
	if err != nil {
		writeErr(w, err)
		return
	}
	re, im, err := s.App.EvaluateImpedance(id, freq, values)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{
		"real_ohm": re, "imag_ohm": im, "frequency_hz": freq,
	})
}

// parseFloatList 解析逗号分隔的浮点列表。
func parseFloatList(s string) ([]float64, error) {
	if s == "" {
		return nil, model.NewError(model.ErrInvalidInput, "values 参数为空")
	}
	var out []float64
	for _, part := range splitCSV(s) {
		v, err := strconv.ParseFloat(part, 64)
		if err != nil {
			return nil, model.Errorf(model.ErrInvalidInput, "values 含非法数值 %q", part)
		}
		out = append(out, v)
	}
	return out, nil
}

// splitCSV 按逗号切分并去掉空白。
func splitCSV(s string) []string {
	var out []string
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ',' {
			part := trimSpace(s[start:i])
			if part != "" {
				out = append(out, part)
			}
			start = i + 1
		}
	}
	return out
}

// trimSpace 去除首尾空白。
func trimSpace(s string) string {
	lo, hi := 0, len(s)
	for lo < hi && (s[lo] == ' ' || s[lo] == '\t') {
		lo++
	}
	for hi > lo && (s[hi-1] == ' ' || s[hi-1] == '\t') {
		hi--
	}
	return s[lo:hi]
}
