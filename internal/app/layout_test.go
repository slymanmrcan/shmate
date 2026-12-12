package app

import "testing"

func TestDefaultLayout(t *testing.T) {
	r := NewModel().rects()
	if r.Term != (Rect{84, 24}) || r.Files != (Rect{35, 16}) ||
		r.System != (Rect{35, 16}) || r.Bottom != (Rect{84, 8}) || r.Status != (Rect{120, 3}) {
		t.Fatalf("unexpected 120x36 layout: %+v", r)
	}
}

func TestComputeLayoutGuards(t *testing.T) {
	for _, size := range [][2]int{{79, 24}, {80, 23}, {80, 24}, {81, 25}, {100, 32}, {120, 36}, {200, 64}} {
		w, h := size[0], size[1]
		for mask := range 8 {
			files, system, bottom := mask&1 != 0, mask&2 != 0, mask&4 != 0
			r := ComputeLayout(w, h, files, system, bottom)
			if w < minCols || h < minRows {
				if !r.Narrow || r.Status != (Rect{w, 1}) || r.Term != (Rect{w, h - 1}) ||
					r.Files != (Rect{}) || r.System != (Rect{}) || r.Bottom != (Rect{}) {
					t.Fatalf("expected narrow terminal: %+v", r)
				}
				continue
			}
			if r.Narrow || r.Status != (Rect{w, 3}) || r.Term.W < 50 || r.Term.H < 12 ||
				r.Term.W*100 < w*60 || r.Term.H*100 < (h-3)*60 {
				t.Fatalf("terminal or footer out of bounds: %+v", r)
			}
			if (r.Files.H > 0) != files || (r.System.H > 0) != system || (r.Bottom.H > 0) != bottom {
				t.Fatalf("wrong panes for mask %d: %+v", mask, r)
			}
			width, height := r.Term.W, r.Term.H
			if files || system {
				right := r.Files.H + r.System.H
				if files && system {
					right++
				}
				if right != h-3 || files && system && r.Files.W != r.System.W {
					t.Fatalf("invalid right column: %+v", r)
				}
				width += 1 + max(r.Files.W, r.System.W)
			}
			if bottom {
				if r.Bottom.W != r.Term.W {
					t.Fatalf("drawer must line up with terminal: %+v", r)
				}
				height += 1 + r.Bottom.H
			}
			if width != w || height+r.Status.H != h {
				t.Fatalf("%dx%d has gaps or overflow: %+v", w, h, r)
			}
		}
	}
}
