package store

import (
	"database/sql"
	"time"
)

func (s *Store) CreateUser(username, encryptedPassword string, isAdmin bool, email string) (int64, error) {
	res, err := s.DB.Exec(`INSERT INTO users(username,password,is_admin,email,created_at) VALUES(?,?,?,?,?)`,
		username, encryptedPassword, boolInt(isAdmin), email, time.Now().Unix())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UserByName(username string) (*User, error) {
	row := s.DB.QueryRow(`SELECT id,username,password,is_admin,email,created_at,last_login FROM users WHERE username=?`, username)
	return scanUser(row)
}

func (s *Store) UserByID(id int64) (*User, error) {
	row := s.DB.QueryRow(`SELECT id,username,password,is_admin,email,created_at,last_login FROM users WHERE id=?`, id)
	return scanUser(row)
}

func (s *Store) Users() ([]User, error) {
	rows, err := s.DB.Query(`SELECT id,username,password,is_admin,email,created_at,last_login FROM users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, nil
}

func (s *Store) CountUsers() int {
	var n int
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n
}

func (s *Store) UpdateUser(id int64, email string, isAdmin bool, encryptedPassword string) error {
	if encryptedPassword == "" {
		_, err := s.DB.Exec(`UPDATE users SET email=?, is_admin=? WHERE id=?`, email, boolInt(isAdmin), id)
		return err
	}
	_, err := s.DB.Exec(`UPDATE users SET email=?, is_admin=?, password=? WHERE id=?`, email, boolInt(isAdmin), encryptedPassword, id)
	return err
}

func (s *Store) SetUserPassword(id int64, encryptedPassword string) error {
	_, err := s.DB.Exec(`UPDATE users SET password=? WHERE id=?`, encryptedPassword, id)
	return err
}

func (s *Store) DeleteUser(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM users WHERE id=?`, id)
	return err
}

func (s *Store) TouchLogin(id int64) {
	_, _ = s.DB.Exec(`UPDATE users SET last_login=? WHERE id=?`, time.Now().Unix(), id)
}

func scanUser(row interface{ Scan(...any) error }) (*User, error) {
	var u User
	var admin int
	err := row.Scan(&u.ID, &u.Username, &u.Password, &admin, &u.Email, &u.CreatedAt, &u.LastLogin)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, err
		}
		return nil, err
	}
	u.IsAdmin = admin == 1
	return &u, nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
