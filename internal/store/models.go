package store

type Track struct {
	ID          int64
	AlbumID     int64
	ArtistID    int64
	Title       string
	Album       string
	Artist      string
	AlbumArtist string
	Track       int
	Disc        int
	Year        int
	Genre       string
	Duration    float64
	Bitrate     int
	Size        int64
	Suffix      string
	ContentType string
	Path        string
	SampleRate  int
	Channels    int
	Lossless    bool
	CreatedAt   int64
	PlayCount   int
	Starred     bool
}

type Album struct {
	ID        int64
	Name      string
	Artist    string
	ArtistID  int64
	Year      int
	Genre     string
	Cover     string
	SongCount int
	Duration  float64
	CreatedAt int64
	Starred   bool
}

type Artist struct {
	ID         int64
	Name       string
	AlbumCount int
	SongCount  int
	Cover      string
}

type Playlist struct {
	ID        int64
	Name      string
	Comment   string
	Owner     string
	OwnerID   int64
	Public    bool
	SongCount int
	Duration  float64
	CreatedAt int64
	UpdatedAt int64
}

type User struct {
	ID        int64
	Username  string
	Password  string
	IsAdmin   bool
	Email     string
	CreatedAt int64
	LastLogin int64
}

type Stats struct {
	Tracks    int     `json:"tracks"`
	Albums    int     `json:"albums"`
	Artists   int     `json:"artists"`
	Playlists int     `json:"playlists"`
	Duration  float64 `json:"duration"`
	Lossless  int     `json:"lossless"`
}

type Genre struct {
	Name       string
	SongCount  int
	AlbumCount int
}
