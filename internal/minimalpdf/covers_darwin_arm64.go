//go:build !ios

package minimalpdf

import (
	"context"
	"fmt"

	"github.com/pablobernardo/skelepress/internal/config"
)

var coverKeys = [...]string{"cover-image", "back-cover-image"}
var coverVariables = [...]string{"skelepress-front-cover", "skelepress-back-cover"}

func (p *projectImages) prepareCovers(ctx context.Context, project *plannedPandoc) error {
	for side, path := range project.covers {
		if path == "" {
			continue
		}
		file, err := p.materialize(ctx, project.base, path)
		if err != nil {
			return ErrResources
		}
		w, h := file.width, file.height
		if !project.paper.fitsCover(w, h) {
			return project.paper.coverRejection(coverKeys[side], w, h)
		}
		project.args = append(project.args, "-V", fmt.Sprintf("%s={%s}{%d}{%d}", coverVariables[side], file.name, w, h))
	}
	return nil
}

// Half-pixel rounding on each dimension bounds the cross product by
// half the sum of the sheet dimensions. Dividing by the fitted axis'
// pixel count gives the residual in tenths of a millimeter; allow one.
func (s paperSize) fitsCover(w, h int64) bool {
	difference, fitted := w*s.Height-h*s.Width, w
	if difference < 0 {
		difference, fitted = -difference, h
	}
	return 2*difference <= s.Width+s.Height && difference <= fitted
}

func (s paperSize) coverRejection(side string, w, h int64) error {
	// Reduce to the smallest exact integer raster. It is within the image
	// budget even when an unusually small source must be exported larger.
	a, b := s.Width, s.Height
	for b != 0 {
		a, b = b, a%b
	}
	unitW, unitH := s.Width/a, s.Height/a
	scale := max(1, min(w/unitW, h/unitH))
	return &config.ValidationMessage{Key: "render.native.cover_ratio", Replacements: []string{
		"{side}", side, "{actual}", fmt.Sprintf("%d × %d", w, h),
		"{size}", s.Name, "{ratio}", paperMM(s.Width) + ":" + paperMM(s.Height),
		"{recommended}", fmt.Sprintf("%d × %d", unitW*scale, unitH*scale),
	}}
}
