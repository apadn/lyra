package subsonic

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

var setupMu sync.Mutex

// handleSetup drives first-run initialization from the web interface: the
// account is created by the visitor, never from environment variables.
func (s *Server) handleSetup(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		writeJSON(w, map[string]any{"needed": s.st.CountUsers() == 0})
		return
	case http.MethodPost:
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		setupFail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	name := strings.TrimSpace(body.Username)
	if msg := checkUsername(name); msg != "" {
		setupFail(w, http.StatusBadRequest, msg)
		return
	}
	if n := utf8.RuneCountInString(body.Password); n < 6 || n > 128 {
		setupFail(w, http.StatusBadRequest, "密码需要 6 到 128 个字符")
		return
	}

	setupMu.Lock()
	defer setupMu.Unlock()
	if s.st.CountUsers() > 0 {
		setupFail(w, http.StatusConflict, "已经初始化过了，请直接登录")
		return
	}
	if _, err := s.st.CreateUser(name, s.crypt.Encrypt(body.Password), true, ""); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			setupFail(w, http.StatusConflict, "用户名已被占用")
			return
		}
		log.Printf("创建管理员失败: %v", err)
		setupFail(w, http.StatusInternalServerError, "创建账号失败")
		return
	}
	log.Printf("已创建管理员账号: %s", name)
	writeJSON(w, map[string]any{"ok": true, "username": name})
}

func checkUsername(name string) string {
	n := utf8.RuneCountInString(name)
	if n < 2 || n > 32 {
		return "用户名需要 2 到 32 个字符"
	}
	for _, r := range name {
		if unicode.IsSpace(r) || unicode.IsControl(r) || r == '/' || r == '\\' {
			return "用户名不能包含空格或斜杠"
		}
	}
	return ""
}

func setupFail(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": msg})
}
