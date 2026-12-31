//go:build !ios

package minimalpdf

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/pablobernardo/skelepress/internal/config"
)

type paperSize struct {
	config.PaperSize
	layout config.PageLayout
}

func (s paperSize) geometryArgs() []string {
	var args []string
	if s.Name != "" && s.Name != "A4" {
		args = append(args, "-V", "skelepress-page-geometry=paperwidth="+paperMM(s.Width)+"mm,paperheight="+paperMM(s.Height)+"mm")
	}
	var options []string
	if m := s.layout.Margins; m != (config.Margins{}) {
		options = append(options, fmt.Sprintf("top=%smm,bottom=%smm,left=%smm,right=%smm",
			paperMM(m.Top), paperMM(m.Bottom), paperMM(m.Inner), paperMM(m.Outer)))
	}
	if s.layout.TwoSided {
		options = append(options, "twoside")
		args = append(args, "-V", "skelepress-two-sided=true")
	}
	if s.layout.BindingOffset != 0 {
		options = append(options, "bindingoffset="+paperMM(s.layout.BindingOffset)+"mm")
	}
	if len(options) != 0 {
		args = append(args, "-V", "skelepress-body-margins="+strings.Join(options, ","))
	}
	return args
}

func paperMM(tenths int64) string {
	whole := strconv.FormatInt(tenths/10, 10)
	if tenths%10 == 0 {
		return whole
	}
	return whole + "." + strconv.FormatInt(tenths%10, 10)
}
