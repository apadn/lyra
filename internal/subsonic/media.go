package subsonic

import (
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/apadn/lyra/internal/transcode"
)

func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
	user, code, msg := s.authenticate(r)
	if code != 0 {
		s.fail(w, code, msg)
		return
	}
	t, err := s.st.TrackByID(queryInt64(r, "id"), user.ID)
	if err != nil {
		s.fail(w, 70, "曲目不存在")
		return
	}
	format := strings.ToLower(strings.TrimSpace(param(r, "format")))
	bitrate := queryInt(r, "maxBitRate", 0)
	needsTranscode := (format != "" && format != "raw") || (bitrate > 0 && bitrate < t.Bitrate)
	if needsTranscode && s.tr.Available() {
		if format == "" || format == "raw" {
			format = "mp3"
		}
		if format != "mp3" && format != "opus" && format != "aac" && format != "flac" {
			format = "mp3"
		}
		if err := s.tr.Stream(r.Context(), t.Path, transcode.Options{Format: format, BitRate: bitrate}, w); err != nil {
			log.Printf("stream %d: %v", t.ID, err)
		}
		return
	}
	s.serveFile(w, r, t.Path, t.ContentType, filepath.Base(t.Path), false)
}

func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	user, code, msg := s.authenticate(r)
	if code != 0 {
		s.fail(w, code, msg)
		return
	}
	t, err := s.st.TrackByID(queryInt64(r, "id"), user.ID)
	if err != nil {
		s.fail(w, 70, "曲目不存在")
		return
	}
	s.serveFile(w, r, t.Path, t.ContentType, filepath.Base(t.Path), true)
}

func (s *Server) serveFile(w http.ResponseWriter, r *http.Request, path, contentType, name string, attachment bool) {
	f, err := os.Open(path)
	if err != nil {
		http.Error(w, "文件不可用", http.StatusNotFound)
		return
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		http.Error(w, "文件不可用", http.StatusNotFound)
		return
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	h := w.Header()
	h.Set("Content-Type", contentType)
	h.Set("Accept-Ranges", "bytes")
	h.Set("Cache-Control", "private, max-age=3600")
	if attachment {
		h.Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(name))
	}
	http.ServeContent(w, r, name, fi.ModTime(), f)
}

func (s *Server) handleCover(w http.ResponseWriter, r *http.Request) {
	if _, code, msg := s.authenticate(r); code != 0 {
		s.fail(w, code, msg)
		return
	}
	id := queryInt64(r, "id")
	if id <= 0 {
		http.NotFound(w, r)
		return
	}
	album, err := s.st.AlbumByID(id, 0)
	if err != nil || album.Cover == "" {
		http.NotFound(w, r)
		return
	}
	path := filepath.Join(s.cfg.CoverDir, album.Cover)
	f, err := os.Open(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	h.Set("Cache-Control", "public, max-age=2592000")
	h.Set("ETag", `"`+strconv.FormatInt(fi.ModTime().UnixNano(), 36)+`"`)
	http.ServeContent(w, r, album.Cover, fi.ModTime(), f)
}
