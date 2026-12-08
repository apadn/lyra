package subsonic

import (
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/apadn/lyra/internal/auth"
	"github.com/apadn/lyra/internal/config"
	"github.com/apadn/lyra/internal/scanner"
	"github.com/apadn/lyra/internal/store"
	"github.com/apadn/lyra/internal/transcode"
)

const apiVersion = "1.16.1"

type Server struct {
	cfg   config.Config
	st    *store.Store
	sc    *scanner.Scanner
	tr    *transcode.Transcoder
	crypt *auth.Cipher
	ver   string
}

func New(cfg config.Config, st *store.Store, sc *scanner.Scanner, tr *transcode.Transcoder, crypt *auth.Cipher, version string) *Server {
	return &Server{cfg: cfg, st: st, sc: sc, tr: tr, crypt: crypt, ver: version}
}

func (s *Server) Version() string { return s.ver }

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	switch {
	case strings.HasPrefix(path, "/rest/"):
		s.handleREST(w, r)
	case path == "/api/version":
		writeJSON(w, map[string]any{"name": "Lyra", "version": s.ver})
	case path == "/api/setup":
		s.handleSetup(w, r)
	case path == "/api/stats":
		s.handleStats(w, r)
	case path == "/healthz":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok"))
	case path == "/api/cover":
		s.handleCover(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	if _, code, msg := s.authenticate(r); code != 0 {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": msg})
		return
	}
	st := s.st.Stats()
	writeJSON(w, map[string]any{
		"tracks":    st.Tracks,
		"albums":    st.Albums,
		"artists":   st.Artists,
		"playlists": st.Playlists,
		"duration":  st.Duration,
		"lossless":  st.Lossless,
		"scan":      s.sc.Status(),
	})
}

func (s *Server) handleREST(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
	h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/rest/")
	name = strings.TrimSuffix(name, ".view")
	name = strings.TrimSuffix(name, ".json")

	user, code, msg := s.authenticate(r)
	if code != 0 {
		s.fail(w, code, msg)
		return
	}
	if name == "ping" {
		s.ok(w, nil)
		return
	}

	switch name {
	case "getLicense":
		s.ok(w, map[string]any{"license": map[string]any{
			"valid": true, "email": "", "licenseExpires": "2099-01-01T00:00:00Z",
		}})
	case "getMusicFolders":
		s.ok(w, map[string]any{"musicFolders": map[string]any{
			"musicFolder": []any{map[string]any{"id": "1", "name": "音乐库"}},
		}})
	case "getArtists":
		s.handleArtists(w, user)
	case "getIndexes":
		s.handleIndexes(w, user)
	case "getArtist":
		s.handleArtist(w, r, user)
	case "getAlbum":
		s.handleAlbum(w, r, user)
	case "getSong":
		s.handleSong(w, r, user)
	case "getAllSongs":
		s.handleAllSongs(w, r, user)
	case "getAlbumList2":
		s.handleAlbumList(w, r, user, "albumList2")
	case "getAlbumList":
		s.handleAlbumList(w, r, user, "albumList")
	case "getRandomSongs":
		s.handleRandomSongs(w, r, user)
	case "getSongsByGenre":
		s.handleSongsByGenre(w, r, user)
	case "getGenres":
		s.handleGenres(w)
	case "search3":
		s.handleSearch(w, r, user, "searchResult3")
	case "search2":
		s.handleSearch(w, r, user, "searchResult2")
	case "getStarred2":
		s.handleStarred(w, user, "starred2")
	case "getStarred":
		s.handleStarred(w, user, "starred")
	case "star":
		s.handleStar(w, r, user, true)
	case "unstar":
		s.handleStar(w, r, user, false)
	case "stream":
		s.handleStream(w, r)
	case "download":
		s.handleDownload(w, r)
	case "getCoverArt":
		s.handleCover(w, r)
	case "getPlaylists":
		s.handlePlaylists(w, user)
	case "getPlaylist":
		s.handlePlaylist(w, r, user)
	case "createPlaylist":
		s.handleCreatePlaylist(w, r, user)
	case "updatePlaylist":
		s.handleUpdatePlaylist(w, r, user)
	case "deletePlaylist":
		s.handleDeletePlaylist(w, r, user)
	case "scrobble":
		s.handleScrobble(w, r, user)
	case "getScanStatus":
		s.ok(w, map[string]any{"scanStatus": s.scanJSON()})
	case "startScan":
		if !user.IsAdmin {
			s.fail(w, 50, "需要管理员权限")
			return
		}
		s.sc.StartScan()
		s.ok(w, map[string]any{"scanStatus": s.scanJSON()})
	case "getUser":
		s.handleGetUser(w, r, user)
	case "getUsers":
		s.handleGetUsers(w, user)
	case "createUser":
		s.handleCreateUser(w, r, user)
	case "updateUser":
		s.handleUpdateUser(w, r, user)
	case "deleteUser":
		s.handleDeleteUser(w, r, user)
	case "changePassword":
		s.handleChangePassword(w, r, user)
	case "getArtistInfo2", "getArtistInfo":
		s.ok(w, map[string]any{"artistInfo2": map[string]any{"biography": "", "similarArtist": []any{}}})
	case "getLyricsBySongId":
		s.handleLyricsBySongID(w, r)
	case "getLyrics":
		s.handleLegacyLyrics(w, r)
	case "getOpenSubsonicExtensions":
		s.ok(w, map[string]any{"openSubsonicExtensions": []any{}})
	default:
		s.fail(w, 0, "不支持的方法: "+name)
	}
}

func (s *Server) scanJSON() map[string]any {
	st := s.sc.Status()
	m := map[string]any{
		"scanning": st.Scanning,
		"count":    st.Count,
	}
	if st.LastScan > 0 {
		m["lastScan"] = ts(st.LastScan)
	}
	return m
}

// ---- auth ----

// param reads a Subsonic parameter from the query string or, for clients that
// POST form bodies, from the parsed form.
func param(r *http.Request, key string) string {
	if v := r.URL.Query().Get(key); v != "" {
		return v
	}
	if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
		_ = r.ParseForm()
		return r.Form.Get(key)
	}
	return ""
}

func (s *Server) authenticate(r *http.Request) (*store.User, int, string) {
	username := param(r, "u")
	password := param(r, "p")
	token := param(r, "t")
	salt := param(r, "s")
	if username == "" {
		if u, p, ok := r.BasicAuth(); ok {
			username, password = u, p
		}
	}
	if username == "" {
		return nil, 10, "缺少用户名参数"
	}
	if strings.HasPrefix(password, "enc:") {
		if raw, err := hex.DecodeString(strings.TrimPrefix(password, "enc:")); err == nil {
			password = string(raw)
		}
	}
	user, err := s.st.UserByName(username)
	if err != nil {
		return nil, 40, "用户名或密码错误"
	}
	valid := false
	switch {
	case password != "":
		valid = s.crypt.Verify(user.Password, password)
	case token != "" && salt != "":
		valid = s.crypt.TokenMatches(user.Password, salt, token)
	}
	if !valid {
		return nil, 40, "用户名或密码错误"
	}
	return user, 0, ""
}

// ---- response helpers ----

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) ok(w http.ResponseWriter, extra map[string]any) {
	m := map[string]any{
		"status":        "ok",
		"version":       apiVersion,
		"type":          "lyra",
		"serverVersion": s.ver,
		"openSubsonic":  true,
	}
	for k, v := range extra {
		m[k] = v
	}
	writeJSON(w, map[string]any{"subsonic-response": m})
}

func (s *Server) fail(w http.ResponseWriter, code int, message string) {
	if code == 0 {
		code = 70
	}
	writeJSON(w, map[string]any{"subsonic-response": map[string]any{
		"status": "failed", "version": apiVersion, "type": "lyra", "serverVersion": s.ver,
		"error": map[string]any{"code": code, "message": message},
	}})
}

func ts(unix int64) string {
	if unix <= 0 {
		return ""
	}
	return time.Unix(unix, 0).UTC().Format("2006-01-02T15:04:05Z")
}

func idStr(n int64) string { return strconv.Itoa(int(n)) }

func queryInt(r *http.Request, key string, def int) int {
	if v := param(r, key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func queryInt64(r *http.Request, key string) int64 {
	if n, err := strconv.ParseInt(param(r, key), 10, 64); err == nil {
		return n
	}
	return 0
}

func queryBool(r *http.Request, key string) bool {
	switch strings.ToLower(param(r, key)) {
	case "true", "1", "yes":
		return true
	}
	return false
}

// ---- json builders ----

func childJSON(t store.Track) map[string]any {
	m := map[string]any{
		"id":          idStr(t.ID),
		"parent":      idStr(t.AlbumID),
		"isDir":       false,
		"title":       t.Title,
		"album":       t.Album,
		"artist":      t.Artist,
		"track":       t.Track,
		"year":        t.Year,
		"genre":       t.Genre,
		"coverArt":    idStr(t.AlbumID),
		"size":        t.Size,
		"contentType": t.ContentType,
		"suffix":      t.Suffix,
		"duration":    int(t.Duration + 0.5),
		"bitRate":     t.Bitrate,
		"path":        t.Path,
		"playCount":   t.PlayCount,
		"discNumber":  t.Disc,
		"created":     ts(t.CreatedAt),
		"albumId":     idStr(t.AlbumID),
		"artistId":    idStr(t.ArtistID),
		"type":        "music",
		"isVideo":     false,
	}
	if t.AlbumArtist != "" {
		m["displayArtist"] = t.AlbumArtist
	}
	if t.SampleRate > 0 {
		m["samplingRate"] = t.SampleRate
	}
	if t.Channels > 0 {
		m["channelCount"] = t.Channels
	}
	if t.Lossless {
		m["isLossless"] = true
	}
	if t.Starred {
		m["starred"] = ts(t.CreatedAt)
	}
	return m
}

func albumJSON(a store.Album) map[string]any {
	m := map[string]any{
		"id":        idStr(a.ID),
		"name":      a.Name,
		"artist":    a.Artist,
		"artistId":  idStr(a.ArtistID),
		"coverArt":  idStr(a.ID),
		"songCount": a.SongCount,
		"duration":  int(a.Duration + 0.5),
		"created":   ts(a.CreatedAt),
		"year":      a.Year,
		"genre":     a.Genre,
	}
	if a.SongCount == 0 && a.Cover == "" {
		m["coverArt"] = ""
	}
	if a.Starred {
		m["starred"] = ts(a.CreatedAt)
	}
	return m
}

func artistJSON(a store.Artist) map[string]any {
	return map[string]any{
		"id":         idStr(a.ID),
		"name":       a.Name,
		"albumCount": a.AlbumCount,
		"songCount":  a.SongCount,
	}
}

// ---- indexes ----

type indexGroup struct {
	Name    string         `json:"name"`
	Artists []store.Artist `json:"-"`
	JSON    []any          `json:"artist,omitempty"`
}

func groupArtists(list []store.Artist) []indexGroup {
	groups := map[string][]store.Artist{}
	for _, a := range list {
		key := "#"
		for _, r := range a.Name {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				key = strings.ToUpper(string(r))
				break
			}
		}
		groups[key] = append(groups[key], a)
	}
	out := make([]indexGroup, 0, len(groups))
	for k, v := range groups {
		g := indexGroup{Name: k, Artists: v}
		sort.Slice(v, func(i, j int) bool {
			return strings.ToLower(v[i].Name) < strings.ToLower(v[j].Name)
		})
		g.Artists = v
		g.JSON = make([]any, 0, len(v))
		for _, a := range v {
			g.JSON = append(g.JSON, artistJSON(a))
		}
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name == "#" {
			return false
		}
		if out[j].Name == "#" {
			return true
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func (s *Server) handleArtists(w http.ResponseWriter, user *store.User) {
	list, err := s.st.Artists()
	if err != nil {
		log.Printf("getArtists: %v", err)
		s.fail(w, 0, "读取艺术家失败")
		return
	}
	groups := groupArtists(list)
	idx := make([]any, 0, len(groups))
	for _, g := range groups {
		idx = append(idx, map[string]any{"name": g.Name, "artist": g.JSON})
	}
	s.ok(w, map[string]any{"artists": map[string]any{
		"ignoredArticles": "The El La Los Las Le Les",
		"index":           idx,
	}})
}

func (s *Server) handleIndexes(w http.ResponseWriter, user *store.User) {
	list, err := s.st.Artists()
	if err != nil {
		s.fail(w, 0, "读取艺术家失败")
		return
	}
	groups := groupArtists(list)
	idx := make([]any, 0, len(groups))
	for _, g := range groups {
		idx = append(idx, map[string]any{"name": g.Name, "artist": g.JSON})
	}
	st := s.sc.Status()
	last := int64(0)
	if st.LastScan > 0 {
		last = st.LastScan * 1000
	}
	s.ok(w, map[string]any{"indexes": map[string]any{
		"ignoredArticles": "The El La Los Las Le Les",
		"lastModified":    last,
		"index":           idx,
	}})
}

func (s *Server) handleArtist(w http.ResponseWriter, r *http.Request, user *store.User) {
	id := queryInt64(r, "id")
	artist, err := s.st.ArtistByID(id)
	if err != nil {
		s.fail(w, 70, "艺术家不存在")
		return
	}
	albums, err := s.st.AlbumsByArtist(id, user.ID)
	if err != nil {
		s.fail(w, 0, "读取专辑失败")
		return
	}
	albumsJSON := make([]any, 0, len(albums))
	for _, a := range albums {
		albumsJSON = append(albumsJSON, albumJSON(a))
	}
	m := artistJSON(*artist)
	m["album"] = albumsJSON
	s.ok(w, map[string]any{"artist": m})
}

func (s *Server) handleAlbum(w http.ResponseWriter, r *http.Request, user *store.User) {
	id := queryInt64(r, "id")
	album, err := s.st.AlbumByID(id, user.ID)
	if err != nil {
		s.fail(w, 70, "专辑不存在")
		return
	}
	tracks, err := s.st.AlbumTracks(id, user.ID)
	if err != nil {
		s.fail(w, 0, "读取曲目失败")
		return
	}
	songs := make([]any, 0, len(tracks))
	for _, t := range tracks {
		songs = append(songs, childJSON(t))
	}
	m := albumJSON(*album)
	m["song"] = songs
	s.ok(w, map[string]any{"album": m})
}

func (s *Server) handleSong(w http.ResponseWriter, r *http.Request, user *store.User) {
	t, err := s.st.TrackByID(queryInt64(r, "id"), user.ID)
	if err != nil {
		s.fail(w, 70, "曲目不存在")
		return
	}
	s.ok(w, map[string]any{"song": childJSON(*t)})
}

func (s *Server) handleAllSongs(w http.ResponseWriter, r *http.Request, user *store.User) {
	tracks, err := s.st.AllTracks(user.ID, queryInt(r, "limit", 0))
	if err != nil {
		s.fail(w, 0, "读取曲目失败")
		return
	}
	list := make([]any, 0, len(tracks))
	for _, t := range tracks {
		list = append(list, childJSON(t))
	}
	s.ok(w, map[string]any{"allSongs": map[string]any{"song": list}})
}

func (s *Server) handleAlbumList(w http.ResponseWriter, r *http.Request, user *store.User, key string) {
	size := queryInt(r, "size", 50)
	offset := queryInt(r, "offset", 0)
	fromYear := queryInt(r, "fromYear", 0)
	toYear := queryInt(r, "toYear", 0)
	genre := param(r, "genre")
	kind := param(r, "type")
	albums, err := s.st.AlbumList(kind, size, offset, user.ID, fromYear, toYear, genre)
	if err != nil {
		s.fail(w, 0, "读取专辑失败")
		return
	}
	list := make([]any, 0, len(albums))
	for _, a := range albums {
		list = append(list, albumJSON(a))
	}
	s.ok(w, map[string]any{key: map[string]any{"album": list}})
}

func (s *Server) handleRandomSongs(w http.ResponseWriter, r *http.Request, user *store.User) {
	tracks, err := s.st.RandomSongs(queryInt(r, "size", 50), user.ID, param(r, "genre"))
	if err != nil {
		s.fail(w, 0, "读取曲目失败")
		return
	}
	list := make([]any, 0, len(tracks))
	for _, t := range tracks {
		list = append(list, childJSON(t))
	}
	s.ok(w, map[string]any{"randomSongs": map[string]any{"song": list}})
}

func (s *Server) handleSongsByGenre(w http.ResponseWriter, r *http.Request, user *store.User) {
	tracks, err := s.st.SongsByGenre(param(r, "genre"), queryInt(r, "count", 100), user.ID, queryInt(r, "offset", 0))
	if err != nil {
		s.fail(w, 0, "读取曲目失败")
		return
	}
	list := make([]any, 0, len(tracks))
	for _, t := range tracks {
		list = append(list, childJSON(t))
	}
	s.ok(w, map[string]any{"songsByGenre": map[string]any{"song": list}})
}

func (s *Server) handleGenres(w http.ResponseWriter) {
	genres, err := s.st.Genres()
	if err != nil {
		s.fail(w, 0, "读取流派失败")
		return
	}
	list := make([]any, 0, len(genres))
	for _, g := range genres {
		list = append(list, map[string]any{"value": g.Name, "songCount": g.SongCount, "albumCount": g.AlbumCount})
	}
	s.ok(w, map[string]any{"genres": map[string]any{"genre": list}})
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request, user *store.User, key string) {
	q := param(r, "query")
	artists, albums, tracks, err := s.st.Search(q, user.ID,
		queryInt(r, "artistCount", 20), queryInt(r, "albumCount", 20), queryInt(r, "songCount", 50),
		queryInt(r, "artistOffset", 0), queryInt(r, "albumOffset", 0), queryInt(r, "songOffset", 0))
	if err != nil {
		s.fail(w, 0, "搜索失败")
		return
	}
	ar := make([]any, 0, len(artists))
	for _, a := range artists {
		ar = append(ar, artistJSON(a))
	}
	al := make([]any, 0, len(albums))
	for _, a := range albums {
		al = append(al, albumJSON(a))
	}
	sg := make([]any, 0, len(tracks))
	for _, t := range tracks {
		sg = append(sg, childJSON(t))
	}
	s.ok(w, map[string]any{key: map[string]any{
		"artist": ar, "album": al, "song": sg, "match": []any{},
	}})
}

func (s *Server) handleStarred(w http.ResponseWriter, user *store.User, key string) {
	tracks, albums, artists, err := s.st.Starred(user.ID)
	if err != nil {
		s.fail(w, 0, "读取收藏失败")
		return
	}
	tr := make([]any, 0, len(tracks))
	for _, t := range tracks {
		tr = append(tr, childJSON(t))
	}
	al := make([]any, 0, len(albums))
	for _, a := range albums {
		al = append(al, albumJSON(a))
	}
	ar := make([]any, 0, len(artists))
	for _, a := range artists {
		ar = append(ar, artistJSON(a))
	}
	s.ok(w, map[string]any{key: map[string]any{"artist": ar, "album": al, "song": tr}})
}

func (s *Server) setStar(w http.ResponseWriter, r *http.Request, user *store.User, on bool) {
	changed := false
	if id := queryInt64(r, "id"); id > 0 {
		if err := s.st.SetStar(user.ID, "track", id, on); err == nil {
			changed = true
		}
	}
	if id := queryInt64(r, "albumId"); id > 0 {
		if err := s.st.SetStar(user.ID, "album", id, on); err == nil {
			changed = true
		}
	}
	if id := queryInt64(r, "artistId"); id > 0 {
		if err := s.st.SetStar(user.ID, "artist", id, on); err == nil {
			changed = true
		}
	}
	_ = changed
	s.ok(w, nil)
}

func (s *Server) handleStar(w http.ResponseWriter, r *http.Request, user *store.User, on bool) {
	s.setStar(w, r, user, on)
}
