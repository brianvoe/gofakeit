package gofakeit

func AlbumName() string { return albumName(GlobalFaker) }

func (f *Faker) AlbumName() string { return albumName(f) }

func albumName(f *Faker) string { return getRandValue(f, []string{"album", "name"}) }

func AlbumGenre() string { return albumGenre(GlobalFaker) }

func (f *Faker) AlbumGenre() string { return albumGenre(f) }

func albumGenre(f *Faker) string { return getRandValue(f, []string{"album", "genre"}) }

func AlbumLabel() string { return albumLabel(GlobalFaker) }

func (f *Faker) AlbumLabel() string { return albumLabel(f) }

func albumLabel(f *Faker) string { return getRandValue(f, []string{"album", "label"}) }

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

func addAlbumLookup() {
	AddFuncLookup("album", Info{
		Display:     "Album",
		Category:    "album",
		Description: "Collection of songs or audio tracks released together as a single body of work",
		Example: `{
			"name": "Steal this album",
			"genre": "alternative metal"
		}`,
		Output:      "map[string]string",
		ContentType: "application/json",
		Aliases: []string{
			"musical work",
			"sound piece",
			"single release",
			"album title",
			"album name",
			"audio selection",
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
		Category:    "album",
		Description: "Title or name of a specific album used for identification and reference",
		Example:     "Steal this album",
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
		Category:    "album",
		Description: "Publisher of the album",
		Example:     "American Records",
		Output:      "string",
		Aliases: []string{
			"record label", "musical label", "publishing house", "record company",
		},
		Keywords: []string{
			"publisher", "discography", "distributer", "genre",
			"roster", "producer",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			return albumLabel(f), nil
		},
	})

	AddFuncLookup("albumgenre", Info{
		Display:     "Genre",
		Category:    "album",
		Description: "Category that classifies album based on common themes, styles, and storytelling approaches",
		Example:     "Action",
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
