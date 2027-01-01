package main

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// appContent builds the window: a sidebar on the left and one page at a time.
func appContent(model *productsModel, shell *appShell) fluidui.Element {
	pages := fluidui.Pages(shell.nav).
		Page("products", productsPage(model)).
		Page("sales", comingSoon("Ventas")).
		Page("purchase", comingSoon("Compras")).
		Grow(1)

	return fluidui.FlexRow(
		sidebar(shell, model),
		fluidui.FlexColumn(
			topBar(),
			pages,
		).Grow(1).Background(fluidui.Solid(fluidui.ColorCard)).MinHeight(fluidui.Px(0)),
	).Fill()
}

func topBar() fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.NewIcon(lucide.LayoutDashboard, fluidui.IconOptions{
				Color:       fluidui.ColorMutedForeground,
				StrokeWidth: 1.75,
			}).Size(16, 16),
			fluidui.Text("Catálogo · Productos").FontSize(12).Muted(),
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
