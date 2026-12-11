package model

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Item is one thing waiting to be sent: a file, a folder, an image or a
// piece of pasted text.
type Item struct {
	ID        int
	Kind      ItemKind
	Name      string
	Path      string     // files, folders and images from disk
	Text      string     // pasted text
	PastedPNG []byte     // original clipboard bytes, immutable while on the stack
	Detail    string     // size, count or length, in words
	Preview   *ui.Bitmap // images that decode: the picture on the card
	// Tint is the image's own color, which the send animation fills its
	// card with; HasTint is false for things with none (the accent then).
	Tint    s.Color
	HasTint bool
}

type ItemKind int

const (
	FileItem ItemKind = iota
	FolderItem
	ImageItem
	TextItem
)

var imageExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true,
	".webp": true, ".bmp": true, ".heic": true, ".svg": true,
}

// previewSide is the most pixels a preview keeps on a side: enough for a
// card at 2x.
const previewSide = 400

// ItemFromPath makes the item for a file or folder dropped or pasted.
func ItemFromPath(id int, path string) Item {
	it := Item{ID: id, Kind: FileItem, Name: filepath.Base(path), Path: path}
	fi, err := os.Stat(path)
	switch {
	case err == nil && fi.IsDir():
		it.Kind = FolderItem
		if entries, err := os.ReadDir(path); err == nil {
			it.Detail = Plural(len(entries), "item")
		}
	case imageExts[strings.ToLower(filepath.Ext(path))]:
		it.Kind = ImageItem
	}
	if err == nil && !fi.IsDir() {
		it.Detail = HumanSize(fi.Size())
	}
	if it.Kind == ImageItem {
		if data, err := os.ReadFile(path); err == nil {
			it.Preview, _ = ui.DecodeBitmapScaled(data, previewSide)
			it.Tint, it.HasTint = TintOf(data)
		}
	}
	return it
}

// TextItemOf makes the item for pasted text.
func TextItemOf(id int, text string) Item {
	name := strings.Join(strings.Fields(text), " ")
	if r := []rune(name); len(r) > 32 {
		name = string(r[:32]) + "…"
	}
	return Item{ID: id, Kind: TextItem, Name: fmt.Sprintf("“%s”", name), Text: text,
		Detail: Plural(len([]rune(text)), "character")}
}

// Label is the word on a card that has no picture.
func (it Item) Label() string {
	switch it.Kind {
	case FolderItem:
		return "Folder"
	case TextItem:
		return "Text"
	}
	if ext := strings.TrimPrefix(filepath.Ext(it.Name), "."); ext != "" {
		return strings.ToUpper(ext)
	}
	return "File"
}

// Describe is the item's name and detail, for its tooltip.
func (it Item) Describe() string {
	if it.Detail == "" {
		return it.Name
	}
	return it.Name + " · " + it.Detail
}

// Plural says how many: "1 item", "3 items".
func Plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// HumanSize says a size in bytes as people read it: "2.4 MB".
func HumanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

// PastedImage keeps the clipboard snapshot only as long as the item is in use.
func PastedImage(id int, png []byte) Item {
	it := Item{ID: id, Kind: ImageItem, Name: "Pasted image.png", PastedPNG: png, Detail: HumanSize(int64(len(png)))}
	it.Preview, _ = ui.DecodeBitmapScaled(png, previewSide)
	it.Tint, it.HasTint = TintOf(png)
	return it
}

// ImageBytes returns the original image for viewing or sending.
func (it Item) ImageBytes() ([]byte, error) {
	if it.PastedPNG != nil {
		return it.PastedPNG, nil
	}
	return os.ReadFile(it.Path)
}

// TintOf finds the color an image reads as: the average of its pixels,
// leaning to the more colorful ones, and brightened enough to glow.
func TintOf(data []byte) (s.Color, bool) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return s.Color{}, false
	}
	b := img.Bounds()
	if b.Empty() {
		return s.Color{}, false
	}
	const grid = 24
	var r, g, bl, w float64
	for y := 0; y < grid; y++ {
		for x := 0; x < grid; x++ {
			cr, cg, cb, ca := img.At(b.Min.X+x*b.Dx()/grid, b.Min.Y+y*b.Dy()/grid).RGBA()
			if ca == 0 {
				continue
			}
			fr, fg, fb := float64(cr)/65535, float64(cg)/65535, float64(cb)/65535
			sat := max(fr, fg, fb) - min(fr, fg, fb)
			k := 0.15 + sat*sat*4 // colorful pixels count more than gray ones
			r, g, bl, w = r+fr*k, g+fg*k, bl+fb*k, w+k
		}
	}
	if w == 0 {
		return s.Color{}, false
	}
	r, g, bl = r/w, g/w, bl/w
	if m := max(r, g, bl); m > 0 && m < 0.75 {
		f := 0.75 / m
		r, g, bl = r*f, g*f, bl*f
	}
	return s.RGB(uint8(r*255), uint8(g*255), uint8(bl*255)), true
}
