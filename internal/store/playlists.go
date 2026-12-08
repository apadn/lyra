package store

import "time"

const playlistCols = `p.id, p.name, p.comment, p.owner_id, COALESCE(u.username,'') AS owner,
 p.public, p.created_at, p.updated_at`

const playlistStats = `(SELECT COUNT(*) FROM playlist_tracks pt WHERE pt.playlist_id=p.id) AS song_count,
 (SELECT COALESCE(SUM(t.duration),0) FROM playlist_tracks pt JOIN tracks t ON t.id=pt.track_id WHERE pt.playlist_id=p.id) AS duration`

func scanPlaylist(row rowScanner) (*Playlist, error) {
	var p Playlist
	var pub int
	err := row.Scan(&p.ID, &p.Name, &p.Comment, &p.OwnerID, &p.Owner, &pub, &p.CreatedAt, &p.UpdatedAt, &p.SongCount, &p.Duration)
	if err != nil {
		return nil, err
	}
	p.Public = pub == 1
	return &p, nil
}

func (s *Store) Playlists(userID int64, isAdmin bool) ([]Playlist, error) {
	q := `SELECT ` + playlistCols + `, ` + playlistStats + ` FROM playlists p
		LEFT JOIN users u ON u.id=p.owner_id`
	args := []any{}
	if !isAdmin {
		q += ` WHERE p.owner_id=? OR p.public=1`
		args = append(args, userID)
	}
	q += ` ORDER BY p.name COLLATE NOCASE`
	rows, err := s.DB.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Playlist
	for rows.Next() {
		p, err := scanPlaylist(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (s *Store) PlaylistByID(id int64) (*Playlist, error) {
	row := s.DB.QueryRow(`SELECT `+playlistCols+`, `+playlistStats+` FROM playlists p
		LEFT JOIN users u ON u.id=p.owner_id WHERE p.id=?`, id)
	return scanPlaylist(row)
}

func (s *Store) PlaylistTracks(id, userID int64) ([]Track, error) {
	rows, err := s.DB.Query(`SELECT `+trackCols+`, `+trackStarred+` FROM playlist_tracks pt
		JOIN tracks t ON t.id=pt.track_id
		WHERE pt.playlist_id=? ORDER BY pt.position, pt.id`, userID, id)
	if err != nil {
		return nil, err
	}
	return collectTracks(rows)
}

func (s *Store) CreatePlaylist(name, comment string, ownerID int64, public bool, songIDs []int64) (int64, error) {
	now := time.Now().Unix()
	tx, err := s.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`INSERT INTO playlists(name,comment,owner_id,public,created_at,updated_at) VALUES(?,?,?,?,?,?)`,
		name, comment, ownerID, boolInt(public), now, now)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	for i, tid := range songIDs {
		if _, err := tx.Exec(`INSERT INTO playlist_tracks(playlist_id,track_id,position) VALUES(?,?,?)`, id, tid, i); err != nil {
			return 0, err
		}
	}
	return id, tx.Commit()
}

func (s *Store) UpdatePlaylist(id int64, name, comment *string, public *bool, addIDs []int64, removeIdx []int) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if name != nil {
		if _, err := tx.Exec(`UPDATE playlists SET name=? WHERE id=?`, *name, id); err != nil {
			return err
		}
	}
	if comment != nil {
		if _, err := tx.Exec(`UPDATE playlists SET comment=? WHERE id=?`, *comment, id); err != nil {
			return err
		}
	}
	if public != nil {
		if _, err := tx.Exec(`UPDATE playlists SET public=? WHERE id=?`, boolInt(*public), id); err != nil {
			return err
		}
	}
	// Remove by index first (descending so positions stay valid).
	rows, err := tx.Query(`SELECT id FROM playlist_tracks WHERE playlist_id=? ORDER BY position, id`, id)
	if err != nil {
		return err
	}
	var rowIDs []int64
	for rows.Next() {
		var rid int64
		if err := rows.Scan(&rid); err != nil {
			rows.Close()
			return err
		}
		rowIDs = append(rowIDs, rid)
	}
	rows.Close()
	for _, idx := range removeIdx {
		if idx >= 0 && idx < len(rowIDs) {
			if _, err := tx.Exec(`DELETE FROM playlist_tracks WHERE id=?`, rowIDs[idx]); err != nil {
				return err
			}
		}
	}
	var pos int
	_ = tx.QueryRow(`SELECT COALESCE(MAX(position)+1,0) FROM playlist_tracks WHERE playlist_id=?`, id).Scan(&pos)
	for _, tid := range addIDs {
		if _, err := tx.Exec(`INSERT INTO playlist_tracks(playlist_id,track_id,position) VALUES(?,?,?)`, id, tid, pos); err != nil {
			return err
		}
		pos++
	}
	if _, err := tx.Exec(`UPDATE playlists SET updated_at=? WHERE id=?`, time.Now().Unix(), id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) DeletePlaylist(id int64) error {
	if _, err := s.DB.Exec(`DELETE FROM playlists WHERE id=?`, id); err != nil {
		return err
	}
	_, err := s.DB.Exec(`DELETE FROM playlist_tracks WHERE playlist_id=?`, id)
	return err
}
