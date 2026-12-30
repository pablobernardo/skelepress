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

// ParsePageMargins checks a schema-valid page using the converter's exact,
// bounded number tokens. Zero Margins means use the original template path.
func ParsePageMargins(page map[string]any, sheet PaperSize) (Margins, ValidationMessage) {
	raw, present := page["margins"].(map[string]any)
	if !present {
		return Margins{}, ValidationMessage{}
	}
	area := ValidationMessage{Key: "validate.native.error.margin_body"}
	var m Margins
	for _, field := range []struct {
		name string
		out  *int64
	}{{"top", &m.Top}, {"bottom", &m.Bottom}, {"inner", &m.Inner}, {"outer", &m.Outer}} {
		tenths, ok := new(big.Rat).SetString(string(raw[field.name].(json.Number)))
		if !ok || !tenths.Mul(tenths, big.NewRat(10, 1)).IsInt() {
			return Margins{}, validationMessage("validate.native.error.margin_precision", "{label}", "page.margins."+field.name)
		}
		if !tenths.Num().IsInt64() {
			return Margins{}, area
		}
		*field.out = tenths.Num().Int64()
	}
	// Schema minima are positive. Subtract one side before comparing the
	// other so even a margin near MaxInt64 cannot wrap a sum.
	if sheet.Width-1060-m.Inner < m.Outer || sheet.Height-1400-m.Top < m.Bottom {
		return Margins{}, area
	}
	if m == (Margins{20 * 10, 20 * 10, 20 * 10, 20 * 10}) {
		m = Margins{}
	}
	return m, ValidationMessage{}
}
