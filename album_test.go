package gofakeit

import (
	"fmt"
	"testing"
)

func ExampleAlbum() {
	Seed(11)
	album := Album()
	fmt.Println(album.Name)
	fmt.Println(album.Label)
	fmt.Println(album.Genre)

	// Output: The Nutcracker
	// Capitol
	// Singer-Songwriter
}

func ExampleFaker_Album() {
	f := New(11)
	album := f.Album()
	fmt.Println(album.Name)
	fmt.Println(album.Label)
	fmt.Println(album.Genre)

	// Output: The Nutcracker
	// Capitol
	// Singer-Songwriter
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

	// Output: Soul
}

func ExampleFaker_AlbumGenre() {
	f := New(11)
	fmt.Println(f.AlbumGenre())

	// Output: Soul
}

func BenchmarkAlbumGenre(b *testing.B) {
	for i := 0; i < b.N; i++ {
		AlbumGenre()
	}
}
