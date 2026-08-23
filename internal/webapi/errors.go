package webapi

import (
	"encoding/json"
	"net/http"
)

// errorBody 是所有 API 失败的统一错误体。
//
// 前端只读 error 字段展示；CLI 用相同结构。绝不在失败时返回
// 半成品数值。
type errorBody struct {
	OK    bool   `json:"ok"`
	Error string `json:"error"`
}

// writeJSON 以 content-type application/json 写出响应。
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

// writeError 写出统一错误体。
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorBody{OK: false, Error: msg})
}
