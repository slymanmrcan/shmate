package app

import "testing"

func TestSplitPaneDynamicTabs(t *testing.T) {
	var s SplitPane
	if !s.IsEmpty() {
		t.Fatal("new split should be empty")
	}

	s.OpenOrFocus(PanelFiles)
	s.OpenOrFocus(PanelPorts)
	s.OpenOrFocus(PanelFiles) // focuses existing, does not duplicate
	if len(s.Tabs) != 2 {
		t.Fatalf("expected 2 tabs, got %d", len(s.Tabs))
	}
	if active, ok := s.Active(); !ok || active != PanelFiles {
		t.Fatalf("expected FILES active, got %v", active)
	}

	s.NextTab()
	if active, _ := s.Active(); active != PanelPorts {
		t.Fatalf("expected PORTS after NextTab, got %v", active)
	}

	if empty := s.CloseActive(); empty {
		t.Fatal("expected split to remain open with 1 tab")
	}
	if empty := s.CloseActive(); !empty {
		t.Fatal("expected split to collapse when last tab closes")
	}
}

func TestComputeLayoutGuards(t *testing.T) {
	// Narrow terminal auto-collapses to Pure Terminal.
	r := ComputeLayout(70, 20, LayoutRight, true, false)
	if !r.Narrow || r.Effective != LayoutPure {
		t.Fatalf("expected narrow pure fallback, got %+v", r)
	}

	// Standard 120x36 Right split keeps exact column sum and >= 60% terminal.
	r = ComputeLayout(120, 36, LayoutRight, true, false)
	if r.Effective != LayoutRight {
		t.Fatalf("expected LayoutRight, got %v", r.Effective)
	}
	if r.Term.W+1+r.Primary.W != 120 {
		t.Fatalf("column mismatch: term=%d + 1 + split=%d != 120", r.Term.W, r.Primary.W)
	}
	if r.Term.W*100 < 120*60 {
		t.Fatalf("terminal fell below 60%% floor: %d/120", r.Term.W)
	}

	// Dual split on 140x40 splits right column evenly with exact row sum.
	r = ComputeLayout(140, 40, LayoutDual, true, true)
	if r.Effective != LayoutDual {
		t.Fatalf("expected LayoutDual, got %v", r.Effective)
	}
	if r.Primary.H+1+r.Secondary.H != r.Term.H {
		t.Fatalf("dual row mismatch: top=%d + 1 + bot=%d != %d", r.Primary.H, r.Secondary.H, r.Term.H)
	}

	// Dual split below 120 cols gracefully degrades to Right.
	r = ComputeLayout(100, 32, LayoutDual, true, true)
	if r.Effective != LayoutRight {
		t.Fatalf("expected Dual->Right degrade at 100 cols, got %v", r.Effective)
	}
}

func TestFooterReservesSpaceOutsideTerminal(t *testing.T) {
	for _, mode := range []LayoutMode{LayoutPure, LayoutRight, LayoutBottom, LayoutDual} {
		for _, size := range [][3]int{{79, 24, 1}, {80, 23, 1}, {80, 24, 3}, {120, 36, 3}} {
			w, h, footer := size[0], size[1], size[2]
			r := ComputeLayout(w, h, mode, true, true)
			body := r.Term.H
			if r.Effective == LayoutBottom {
				body += 1 + r.Primary.H
			}
			if r.Status.W != w || r.Status.H != footer || body+footer != h {
				t.Errorf("%dx%d %s has wrong footer or body: %+v", w, h, mode, r)
			}
		}
	}
}
