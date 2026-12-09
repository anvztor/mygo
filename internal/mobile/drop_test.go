package mobile

import (
	"slices"
	"sync"
	"testing"

	"github.com/egoist/mygo/internal/mobile/wire"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/transfer"
)

// dropTaker is content that takes, of what is dragged over it, the formats it lists.
type dropTaker struct {
	platform.WindowHandler
	takes []transfer.Format
	mu    sync.Mutex
	seen  []platform.SurfaceEvent
	data  transfer.Data
}

func (d *dropTaker) SurfaceEvent(ev platform.SurfaceEvent) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.seen = append(d.seen, ev)
	switch ev.Kind {
	case platform.DataDragOver:
		for _, f := range d.takes {
			if slices.Contains(ev.Drag.Offer.Formats, f) {
				ev.Drag.Formats = append(ev.Drag.Formats, f)
			}
		}
		if len(ev.Drag.Formats) == 0 {
			return false
		}
		ev.Drag.Operation = transfer.Copy
		return true
	case platform.DataDrop:
		d.data = ev.Drag.Data
		return true
	}
	return false
}

func (d *dropTaker) kinds() []platform.SurfaceEventKind {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []platform.SurfaceEventKind
	for _, ev := range d.seen {
		out = append(out, ev.Kind)
	}
	return out
}

func dropWindow(t *testing.T, b *Backend, d *dropTaker) *window {
	t.Helper()
	var w *window
	onMain(b, func() {
		pw, err := b.NewWindow(&platform.WindowOptions{Surface: true}, d)
		if err != nil {
			t.Fatal(err)
		}
		w = pw.(*window)
		w.s.handle = 1
	})
	return w
}

// askTaken sends an event the host waits for and reads its Taken answer.
func askTaken(h *fakeHost, f func(w *wire.Writer)) bool {
	var reply []byte
	h.onUI(func() { reply = deliver(encodeEvent(f), true) })
	r := wire.Reader{Buf: reply}
	return r.Bool()
}

func dropEvent(id int, x, y float64, text string, files []string) func(w *wire.Writer) {
	return func(w *wire.Writer) {
		w.Uvarint(wire.EventDrop)
		w.Int(id)
		w.Float(x)
		w.Float(y)
		w.String(text)
		w.Strings(files)
	}
}

// A phone's drop from another app reaches the content as a desktop's does: the
// formats asked for while it hovers, then the words and the files' paths.
func TestPhoneDropGivesWordsAndFiles(t *testing.T) {
	b, h := startBackend(t)
	d := &dropTaker{takes: []transfer.Format{transfer.FileList, transfer.Text}}
	w := dropWindow(t, b, d)

	over := askTaken(h, func(wr *wire.Writer) {
		wr.Uvarint(wire.EventDragOver)
		wr.Int(w.id)
		wr.Float(10)
		wr.Float(20)
		wr.Bool(true)
		wr.Bool(true)
	})
	if !over {
		t.Fatal("the content did not take the hovering drag")
	}
	files := []string{"/data/cache/mygo-drops/1/photo one.jpg", "/data/cache/mygo-drops/1/notes.txt"}
	if !askTaken(h, dropEvent(w.id, 10, 20, "hello there", files)) {
		t.Fatal("the drop was not taken")
	}
	got, err := d.data.Files()
	if err != nil || !slices.Equal(got, files) {
		t.Errorf("files %q (%v), want %q", got, err, files)
	}
	if b, err := d.data.Read(transfer.Text); err != nil || string(b) != "hello there" {
		t.Errorf("text %q (%v)", b, err)
	}
	want := []platform.SurfaceEventKind{platform.DataDragOver, platform.DataDragOver, platform.DataDrop}
	if k := d.kinds(); !slices.Equal(k, want) {
		t.Errorf("events %v, want %v", k, want)
	}
}

// Words alone offer no files; a drop the content does not take there is
// answered so, and its hover cue goes.
func TestPhoneDropRefused(t *testing.T) {
	b, h := startBackend(t)
	d := &dropTaker{takes: []transfer.Format{transfer.FileList}}
	w := dropWindow(t, b, d)
	if askTaken(h, dropEvent(w.id, 5, 5, "only words", nil)) {
		t.Fatal("content that takes files took words")
	}
	want := []platform.SurfaceEventKind{platform.DataDragOver, platform.DataDragLeave}
	if k := d.kinds(); !slices.Equal(k, want) {
		t.Errorf("events %v, want %v", k, want)
	}
	if d.seen[0].Drag.HasFiles || slices.Contains(d.seen[0].Drag.Offer.Formats, transfer.FileList) {
		t.Errorf("words offered files: %+v", d.seen[0].Drag.Offer)
	}
}

// The drag leaving tells the content, which drops its cue.
func TestPhoneDragLeave(t *testing.T) {
	b, h := startBackend(t)
	d := &dropTaker{takes: []transfer.Format{transfer.Text}}
	w := dropWindow(t, b, d)
	h.onUI(func() {
		deliver(encodeEvent(func(wr *wire.Writer) {
			wr.Uvarint(wire.EventDragLeave)
			wr.Int(w.id)
		}), true)
	})
	onMain(b, func() {})
	if k := d.kinds(); !slices.Equal(k, []platform.SurfaceEventKind{platform.DataDragLeave}) {
		t.Errorf("events %v", k)
	}
}
