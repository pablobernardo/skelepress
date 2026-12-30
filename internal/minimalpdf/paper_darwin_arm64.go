//go:build !ios

package minimalpdf

import (
	"fmt"
	"strconv"

	"github.com/pablobernardo/skelepress/internal/config"
)

type paperSize struct {
	config.PaperSize
	margins config.Margins
}

func (s paperSize) geometryArgs() []string {
	var args []string
	if s.Name != "" && s.Name != "A4" {
		args = append(args, "-V", "skelepress-page-geometry=paperwidth="+paperMM(s.Width)+"mm,paperheight="+paperMM(s.Height)+"mm")
	}
	if m := s.margins; m != (config.Margins{}) {
		args = append(args, "-V", fmt.Sprintf("skelepress-body-margins=top=%smm,bottom=%smm,left=%smm,right=%smm",
			paperMM(m.Top), paperMM(m.Bottom), paperMM(m.Inner), paperMM(m.Outer)))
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
