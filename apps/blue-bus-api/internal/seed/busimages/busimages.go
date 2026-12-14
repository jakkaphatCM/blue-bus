// Package busimages holds the demo bus illustrations `task seed` attaches to
// the first VIP buses. They are original flat drawings made for this repo by
// ./gen (regenerate with go generate); no third-party images.
package busimages

import "embed"

//go:generate go run ./gen

//go:embed front.png side.png interior.png
var files embed.FS

// Image is one fixture: its bytes and content type.
type Image struct {
	Name        string
	ContentType string
	Body        []byte
}

// All returns the fixtures in display order (front, side, interior).
func All() ([]Image, error) {
	out := make([]Image, 0, 3)
	for _, n := range []string{"front.png", "side.png", "interior.png"} {
		b, err := files.ReadFile(n)
		if err != nil {
			return nil, err
		}
		out = append(out, Image{Name: n, ContentType: "image/png", Body: b})
	}
	return out, nil
}
