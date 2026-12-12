package app

// LayoutMode selects where auxiliary splits dock relative to the dominant terminal.
type LayoutMode int

const (
	LayoutPure   LayoutMode = iota // 100% terminal, 0 splits visible
	LayoutRight                    // Layout A: Right vertical split (default split)
	LayoutBottom                   // Layout B: Bottom horizontal split
	LayoutDual                     // Layout C: Right column stacked top + bottom
)

func (l LayoutMode) String() string {
	switch l {
	case LayoutPure:
		return "pure"
	case LayoutRight:
		return "right"
	case LayoutBottom:
		return "bottom"
	case LayoutDual:
		return "dual"
	default:
		return "pure"
	}
}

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

// LayoutRects holds exact cell dimensions for the current frame.
type LayoutRects struct {
	Effective LayoutMode
	Narrow    bool

	Term      Rect
	Primary   Rect
	Secondary Rect
	Status    Rect
}

const (
	minCols     = 80
	minRows     = 24
	minTermCols = 50
	minTermRows = 12
	dualMinCols = 120
)

// ComputeLayout calculates exact non-overlapping cell dimensions enforcing
// the >= 60% terminal dominance floor and minimum size guardrails.
func ComputeLayout(w, h int, requested LayoutMode, hasPrimary, hasSecondary bool) LayoutRects {
	if w < 1 {
		w = 1
	}
	if h < 2 {
		h = 2
	}
	narrow := w < minCols || h < minRows
	status := Rect{W: w, H: 1}
	if !narrow {
		status.H = 3 // one row of shortcuts between two border lines
	}
	bodyH := h - status.H

	res := LayoutRects{
		Effective: LayoutPure,
		Narrow:    narrow,
		Term:      Rect{W: w, H: bodyH},
		Status:    status,
	}

	if res.Narrow || requested == LayoutPure || !hasPrimary {
		return res
	}

	eff := requested
	if eff == LayoutDual && (!hasSecondary || w < dualMinCols) {
		eff = LayoutRight
	}

	switch eff {
	case LayoutRight:
		// 70% terminal / 30% split, split capped at 52 cols on wide displays
		splitW := (w - 1) * 30 / 100
		if splitW > 52 {
			splitW = 52
		}
		if splitW < 26 {
			splitW = 26
		}
		termW := w - 1 - splitW
		if termW < minTermCols || termW*100 < w*60 {
			// Fall back to bottom split if horizontal space is too tight, else pure.
			if bodyH >= minTermRows+8 {
				return computeBottom(res)
			}
			return res
		}
		res.Effective = LayoutRight
		res.Term = Rect{W: termW, H: bodyH}
		res.Primary = Rect{W: splitW, H: bodyH}
		return res

	case LayoutBottom:
		return computeBottom(res)

	case LayoutDual:
		// 60% terminal / 40% right column split into top + bottom stacked panes
		splitW := (w - 1) * 38 / 100
		if splitW > 58 {
			splitW = 58
		}
		if splitW < 36 {
			splitW = 36
		}
		termW := w - 1 - splitW
		if termW < minTermCols || termW*100 < w*60 || bodyH < 16 {
			// Degrade gracefully from Dual -> Right
			return ComputeLayout(w, h, LayoutRight, hasPrimary, false)
		}
		topH := (bodyH - 1) / 2
		botH := bodyH - 1 - topH
		res.Effective = LayoutDual
		res.Term = Rect{W: termW, H: bodyH}
		res.Primary = Rect{W: splitW, H: topH}
		res.Secondary = Rect{W: splitW, H: botH}
		return res
	}

	return res
}

func computeBottom(res LayoutRects) LayoutRects {
	w, bodyH := res.Term.W, res.Term.H
	drawerH := (bodyH - 1) * 28 / 100
	if drawerH < 7 {
		drawerH = 7
	}
	if drawerH > 12 {
		drawerH = 12
	}
	termH := bodyH - 1 - drawerH
	if termH < minTermRows || termH*100 < bodyH*60 {
		return res
	}
	res.Effective = LayoutBottom
	res.Term = Rect{W: w, H: termH}
	res.Primary = Rect{W: w, H: drawerH}
	return res
}
