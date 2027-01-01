package main

import (
	"strings"

	"farmacia-go/internal/storage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	pageProducts   = "products"
	pageBranches   = "branches"
	pageSuppliers  = "suppliers"
	pageSales      = "sales"
	pagePurchases  = "purchase"
	pageRecetas    = "prescriptions"
	pageCoberturas = "coverage"
)

// appModels bundles the screen models that share one catalogue and store.
type appModels struct {
	products   *productsModel
	branches   *branchesModel
	suppliers  *suppliersModel
	purchases  *purchasesModel
	ventas     *ventasModel
	recetas    *recetasModel
	coberturas *coberturasModel
}

// newAppModels builds every screen model over the same shared catalogue.
func newAppModels(store *storage.Store, data catalogData) *appModels {
	products := newProductsModel(store, data)
	return &appModels{
		products:   products,
		branches:   newBranchesModel(store, products),
		suppliers:  newSuppliersModel(store, products),
		purchases:  newPurchasesModel(store, products),
		ventas:     newVentasModel(store, products),
		recetas:    newRecetasModel(store, products),
		coberturas: newCoberturasModel(store, products),
	}
}

// appContent builds the window: a sidebar on the left and one page at a time.
func appContent(models *appModels, shell *appShell) fluidui.Element {
	pages := fluidui.Pages(shell.nav).
		Page(pageProducts, productsPage(models.products)).
		Page(pageBranches, branchesPage(models.branches)).
		Page(pageSuppliers, suppliersPage(models.suppliers)).
		Page(pageSales, ventasPage(models.ventas)).
		Page(pagePurchases, purchasesPage(models.purchases)).
		Page(pageRecetas, recetasPage(models.recetas)).
		Page(pageCoberturas, coberturasPage(models.coberturas)).
		Grow(1)

	return fluidui.FlexRow(
		sidebar(shell, models),
		fluidui.FlexColumn(
			topBar(shell, models),
			pages,
		).Grow(1).Background(fluidui.Solid(fluidui.ColorCard)).MinHeight(fluidui.Px(0)),
	).Fill()
}

func topBar(shell *appShell, models *appModels) fluidui.Element {
	title := fluidui.Computed2(shell.nav, models.ventas.tab, func(page, salesTab string) string {
		switch page {
		case pageBranches:
			return "Organización · Sucursales"
		case pageSuppliers:
			return "Organización · Proveedores"
		case pageSales:
			switch salesTab {
			case ventasTabCash:
				return "Ventas · Caja"
			case ventasTabCustomers:
				return "Ventas · Clientes"
			default:
				return "Ventas · Nueva venta"
			}
		case pagePurchases:
			return "Compras · Recepción de compra"
		case pageRecetas:
			return "Recetas · Control de recetas y dispensaciones"
		case pageCoberturas:
			return "Coberturas · Obras sociales y pacientes"
		default:
			return "Catálogo · Productos"
		}
	})
	return fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.NewIcon(lucide.LayoutDashboard, fluidui.IconOptions{
				Color:       fluidui.ColorMutedForeground,
				StrokeWidth: 1.75,
			}).Size(16, 16),
			fluidui.Text("").BindText(title).FontSize(12).Muted().Truncate().
				Grow(1).MinWidth(fluidui.Px(0)),
		).Gap(6).Align(fluidui.AlignCenter).Padding(12, 20).Fluid(),
		fluidui.NewSeparator(),
	).NoShrink()
}

// comingSoon is the placeholder for pages that are not built yet.
func comingSoon(title string) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(title).FontSize(24).Weight(600),
		fluidui.Text("Próximamente").Muted(),
	).Center().Grow(1).Padding(24).Gap(8)
}

const (
	windowDefaultWidth  = 1400
	windowDefaultHeight = 820
	windowMinWidth      = 960
	windowMinHeight     = 600

	sidebarAutoCollapseBreakpoint = 1120.0
	saleEditorStackBreakpoint     = 1040.0
)

// tableColumn describes one responsive table column. Basis is its preferred
// width, Min the narrowest it may shrink to, and HideBelow the viewport width
// under which secondary content leaves the row. Header and body cells use the
// same spec so they stay aligned at every width.
type tableColumn struct {
	ID        string
	Basis     float64
	Min       float64
	Grow      bool
	HideBelow float64
}

func (c tableColumn) style(e fluidui.Element) fluidui.Element {
	e = e.Basis(fluidui.Px(c.Basis)).MinWidth(fluidui.Px(c.Min))
	if c.Grow {
		e = e.Grow(1)
	}
	return e
}

func (c tableColumn) cell(e fluidui.Element) responsiveCell {
	e = c.style(e)
	if c.ID != "" {
		e = e.ID(c.ID)
	}
	return responsiveCell{element: e, id: c.ID, hideBelow: c.HideBelow}
}

func (c tableColumn) header(label string, align fluidui.TextAlign) responsiveCell {
	e := fluidui.Text(label).FontSize(11).Weight(700).Muted().
		TextAlign(align).Truncate().Padding(0, 8)
	return c.cell(e)
}

type responsiveCell struct {
	element   fluidui.Element
	id        string
	hideBelow float64
}

// responsiveRow builds a table row whose secondary cells hide below the
// viewport widths their column specs name. Cells are resolved by their IDs so
// the callback keeps working after a List reuses and patches a row slot.
func responsiveRow(rowID string, cells ...responsiveCell) fluidui.Element {
	children := make([]fluidui.Element, len(cells))
	cols := make([]responsiveCell, len(cells))
	for i, c := range cells {
		children[i] = c.element
		cols[i] = c
	}
	row := fluidui.FlexRow(children...)
	if rowID != "" {
		row = row.ID(rowID)
	}
	return row.WithBeforeLayout(func(ui *fluidui.UI, w *fluidui.Widget) {
		prefix := ""
		if rowID != "" && strings.HasSuffix(w.ID, rowID) {
			prefix = strings.TrimSuffix(w.ID, rowID)
		}
		for _, c := range cols {
			if c.id == "" || c.hideBelow <= 0 {
				continue
			}
			if cell, ok := ui.Lookup(prefix + c.id); ok {
				cell.Hidden = ui.Viewport.W > 0 && ui.Viewport.W < c.hideBelow
			}
		}
	})
}

// formRow lays form columns out side by side while they fit and wraps them
// onto further lines as the window narrows.
func formRow(children ...fluidui.Element) fluidui.Element {
	for _, child := range children {
		if child.Widget == nil {
			continue
		}
		if child.Widget.Flex == nil {
			child.Widget.Flex = &fluidui.FlexStyle{}
		}
		f := child.Widget.Flex
		basisAuto := f.Basis.Unit == fluidui.AutoLength || f.Basis == fluidui.Px(0)
		if basisAuto && f.Width.Unit == fluidui.AutoLength {
			if f.Grow == 0 {
				f.Grow = 1
			}
			f.Basis = fluidui.Px(260)
			if f.MinWidth.Unit == fluidui.AutoLength || f.MinWidth == fluidui.Px(0) {
				f.MinWidth = fluidui.Px(190)
			}
		}
	}
	return fluidui.FlexRow(children...).Wrap().Gap(12).Align(fluidui.AlignStart)
}

// scrollableFormPage keeps a tall form scrollable inside the page body and
// bounds its content width so it fits narrow windows.
func scrollableFormPage(inner fluidui.Element, vertical, horizontal float64) fluidui.Element {
	return fluidui.ScrollArea(
		fluidui.FlexColumn(inner).Padding(vertical, horizontal).Fluid().Align(fluidui.AlignStart),
	).Fluid().Grow(1).Basis(fluidui.Px(0)).MinHeight(fluidui.Px(0)).MinWidth(fluidui.Px(0))
}

// sidebarState turns viewport width and a manual toggle into the effective
// collapsed state. Windows below the breakpoint default to the collapsed rail;
// a manual toggle keeps working and is remembered until the next crossing.
type sidebarState struct {
	narrow         bool
	hasOverride    bool
	narrowOverride bool
	wideCollapsed  bool
}

func (s *sidebarState) collapsedAt(viewportWidth float64) bool {
	narrow := viewportWidth > 0 && viewportWidth < sidebarAutoCollapseBreakpoint
	if !narrow {
		s.narrow = false
		s.hasOverride = false
		return s.wideCollapsed
	}
	if !s.narrow {
		s.narrow = true
		s.hasOverride = false
	}
	if s.hasOverride {
		return s.narrowOverride
	}
	return true
}

func (s *sidebarState) toggle(viewportWidth float64, current bool) bool {
	next := !current
	narrow := viewportWidth > 0 && viewportWidth < sidebarAutoCollapseBreakpoint
	if narrow {
		s.narrow = true
		s.hasOverride = true
		s.narrowOverride = next
		return next
	}
	s.narrow = false
	s.hasOverride = false
	s.wideCollapsed = next
	return next
}
