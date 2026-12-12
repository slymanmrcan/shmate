# SMate — TUI Design Brief

## 1. Product Context
- **Name:** SMate (`shmate`)
- **Target runtime:** Native Linux terminal over SSH
- **Target Stack:** Go — Charm ecosystem (`Bubble Tea` + `Lip Gloss`, plus `Bubbles` where applicable)
- **Primary Goal:** Keep the real interactive terminal as the dominant working area while providing fast, collapsible operational panels alongside it.

## 2. Core Design Principles
- **Terminal-first:** Uninterrupted shell usage is priority #1.
- **Visual simplicity & density:** Monospace character grid, high information density, crisp readability.
- **Keyboard-driven:** Full keyboard navigation with concise, discoverable shortcuts and clear active-panel indicators.
- **Strictly terminal-native:** No rounded cards, shadows, gradients, graphical buttons, large headings, excessive borders, or web-style dashboards.

## 3. Color Strategy
- **Baseline:** 16-color ANSI palette (respects the user's own terminal theme over SSH).
- **Enhancement:** Optional TrueColor accent fallback where supported, degrading cleanly to 16-color ANSI / `NO_COLOR`.

## 4. Functional Scope (Panels & Views)
### Main Area
- Dominant real terminal pane (always primary, expandable to full focus).

### Optional Collapsible Panels
1. **Files** — directory/file navigation & quick inspection
2. **System Information** — CPU, memory, uptime, load, host basics
3. **Ports** — listening sockets / active ports
4. **Storage** — disk/mount/usage overview
5. **Command References** — quick searchable/selectable command cheat-sheet

### Required Layout & Density Coverage
- **3 distinct layout alternatives** with different panel placements
- **3 information density states:** `normal`, `compact`, `expanded`
- **Active panel indicators** & **concise keyboard shortcuts**

## 5. Deliverables & Current Status
- [x] [Design specification](../DESIGN.md) for layouts, keyboard behavior and panel data
- [x] [Right split reference](references/layout-a-right-split.png) for spacing, typography and focus cues
- See the [quick start](../README.md) for the runnable build and the [roadmap](ROADMAP.md) for delivery status and acceptance checks.
