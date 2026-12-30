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
		if !coverRatio(w, h) {
			// Recommend an exact A4 ratio at a scale within the source bounds.
			scale := max(1, min(w/70, h/99))
			return &config.ValidationMessage{Key: "render.native.cover_ratio", Replacements: []string{
				"{side}", coverKeys[side], "{actual}", fmt.Sprintf("%d × %d", w, h),
				"{ratio}", "210:297", "{recommended}", fmt.Sprintf("%d × %d", 70*scale, 99*scale),
			}}
		}
		project.args = append(project.args, "-V", fmt.Sprintf("%s={%s}{%d}{%d}", coverVariables[side], file.name, w, h))
	}
	return nil
}

// Match the pinned template's A4 page. Half-pixel rounding on each
// dimension allows at most (297+210)/2 in the cross product. The same
// difference divided by the fitted axis' pixel count is the total residual
// on the other axis in mm; allow at most 0.10 mm.
func coverRatio(w, h int64) bool {
	difference, fitted := w*297-h*210, w
	if difference < 0 {
		difference, fitted = -difference, h
	}
	return 2*difference <= 297+210 && 10*difference <= fitted
}
