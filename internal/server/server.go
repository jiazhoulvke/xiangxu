package server

import (
	"encoding/json"
	"regexp"
	"fmt"
	"log"
	"net/http"
	"strings"
	"github.com/jiaozhouke/xiangxu/internal/dict"
	"github.com/jiaozhouke/xiangxu/internal/render"
)

type Server struct {
	DictDir string
	dicts   *dict.Manager
}

func (s *Server) LoadDicts() error {
	s.dicts = dict.NewManager(s.DictDir)
	return s.dicts.Load()
}

func (s *Server) Close() {
	if s.dicts != nil {
		s.dicts.Close()
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == "GET" && r.URL.Path == "/translate":
		s.handleTranslate(w, r)
	case strings.HasPrefix(r.URL.Path, "/static/"):
		s.handleStatic(w, r)
	default:
		http.NotFound(w, r)
	}
}

type translateResponse struct {
	Query   string             `json:"query"`
	Format  string             `json:"format"`
	Results []translateResult `json:"results"`
}

type translateResult struct {
	Dict       string `json:"dict"`
	Definition string `json:"definition"`
}

func (s *Server) handleTranslate(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	format := r.URL.Query().Get("format")
	if q == "" {
		http.Error(w, "missing q parameter", http.StatusBadRequest)
		return
	}
	switch format {
	case "", "html", "terminal", "text":
	default:
		format = "html"
	}
	if format == "" {
		format = "html"
	}

	results := s.dicts.Lookup(q)
	resp := translateResponse{
		Query:   q,
		Format:  format,
		Results: make([]translateResult, 0, len(results)),
	}
	for _, r := range results {
		var def string
		switch format {
		case "terminal":
			def = stripANSI(render.RenderTerminal(string(r.Record)))
		case "text":
			def = render.RenderPlain(string(r.Record))
		default:
			def = rewriteResources(string(r.Record), r.DictName)
		}
		resp.Results = append(resp.Results, translateResult{
			Dict: r.DictName, Definition: def,
		})
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.Encode(resp)
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	parts := strings.SplitN(strings.TrimPrefix(r.URL.Path, "/static/"), "/", 2)
	if len(parts) != 2 {
		http.NotFound(w, r)
		return
	}
	dictName, path := parts[0], "/"+parts[1]
	data, ctype, ok := s.dicts.LookupResource(dictName, path)
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", ctype)
	w.Write(data)
}

func rewriteResources(htmlStr, dictName string) string {
	prefix := fmt.Sprintf("/static/%s/", dictName)
	result := htmlStr
	for _, attr := range []string{"href=", "src="} {
		result = replaceAttrPath(result, attr, prefix)
	}
	return result
}

func replaceAttrPath(src, attr, prefix string) string {
	var b strings.Builder
	remaining := src
	for {
		idx := strings.Index(remaining, attr)
		if idx < 0 {
			b.WriteString(remaining)
			break
		}
		b.WriteString(remaining[:idx+len(attr)])
		remaining = remaining[idx+len(attr):]
		if len(remaining) == 0 {
			break
		}
		quote := string(remaining[0])
		if quote != "\"" && quote != "'" {
			b.WriteString(remaining)
			break
		}
		b.WriteString(quote)
		remaining = remaining[1:]
		end := strings.Index(remaining, quote)
		if end < 0 {
			b.WriteString(remaining)
			break
		}
		path := remaining[:end]
		remaining = remaining[end+1:]
		if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") || strings.HasPrefix(path, "/") {
			b.WriteString(path)
		} else {
			path = strings.TrimPrefix(path, "./")
			path = strings.TrimPrefix(path, "../")
			b.WriteString(prefix + path)
		}
	}
	return b.String()
}

func Start(addr, dictDir string) error {
	srv := &Server{DictDir: dictDir}
	if err := srv.LoadDicts(); err != nil {
		return fmt.Errorf("load dicts: %w", err)
	}
	defer srv.Close()
	log.Printf("xiangxu server on %s", addr)
	return http.ListenAndServe(addr, srv)
}
var ansiPattern = regexp.MustCompile(`\[[0-9;]*m`)

func stripANSI(s string) string {
	return ansiPattern.ReplaceAllString(s, "")
}
