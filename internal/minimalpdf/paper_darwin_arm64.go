//go:build !ios

package minimalpdf

import "strconv"

// Physical dimensions are exact integer tenths of a millimeter.
type paperSize struct {
	name          string
	width, height int64
}

func projectPaper(size string) (paperSize, bool) {
	switch size {
	case "", "a4":
		return paperSize{"A4", 2100, 2970}, true
	case "a5":
		return paperSize{"A5", 1480, 2100}, true
	case "6x9":
		return paperSize{"6x9", 1524, 2286}, true
	default:
		return paperSize{}, false
	}
}

func (s paperSize) geometry() string {
	if s.name == "" || s.name == "A4" {
		return "" // Keep the original a4paper template path.
	}
	return "skelepress-page-geometry=paperwidth=" + paperMM(s.width) + "mm,paperheight=" + paperMM(s.height) + "mm"
}

func paperMM(tenths int64) string {
	whole := strconv.FormatInt(tenths/10, 10)
	if tenths%10 == 0 {
		return whole
	}
	return whole + "." + strconv.FormatInt(tenths%10, 10)
}
