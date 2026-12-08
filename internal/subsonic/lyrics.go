package subsonic

import (
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type lyricLine struct {
	Start int64
	Value string
}

var (
	lrcTimestamp = regexp.MustCompile(`\[(\d{1,3}):(\d{1,2})(?:[.:](\d{1,3}))?\]`)
	lrcMeta      = regexp.MustCompile(`^\[[a-zA-Z#]+:.*\]$`)
)

// parseLyrics accepts LRC or plain text. Returns whether the lines carry
// timestamps, plus the lines sorted by time.
func parseLyrics(raw string) (bool, []lyricLine) {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")

	var synced []lyricLine
	var plain []lyricLine

	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		matches := lrcTimestamp.FindAllStringSubmatchIndex(line, -1)
		if len(matches) == 0 {
			if !lrcMeta.MatchString(line) {
				plain = append(plain, lyricLine{Value: line})
			}
			continue
		}
		text := strings.TrimSpace(lrcTimestamp.ReplaceAllString(line, ""))
		for _, idx := range matches {
			minutes, _ := strconv.Atoi(line[idx[2]:idx[3]])
			seconds, _ := strconv.Atoi(line[idx[4]:idx[5]])
			var frac int
			if idx[6] >= 0 {
				f := line[idx[6]:idx[7]]
				switch len(f) {
				case 1:
					frac, _ = strconv.Atoi(f)
					frac *= 100
				case 2:
					frac, _ = strconv.Atoi(f)
					frac *= 10
				default:
					frac, _ = strconv.Atoi(f[:3])
				}
			}
			start := int64(minutes)*60000 + int64(seconds)*1000 + int64(frac)
			synced = append(synced, lyricLine{Start: start, Value: text})
		}
	}

	if len(synced) > 0 {
		sort.SliceStable(synced, func(i, j int) bool { return synced[i].Start < synced[j].Start })
		return true, synced
	}
	return false, plain
}

func (s *Server) handleLyricsBySongID(w http.ResponseWriter, r *http.Request) {
	track, err := s.st.TrackByID(queryInt64(r, "id"), 0)
	if err != nil {
		s.fail(w, 70, "曲目不存在")
		return
	}
	raw, _ := s.st.TrackLyrics(track.ID)
	structured := make([]any, 0, 1)
	if strings.TrimSpace(raw) != "" {
		synced, lines := parseLyrics(raw)
		items := make([]any, 0, len(lines))
		for _, l := range lines {
			item := map[string]any{"value": l.Value}
			if synced {
				item["start"] = l.Start
			}
			items = append(items, item)
		}
		structured = append(structured, map[string]any{
			"displayArtist": track.Artist,
			"displayTitle":  track.Title,
			"lang":          "",
			"synced":        synced,
			"line":          items,
		})
	}
	s.ok(w, map[string]any{"lyricsList": map[string]any{"structuredLyrics": structured}})
}

func (s *Server) handleLegacyLyrics(w http.ResponseWriter, r *http.Request) {
	title := strings.TrimSpace(param(r, "title"))
	artist := strings.TrimSpace(param(r, "artist"))
	if title == "" {
		s.ok(w, nil)
		return
	}
	raw, err := s.st.LyricsByTitle(title, artist)
	if err != nil || strings.TrimSpace(raw) == "" {
		s.ok(w, nil)
		return
	}
	s.ok(w, map[string]any{"lyrics": map[string]any{
		"artist": artist,
		"title":  title,
		"value":  raw,
	}})
}
