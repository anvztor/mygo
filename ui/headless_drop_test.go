package ui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/transfer"
)

// Tester.DropData hands words to an element that asks for them, and files to an
// element that takes files alone, as a window's content turns a drop over.
func TestTesterDropData(t *testing.T) {
	var words []string
	var files []string
	tt := coreNewTester(func(c *context) {
		coreColumn(c).Fill().Children(func() {
			wordsZone := coreBox(c).Size(200, 100)
			opts := transfer.DropOptions{Formats: []transfer.Format{transfer.Text}, Operations: transfer.Copy}
			coreDataDragOver(wordsZone, opts)
			if d, ok := coreDropData(wordsZone, opts); ok {
				if b, err := d.Data.Read(transfer.Text); err == nil {
					words = append(words, string(b))
				}
			}
			filesZone := coreBox(c).Size(200, 100)
			if got := filesZone.DroppedFiles(); got != nil {
				files = append(files, got...)
			}
		})
	}, 300, 300)
	if !tt.DropData(50, 50, transfer.TextData("hello")) || !slices.Equal(words, []string{"hello"}) {
		t.Fatalf("words zone: %q", words)
	}
	fileData := transfer.New(transfer.NewItem(transfer.Bytes(transfer.FileList, []byte("file:///tmp/a%20b.png"))))
	if !tt.DropData(50, 150, fileData) || !slices.Equal(files, []string{"/tmp/a b.png"}) {
		t.Fatalf("files zone: %q", files)
	}
	if tt.DropData(50, 150, transfer.TextData("words")) {
		t.Error("the files zone took words")
	}
	if tt.DropData(50, 280, fileData) {
		t.Error("nothing there took the files")
	}
}
