package gofakeit

import (
	"fmt"
	"testing"
)

func ExampleSong() {
	Seed(11)
	song := Song()
	fmt.Println(song.Name)
	fmt.Println(song.Artist)
	fmt.Println(song.Genre)

	// Output: What Was I Made For?
	// Taylor Swift
	// Dancehall
}

func ExampleFaker_Song() {
	f := New(11)
	song := f.Song()
	fmt.Println(song.Name)
	fmt.Println(song.Artist)
	fmt.Println(song.Genre)

	// Output: What Was I Made For?
	// Taylor Swift
	// Dancehall
}

func BenchmarkSong(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Song()
	}
}

func TestSong(t *testing.T) {
	for range 100 {
		Song()
	}
}

func ExampleSongName() {
	Seed(11)
	fmt.Println(SongName())

	// Output: What Was I Made For?
}

func ExampleFaker_SongName() {
	f := New(11)
	fmt.Println(f.SongName())

	// Output: What Was I Made For?
}

func BenchmarkSongName(b *testing.B) {
	for i := 0; i < b.N; i++ {
		SongName()
	}
}

func ExampleSongArtist() {
	Seed(11)
	fmt.Println(SongArtist())

	// Output: The Jacksons
}

func ExampleFaker_SongArtist() {
	f := New(11)
	fmt.Println(f.SongArtist())

	// Output: The Jacksons
}

func BenchmarkSongArtist(b *testing.B) {
	for i := 0; i < b.N; i++ {
		SongArtist()
	}
}

func ExampleSongGenre() {
	Seed(11)
	fmt.Println(SongGenre())

	// Output: Synthwave
}

func ExampleFaker_SongGenre() {
	f := New(11)
	fmt.Println(f.SongGenre())

	// Output: Synthwave
}

func BenchmarkSongGenre(b *testing.B) {
	for i := 0; i < b.N; i++ {
		SongGenre()
	}
}

func ExampleAlbum() {
	Seed(11)
	album := Album()
	fmt.Println(album.Name)
	fmt.Println(album.Label)
	fmt.Println(album.Genre)

	// Output: The Nutcracker
	// Capitol
	// Soul
}

func ExampleFaker_Album() {
	f := New(11)
	album := f.Album()
	fmt.Println(album.Name)
	fmt.Println(album.Label)
	fmt.Println(album.Genre)

	// Output: The Nutcracker
	// Capitol
	// Soul
}

func BenchmarkAlbum(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Album()
	}
}

func TestAlbum(t *testing.T) {
	for range 100 {
		album := Album()
		if album.Name == "" {
			t.Error("Name is empty")
		}
		if album.Genre == "" {
			t.Error("Genre is empty")
		}
		if album.Label == "" {
			t.Error("Label is empty")
		}
	}
}

func ExampleAlbumName() {
	Seed(11)
	fmt.Println(AlbumName())

	// Output: The Nutcracker
}

func ExampleFaker_AlbumName() {
	f := New(11)
	fmt.Println(f.AlbumName())

	// Output: The Nutcracker
}

func BenchmarkAlbumName(b *testing.B) {
	for i := 0; i < b.N; i++ {
		AlbumName()
	}
}

func ExampleAlbumLabel() {
	Seed(11)
	fmt.Println(AlbumLabel())

	// Output: Verve
}

func ExampleFaker_AlbumLabel() {
	f := New(11)
	fmt.Println(f.AlbumLabel())

	// Output: Verve
}

func BenchmarkAlbumLabel(b *testing.B) {
	for i := 0; i < b.N; i++ {
		AlbumLabel()
	}
}

func ExampleAlbumGenre() {
	Seed(11)
	fmt.Println(AlbumGenre())

	// Output: Synthwave
}

func ExampleFaker_AlbumGenre() {
	f := New(11)
	fmt.Println(f.AlbumGenre())

	// Output: Synthwave
}

func BenchmarkAlbumGenre(b *testing.B) {
	for i := 0; i < b.N; i++ {
		AlbumGenre()
	}
}
