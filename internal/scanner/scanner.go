package scanner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dhowden/tag"

	"github.com/apadn/lyra/internal/config"
	"github.com/apadn/lyra/internal/store"
)

var ErrBusy = errors.New("scan already running")

var audioTypes = map[string]string{
	"mp3":  "audio/mpeg",
	"flac": "audio/flac",
	"m4a":  "audio/mp4",
	"mp4":  "audio/mp4",
	"aac":  "audio/aac",
	"ogg":  "audio/ogg",
	"oga":  "audio/ogg",
	"opus": "audio/opus",
	"wav":  "audio/wav",
	"aif":  "audio/aiff",
	"aiff": "audio/aiff",
	"ape":  "audio/x-ape",
	"wma":  "audio/x-ms-wma",
	"dsf":  "audio/x-dsf",
	"dff":  "audio/x-dff",
}

var losslessExt = map[string]bool{"flac": true, "wav": true, "aif": true, "aiff": true, "ape": true, "dsf": true, "dff": true}

var skipDirs = map[string]bool{
	"@eadir": true, ".@__thumb": true, "#recycle": true, "$recycle.bin": true,
	"system volume information": true, "lost+found": true, "node_modules": true,
	".git": true, "__macosx": true, ".trash": true, "@recycle": true,
}

type Status struct {
	Scanning bool   `json:"scanning"`
	Count    int64  `json:"count"`
	Total    int64  `json:"total"`
	LastScan int64  `json:"lastScan"`
	Error    string `json:"error"`
}

type Scanner struct {
	cfg config.Config
	st  *store.Store

	scanning  atomic.Bool
	processed atomic.Int64
	total     atomic.Int64
	lastScan  atomic.Int64
	lastErr   atomic.Value // string

	mu      sync.Mutex
	trigger chan struct{}
}

func New(cfg config.Config, st *store.Store) *Scanner {
	s := &Scanner{cfg: cfg, st: st, trigger: make(chan struct{}, 1)}
	if v := st.GetSetting("last_scan"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			s.lastScan.Store(n)
		}
	}
	return s
}

// Run performs an optional scan at startup and then honours the interval and
// manual triggers until the context is cancelled.
func (s *Scanner) Run(ctx context.Context) {
	if s.cfg.ScanOnStart {
		go func() {
			if err := s.Scan(); err != nil && !errors.Is(err, ErrBusy) {
				log.Printf("scan: %v", err)
			}
		}()
	}
	var tick <-chan time.Time
	if s.cfg.ScanInterval > 0 {
		t := time.NewTicker(s.cfg.ScanInterval)
		defer t.Stop()
		tick = t.C
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick:
			go func() {
				if err := s.Scan(); err != nil && !errors.Is(err, ErrBusy) {
					log.Printf("scheduled scan: %v", err)
				}
			}()
		case <-s.trigger:
			go func() {
				if err := s.Scan(); err != nil && !errors.Is(err, ErrBusy) {
					log.Printf("manual scan: %v", err)
				}
			}()
		}
	}
}

func (s *Scanner) StartScan() bool {
	select {
	case s.trigger <- struct{}{}:
		return true
	default:
		return false
	}
}

func (s *Scanner) Status() Status {
	msg := ""
	if v, ok := s.lastErr.Load().(string); ok {
		msg = v
	}
	return Status{
		Scanning: s.scanning.Load(),
		Count:    s.processed.Load(),
		Total:    s.total.Load(),
		LastScan: s.lastScan.Load(),
		Error:    msg,
	}
}

func (s *Scanner) Scan() error {
	if !s.scanning.CompareAndSwap(false, true) {
		return ErrBusy
	}
	defer s.scanning.Store(false)
	s.mu.Lock()
	defer s.mu.Unlock()

	start := time.Now()
	scanID := start.UnixMilli()
	s.processed.Store(0)
	s.total.Store(0)
	s.lastErr.Store("")

	root := s.cfg.MusicDir
	if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
		s.lastErr.Store(fmt.Sprintf("音乐目录不可访问: %s", root))
		return fmt.Errorf("music dir %s: %v", root, err)
	}
	libID, err := s.st.EnsureLibrary(root)
	if err != nil {
		return err
	}

	files, err := s.collect(root)
	if err != nil {
		s.lastErr.Store(err.Error())
		return err
	}
	s.total.Store(int64(len(files)))
	log.Printf("scan: %d files in %s", len(files), root)

	type job struct {
		in  store.TrackInput
		art []byte
		ext string
	}
	jobs := make(chan job, 128)

	var writeErr error
	var writerWG sync.WaitGroup
	writerWG.Add(1)
	go func() {
		defer writerWG.Done()
		for j := range jobs {
			_, albumID, err := s.st.UpsertTrack(j.in, scanID)
			if err != nil {
				log.Printf("scan: store %s: %v", j.in.Path, err)
				continue
			}
			if len(j.art) > 0 {
				s.attachCover(albumID, j.art, j.ext)
			}
		}
	}()

	pathCh := make(chan string)
	var workerWG sync.WaitGroup
	workers := 4
	for i := 0; i < workers; i++ {
		workerWG.Add(1)
		go func() {
			defer workerWG.Done()
			for p := range pathCh {
				fi, err := os.Stat(p)
				if err != nil {
					s.processed.Add(1)
					continue
				}
				if id, mtime, size, lyricsLen, ok := s.st.TrackStamp(p); ok &&
					mtime == fi.ModTime().Unix() && size == fi.Size() {
					// Pick up lyrics added as a sidecar file after the initial scan.
					if lyricsLen > 0 || sidecarLyrics(p) == "" {
						s.st.MarkSeen(id, scanID)
						s.processed.Add(1)
						continue
					}
				}
				in, art, ext, err := s.inspect(p, fi, libID)
				if err != nil {
					log.Printf("scan: %s: %v", p, err)
					s.processed.Add(1)
					continue
				}
				jobs <- job{in: in, art: art, ext: ext}
				s.processed.Add(1)
			}
		}()
	}
	for _, p := range files {
		pathCh <- p
	}
	close(pathCh)
	workerWG.Wait()
	close(jobs)
	writerWG.Wait()

	removed, err := s.st.FinishScan(scanID)
	if err != nil {
		writeErr = err
	}
	s.cleanupCovers()

	s.lastScan.Store(time.Now().Unix())
	_ = s.st.SetSetting("last_scan", strconv.FormatInt(s.lastScan.Load(), 10))
	if writeErr != nil {
		s.lastErr.Store(writeErr.Error())
		return writeErr
	}
	log.Printf("scan done in %s: %d tracks (%d removed)", time.Since(start).Round(time.Millisecond), s.st.TrackCount(), removed)
	return nil
}

func (s *Scanner) collect(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if path != root && (strings.HasPrefix(d.Name(), ".") || skipDirs[strings.ToLower(d.Name())]) {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
		if _, ok := audioTypes[ext]; ok {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

func (s *Scanner) attachCover(albumID int64, data []byte, ext string) {
	if ext == "" {
		ext = "jpg"
	}
	name := fmt.Sprintf("al-%d.%s", albumID, ext)
	path := filepath.Join(s.cfg.CoverDir, name)
	if _, err := os.Stat(path); err == nil {
		_, _ = s.st.SetAlbumCoverIfEmpty(albumID, name)
		return
	}
	if err := os.MkdirAll(s.cfg.CoverDir, 0o755); err != nil {
		return
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return
	}
	ok, err := s.st.SetAlbumCoverIfEmpty(albumID, name)
	if err == nil && !ok {
		_ = os.Remove(path)
	}
}

func (s *Scanner) cleanupCovers() {
	entries, err := os.ReadDir(s.cfg.CoverDir)
	if err != nil {
		return
	}
	used, err := s.st.AllCovers()
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() || used[e.Name()] {
			continue
		}
		_ = os.Remove(filepath.Join(s.cfg.CoverDir, e.Name()))
	}
}

type probeResult struct {
	Duration   float64
	BitRate    int64
	SampleRate int
	Channels   int
	Codec      string
}

func (s *Scanner) probe(path string) (probeResult, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, s.cfg.FFprobe, "-v", "quiet", "-print_format", "json",
		"-show_format", "-show_streams", path)
	out, err := cmd.Output()
	if err != nil {
		return probeResult{}, false
	}
	var raw struct {
		Streams []struct {
			CodecType  string `json:"codec_type"`
			CodecName  string `json:"codec_name"`
			SampleRate string `json:"sample_rate"`
			Channels   int    `json:"channels"`
			BitRate    string `json:"bit_rate"`
		} `json:"streams"`
		Format struct {
			Duration string `json:"duration"`
			BitRate  string `json:"bit_rate"`
		} `json:"format"`
	}
	if err := json.Unmarshal(out, &raw); err != nil {
		return probeResult{}, false
	}
	var res probeResult
	res.Duration, _ = strconv.ParseFloat(raw.Format.Duration, 64)
	res.BitRate, _ = strconv.ParseInt(raw.Format.BitRate, 10, 64)
	for _, st := range raw.Streams {
		if st.CodecType != "audio" {
			continue
		}
		res.Codec = st.CodecName
		res.SampleRate, _ = strconv.Atoi(st.SampleRate)
		res.Channels = st.Channels
		if br, err := strconv.ParseInt(st.BitRate, 10, 64); err == nil && br > 0 {
			res.BitRate = br
		}
		break
	}
	return res, res.Duration > 0
}

func (s *Scanner) inspect(path string, fi os.FileInfo, libID int64) (store.TrackInput, []byte, string, error) {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	in := store.TrackInput{
		LibraryID:   libID,
		Path:        path,
		Suffix:      ext,
		ContentType: audioTypes[ext],
		Size:        fi.Size(),
		MTime:       fi.ModTime().Unix(),
		Lossless:    losslessExt[ext],
		Disc:        1,
	}

	var art []byte
	artExt := ""
	if f, err := os.Open(path); err == nil {
		if m, err := tag.ReadFrom(f); err == nil {
			in.Title = strings.TrimSpace(m.Title())
			in.Artist = strings.TrimSpace(m.Artist())
			in.Album = strings.TrimSpace(m.Album())
			in.AlbumArtist = strings.TrimSpace(m.AlbumArtist())
			in.Genre = strings.TrimSpace(m.Genre())
			in.Year = m.Year()
			if n, _ := m.Track(); n > 0 {
				in.Track = n
			}
			if n, _ := m.Disc(); n > 0 {
				in.Disc = n
			}
			in.Lyrics = strings.TrimSpace(m.Lyrics())
			if pic := m.Picture(); pic != nil && len(pic.Data) > 0 {
				art = pic.Data
				artExt = strings.ToLower(pic.Ext)
				if artExt == "jpeg" {
					artExt = "jpg"
				}
			}
		}
		f.Close()
	}

	if pr, ok := s.probe(path); ok {
		in.Duration = pr.Duration
		in.Bitrate = pr.BitRate / 1000
		in.SampleRate = pr.SampleRate
		in.Channels = pr.Channels
		if pr.Codec == "alac" || pr.Codec == "flac" || pr.Codec == "ape" || pr.Codec == "wavpack" {
			in.Lossless = true
		}
	}
	if in.Duration == 0 && in.Bitrate > 0 {
		in.Duration = float64(in.Size*8) / float64(in.Bitrate*1000)
	}

	dir := filepath.Dir(path)
	if in.Title == "" {
		in.Title = titleFromFilename(filepath.Base(path))
	}
	if in.Album == "" {
		in.Album = filepath.Base(dir)
	}
	if in.Lyrics == "" {
		in.Lyrics = sidecarLyrics(path)
	}
	if len(art) == 0 {
		if data, ext, ok := folderArt(dir); ok {
			art, artExt = data, ext
		}
	}
	return in, art, artExt, nil
}

func leadingTrackNo(name string) (int, string) {
	if len(name) > 3 && name[0] >= '0' && name[0] <= '9' {
		i := strings.IndexAny(name, " -._")
		if i > 0 {
			if n, err := strconv.Atoi(strings.TrimSpace(strings.TrimRight(name[:i], "-._ "))); err == nil && n < 1000 {
				rest := strings.TrimLeft(name[i:], " -._")
				if rest != "" {
					return n, rest
				}
			}
		}
	}
	return 0, name
}

func titleFromFilename(base string) string {
	name := strings.TrimSuffix(base, filepath.Ext(base))
	if _, rest := leadingTrackNo(name); rest != "" {
		return strings.TrimSpace(rest)
	}
	return strings.TrimSpace(name)
}

// sidecarLyrics reads a matching .lrc/.txt lyrics file next to the audio file.
func sidecarLyrics(audioPath string) string {
	base := strings.TrimSuffix(audioPath, filepath.Ext(audioPath))
	for _, ext := range []string{".lrc", ".LRC", ".txt"} {
		fi, err := os.Stat(base + ext)
		if err != nil || fi.Size() == 0 || fi.Size() > 512*1024 {
			continue
		}
		data, err := os.ReadFile(base + ext)
		if err != nil {
			continue
		}
		return strings.TrimSpace(string(data))
	}
	return ""
}

func folderArt(dir string) ([]byte, string, bool) {
	candidates := []string{"cover.jpg", "folder.jpg", "front.jpg", "album.jpg", "cover.jpeg", "folder.jpeg", "cover.png", "folder.png"}
	for _, c := range candidates {
		p := filepath.Join(dir, c)
		if fi, err := os.Stat(p); err == nil && fi.Size() > 0 && fi.Size() < 12<<20 {
			f, err := os.Open(p)
			if err != nil {
				continue
			}
			data, err := io.ReadAll(f)
			f.Close()
			if err != nil {
				continue
			}
			ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(c)), ".")
			return data, ext, true
		}
	}
	return nil, "", false
}
