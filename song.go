package gofakeit

func SongName() string { return songName(GlobalFaker) }

func (f *Faker) SongName() string { return songName(f) }

func songName(f *Faker) string { return getRandValue(f, []string{"song", "name"}) }

func SongArtist() string { return songArtist(GlobalFaker) }

func (f *Faker) SongArtist() string { return songArtist(f) }

func songArtist(f *Faker) string { return getRandValue(f, []string{"song", "artist"}) }

func SongGenre() string { return songGenre(GlobalFaker) }

func (f *Faker) SongGenre() string { return songGenre(f) }

func songGenre(f *Faker) string { return getRandValue(f, []string{"song", "genre"}) }

type SongInfo struct {
	Name   string `json:"name" xml:"name"`
	Artist string `json:"artist" xml:"artist"`
	Genre  string `json:"genre" xml:"genre"`
}

func Song() *SongInfo { return song(GlobalFaker) }

func (f *Faker) Song() *SongInfo { return song(f) }

func song(f *Faker) *SongInfo {
	return &SongInfo{
		Name:   songName(f),
		Artist: songArtist(f),
		Genre:  songGenre(f),
	}
}

func AlbumName() string { return albumName(GlobalFaker) }

func (f *Faker) AlbumName() string { return albumName(f) }

func albumName(f *Faker) string { return getRandValue(f, []string{"song", "album"}) }

func AlbumGenre() string { return albumGenre(GlobalFaker) }

func (f *Faker) AlbumGenre() string { return albumGenre(f) }

// albumGenre picks from the same genres as songGenre
func albumGenre(f *Faker) string { return getRandValue(f, []string{"song", "genre"}) }

func AlbumLabel() string { return albumLabel(GlobalFaker) }

func (f *Faker) AlbumLabel() string { return albumLabel(f) }

func albumLabel(f *Faker) string { return getRandValue(f, []string{"song", "label"}) }

type AlbumInfo struct {
	Name  string `json:"name" xml:"name"`
	Genre string `json:"genre" xml:"genre"`
	Label string `json:"label" xml:"label"`
}

func Album() *AlbumInfo { return album(GlobalFaker) }

func (f *Faker) Album() *AlbumInfo { return album(f) }

func album(f *Faker) *AlbumInfo {
	return &AlbumInfo{
		Name:  albumName(f),
		Genre: albumGenre(f),
		Label: albumLabel(f),
	}
}

func addSongLookup() {
	AddFuncLookup("song", Info{
		Display:     "Song",
		Category:    "song",
		Description: "Song with a drum and horn instrumentation",
		Example: `{
	"name": "New Rules",
	"artist": "Dua Lipa",
	"genre": "Pop"
}`,
		Output:      "map[string]string",
		ContentType: "application/json",
		Aliases: []string{
			"musical work",
			"sound piece",
			"single release",
			"record title",
			"audio selection",
		},
		Keywords: []string{
			"music", "track", "tune", "melody",
			"artist", "genre", "name", "composition", "recording",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			return song(f), nil
		},
	})

	AddFuncLookup("songname", Info{
		Display:     "Song Name",
		Category:    "song",
		Description: "Title or name of a specific song used for identification and reference",
		Example:     "New Rules",
		Output:      "string",
		Aliases: []string{
			"song title",
			"track name",
			"music title",
			"song label",
		},
		Keywords: []string{
			"song", "title", "name", "track", "music",
			"single", "hit", "tune", "recording",
			"composition", "melody",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			return songName(f), nil
		},
	})

	AddFuncLookup("songartist", Info{
		Display:     "Song Artist",
		Category:    "song",
		Description: "The artist of maker of song",
		Example:     "Dua Lipa",
		Output:      "string",
		Aliases: []string{
			"performer name",
			"music act",
			"band name",
			"recording artist",
			"song creator",
		},
		Keywords: []string{
			"song", "artist", "singer", "musician", "composer",
			"band", "producer", "vocalist", "group", "instrumentalist",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			return songArtist(f), nil
		},
	})

	AddFuncLookup("songgenre", Info{
		Display:     "Genre",
		Category:    "song",
		Description: "Category that classifies song based on common themes, styles, and storytelling approaches",
		Example:     "Pop",
		Output:      "string",
		Aliases: []string{
			"music style",
			"song category",
			"musical classification",
			"sound type",
			"genre label",
		},
		Keywords: []string{
			"song", "style", "category", "type",
			"classification", "theme", "musical", "subgenre", "influence",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			return songGenre(f), nil
		},
	})

	AddFuncLookup("album", Info{
		Display:     "Album",
		Category:    "song",
		Description: "Collection of songs or audio tracks released together as a single body of work",
		Example: `{
	"name": "Abbey Road",
	"genre": "Rock",
	"label": "Apple"
}`,
		Output:      "map[string]string",
		ContentType: "application/json",
		Aliases: []string{
			"music album",
			"album info",
			"full-length release",
			"studio album",
			"record album",
		},
		Keywords: []string{
			"music", "tune", "melody", "artist",
			"genre", "name", "composition", "recording",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			return album(f), nil
		},
	})

	AddFuncLookup("albumname", Info{
		Display:     "Album Name",
		Category:    "song",
		Description: "Title or name of a specific album used for identification and reference",
		Example:     "Abbey Road",
		Output:      "string",
		Aliases: []string{
			"album title", "album name", "song compilation",
			"collection", "lp",
		},
		Keywords: []string{
			"album", "title", "name", "music",
			"record", "theme", "genre",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			return albumName(f), nil
		},
	})

	AddFuncLookup("albumlabel", Info{
		Display:     "Album Label",
		Category:    "song",
		Description: "Publisher of the album",
		Example:     "Columbia",
		Output:      "string",
		Aliases: []string{
			"record label", "musical label", "publishing house", "record company",
		},
		Keywords: []string{
			"publisher", "discography", "distributor", "genre",
			"roster", "producer",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			return albumLabel(f), nil
		},
	})

	AddFuncLookup("albumgenre", Info{
		Display:     "Album Genre",
		Category:    "song",
		Description: "Category that classifies an album based on its musical style",
		Example:     "Jazz",
		Output:      "string",
		Aliases: []string{
			"album style",
			"album category",
			"musical classification",
			"sound type",
			"genre label",
		},
		Keywords: []string{
			"album", "style", "category", "type",
			"classification", "theme", "musical", "subgenre", "influence",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			return albumGenre(f), nil
		},
	})
}
