package config

import (
	"encoding/json"
	"math/big"
)

// PaperSize dimensions and Margins are measured in integer tenths of a millimeter.
type PaperSize struct {
	Name          string
	Width, Height int64
}

type Margins struct{ Top, Bottom, Inner, Outer int64 }

type PageLayout struct {
	Margins       Margins
	BindingOffset int64 // Tenths of a millimeter.
	TwoSided      bool
}

func SheetSize(size string) (PaperSize, bool) {
	switch size {
	case "", "a4":
		return PaperSize{"A4", 2100, 2970}, true
	case "a5":
		return PaperSize{"A5", 1480, 2100}, true
	case "6x9":
		return PaperSize{"6x9", 1524, 2286}, true
	default:
		return PaperSize{}, false
	}
}

// ParsePageLayout checks a schema-valid page using the converter's exact,
// bounded number tokens. Zero Margins leaves the template's default margins.
func ParsePageLayout(page map[string]any, sheet PaperSize) (PageLayout, ValidationMessage) {
	raw, _ := page["margins"].(map[string]any)
	defaults := Margins{200, 200, 200, 200}
	layout := PageLayout{Margins: defaults, TwoSided: page["layout"] == "two-sided"}
	m := &layout.Margins
	area := ValidationMessage{Key: "validate.native.error.margin_body"}
	for _, field := range []struct {
		label string
		value any
		out   *int64
	}{
		{"page.margins.top", raw["top"], &m.Top},
		{"page.margins.bottom", raw["bottom"], &m.Bottom},
		{"page.margins.inner", raw["inner"], &m.Inner},
		{"page.margins.outer", raw["outer"], &m.Outer},
		{"page.binding_offset", page["binding_offset"], &layout.BindingOffset},
	} {
		if field.value == nil {
			continue
		}
		tenths, ok := new(big.Rat).SetString(string(field.value.(json.Number)))
		if !ok || !tenths.Mul(tenths, big.NewRat(10, 1)).IsInt() {
			return PageLayout{}, validationMessage("validate.native.error.margin_precision", "{label}", field.label)
		}
		if !tenths.Num().IsInt64() {
			return PageLayout{}, area
		}
		*field.out = tenths.Num().Int64()
	}
	// Check before each subtraction so near-MaxInt64 settings cannot wrap.
	width := sheet.Width - 1060 - m.Inner
	if width < m.Outer || width-m.Outer < layout.BindingOffset || sheet.Height-1400-m.Top < m.Bottom {
		return PageLayout{}, area
	}
	if *m == defaults {
		*m = Margins{}
	}
	return layout, ValidationMessage{}
}
