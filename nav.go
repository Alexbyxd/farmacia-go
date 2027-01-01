package main

import (
	"image/color"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	sidebarID      = "sidebar"
	sidebarToggle  = "sidebar-toggle"
	sidebarBrand   = "sidebar-brand"
	sidebarBrandMk = "sidebar-brand-mark"
	sidebarNav     = "sidebar-nav"
	sidebarFoot    = "sidebar-footer"

	navProductsID      = "nav-products"
	navBranchesID      = "nav-branches"
	navSuppliersID     = "nav-suppliers"
	navSalesID         = "nav-sales"
	navPurchasesID     = "nav-purchase"
	navPrescriptionsID = "nav-prescriptions"
	navCoverageID      = "nav-coverage"

	sidebarExpandedWidth  = 208.0
	sidebarCollapsedWidth = 60.0
)

// appShell is the window's navigation state: which page is showing and whether
// the sidebar is collapsed. The sidebar collapses itself on narrow windows while
// the toggle stays available for an explicit choice.
type appShell struct {
	nav       *fluidui.Nav
	sidebar   sidebarState
	collapsed bool
	view      *fluidui.UI

	root      *fluidui.Widget
	brand     *fluidui.Widget
	brandText *fluidui.Widget
	footer    *fluidui.Widget
	toggle    *fluidui.Widget
}

func newAppShell() *appShell {
	return &appShell{nav: fluidui.NewNav("products")}
}

// bind remembers the UI so a manual toggle can lay the sidebar out again.
func (s *appShell) bind(view *fluidui.UI) error {
	s.view = view
	return nil
}

// prepareSidebar runs before each layout with the new viewport width, so the
// auto-collapse takes effect in the same frame.
func (s *appShell) prepareSidebar(ui *fluidui.UI) {
	s.collapsed = s.sidebar.collapsedAt(ui.Viewport.W)
	s.applySidebar()
}

// toggleSidebar flips the effective state and keeps that choice until the next
// breakpoint crossing.
func (s *appShell) toggleSidebar() {
	width := 0.0
	if s.view != nil {
		width = s.view.Viewport.W
	}
	s.collapsed = s.sidebar.toggle(width, s.collapsed)
	s.applySidebar()
	if s.view != nil && s.view.Viewport.W > 0 && s.view.Viewport.H > 0 {
		_ = s.view.Layout(s.view.Viewport)
	}
}

func (s *appShell) applySidebar() {
	width := fluidui.Px(sidebarExpandedWidth)
	if s.collapsed {
		width = fluidui.Px(sidebarCollapsedWidth)
	}
	if s.root != nil {
		if s.root.Flex == nil {
			s.root.Flex = &fluidui.FlexStyle{}
		}
		s.root.Flex.Width = width
	}
	if s.brand != nil {
		if s.brand.Flex == nil {
			s.brand.Flex = &fluidui.FlexStyle{}
		}
		if s.collapsed {
			s.brand.Flex.Direction = fluidui.Column
			s.brand.Flex.AlignItems = fluidui.AlignCenter
			s.brand.Flex.Gap = 8
			s.brand.Flex.Padding = fluidui.Edges{Top: 2, Bottom: 14}
		} else {
			s.brand.Flex.Direction = fluidui.Row
			s.brand.Flex.AlignItems = fluidui.AlignCenter
			s.brand.Flex.Gap = 10
			s.brand.Flex.Padding = fluidui.Edges{Top: 2, Right: 4, Bottom: 14, Left: 4}
		}
	}
	if s.brandText != nil {
		s.brandText.Hidden = s.collapsed
	}
	if s.footer != nil {
		s.footer.Hidden = s.collapsed
	}
	label := "Compactar menú"
	if s.collapsed {
		label = "Expandir menú"
	}
	if s.toggle != nil {
		s.toggle.Text = label
		s.toggle.Tooltip = label
	}
}

// sidebar builds the navigation column with the brand block, the destinations
// and the counter's footer.
func sidebar(shell *appShell, models *appModels) fluidui.Element {
	productCount := fluidui.Computed(models.products.data, func(data catalogData) string {
		return strconv.Itoa(len(data.Products))
	})
	branchCount := fluidui.Computed(models.branches.data, func(data catalogData) string {
		return strconv.Itoa(len(data.Branches))
	})
	supplierCount := fluidui.Computed(models.suppliers.data, func(data catalogData) string {
		return strconv.Itoa(len(data.Suppliers))
	})
	purchaseCount := fluidui.Computed(models.purchases.data, func(data catalogData) string {
		return strconv.Itoa(len(data.Receipts))
	})
	salesCount := fluidui.Computed(models.products.data, func(data catalogData) string {
		return strconv.Itoa(len(data.Sales))
	})
	prescriptionCount := fluidui.Computed(models.products.data, func(data catalogData) string {
		return strconv.Itoa(len(data.Prescriptions))
	})
	coverageCount := fluidui.Computed(models.products.data, func(data catalogData) string {
		return strconv.Itoa(len(data.PatientPolicies))
	})

	mark := sidebarBrandMark()
	name := sidebarText(sidebarBrand+"-name", "Farmacia Rivadavia", 13, 700, func(t fluidui.Theme) color.NRGBA {
		return t.SidebarPrimaryForeground
	})
	sub := sidebarText(sidebarBrand+"-sub", "Administración", 11, 400, sidebarMutedColor)
	brandText := fluidui.FlexColumn(name, sub).Gap(2).
		Grow(1).Basis(fluidui.Px(0)).MinWidth(fluidui.Px(0))
	shell.brandText = brandText.Widget

	toggle := fluidui.NewButton("Compactar menú", fluidui.ButtonProps{
		Variant: fluidui.Ghost,
		OnClick: func() { shell.toggleSidebar() },
	}).ID(sidebarToggle).Size(26, 26).NoShrink().WithTooltip("Compactar menú")
	toggle.Widget.PaintControl = paintSidebarToggle(shell)
	shell.toggle = toggle.Widget

	brandRow := fluidui.FlexRow(mark, brandText, toggle).
		ID(sidebarBrand).Gap(10).Align(fluidui.AlignCenter).Padding(2, 4, 14, 4).Fluid()
	shell.brand = brandRow.Widget
	brandBlock := fluidui.FlexColumn(brandRow, sidebarRule()).Fluid().Margin(0, 0, 10, 0)

	products := fluidui.NewButton("Productos", fluidui.ButtonProps{
		Variant: fluidui.Ghost,
		OnClick: func() {
			shell.nav.Set(pageProducts)
			models.products.backToList()
		},
	}).ID(navProductsID).Height(fluidui.Px(36)).Fluid().NoShrink()
	products.Widget.PaintControl = paintNavItem(shell, pageProducts, lucide.Package, false, productCount)

	branches := fluidui.NewButton("Sucursales", fluidui.ButtonProps{
		Variant: fluidui.Ghost,
		OnClick: func() {
			shell.nav.Set(pageBranches)
			models.branches.backToList()
		},
	}).ID(navBranchesID).Height(fluidui.Px(36)).Fluid().NoShrink()
	branches.Widget.PaintControl = paintNavItem(shell, pageBranches, lucide.Building, false, branchCount)

	suppliers := fluidui.NewButton("Proveedores", fluidui.ButtonProps{
		Variant: fluidui.Ghost,
		OnClick: func() {
			shell.nav.Set(pageSuppliers)
			models.suppliers.backToList()
		},
	}).ID(navSuppliersID).Height(fluidui.Px(36)).Fluid().NoShrink()
	suppliers.Widget.PaintControl = paintNavItem(shell, pageSuppliers, lucide.Truck, false, supplierCount)

	sales := fluidui.NewButton("Ventas", fluidui.ButtonProps{
		Variant: fluidui.Ghost,
		OnClick: func() {
			shell.nav.Set(pageSales)
			models.ventas.showSaleTab()
		},
	}).ID(navSalesID).Height(fluidui.Px(36)).Fluid().NoShrink()
	sales.Widget.PaintControl = paintNavItem(shell, pageSales, lucide.ShoppingCart, false, salesCount)

	purchases := fluidui.NewButton("Compras", fluidui.ButtonProps{
		Variant: fluidui.Ghost,
		OnClick: func() {
			shell.nav.Set(pagePurchases)
			models.purchases.backToList()
		},
	}).ID(navPurchasesID).Height(fluidui.Px(36)).Fluid().NoShrink()
	purchases.Widget.PaintControl = paintNavItem(shell, pagePurchases, lucide.ReceiptText, false, purchaseCount)

	prescriptions := fluidui.NewButton("Recetas", fluidui.ButtonProps{
		Variant: fluidui.Ghost,
		OnClick: func() {
			shell.nav.Set(pageRecetas)
			models.recetas.backToList()
		},
	}).ID(navPrescriptionsID).Height(fluidui.Px(36)).Fluid().NoShrink()
	prescriptions.Widget.PaintControl = paintNavItem(shell, pageRecetas, lucide.ClipboardList, false, prescriptionCount)

	coverage := fluidui.NewButton("Coberturas", fluidui.ButtonProps{
		Variant: fluidui.Ghost,
		OnClick: func() {
			shell.nav.Set(pageCoberturas)
			models.coberturas.backToList()
		},
	}).ID(navCoverageID).Height(fluidui.Px(36)).Fluid().NoShrink()
	coverage.Widget.PaintControl = paintNavItem(shell, pageCoberturas, lucide.ShieldCheck, false, coverageCount)

	navList := fluidui.FlexColumn(products, branches, suppliers, sales, purchases, prescriptions, coverage).
		ID(sidebarNav).Gap(2).Fluid().NoShrink()

	footerTitle := sidebarText("", "Mostrador 1", 12, 600, func(t fluidui.Theme) color.NRGBA {
		return t.SidebarForeground
	})
	footerBody := sidebarText("", "Turno mañana · Administración", 11, 400, sidebarMutedColor)
	footer := fluidui.FlexColumn(
		sidebarRule(),
		fluidui.FlexColumn(footerTitle, footerBody).Gap(2).Padding(12, 8, 0, 8).Fluid(),
	).ID(sidebarFoot).Fluid().NoShrink()
	shell.footer = footer.Widget

	root := fluidui.FlexColumn(
		brandBlock,
		navList,
		fluidui.FlexRow().Grow(1),
		footer,
	).ID(sidebarID).Width(fluidui.Px(sidebarExpandedWidth)).Height(fluidui.Percent(100)).
		Padding(14, 10).NoShrink().Background(fluidui.Solid(fluidui.ColorSidebar))
	root.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(fluidui.Rect{X: b.X + b.W - 1, Y: b.Y, W: 1, H: b.H}, 0, r.Theme.SidebarBorder)
	}
	shell.root = root.Widget
	root = root.WithBeforeLayout(func(ui *fluidui.UI, _ *fluidui.Widget) {
		shell.prepareSidebar(ui)
	})
	return root
}

func sidebarRule() fluidui.Element {
	rule := fluidui.FlexRow().Height(fluidui.Px(1)).Fluid().NoShrink()
	rule.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 0, r.Theme.SidebarBorder)
	}
	return rule
}

func sidebarBrandMark() fluidui.Element {
	mark := fluidui.FlexRow().ID(sidebarBrandMk).Size(32, 32).NoShrink()
	mark.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		bg, ink := sidebarBrandColors(r.Theme)
		radius := 7.0
		if r.Theme.Dark {
			radius = 8
		}
		r.Fill(b, radius, bg)
		const iconSize = 18.0
		iconRect := fluidui.Rect{
			X: b.X + (b.W-iconSize)/2,
			Y: b.Y + (b.H-iconSize)/2,
			W: iconSize, H: iconSize,
		}
		_ = r.DrawIcon(iconRect, lucide.Pill, fluidui.IconOptions{Color: ink, StrokeWidth: 1.75})
	}
	return mark
}

func paintSidebarToggle(shell *appShell) func(*fluidui.Renderer, *fluidui.Widget, fluidui.ControlState) bool {
	return func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		t := r.Theme
		b := w.Bounds
		fg := sidebarMutedColor(t)
		if s.Hovered && !s.Disabled {
			r.Fill(b, 6, t.SidebarAccent)
			fg = t.SidebarAccentForeground
		}
		r.Border(b, 6, 1, t.SidebarBorder)
		icon := lucide.ChevronsLeft
		if shell.collapsed {
			icon = lucide.ChevronsRight
		}
		const iconSize = 15.0
		iconRect := fluidui.Rect{X: b.X + (b.W-iconSize)/2, Y: b.Y + (b.H-iconSize)/2, W: iconSize, H: iconSize}
		_ = r.DrawIcon(iconRect, icon, fluidui.IconOptions{Color: fg, StrokeWidth: 1.75})
		return true
	}
}

func paintNavItem(shell *appShell, page string, icon lucide.Icon, planned bool, count fluidui.Ref[string]) func(*fluidui.Renderer, *fluidui.Widget, fluidui.ControlState) bool {
	return func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		t := r.Theme
		b := w.Bounds
		active := !planned && shell.nav.Get() == page
		bg := color.NRGBA{}
		fg := t.SidebarForeground
		weight := 500
		switch {
		case active:
			bg = t.SidebarPrimary
			fg = t.SidebarPrimaryForeground
			weight = 600
		case planned:
			fg = sidebarMutedColor(t)
		case s.Hovered && !s.Disabled:
			bg = t.SidebarAccent
			fg = t.SidebarAccentForeground
		}
		if bg.A != 0 {
			r.Fill(b, 6, bg)
		}
		const iconSize = 18.0
		if shell.collapsed {
			iconRect := fluidui.Rect{X: b.X + (b.W-iconSize)/2, Y: b.Y + (b.H-iconSize)/2, W: iconSize, H: iconSize}
			_ = r.DrawIcon(iconRect, icon, fluidui.IconOptions{Color: fg, StrokeWidth: 1.75})
			return true
		}
		const padX = 10.0
		iconRect := fluidui.Rect{X: b.X + padX, Y: b.Y + (b.H-iconSize)/2, W: iconSize, H: iconSize}
		_ = r.DrawIcon(iconRect, icon, fluidui.IconOptions{Color: fg, StrokeWidth: 1.75})
		textX := iconRect.X + iconSize + 10
		rightEdge := b.X + b.W - padX
		if planned {
			tagText := "PRONTO"
			tw, _ := r.Measure(tagText, 9.5, 700)
			tagW := tw + 10
			const tagH = 16.0
			tagRect := fluidui.Rect{X: rightEdge - tagW, Y: b.Y + (b.H-tagH)/2, W: tagW, H: tagH}
			tagRadius := 4.0
			if t.Dark {
				tagRadius = 9
			}
			r.Fill(tagRect, tagRadius, t.SidebarAccent)
			r.Border(tagRect, tagRadius, 1, t.SidebarBorder)
			r.Text(tagRect, tagText, 9.5, 700, sidebarMutedColor(t), true)
			rightEdge = tagRect.X - 6
		} else if count != nil {
			countText := count.Get()
			tw, _ := r.Measure(countText, 10.5, 700)
			badgeW := max(18.0, tw+10)
			const badgeH = 18.0
			badgeRect := fluidui.Rect{X: rightEdge - badgeW, Y: b.Y + (b.H-badgeH)/2, W: badgeW, H: badgeH}
			if active {
				r.Fill(badgeRect, 9, t.Accent)
				if t.Dark {
					r.Border(badgeRect, 9, 1, t.SidebarBorder)
				}
				r.Text(badgeRect, countText, 10.5, 700, t.AccentForeground, true)
			} else {
				r.Fill(badgeRect, 9, t.SidebarAccent)
				r.Border(badgeRect, 9, 1, t.SidebarBorder)
				r.Text(badgeRect, countText, 10.5, 700, t.SidebarForeground, true)
			}
			rightEdge = badgeRect.X - 6
		}
		labelRect := fluidui.Rect{X: textX, Y: b.Y, W: max(0, rightEdge-textX), H: b.H}
		r.Clip(labelRect, 0, func() {
			r.Text(labelRect, w.Text, 13, weight, fg, false)
		})
		return true
	}
}

func sidebarText(id, text string, size float64, weight int, ink func(fluidui.Theme) color.NRGBA) fluidui.Element {
	e := fluidui.Text(text).FontSize(size).Weight(weight)
	if id != "" {
		e = e.ID(id)
	}
	e.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, _ fluidui.ControlState) bool {
		paintWrappedSidebarText(r, w, size, weight, ink(r.Theme))
		return true
	}
	return e
}

func paintWrappedSidebarText(r *fluidui.Renderer, w *fluidui.Widget, size float64, weight int, ink color.NRGBA) {
	b := w.Bounds
	r.Clip(b, 0, func() {
		lines := r.WrapText(w.Text, b.W, size, weight)
		if len(lines) <= 1 {
			r.Text(b, w.Text, size, weight, ink, false)
			return
		}
		lineH := fluidui.TextLineHeight(size) * r.TextScale()
		fits := int((b.H + 0.5) / lineH)
		shown := min(len(lines), max(1, fits))
		top := b.Y + (b.H-float64(shown)*lineH)/2
		for i, line := range lines[:shown] {
			lineRect := fluidui.Rect{X: b.X, Y: top + float64(i)*lineH, W: b.W, H: lineH}
			r.Text(lineRect, line, size, weight, ink, false)
		}
	})
}

func sidebarMutedColor(t fluidui.Theme) color.NRGBA {
	if t.Dark {
		return fluidui.RGB(0x90a5b8)
	}
	return fluidui.RGB(0x9fb0a8)
}

func sidebarBrandColors(t fluidui.Theme) (bg, ink color.NRGBA) {
	if t.Dark {
		return t.SidebarPrimary, t.Primary
	}
	return t.SidebarPrimary, t.Accent
}
