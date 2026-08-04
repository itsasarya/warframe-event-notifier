package assets

import (
	"embed"
	"fmt"
)

//go:embed *.png
var Images embed.FS

// Read returns the contents of an embedded image.
func Read(name string) ([]byte, error) {
	return Images.ReadFile(name)
}

// RelicImage returns the filename and image bytes for the given relic tier.
func RelicImage(tier string) (string, []byte, error) {
	file := relicFileName(tier)

	data, err := Images.ReadFile(file)
	if err != nil {
		return "", nil, fmt.Errorf("read embedded image %q: %w", file, err)
	}

	return file, data, nil
}

func relicFileName(tier string) string {
	switch tier {
	case "Lith":
		return "LithRelic.png"
	case "Meso":
		return "MesoRelic.png"
	case "Neo":
		return "NeoRelic.png"
	case "Axi":
		return "AxiRelic.png"
	case "Requiem":
		return "RequiemRelic.png"
	case "Omnia":
		return "VoidRelicPack.png"
	default:
		return ""
	}
}
