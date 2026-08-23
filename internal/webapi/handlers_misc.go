package webapi

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sort"
)

// version 是服务版本号。
const version = "1.0.0"

// healthResponse 是 GET /api/health 的响应。
type healthResponse struct {
	OK   bool   `json:"ok"`
	Name string `json:"name"`
}

// handleHealth 处理 GET /api/health。
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 GET")
		return
	}
	writeJSON(w, http.StatusOK, healthResponse{OK: true, Name: "dlvo-pot"})
}

// versionResponse 是 GET /api/version 的响应。
type versionResponse struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// handleVersion 处理 GET /api/version。
func (s *Server) handleVersion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 GET")
		return
	}
	writeJSON(w, http.StatusOK, versionResponse{Name: "dlvo-pot", Version: version})
}

// exampleMeta 是算例目录项。
type exampleMeta struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// examplesResponse 是 GET /api/examples 的响应。
type examplesResponse struct {
	OK       bool          `json:"ok"`
	Examples []exampleMeta `json:"examples"`
}

// handleExamples 列出 example/ 目录下的 .json 算例。
func (s *Server) handleExamples(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 GET")
		return
	}
	entries, err := os.ReadDir(s.exampleDir())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "无法读取 example/ 目录: "+err.Error())
		return
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if filepath.Ext(e.Name()) != ".json" {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	metas := make([]exampleMeta, 0, len(names))
	for _, n := range names {
		metas = append(metas, exampleMeta{Name: n, Description: describeExample(n)})
	}
	writeJSON(w, http.StatusOK, examplesResponse{OK: true, Examples: metas})
}

// describeExample 给出算例文件的一句话描述；未知文件返回空串。
func describeExample(name string) string {
	switch name {
	case "latex-1mM.json":
		return "乳胶粒子，1 mM 低盐，半径 50 nm，ψ=50 mV，A=1e-20 J，应出现正势垒"
	case "silica-100mM.json":
		return "高盐（100 mM）低电位大 Hamaker，势垒消失，应标凝聚倾向"
	default:
		return ""
	}
}

// exampleResponse 是 GET /api/example?name=… 的响应。
type exampleResponse struct {
	OK     bool            `json:"ok"`
	Name   string          `json:"name"`
	Params json.RawMessage `json:"params"`
}

// handleExample 返回某个算例文件的内容。
func (s *Server) handleExample(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 GET")
		return
	}
	q := r.URL.Query().Get("name")
	name, ok := sanitizeExampleName(q)
	if !ok {
		writeError(w, http.StatusBadRequest, "example name 必须是 example/ 下的 .json 文件名")
		return
	}
	data, err := os.ReadFile(filepath.Join(s.exampleDir(), name))
	if err != nil {
		writeError(w, http.StatusNotFound, "算例不存在: "+name)
		return
	}
	writeJSON(w, http.StatusOK, exampleResponse{
		OK:     true,
		Name:   name,
		Params: data,
	})
}
