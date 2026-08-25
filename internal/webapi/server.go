package webapi

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type Server struct {
	Root string
}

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

type SetupError struct {
	Msg string
}

func (e *SetupError) Error() string {
	return e.Msg
}

func (s *Server) exampleDir() string {
	return filepath.Join(s.Root, "example")
}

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
