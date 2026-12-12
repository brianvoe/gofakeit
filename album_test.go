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

	// Output: The Jackson 5 Christmas Album
	// Geffen/Interscope Capitol
	// Soul
}

func ExampleFaker_Album() {
	f := New(11)
	album := f.Album()
	fmt.Println(album.Name)
	fmt.Println(album.Label)
	fmt.Println(album.Genre)

	// Output: The Jackson 5 Christmas Album
	// Geffen/Interscope Capitol
	// Soul
}

func BenchmarkAlbum(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Album()
	}
}

func TestAlbum(t *testing.T) {
	for range 100 {
		Album()
	}
}

func ExampleAlbumName() {
	Seed(11)
	fmt.Println(AlbumName())

	// Output: The Jackson 5 Christmas Album
}

func ExampleFaker_AlbumName() {
	f := New(11)
	fmt.Println(f.AlbumName())

	// Output: The Jackson 5 Christmas Album
}

func BenchmarkAlbumName(b *testing.B) {
	for i := 0; i < b.N; i++ {
		AlbumName()
	}
}

func ExampleAlbumLabel() {
	Seed(11)
	fmt.Println(AlbumLabel())

	// Output: Motown/UMe
}

func ExampleFaker_AlbumLabel() {
	f := New(11)
	fmt.Println(f.AlbumLabel())

	// Output: Motown/UMe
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
