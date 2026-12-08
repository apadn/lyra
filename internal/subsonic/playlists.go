package subsonic

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/apadn/lyra/internal/store"
)

func multiParam(r *http.Request, key string) []string {
	_ = r.ParseForm()
	vals := r.Form[key]
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func multiInt64(r *http.Request, key string) []int64 {
	var out []int64
	for _, v := range multiParam(r, key) {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			out = append(out, n)
		}
	}
	return out
}

func multiInt(r *http.Request, key string) []int {
	var out []int
	for _, v := range multiParam(r, key) {
		if n, err := strconv.Atoi(v); err == nil {
			out = append(out, n)
		}
	}
	return out
}

func canView(p *store.Playlist, u *store.User) bool {
	return p.Public || p.OwnerID == u.ID || u.IsAdmin
}

func canEdit(p *store.Playlist, u *store.User) bool {
	return p.OwnerID == u.ID || u.IsAdmin
}

func playlistJSON(p store.Playlist) map[string]any {
	owner := p.Owner
	if owner == "" {
		owner = "unknown"
	}
	return map[string]any{
		"id":        idStr(p.ID),
		"name":      p.Name,
		"owner":     owner,
		"comment":   p.Comment,
		"public":    p.Public,
		"songCount": p.SongCount,
		"duration":  int(p.Duration + 0.5),
		"created":   ts(p.CreatedAt),
		"changed":   ts(p.UpdatedAt),
		"coverArt":  "",
	}
}

func (s *Server) handlePlaylists(w http.ResponseWriter, user *store.User) {
	list, err := s.st.Playlists(user.ID, user.IsAdmin)
	if err != nil {
		s.fail(w, 0, "读取歌单失败")
		return
	}
	out := make([]any, 0, len(list))
	for _, p := range list {
		out = append(out, playlistJSON(p))
	}
	s.ok(w, map[string]any{"playlists": map[string]any{"playlist": out}})
}

func (s *Server) handlePlaylist(w http.ResponseWriter, r *http.Request, user *store.User) {
	id := queryInt64(r, "id")
	p, err := s.st.PlaylistByID(id)
	if err != nil {
		s.fail(w, 70, "歌单不存在")
		return
	}
	if !canView(p, user) {
		s.fail(w, 50, "无权访问该歌单")
		return
	}
	tracks, err := s.st.PlaylistTracks(id, user.ID)
	if err != nil {
		s.fail(w, 0, "读取歌单失败")
		return
	}
	entries := make([]any, 0, len(tracks))
	for _, t := range tracks {
		entries = append(entries, childJSON(t))
	}
	m := playlistJSON(*p)
	m["entry"] = entries
	m["allowedUser"] = []any{}
	s.ok(w, map[string]any{"playlist": m})
}

func (s *Server) handleCreatePlaylist(w http.ResponseWriter, r *http.Request, user *store.User) {
	name := strings.TrimSpace(param(r, "name"))
	if name == "" {
		name = strings.TrimSpace(r.FormValue("name"))
	}
	songIDs := multiInt64(r, "songId")
	playlistID := queryInt64(r, "playlistId")

	if playlistID > 0 {
		p, err := s.st.PlaylistByID(playlistID)
		if err != nil {
			s.fail(w, 70, "歌单不存在")
			return
		}
		if !canEdit(p, user) {
			s.fail(w, 50, "无权修改该歌单")
			return
		}
		// Replace contents: remove all indices then append.
		tracks, _ := s.st.PlaylistTracks(playlistID, user.ID)
		idx := make([]int, 0, len(tracks))
		for i := range tracks {
			idx = append(idx, i)
		}
		var namePtr *string
		if name != "" && name != p.Name {
			namePtr = &name
		}
		if err := s.st.UpdatePlaylist(playlistID, namePtr, nil, nil, songIDs, idx); err != nil {
			log.Printf("replace playlist: %v", err)
			s.fail(w, 0, "更新歌单失败")
			return
		}
		s.respondPlaylist(w, playlistID)
		return
	}

	if name == "" {
		name = "新建歌单"
	}
	id, err := s.st.CreatePlaylist(name, "", user.ID, false, songIDs)
	if err != nil {
		s.fail(w, 0, "创建歌单失败")
		return
	}
	s.respondPlaylist(w, id)
}

func (s *Server) respondPlaylist(w http.ResponseWriter, id int64) {
	p, err := s.st.PlaylistByID(id)
	if err != nil {
		s.fail(w, 70, "歌单不存在")
		return
	}
	tracks, _ := s.st.PlaylistTracks(id, 0)
	entries := make([]any, 0, len(tracks))
	for _, t := range tracks {
		entries = append(entries, childJSON(t))
	}
	m := playlistJSON(*p)
	m["entry"] = entries
	s.ok(w, map[string]any{"playlist": m})
}

func (s *Server) handleUpdatePlaylist(w http.ResponseWriter, r *http.Request, user *store.User) {
	id := queryInt64(r, "playlistId")
	p, err := s.st.PlaylistByID(id)
	if err != nil {
		s.fail(w, 70, "歌单不存在")
		return
	}
	if !canEdit(p, user) {
		s.fail(w, 50, "无权修改该歌单")
		return
	}
	var namePtr, commentPtr *string
	if v := strings.TrimSpace(param(r, "name")); v != "" {
		namePtr = &v
	}
	if vals, ok := r.URL.Query()["comment"]; ok {
		c := ""
		if len(vals) > 0 {
			c = vals[0]
		}
		commentPtr = &c
	}
	var publicPtr *bool
	if v := param(r, "public"); v != "" {
		b := v == "true" || v == "1"
		publicPtr = &b
	}
	add := multiInt64(r, "songIdToAdd")
	remove := multiInt(r, "songIndexToRemove")
	if err := s.st.UpdatePlaylist(id, namePtr, commentPtr, publicPtr, add, remove); err != nil {
		s.fail(w, 0, "更新歌单失败")
		return
	}
	s.ok(w, nil)
}

func (s *Server) handleDeletePlaylist(w http.ResponseWriter, r *http.Request, user *store.User) {
	id := queryInt64(r, "id")
	p, err := s.st.PlaylistByID(id)
	if err != nil {
		s.fail(w, 70, "歌单不存在")
		return
	}
	if !canEdit(p, user) {
		s.fail(w, 50, "无权删除该歌单")
		return
	}
	if err := s.st.DeletePlaylist(id); err != nil {
		s.fail(w, 0, "删除歌单失败")
		return
	}
	s.ok(w, nil)
}

func (s *Server) handleScrobble(w http.ResponseWriter, r *http.Request, user *store.User) {
	ids := multiInt64(r, "id")
	if len(ids) == 0 {
		if id := queryInt64(r, "id"); id > 0 {
			ids = []int64{id}
		}
	}
	submission := true
	if v := param(r, "submission"); v != "" {
		submission = v == "true" || v == "1"
	}
	for _, id := range ids {
		if err := s.st.Scrobble(user.ID, id, submission); err != nil {
			log.Printf("scrobble %d: %v", id, err)
		}
	}
	s.ok(w, nil)
}
