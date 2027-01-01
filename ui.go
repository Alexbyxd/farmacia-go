package main

import (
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
			fluidui.Text("").BindText(title).FontSize(12).Muted(),
		).Gap(6).Align(fluidui.AlignCenter).Padding(12, 20),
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
