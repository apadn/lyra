package subsonic

import (
	"net/http"
	"strings"

	"github.com/apadn/lyra/internal/store"
)

func userJSON(u store.User) map[string]any {
	return map[string]any{
		"username":            u.Username,
		"email":               u.Email,
		"scrobblingEnabled":   true,
		"adminRole":           u.IsAdmin,
		"settingsRole":        u.IsAdmin,
		"downloadRole":        true,
		"uploadRole":          false,
		"playlistRole":        true,
		"coverArtRole":        true,
		"commentRole":         false,
		"podcastRole":         false,
		"streamRole":          true,
		"jukeboxRole":         false,
		"shareRole":           false,
		"videoConversionRole": false,
		"folder":              []any{map[string]any{"id": "1", "name": "音乐库"}},
	}
}

func (s *Server) handleGetUser(w http.ResponseWriter, r *http.Request, user *store.User) {
	name := param(r, "username")
	if name == "" {
		name = user.Username
	}
	if name != user.Username && !user.IsAdmin {
		s.fail(w, 50, "无权查看其他用户")
		return
	}
	u, err := s.st.UserByName(name)
	if err != nil {
		s.fail(w, 70, "用户不存在")
		return
	}
	s.ok(w, map[string]any{"user": userJSON(*u)})
}

func (s *Server) handleGetUsers(w http.ResponseWriter, user *store.User) {
	if !user.IsAdmin {
		s.fail(w, 50, "需要管理员权限")
		return
	}
	list, err := s.st.Users()
	if err != nil {
		s.fail(w, 0, "读取用户失败")
		return
	}
	out := make([]any, 0, len(list))
	for _, u := range list {
		out = append(out, userJSON(u))
	}
	s.ok(w, map[string]any{"users": map[string]any{"user": out}})
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request, user *store.User) {
	if !user.IsAdmin {
		s.fail(w, 50, "需要管理员权限")
		return
	}
	username := strings.TrimSpace(param(r, "username"))
	password := param(r, "password")
	if username == "" || password == "" {
		s.fail(w, 10, "用户名和密码不能为空")
		return
	}
	if _, err := s.st.UserByName(username); err == nil {
		s.fail(w, 0, "用户已存在")
		return
	}
	isAdmin := queryBool(r, "adminRole")
	if _, err := s.st.CreateUser(username, s.crypt.Encrypt(password), isAdmin, param(r, "email")); err != nil {
		s.fail(w, 0, "创建用户失败")
		return
	}
	s.ok(w, nil)
}

func (s *Server) handleUpdateUser(w http.ResponseWriter, r *http.Request, user *store.User) {
	username := strings.TrimSpace(param(r, "username"))
	if username == "" {
		s.fail(w, 10, "缺少用户名")
		return
	}
	if !user.IsAdmin && username != user.Username {
		s.fail(w, 50, "无权修改其他用户")
		return
	}
	target, err := s.st.UserByName(username)
	if err != nil {
		s.fail(w, 70, "用户不存在")
		return
	}
	isAdmin := target.IsAdmin
	if v := param(r, "adminRole"); v != "" && user.IsAdmin {
		isAdmin = v == "true" || v == "1"
	}
	if target.Username == user.Username && target.IsAdmin && !isAdmin {
		s.fail(w, 50, "不能撤销自己的管理员权限")
		return
	}
	email := target.Email
	if v := param(r, "email"); v != "" {
		email = v
	}
	enc := ""
	if pw := param(r, "password"); pw != "" {
		enc = s.crypt.Encrypt(pw)
	}
	if err := s.st.UpdateUser(target.ID, email, isAdmin, enc); err != nil {
		s.fail(w, 0, "更新用户失败")
		return
	}
	s.ok(w, nil)
}

func (s *Server) handleDeleteUser(w http.ResponseWriter, r *http.Request, user *store.User) {
	if !user.IsAdmin {
		s.fail(w, 50, "需要管理员权限")
		return
	}
	username := strings.TrimSpace(param(r, "username"))
	if username == user.Username {
		s.fail(w, 50, "不能删除当前登录用户")
		return
	}
	target, err := s.st.UserByName(username)
	if err != nil {
		s.fail(w, 70, "用户不存在")
		return
	}
	if err := s.st.DeleteUser(target.ID); err != nil {
		s.fail(w, 0, "删除用户失败")
		return
	}
	s.ok(w, nil)
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request, user *store.User) {
	username := strings.TrimSpace(param(r, "username"))
	if username == "" {
		username = user.Username
	}
	if username != user.Username && !user.IsAdmin {
		s.fail(w, 50, "无权修改其他用户密码")
		return
	}
	password := param(r, "password")
	if password == "" {
		s.fail(w, 10, "新密码不能为空")
		return
	}
	target, err := s.st.UserByName(username)
	if err != nil {
		s.fail(w, 70, "用户不存在")
		return
	}
	if err := s.st.SetUserPassword(target.ID, s.crypt.Encrypt(password)); err != nil {
		s.fail(w, 0, "修改密码失败")
		return
	}
	s.ok(w, nil)
}
