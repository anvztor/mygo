package mobile

import (
	"net/url"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/internal/mobile/wire"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/transfer"
)

// Drops from other apps. The host has the phone's own drag and drop (Android's
// OnDragListener, iOS's UIDropInteraction) and tells what a drag carries while
// it hovers (DragOver) and, once let go, its words and the copies it made of its
// files (Drop). The content hears of them as it does on a desktop: DataDragOver,
// DataDragLeave and DataDrop, which the core turns into FileDragOver and FileDrop
// for content that takes files alone.

// dropOffer is what a drag of another app offers while it hovers: words, files, or both.
func dropOffer(text, files bool) *platform.DataDragEvent {
	d := &platform.DataDragEvent{Offer: transfer.Offer{Operations: transfer.Copy}, HasFiles: files}
	if files {
		d.Offer.Formats = append(d.Offer.Formats, transfer.FileList, transfer.URIList)
	}
	if text {
		d.Offer.Formats = append(d.Offer.Formats, transfer.Text)
	}
	return d
}

// fileURLs is paths as file URLs, one a line, as FileList and URIList carry them.
func fileURLs(paths []string) []byte {
	lines := make([]string, 0, len(paths))
	for _, p := range paths {
		lines = append(lines, (&url.URL{Scheme: "file", Path: filepath.ToSlash(p)}).String())
	}
	return []byte(strings.Join(lines, "\r\n"))
}

// dropData is a drop's data in the formats the content accepted.
func dropData(formats []transfer.Format, text string, files []string) transfer.Data {
	var reps []transfer.Representation
	for _, f := range formats {
		switch {
		case f == transfer.Text && text != "":
			reps = append(reps, transfer.Bytes(f, []byte(text)))
		case (f == transfer.FileList || f == transfer.URIList) && len(files) > 0:
			reps = append(reps, transfer.Bytes(f, fileURLs(files)))
		}
	}
	if len(reps) == 0 {
		return transfer.New()
	}
	return transfer.New(transfer.NewItem(reps...))
}

// dragOver asks the content whether it takes a drag carrying words (text) or files at x, y.
func (s *surface) dragOver(x, y float64, text, files bool) bool {
	if !text && !files {
		return false
	}
	return s.send(platform.SurfaceEvent{Kind: platform.DataDragOver, X: x, Y: y, Drag: dropOffer(text, files)})
}

// dragLeave clears the content's hover state of a drag.
func (s *surface) dragLeave() {
	s.send(platform.SurfaceEvent{Kind: platform.DataDragLeave, Drag: &platform.DataDragEvent{}})
}

// drop gives the content what was let go at x, y: the content first says which
// formats it takes there (DataDragOver), then gets them (DataDrop), as the
// desktops do. It reports whether the content took the drop.
func (s *surface) drop(x, y float64, text string, files []string) bool {
	d := dropOffer(text != "", len(files) > 0)
	if len(d.Offer.Formats) == 0 {
		return false
	}
	if !s.send(platform.SurfaceEvent{Kind: platform.DataDragOver, X: x, Y: y, Drag: d}) {
		s.dragLeave()
		return false
	}
	d.Data = dropData(d.Formats, text, files)
	taken := s.send(platform.SurfaceEvent{Kind: platform.DataDrop, X: x, Y: y, Drag: d, Files: files})
	if !taken {
		s.dragLeave()
	}
	return taken
}

// handleDrop handles the host's drag and drop events; false for other events.
func (b *Backend) handleDrop(op uint64, r *wire.Reader, w *wire.Writer) bool {
	sf := func(id int) *surface {
		if win := b.windows[id]; win != nil {
			return win.s
		}
		return nil
	}
	switch op {
	case wire.EventDragOver:
		var e wire.DragOverEvent
		e.Decode(r)
		reply := wire.DragOverReply{}
		if s := sf(e.ID); s != nil {
			reply.Taken = s.dragOver(e.X, e.Y, e.Text, e.Files)
		}
		reply.Encode(w)
	case wire.EventDragLeave:
		var e wire.DragLeaveEvent
		e.Decode(r)
		if s := sf(e.ID); s != nil {
			s.dragLeave()
		}
	case wire.EventDrop:
		var e wire.DropEvent
		e.Decode(r)
		reply := wire.DropReply{}
		if s := sf(e.ID); s != nil {
			reply.Taken = s.drop(e.X, e.Y, e.Text, e.Files)
		}
		reply.Encode(w)
	default:
		return false
	}
	return true
}
