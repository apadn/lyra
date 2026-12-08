package store

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

const trackCols = `t.id, t.album_id, t.artist_id, t.title, t.album, t.artist, t.album_artist,
 t.track_no, t.disc_no, t.year, t.genre, t.duration, t.bitrate, t.size, t.suffix, t.content_type,
 t.path, t.sample_rate, t.channels, t.lossless, t.created_at, t.play_count`

const trackStarred = `EXISTS(SELECT 1 FROM stars st WHERE st.item_type='track' AND st.item_id=t.id AND st.user_id=?) AS starred`

const albumCols = `a.id, a.name, a.artist, a.artist_id, a.year, a.genre, a.cover, a.song_count, a.duration, a.created_at`
const albumStarred = `EXISTS(SELECT 1 FROM stars st WHERE st.item_type='album' AND st.item_id=a.id AND st.user_id=?) AS starred`

type TrackInput struct {
	LibraryID   int64
	Path        string
	Title       string
	Artist      string
	Album       string
	AlbumArtist string
	Track       int
	Disc        int
	Year        int
	Genre       string
	Duration    float64
	Bitrate     int64
	Size        int64
	Suffix      string
	ContentType string
	SampleRate  int
	Channels    int
	Lossless    bool
	MTime       int64
	Lyrics      string
}

// UpsertTrack stores scanned metadata, creating artist/album rows on demand.
func (s *Store) UpsertTrack(in TrackInput, scanID int64) (int64, int64, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback()

	artistName := firstNonEmpty(in.AlbumArtist, in.Artist, "未知艺术家")
	albumName := firstNonEmpty(in.Album, "未知专辑")

	var artistID int64
	err = tx.QueryRow(`SELECT id FROM artists WHERE name=?`, artistName).Scan(&artistID)
	if err == sql.ErrNoRows {
		res, ierr := tx.Exec(`INSERT INTO artists(name) VALUES(?)`, artistName)
		if ierr != nil {
			return 0, 0, ierr
		}
		artistID, _ = res.LastInsertId()
	} else if err != nil {
		return 0, 0, err
	}

	var albumID int64
	err = tx.QueryRow(`SELECT id FROM albums WHERE name=? AND artist_id=?`, albumName, artistID).Scan(&albumID)
	if err == sql.ErrNoRows {
		now := time.Now().Unix()
		res, ierr := tx.Exec(`INSERT INTO albums(name,artist,artist_id,year,genre,created_at) VALUES(?,?,?,?,?,?)`,
			albumName, artistName, artistID, in.Year, in.Genre, now)
		if ierr != nil {
			return 0, 0, ierr
		}
		albumID, _ = res.LastInsertId()
	} else if err != nil {
		return 0, 0, err
	} else {
		// Fill in missing album level metadata over time.
		_, _ = tx.Exec(`UPDATE albums SET year=CASE WHEN year=0 THEN ? ELSE year END,
		 genre=CASE WHEN genre='' THEN ? ELSE genre END WHERE id=?`, in.Year, in.Genre, albumID)
	}

	now := time.Now().Unix()
	var trackID int64
	err = tx.QueryRow(`SELECT id FROM tracks WHERE path=?`, in.Path).Scan(&trackID)
	if err == sql.ErrNoRows {
		res, ierr := tx.Exec(`INSERT INTO tracks(library_id,path,title,album,artist,album_artist,album_id,artist_id,
			track_no,disc_no,year,genre,duration,bitrate,size,suffix,content_type,sample_rate,channels,lossless,mtime,seen_scan,created_at,lyrics)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			in.LibraryID, in.Path, in.Title, albumName, firstNonEmpty(in.Artist, artistName), artistName, albumID, artistID,
			in.Track, in.Disc, in.Year, in.Genre, in.Duration, in.Bitrate, in.Size, in.Suffix, in.ContentType,
			in.SampleRate, in.Channels, boolInt(in.Lossless), in.MTime, scanID, now, in.Lyrics)
		if ierr != nil {
			return 0, 0, ierr
		}
		trackID, _ = res.LastInsertId()
	} else if err != nil {
		return 0, 0, err
	} else {
		_, err = tx.Exec(`UPDATE tracks SET title=?,album=?,artist=?,album_artist=?,album_id=?,artist_id=?,
			track_no=?,disc_no=?,year=?,genre=?,duration=?,bitrate=?,size=?,suffix=?,content_type=?,
			sample_rate=?,channels=?,lossless=?,mtime=?,seen_scan=?,lyrics=? WHERE id=?`,
			in.Title, albumName, firstNonEmpty(in.Artist, artistName), artistName, albumID, artistID,
			in.Track, in.Disc, in.Year, in.Genre, in.Duration, in.Bitrate, in.Size, in.Suffix, in.ContentType,
			in.SampleRate, in.Channels, boolInt(in.Lossless), in.MTime, scanID, in.Lyrics, trackID)
		if err != nil {
			return 0, 0, err
		}
	}
	return trackID, albumID, tx.Commit()
}

func (s *Store) TrackStamp(path string) (int64, int64, int64, int64, bool) {
	var id, mtime, size, lyricsLen int64
	err := s.DB.QueryRow(`SELECT id,mtime,size,length(lyrics) FROM tracks WHERE path=?`, path).
		Scan(&id, &mtime, &size, &lyricsLen)
	if err != nil {
		return 0, 0, 0, 0, false
	}
	return id, mtime, size, lyricsLen, true
}

func (s *Store) MarkSeen(trackID, scanID int64) {
	_, _ = s.DB.Exec(`UPDATE tracks SET seen_scan=? WHERE id=?`, scanID, trackID)
}

func (s *Store) AllCovers() (map[string]bool, error) {
	rows, err := s.DB.Query(`SELECT cover FROM albums WHERE cover<>''`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]bool)
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err == nil {
			out[c] = true
		}
	}
	return out, rows.Err()
}

func (s *Store) SetAlbumCoverIfEmpty(albumID int64, name string) (bool, error) {
	res, err := s.DB.Exec(`UPDATE albums SET cover=? WHERE id=? AND cover=''`, name, albumID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (s *Store) AlbumCover(albumID int64) (string, *Album, error) {
	a, err := s.AlbumByID(albumID, 0)
	if err != nil {
		return "", nil, err
	}
	return a.Cover, a, nil
}

// FinishScan removes tracks that disappeared and refreshes aggregates.
func (s *Store) FinishScan(scanID int64) (int, error) {
	res, err := s.DB.Exec(`DELETE FROM tracks WHERE seen_scan < ?`, scanID)
	if err != nil {
		return 0, err
	}
	removed, _ := res.RowsAffected()
	_, _ = s.DB.Exec(`DELETE FROM playlist_tracks WHERE track_id NOT IN (SELECT id FROM tracks)`)
	_, _ = s.DB.Exec(`DELETE FROM stars WHERE item_type='track' AND item_id NOT IN (SELECT id FROM tracks)`)
	s.RefreshAggregates()
	return int(removed), nil
}

func (s *Store) RefreshAggregates() {
	_, _ = s.DB.Exec(`UPDATE albums SET
		song_count = (SELECT COUNT(*) FROM tracks WHERE tracks.album_id = albums.id),
		duration   = (SELECT COALESCE(SUM(duration),0) FROM tracks WHERE tracks.album_id = albums.id)`)
	_, _ = s.DB.Exec(`DELETE FROM albums WHERE id NOT IN (SELECT DISTINCT album_id FROM tracks)`)
	_, _ = s.DB.Exec(`UPDATE artists SET
		song_count  = (SELECT COUNT(*) FROM tracks WHERE tracks.artist_id = artists.id),
		album_count = (SELECT COUNT(*) FROM albums WHERE albums.artist_id = artists.id)`)
	_, _ = s.DB.Exec(`DELETE FROM artists WHERE id NOT IN (SELECT DISTINCT artist_id FROM tracks)`)
}

func (s *Store) AlbumByID(id int64, userID int64) (*Album, error) {
	row := s.DB.QueryRow(`SELECT `+albumCols+`, `+albumStarred+` FROM albums a WHERE a.id=?`, userID, id)
	a, err := scanAlbum(row)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Store) AlbumTracks(albumID, userID int64) ([]Track, error) {
	rows, err := s.DB.Query(`SELECT `+trackCols+`, `+trackStarred+` FROM tracks t
		WHERE t.album_id=? ORDER BY t.disc_no, t.track_no, t.title`, userID, albumID)
	if err != nil {
		return nil, err
	}
	return collectTracks(rows)
}

func (s *Store) AlbumsByArtist(artistID, userID int64) ([]Album, error) {
	rows, err := s.DB.Query(`SELECT `+albumCols+`, `+albumStarred+` FROM albums a
		WHERE a.artist_id=? ORDER BY a.year, a.name`, userID, artistID)
	if err != nil {
		return nil, err
	}
	return collectAlbums(rows)
}

func (s *Store) AlbumList(kind string, size, offset int, userID int64, fromYear, toYear int, genre string) ([]Album, error) {
	if size <= 0 {
		size = 50
	}
	base := `SELECT ` + albumCols + `, ` + albumStarred + ` FROM albums a`
	var args []any
	args = append(args, userID)
	order := `a.name COLLATE NOCASE`
	where := ""
	switch kind {
	case "newest":
		order = `a.created_at DESC, a.name`
	case "alphabeticalByName":
		order = `a.name COLLATE NOCASE`
	case "alphabeticalByArtist":
		order = `a.artist COLLATE NOCASE, a.year, a.name`
	case "random":
		order = `RANDOM()`
	case "frequent":
		order = `(SELECT COALESCE(SUM(t.play_count),0) FROM tracks t WHERE t.album_id=a.id) DESC`
	case "recent", "recentlyPlayed":
		order = `(SELECT COALESCE(MAX(p.played_at),0) FROM plays p JOIN tracks t ON t.id=p.track_id WHERE t.album_id=a.id) DESC`
	case "highest":
		order = `(SELECT COALESCE(AVG(t.bitrate),0) FROM tracks t WHERE t.album_id=a.id) DESC`
	case "starred":
		where = ` WHERE EXISTS(SELECT 1 FROM stars st WHERE st.item_type='album' AND st.item_id=a.id AND st.user_id=?)`
		args = append(args, userID)
	case "byYear":
		where = ` WHERE a.year BETWEEN ? AND ?`
		args = append(args, fromYear, toYear)
	case "byGenre":
		where = ` WHERE a.genre = ?`
		args = append(args, genre)
	}
	args = append(args, size, offset)
	rows, err := s.DB.Query(base+where+` ORDER BY `+order+` LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, err
	}
	return collectAlbums(rows)
}

func (s *Store) TrackByID(id, userID int64) (*Track, error) {
	row := s.DB.QueryRow(`SELECT `+trackCols+`, `+trackStarred+` FROM tracks t WHERE t.id=?`, userID, id)
	return scanTrack(row)
}

func (s *Store) TracksByIDs(ids []int64, userID int64) ([]Track, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	ph := strings.Repeat("?,", len(ids))
	ph = ph[:len(ph)-1]
	args := []any{userID}
	for _, id := range ids {
		args = append(args, id)
	}
	rows, err := s.DB.Query(`SELECT `+trackCols+`, `+trackStarred+` FROM tracks t WHERE t.id IN (`+ph+`)`, args...)
	if err != nil {
		return nil, err
	}
	tracks, err := collectTracks(rows)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]Track, len(tracks))
	for _, t := range tracks {
		byID[t.ID] = t
	}
	out := make([]Track, 0, len(ids))
	for _, id := range ids {
		if t, ok := byID[id]; ok {
			out = append(out, t)
		}
	}
	return out, nil
}

func (s *Store) AllTracks(userID int64, limit int) ([]Track, error) {
	if limit <= 0 {
		limit = 20000
	}
	rows, err := s.DB.Query(`SELECT `+trackCols+`, `+trackStarred+` FROM tracks t
		ORDER BY t.title COLLATE NOCASE LIMIT ?`, userID, limit)
	if err != nil {
		return nil, err
	}
	return collectTracks(rows)
}

func (s *Store) RandomSongs(limit int, userID int64, genre string) ([]Track, error) {
	if limit <= 0 {
		limit = 50
	}
	q := `SELECT ` + trackCols + `, ` + trackStarred + ` FROM tracks t`
	args := []any{userID}
	if genre != "" {
		q += ` WHERE t.genre=?`
		args = append(args, genre)
	}
	q += ` ORDER BY RANDOM() LIMIT ?`
	args = append(args, limit)
	rows, err := s.DB.Query(q, args...)
	if err != nil {
		return nil, err
	}
	return collectTracks(rows)
}

func (s *Store) SongsByGenre(genre string, limit int, userID int64, offset int) ([]Track, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.DB.Query(`SELECT `+trackCols+`, `+trackStarred+` FROM tracks t
		WHERE t.genre=? ORDER BY t.artist, t.album, t.track_no LIMIT ? OFFSET ?`, userID, genre, limit, offset)
	if err != nil {
		return nil, err
	}
	return collectTracks(rows)
}

func (s *Store) Search(q string, userID int64, artistCount, albumCount, songCount, artistOffset, albumOffset, songOffset int) ([]Artist, []Album, []Track, error) {
	if q == "" {
		return nil, nil, nil, nil
	}
	like := "%" + q + "%"
	arows, err := s.DB.Query(`SELECT id,name,album_count,song_count FROM artists
		WHERE name LIKE ? ORDER BY name COLLATE NOCASE LIMIT ? OFFSET ?`, like, artistCount, artistOffset)
	if err != nil {
		return nil, nil, nil, err
	}
	artists, err := collectArtists(arows)
	if err != nil {
		return nil, nil, nil, err
	}
	alrows, err := s.DB.Query(`SELECT `+albumCols+`, `+albumStarred+` FROM albums a
		WHERE a.name LIKE ? OR a.artist LIKE ? ORDER BY a.name COLLATE NOCASE LIMIT ? OFFSET ?`,
		userID, like, like, albumCount, albumOffset)
	if err != nil {
		return nil, nil, nil, err
	}
	albums, err := collectAlbums(alrows)
	if err != nil {
		return nil, nil, nil, err
	}
	srows, err := s.DB.Query(`SELECT `+trackCols+`, `+trackStarred+` FROM tracks t
		WHERE t.title LIKE ? OR t.artist LIKE ? OR t.album LIKE ?
		ORDER BY t.title COLLATE NOCASE LIMIT ? OFFSET ?`, userID, like, like, like, songCount, songOffset)
	if err != nil {
		return nil, nil, nil, err
	}
	songs, err := collectTracks(srows)
	if err != nil {
		return nil, nil, nil, err
	}
	return artists, albums, songs, nil
}

func (s *Store) Artists() ([]Artist, error) {
	rows, err := s.DB.Query(`SELECT id,name,album_count,song_count FROM artists ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	return collectArtists(rows)
}

func (s *Store) ArtistByID(id int64) (*Artist, error) {
	var a Artist
	err := s.DB.QueryRow(`SELECT id,name,album_count,song_count FROM artists WHERE id=?`, id).
		Scan(&a.ID, &a.Name, &a.AlbumCount, &a.SongCount)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) Genres() ([]Genre, error) {
	rows, err := s.DB.Query(`SELECT genre, COUNT(*), COUNT(DISTINCT album_id) FROM tracks
		WHERE genre<>'' GROUP BY genre ORDER BY genre COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Genre
	for rows.Next() {
		var g Genre
		if err := rows.Scan(&g.Name, &g.SongCount, &g.AlbumCount); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, nil
}

func (s *Store) SetStar(userID int64, itemType string, itemID int64, on bool) error {
	if on {
		_, err := s.DB.Exec(`INSERT INTO stars(user_id,item_type,item_id,created_at) VALUES(?,?,?,?)
			ON CONFLICT(user_id,item_type,item_id) DO NOTHING`, userID, itemType, itemID, time.Now().Unix())
		return err
	}
	_, err := s.DB.Exec(`DELETE FROM stars WHERE user_id=? AND item_type=? AND item_id=?`, userID, itemType, itemID)
	return err
}

func (s *Store) Starred(userID int64) ([]Track, []Album, []Artist, error) {
	tracks, err := func() ([]Track, error) {
		rows, err := s.DB.Query(`SELECT `+trackCols+`, `+trackStarred+` FROM tracks t
			JOIN stars st ON st.item_id=t.id AND st.item_type='track'
			WHERE st.user_id=? ORDER BY st.created_at DESC LIMIT 500`, userID, userID)
		if err != nil {
			return nil, err
		}
		return collectTracks(rows)
	}()
	if err != nil {
		return nil, nil, nil, err
	}
	albums, err := func() ([]Album, error) {
		rows, err := s.DB.Query(`SELECT `+albumCols+`, `+albumStarred+` FROM albums a
			JOIN stars st ON st.item_id=a.id AND st.item_type='album'
			WHERE st.user_id=? ORDER BY st.created_at DESC LIMIT 500`, userID, userID)
		if err != nil {
			return nil, err
		}
		return collectAlbums(rows)
	}()
	if err != nil {
		return nil, nil, nil, err
	}
	artists, err := func() ([]Artist, error) {
		rows, err := s.DB.Query(`SELECT a.id,a.name,a.album_count,a.song_count FROM artists a
			JOIN stars st ON st.item_id=a.id AND st.item_type='artist'
			WHERE st.user_id=? ORDER BY st.created_at DESC LIMIT 200`, userID)
		if err != nil {
			return nil, err
		}
		return collectArtists(rows)
	}()
	if err != nil {
		return nil, nil, nil, err
	}
	return tracks, albums, artists, nil
}

func (s *Store) Scrobble(userID, trackID int64, submission bool) error {
	now := time.Now().Unix()
	if _, err := s.DB.Exec(`INSERT INTO plays(user_id,track_id,played_at) VALUES(?,?,?)`, userID, trackID, now); err != nil {
		return err
	}
	if submission {
		_, err := s.DB.Exec(`UPDATE tracks SET play_count=play_count+1 WHERE id=?`, trackID)
		return err
	}
	return nil
}

func (s *Store) TrackLyrics(id int64) (string, error) {
	var lyr string
	err := s.DB.QueryRow(`SELECT lyrics FROM tracks WHERE id=?`, id).Scan(&lyr)
	return lyr, err
}

func (s *Store) LyricsByTitle(title, artist string) (string, error) {
	var lyr string
	err := s.DB.QueryRow(`SELECT lyrics FROM tracks WHERE title=? AND (?='' OR artist=?) AND lyrics<>'' LIMIT 1`,
		title, artist, artist).Scan(&lyr)
	return lyr, err
}

func (s *Store) TrackCount() int {
	var n int
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM tracks`).Scan(&n)
	return n
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

type rowScanner interface{ Scan(...any) error }

func scanTrack(row rowScanner) (*Track, error) {
	var t Track
	var lossless int
	err := row.Scan(&t.ID, &t.AlbumID, &t.ArtistID, &t.Title, &t.Album, &t.Artist, &t.AlbumArtist,
		&t.Track, &t.Disc, &t.Year, &t.Genre, &t.Duration, &t.Bitrate, &t.Size, &t.Suffix, &t.ContentType,
		&t.Path, &t.SampleRate, &t.Channels, &lossless, &t.CreatedAt, &t.PlayCount, &t.Starred)
	if err != nil {
		return nil, err
	}
	t.Lossless = lossless == 1
	return &t, nil
}

func collectTracks(rows *sql.Rows) ([]Track, error) {
	defer rows.Close()
	var out []Track
	for rows.Next() {
		t, err := scanTrack(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}

func scanAlbum(row rowScanner) (*Album, error) {
	var a Album
	err := row.Scan(&a.ID, &a.Name, &a.Artist, &a.ArtistID, &a.Year, &a.Genre, &a.Cover,
		&a.SongCount, &a.Duration, &a.CreatedAt, &a.Starred)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func collectAlbums(rows *sql.Rows) ([]Album, error) {
	defer rows.Close()
	var out []Album
	for rows.Next() {
		a, err := scanAlbum(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

func collectArtists(rows *sql.Rows) ([]Artist, error) {
	defer rows.Close()
	var out []Artist
	for rows.Next() {
		var a Artist
		if err := rows.Scan(&a.ID, &a.Name, &a.AlbumCount, &a.SongCount); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) String() string { return fmt.Sprintf("store(%s)", s.DataDir) }
