package app

// Density controls progressive information detail inside auxiliary panels.
type Density int

const (
	DensityAuto Density = iota
	DensityCompact
	DensityNormal
	DensityExpanded
)

func (d Density) String() string {
	switch d {
	case DensityCompact:
		return "compact"
	case DensityNormal:
		return "normal"
	case DensityExpanded:
		return "expanded"
	default:
		return "auto"
	}
}

// ResolveDensity chooses effective density for a given split width.
func ResolveDensity(pref Density, paneWidth int) Density {
	if pref != DensityAuto {
		return pref
	}
	switch {
	case paneWidth < 34:
		return DensityCompact
	case paneWidth >= 55:
		return DensityExpanded
	default:
		return DensityNormal
	}
}

// Rect describes an integer character-cell region.
type Rect struct {
	W int
	H int
}

// A closed panel has a zero rectangle and consumes no divider cells.
type LayoutRects struct {
	Narrow                              bool
	Term, Files, System, Bottom, Status Rect
}

const (
	minCols = 80
	minRows = 24
)

// ComputeLayout docks the drawer below the terminal. Each right-hand
// panel can use the full height when its neighbor is closed.
func ComputeLayout(w, h int, files, system, bottom bool) LayoutRects {
	w, h = max(1, w), max(2, h)
	r := LayoutRects{Narrow: w < minCols || h < minRows, Status: Rect{W: w, H: 3}}
	if r.Narrow {
		r.Status.H = 1
		r.Term = Rect{W: w, H: h - 1}
		return r
	}

	bodyH := h - r.Status.H
	r.Term = Rect{W: w, H: bodyH}
	if files || system {
		width := min(52, max(26, (w-1)*30/100))
		r.Term.W -= width + 1
		switch {
		case files && system:
			top := (bodyH - 1) / 2
			r.Files = Rect{W: width, H: top}
			r.System = Rect{W: width, H: bodyH - 1 - top}
		case files:
			r.Files = Rect{W: width, H: bodyH}
		case system:
			r.System = Rect{W: width, H: bodyH}
		}
	}
	if bottom {
		height := min(12, max(7, (bodyH-1)*28/100))
		r.Term.H -= height + 1
		r.Bottom = Rect{W: r.Term.W, H: height}
	}
	return r
}
