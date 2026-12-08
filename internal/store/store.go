package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type Store struct {
	DB      *sql.DB
	DataDir string
}

const schema = `
CREATE TABLE IF NOT EXISTS users (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  username   TEXT NOT NULL UNIQUE,
  password   TEXT NOT NULL,
  is_admin   INTEGER NOT NULL DEFAULT 0,
  email      TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  last_login INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS libraries (
  id   INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  path TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS artists (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  name        TEXT NOT NULL UNIQUE,
  album_count INTEGER NOT NULL DEFAULT 0,
  song_count  INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS albums (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  name       TEXT NOT NULL,
  artist     TEXT NOT NULL DEFAULT '',
  artist_id  INTEGER NOT NULL DEFAULT 0,
  year       INTEGER NOT NULL DEFAULT 0,
  genre      TEXT NOT NULL DEFAULT '',
  cover      TEXT NOT NULL DEFAULT '',
  song_count INTEGER NOT NULL DEFAULT 0,
  duration   REAL NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL,
  UNIQUE(name, artist_id)
);

CREATE TABLE IF NOT EXISTS tracks (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  library_id   INTEGER NOT NULL DEFAULT 1,
  path         TEXT NOT NULL UNIQUE,
  title        TEXT NOT NULL,
  album        TEXT NOT NULL DEFAULT '',
  artist       TEXT NOT NULL DEFAULT '',
  album_artist TEXT NOT NULL DEFAULT '',
  album_id     INTEGER NOT NULL DEFAULT 0,
  artist_id    INTEGER NOT NULL DEFAULT 0,
  track_no     INTEGER NOT NULL DEFAULT 0,
  disc_no      INTEGER NOT NULL DEFAULT 1,
  year         INTEGER NOT NULL DEFAULT 0,
  genre        TEXT NOT NULL DEFAULT '',
  duration     REAL NOT NULL DEFAULT 0,
  bitrate      INTEGER NOT NULL DEFAULT 0,
  size         INTEGER NOT NULL DEFAULT 0,
  suffix       TEXT NOT NULL DEFAULT '',
  content_type TEXT NOT NULL DEFAULT '',
  sample_rate  INTEGER NOT NULL DEFAULT 0,
  channels     INTEGER NOT NULL DEFAULT 0,
  lossless     INTEGER NOT NULL DEFAULT 0,
  play_count   INTEGER NOT NULL DEFAULT 0,
  mtime        INTEGER NOT NULL DEFAULT 0,
  lyrics       TEXT NOT NULL DEFAULT '',
  seen_scan    INTEGER NOT NULL DEFAULT 0,
  created_at   INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_tracks_album ON tracks(album_id);
CREATE INDEX IF NOT EXISTS idx_tracks_artist ON tracks(artist_id);
CREATE INDEX IF NOT EXISTS idx_tracks_created ON tracks(created_at);

CREATE TABLE IF NOT EXISTS playlists (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  name       TEXT NOT NULL,
  comment    TEXT NOT NULL DEFAULT '',
  owner_id   INTEGER NOT NULL DEFAULT 0,
  public     INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS playlist_tracks (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  playlist_id INTEGER NOT NULL,
  track_id    INTEGER NOT NULL,
  position    INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_pt_playlist ON playlist_tracks(playlist_id, position);
CREATE INDEX IF NOT EXISTS idx_pt_track ON playlist_tracks(track_id);

CREATE TABLE IF NOT EXISTS stars (
  user_id    INTEGER NOT NULL,
  item_type  TEXT NOT NULL,
  item_id    INTEGER NOT NULL,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (user_id, item_type, item_id)
);

CREATE TABLE IF NOT EXISTS plays (
  id        INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id   INTEGER NOT NULL,
  track_id  INTEGER NOT NULL,
  played_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_plays_track ON plays(track_id);
CREATE INDEX IF NOT EXISTS idx_plays_time ON plays(played_at);

CREATE TABLE IF NOT EXISTS settings (
  k TEXT PRIMARY KEY,
  v TEXT NOT NULL
);
`

func Open(dataDir string) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}
	dbPath := filepath.Join(dataDir, "lyra.db")
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(15000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(8)
	if err := db.Ping(); err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	// Added in 1.0.0: lyrics support. Ignore errors for existing databases.
	_, _ = db.Exec(`ALTER TABLE tracks ADD COLUMN lyrics TEXT NOT NULL DEFAULT ''`)
	return &Store{DB: db, DataDir: dataDir}, nil
}

func (s *Store) Close() error { return s.DB.Close() }

func (s *Store) SetSetting(k, v string) error {
	_, err := s.DB.Exec(`INSERT INTO settings(k,v) VALUES(?,?) ON CONFLICT(k) DO UPDATE SET v=excluded.v`, k, v)
	return err
}

func (s *Store) GetSetting(k string) string {
	var v string
	_ = s.DB.QueryRow(`SELECT v FROM settings WHERE k=?`, k).Scan(&v)
	return v
}

func (s *Store) EnsureLibrary(path string) (int64, error) {
	var id int64
	err := s.DB.QueryRow(`SELECT id FROM libraries WHERE path=?`, path).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	res, err := s.DB.Exec(`INSERT INTO libraries(name,path) VALUES(?,?)`, "Music", path)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) Stats() Stats {
	var st Stats
	_ = s.DB.QueryRow(`SELECT COUNT(*), COALESCE(SUM(duration),0), COALESCE(SUM(lossless),0) FROM tracks`).Scan(&st.Tracks, &st.Duration, &st.Lossless)
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM albums`).Scan(&st.Albums)
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM artists`).Scan(&st.Artists)
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM playlists`).Scan(&st.Playlists)
	return st
}
