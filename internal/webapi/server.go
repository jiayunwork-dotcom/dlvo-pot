package webapi

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Server 持有路由与静态资源目录。
type Server struct {
	// Root 是仓根目录，用于定位 example/ 与 web/。
	Root string
}

// NewServer 构造路由。root 指向仓根（包含 example/ 与 web/）。
func NewServer(root string) (http.Handler, error) {
	s := &Server{Root: root}
	mux := http.NewServeMux()

	mux.HandleFunc("/api/v", s.handleV)
	mux.HandleFunc("/api/curve", s.handleCurve)
	mux.HandleFunc("/api/check", s.handleCheck)
	mux.HandleFunc("/api/examples", s.handleExamples)
	mux.HandleFunc("/api/example", s.handleExample)
	mux.HandleFunc("/api/model", s.handleModel)
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/version", s.handleVersion)

	webDir := filepath.Join(root, "web")
	if st, err := os.Stat(webDir); err != nil || !st.IsDir() {
		return nil, &SetupError{Msg: "web/ 目录缺失，无法提供前端"}
	}
	mux.Handle("/", http.FileServer(http.Dir(webDir)))
	return mux, nil
}

// SetupError 描述服务启动期的配置错误。
type SetupError struct {
	Msg string
}

// Error 实现 error 接口。
func (e *SetupError) Error() string {
	return e.Msg
}

// exampleDir 返回 example 目录绝对路径。
func (s *Server) exampleDir() string {
	return filepath.Join(s.Root, "example")
}

// sanitizeExampleName 只允许 example 目录内的 JSON 文件名，
// 阻断路径穿越（../../ 之类）。
func sanitizeExampleName(name string) (string, bool) {
	if name == "" {
		return "", false
	}
	if strings.Contains(name, "/") || strings.Contains(name, "\\") {
		return "", false
	}
	if !strings.HasSuffix(name, ".json") {
		return "", false
	}
	if name != filepath.Base(name) {
		return "", false
	}
	return name, true
}
