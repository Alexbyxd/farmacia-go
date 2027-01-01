package main

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"time"

	"farmacia-go/internal/farmacia"
	"farmacia-go/internal/storage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	productListPage = "list"
	productFormPage = "form"
	packAllFilter   = "all"

	confirmDeleteID     = "confirm-delete"
	cancelDeleteID      = "cancel-delete"
	productDetailID     = "product-detail"
	productSearchID     = "product-search"
	productPackID       = "product-pack-filter"
	productSortID       = "product-sort"
	productPageSizeID   = "product-page-size"
	productNewButtonID  = "product-new"
	productPrevID       = "product-prev"
	productNextID       = "product-next"
	productClearID      = "product-clear-filter"
	productCodeFieldID  = "product-code"
	productNameFieldID  = "product-name-field"
	productPriceFieldID = "product-price-field"
	productPackFieldID  = "product-pack-size-field"

	colCodeWidth    = 122.0
	colPriceWidth   = 140.0
	colPackWidth    = 176.0
	colStockWidth   = 132.0
	colActionsWidth = 204.0
)

// catalogData is the loaded catalogue: products, their lots and price history.
type catalogData struct {
	Products []farmacia.Product
	Lots     []farmacia.Lot
	Prices   []farmacia.Price
}

// productsModel holds the observable state of the Productos section.
type productsModel struct {
	store *storage.Store
	data  *fluidui.Property[catalogData]
	rows  *fluidui.Property[[]productRow]

	search   *fluidui.Property[string]
	pack     *fluidui.Property[string]
	sortBy   *fluidui.Property[string]
	pageSize *fluidui.Property[string]
	page     *fluidui.Property[int]

	countText  *fluidui.Property[string]
	pagerInfo  *fluidui.Property[string]
	pageLabel  *fluidui.Property[string]
	canPrev    *fluidui.Property[bool]
	canNext    *fluidui.Property[bool]
	hasResults *fluidui.Property[bool]
	emptyState *fluidui.Property[bool]
	emptyQuery *fluidui.Property[string]

	mode    *fluidui.Property[string]
	editing *fluidui.Property[bool]
	form    *fluidui.Property[productForm]

	fichaOpen *fluidui.Property[bool]
	ficha     *fluidui.Property[productRow]
	fichaLots *fluidui.Property[[]farmacia.Lot]

	deleteOpen   *fluidui.Property[bool]
	deleteTarget *fluidui.Property[farmacia.Product]
}

// newProductsModel builds the list state from the loaded catalogue.
func newProductsModel(store *storage.Store, products []farmacia.Product, lots []farmacia.Lot, prices []farmacia.Price) *productsModel {
	m := &productsModel{
		store:        store,
		data:         fluidui.NewProperty(catalogData{Products: products, Lots: lots, Prices: prices}),
		rows:         fluidui.NewProperty([]productRow{}),
		search:       fluidui.NewProperty(""),
		pack:         fluidui.NewProperty(packAllFilter),
		sortBy:       fluidui.NewProperty("code"),
		pageSize:     fluidui.NewProperty("10"),
		page:         fluidui.NewProperty(1),
		countText:    fluidui.NewProperty(""),
		pagerInfo:    fluidui.NewProperty(""),
		pageLabel:    fluidui.NewProperty("1"),
		canPrev:      fluidui.NewProperty(false),
		canNext:      fluidui.NewProperty(false),
		hasResults:   fluidui.NewProperty(true),
		emptyState:   fluidui.NewProperty(false),
		emptyQuery:   fluidui.NewProperty(""),
		mode:         fluidui.NewProperty(productListPage),
		editing:      fluidui.NewProperty(false),
		form:         fluidui.NewProperty(productForm{}),
		fichaOpen:    fluidui.NewProperty(false),
		ficha:        fluidui.NewProperty(productRow{}),
		fichaLots:    fluidui.NewProperty([]farmacia.Lot{}),
		deleteOpen:   fluidui.NewProperty(false),
		deleteTarget: fluidui.NewProperty(farmacia.Product{}),
	}

	m.search.Watch(func(string) { m.filtersChanged() })
	m.pack.Watch(func(string) { m.filtersChanged() })
	m.sortBy.Watch(func(string) { m.filtersChanged() })
	m.pageSize.Watch(func(string) { m.filtersChanged() })
	m.data.Watch(func(catalogData) { m.applyFilters() })
	m.applyFilters()
	return m
}

// filtersChanged resets to the first page and recalculates the visible rows.
func (m *productsModel) filtersChanged() {
	m.page.Set(1)
	m.applyFilters()
}

// applyFilters reruns filtering, sorting and pagination in Go and refreshes
// every text and control around the table.
func (m *productsModel) applyFilters() {
	data := m.data.Get()
	rows := buildProductRows(data.Products, data.Lots, data.Prices, time.Now())
	packFilter := m.pack.Get()
	if packFilter == packAllFilter {
		packFilter = ""
	}
	res := filterCatalog(rows, catalogFilters{
		Query:    m.search.Get(),
		PackSize: packFilter,
		Sort:     m.sortBy.Get(),
		PageSize: catalogPageSize(m.pageSize.Get()),
		Page:     m.page.Get(),
	})

	m.page.Set(res.Page)
	m.rows.Set(res.Rows)
	m.countText.Set(fmt.Sprintf("Mostrando %d de %d", res.Matches, res.Total))
	if res.Matches == 0 {
		m.pagerInfo.Set("Ningún producto coincide con el filtro")
	} else {
		m.pagerInfo.Set(fmt.Sprintf("Mostrando %d–%d de %d productos", res.First, res.Last, res.Matches))
	}
	m.pageLabel.Set(strconv.Itoa(res.Page))
	m.canPrev.Set(res.Page > 1)
	m.canNext.Set(res.Page < res.PageCount)
	m.hasResults.Set(res.Matches > 0)
	m.emptyState.Set(res.Matches == 0)
	m.emptyQuery.Set(strings.TrimSpace(m.search.Get()))
}

// catalogPageSize reads the rows-per-page choice, falling back to 10.
func catalogPageSize(text string) int {
	size, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || size <= 0 {
		return 10
	}
	return size
}

func (m *productsModel) previousPage() {
	if m.page.Get() > 1 {
		m.page.Set(m.page.Get() - 1)
		m.applyFilters()
	}
}

func (m *productsModel) nextPage() {
	m.page.Set(m.page.Get() + 1)
	m.applyFilters()
}

func (m *productsModel) clearFilters() {
	m.page.Set(1)
	m.search.Set("")
	m.pack.Set(packAllFilter)
	m.applyFilters()
}

func (m *productsModel) openNewForm() {
	m.editing.Set(false)
	m.form.Set(productForm{})
	m.mode.Set(productFormPage)
}

func (m *productsModel) startEdit(row productRow) {
	m.editing.Set(true)
	m.form.Set(productForm{
		Code:     row.Product.Code,
		Name:     row.Product.Name,
		Price:    formatCentsToPesos(row.PriceCents),
		PackSize: strconv.Itoa(row.Product.PackSize),
	})
	m.mode.Set(productFormPage)
}

func (m *productsModel) editFromFicha() {
	row := m.ficha.Get()
	m.fichaOpen.Set(false)
	if row.Product.Code != "" {
		m.startEdit(row)
	}
}

func (m *productsModel) backToList() {
	m.editing.Set(false)
	m.form.Set(productForm{})
	m.mode.Set(productListPage)
}

func (m *productsModel) openFicha(row productRow) {
	m.ficha.Set(row)
	m.fichaLots.Set(row.Lots)
	m.fichaOpen.Set(true)
}

func (m *productsModel) askDelete(product farmacia.Product) {
	m.deleteTarget.Set(product)
	m.deleteOpen.Set(true)
}

// productsPage is the Productos section: list and form as two sub-views.
func productsPage(m *productsModel) fluidui.Element {
	return fluidui.Pages(m.mode).
		Page(productListPage, productListView(m)).
		Page(productFormPage, productFormView(m)).
		Grow(1)
}

func productListView(m *productsModel) fluidui.Element {
	header := fluidui.FlexRow(
		fluidui.FlexRow(
			fluidui.Text("Productos").FontSize(24).Weight(700),
			fluidui.Text("").BindText(m.countText).FontSize(12).Weight(500).Muted(),
		).Align(fluidui.AlignCenter).Gap(10),
		fluidui.NewButton("Nuevo producto", fluidui.ButtonProps{
			Icons:   fluidui.IconSlots{Trailing: lucide.Plus},
			OnClick: m.openNewForm,
		}).ID(productNewButtonID),
	).Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Padding(16, 20, 12, 20).NoShrink()

	toolbar := fluidui.FlexRow(
		fluidui.Input().
			ID(productSearchID).
			Placeholder("Buscar por nombre o código…").
			BindValue(m.search).
			Width(fluidui.Px(360)),
		fluidui.FlexRow(
			packFilterSelect(m),
			sortSelect(m),
		).Gap(8),
	).Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(12).
		Padding(24, 12).Background(fluidui.Solid(fluidui.ColorMuted)).NoShrink()

	table := fluidui.FlexColumn(
		productTableHeader(),
		fluidui.NewSeparator(),
		fluidui.FlexColumn(
			productList(m).BindVisible(m.hasResults),
			productEmptyState(m).BindVisible(m.emptyState),
		).Grow(1).MinHeight(fluidui.Px(0)),
	).Grow(1).Padding(0, 20).MinHeight(fluidui.Px(0))

	return fluidui.FlexColumn(
		header,
		fluidui.NewSeparator(),
		toolbar,
		fluidui.NewSeparator(),
		table,
		fluidui.NewSeparator(),
		productListFooter(m),
		deleteConfirmDialog(m),
		productDetailDialog(m),
	).Fluid().Grow(1).MinHeight(fluidui.Px(0))
}

func packFilterSelect(m *productsModel) fluidui.Element {
	options := fluidui.Computed(m.data, func(data catalogData) []fluidui.SelectOption {
		out := []fluidui.SelectOption{{Value: packAllFilter, Label: "Todas las presentaciones"}}
		for _, size := range packSizes(data.Products) {
			out = append(out, fluidui.SelectOption{
				Value: strconv.Itoa(size),
				Label: fmt.Sprintf("caja x%d", size),
			})
		}
		return out
	})
	return fluidui.Select().
		ID(productPackID).
		BindOptions(options).
		BindValue(m.pack).
		Width(fluidui.Px(200))
}

func sortSelect(m *productsModel) fluidui.Element {
	return fluidui.NewSelect(fluidui.SelectProps{
		Options: []fluidui.SelectOption{
			{Value: "code", Label: "Ordenar por código"},
			{Value: "name", Label: "Ordenar por nombre"},
			{Value: "price", Label: "Ordenar por precio"},
		},
	}).ID(productSortID).BindValue(m.sortBy).Width(fluidui.Px(190))
}

func productTableHeader() fluidui.Element {
	return fluidui.FlexRow(
		headerCell("CÓDIGO", colCodeWidth, fluidui.TextAlignStart),
		headerCell("PRODUCTO", 0, fluidui.TextAlignStart).
			Grow(1).Basis(fluidui.Px(0)).MinWidth(fluidui.Px(0)),
		headerCell("PRECIO UNITARIO", colPriceWidth, fluidui.TextAlignEnd),
		headerCell("PRESENTACIÓN", colPackWidth, fluidui.TextAlignStart),
		headerCell("STOCK", colStockWidth, fluidui.TextAlignEnd),
		headerCell("ACCIONES", colActionsWidth, fluidui.TextAlignEnd),
	).Align(fluidui.AlignCenter).Padding(11, 10).Fluid().NoShrink()
}

func headerCell(text string, width float64, align fluidui.TextAlign) fluidui.Element {
	cell := fluidui.Text(text).FontSize(11).Weight(700).Muted().TextAlign(align).Padding(0, 10)
	if width > 0 {
		cell = cell.Width(fluidui.Px(width)).NoShrink()
	}
	return cell
}

func productList(m *productsModel) fluidui.Element {
	return fluidui.List(m.rows, func(row productRow) fluidui.Element {
		return productListRow(m, row)
	}).Key(func(row productRow) string { return row.Product.Code }).
		ID("product-list").Grow(1).MinHeight(fluidui.Px(0))
}

func productListRow(m *productsModel, row productRow) fluidui.Element {
	product := row.Product

	nameButton := fluidui.NewButton(product.Name, fluidui.ButtonProps{
		Variant: fluidui.Ghost,
		OnClick: func() { m.openFicha(row) },
	}).Grow(1).Basis(fluidui.Px(0)).MinWidth(fluidui.Px(0)).WithTooltip(product.Name)
	nameButton.Widget.LabelStart = true
	nameButton = nameButton.Height(fluidui.Px(26))
	nameCell := fluidui.FlexRow(nameButton).ClipContent().
		Grow(1).Basis(fluidui.Px(0)).MinWidth(fluidui.Px(0)).Align(fluidui.AlignCenter).Padding(0, 2)

	stockChildren := []fluidui.Element{
		fluidui.Text(fmt.Sprintf("%d u.", row.Stock)).Weight(500),
	}
	if isLowStock(row.Stock, product.PackSize) {
		stockChildren = append(stockChildren, fluidui.NewBadge("Bajo", fluidui.Destructive))
	}
	stockCell := fluidui.FlexRow(stockChildren...).
		Gap(6).Align(fluidui.AlignCenter).Justify(fluidui.JustifyEnd).
		Width(fluidui.Px(colStockWidth)).NoShrink().Padding(0, 10)

	actions := fluidui.FlexRow(
		rowActionButton("product-edit", "Editar", lucide.Pencil, false, func() { m.startEdit(row) }),
		rowActionButton("product-delete", "Eliminar", lucide.Trash, true, func() { m.askDelete(product) }),
	).Gap(6).Justify(fluidui.JustifyEnd).Width(fluidui.Px(colActionsWidth)).NoShrink().Padding(0, 10)

	return fluidui.FlexRow(
		fluidui.Text(product.Code).FontSize(12).Muted().Width(fluidui.Px(colCodeWidth)).NoShrink().Padding(0, 10),
		nameCell,
		fluidui.Text(formatPesos(row.PriceCents)).Weight(600).TextAlign(fluidui.TextAlignEnd).
			Width(fluidui.Px(colPriceWidth)).NoShrink().Padding(0, 10),
		fluidui.Text(fmt.Sprintf("caja x%d", product.PackSize)).FontSize(12).Muted().
			Width(fluidui.Px(colPackWidth)).NoShrink().Padding(0, 10),
		stockCell,
		actions,
	).Align(fluidui.AlignCenter).Fluid().Padding(4, 0)
}

func rowActionButton(id, label string, icon lucide.Icon, remove bool, onClick func()) fluidui.Element {
	variant := fluidui.Outline
	width := 74.0
	if remove {
		variant = fluidui.Ghost
		width = 86.0
	}
	button := fluidui.NewButton(label, fluidui.ButtonProps{
		Variant: variant,
		Icons:   fluidui.IconSlots{Leading: icon},
		OnClick: onClick,
	}).ID(id).Height(fluidui.Px(26)).Width(fluidui.Px(width)).NoShrink()
	button.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		paintRowAction(r, w, s, remove)
		return true
	}
	return button
}

func paintRowAction(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState, remove bool) {
	b := w.Bounds
	bg, border, ink := rowActionPalette(r.Theme, remove, s.Hovered && !s.Disabled)
	const radius = 5.0
	if bg.A != 0 {
		r.Fill(b, radius, bg)
	}
	if border.A != 0 {
		r.Border(b, radius, 1, border)
	}
	if s.Focused && !s.Disabled {
		r.Border(b.Inset(-2), radius+2, 2, r.Theme.Ring)
	}
	icon := w.Icons.Leading
	if !icon.Valid() {
		icon = lucide.Pencil
		if remove {
			icon = lucide.Trash
		}
	}
	const iconSize, gap = 15.0, 5.0
	textWidth, _ := r.Measure(w.Text, 12, 600)
	total := iconSize + gap + textWidth
	x := max(b.X+6, b.X+(b.W-total)/2)
	iconRect := fluidui.Rect{X: x, Y: b.Y + (b.H-iconSize)/2, W: iconSize, H: iconSize}
	_ = r.DrawIcon(iconRect, icon, fluidui.IconOptions{Color: ink, StrokeWidth: 1.75})
	textRect := fluidui.Rect{X: x + iconSize + gap, Y: b.Y, W: textWidth + 2, H: b.H}
	r.Text(textRect, w.Text, 12, 600, ink, false)
}

func rowActionPalette(t fluidui.Theme, remove, hovered bool) (bg, border, ink color.NRGBA) {
	if remove {
		if t.Dark {
			ink = t.Destructive
			if hovered {
				return fluidui.RGB(0x32191d), color.NRGBA{}, fluidui.RGB(0xfca5a5)
			}
			return color.NRGBA{}, color.NRGBA{}, ink
		}
		if hovered {
			return fluidui.RGB(0xfdecea), t.Destructive, fluidui.RGB(0x8f1c13)
		}
		return t.Card, fluidui.RGB(0xe3a7a1), t.Destructive
	}
	if t.Dark {
		if hovered {
			return fluidui.RGB(0x142230), color.NRGBA{}, t.Foreground
		}
		return color.NRGBA{}, color.NRGBA{}, t.MutedForeground
	}
	if hovered {
		return fluidui.RGB(0xf0f6f2), t.Input, t.Foreground
	}
	return t.Card, t.Border, t.Foreground
}

func productEmptyState(m *productsModel) fluidui.Element {
	message := fluidui.Computed(m.emptyQuery, func(query string) string {
		return fmt.Sprintf("No encontramos productos para «%s». Probá con otro nombre o código.", query)
	})
	return fluidui.FlexColumn(
		fluidui.NewIcon(lucide.Search, fluidui.IconOptions{Color: fluidui.ColorMutedForeground}),
		fluidui.Text("").BindText(message).FontSize(13).Muted().TextAlign(fluidui.TextAlignCenter),
		fluidui.NewButton("Quitar filtro", fluidui.ButtonProps{
			Variant: fluidui.Outline,
			Icons:   fluidui.IconSlots{Leading: lucide.X},
			OnClick: m.clearFilters,
		}).ID(productClearID),
	).Center().Gap(8).Padding(32).Grow(1)
}

func productListFooter(m *productsModel) fluidui.Element {
	pagerSize := fluidui.NewSelect(fluidui.SelectProps{
		Options: []fluidui.SelectOption{
			{Value: "10", Label: "10"},
			{Value: "25", Label: "25"},
			{Value: "50", Label: "50"},
		},
	}).ID(productPageSizeID).BindValue(m.pageSize).Width(fluidui.Px(76))

	prev := fluidui.NewButton("Página anterior", fluidui.ButtonProps{
		Variant:  fluidui.Outline,
		IconOnly: true,
		Icons:    fluidui.IconSlots{Leading: lucide.ChevronLeft},
		OnClick:  m.previousPage,
	}).ID(productPrevID).BindEnabled(m.canPrev)

	next := fluidui.NewButton("Página siguiente", fluidui.ButtonProps{
		Variant:  fluidui.Outline,
		IconOnly: true,
		Icons:    fluidui.IconSlots{Leading: lucide.ChevronRight},
		OnClick:  m.nextPage,
	}).ID(productNextID).BindEnabled(m.canNext)

	return fluidui.FlexRow(
		fluidui.Text("").BindText(m.pagerInfo).FontSize(12).Muted(),
		fluidui.FlexRow(
			fluidui.Text("Filas por página").FontSize(12).Muted(),
			pagerSize,
			fluidui.FlexRow(
				prev,
				fluidui.Text("").BindText(m.pageLabel).FontSize(12).Weight(700).
					Width(fluidui.Px(30)).TextAlign(fluidui.TextAlignCenter),
				next,
			).Gap(4).Align(fluidui.AlignCenter),
		).Gap(14).Align(fluidui.AlignCenter),
	).Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Padding(12, 20, 18, 20).NoShrink()
}

func productFormView(m *productsModel) fluidui.Element {
	code := fluidui.FieldOf(m.form, func(f *productForm) *string { return &f.Code })
	name := fluidui.FieldOf(m.form, func(f *productForm) *string { return &f.Name })
	price := fluidui.FieldOf(m.form, func(f *productForm) *string { return &f.Price })
	packSize := fluidui.FieldOf(m.form, func(f *productForm) *string { return &f.PackSize })

	notEditing := fluidui.Computed(m.editing, func(editing bool) bool { return !editing })
	title := fluidui.Computed(m.editing, func(editing bool) string {
		if editing {
			return "Editar producto"
		}
		return "Nuevo producto"
	})

	codeHelp := fluidui.Text("No se puede cambiar una vez guardado.").
		FontSize(12).Muted().BindVisible(m.editing)

	form := fluidui.FormOf(m.form, m.saveProduct,
		fluidui.FlexColumn(
			fluidui.Field(
				fluidui.Input().ID(productCodeFieldID).BindValue(code).BindEnabled(notEditing).Fluid(),
			).Label("Código").Required(),
			codeHelp,
		).Gap(4),
		fluidui.FlexColumn(
			fluidui.Field(
				fluidui.Input().ID(productNameFieldID).BindValue(name).Fluid(),
			).Label("Nombre").Required(),
			fluidui.Text("Tal como figura en la caja: principio activo, dosis y presentación.").
				FontSize(12).Muted(),
		).Gap(4),
		fluidui.FlexRow(
			fluidui.FlexColumn(
				fluidui.Field(
					fluidui.Input().ID(productPriceFieldID).BindValue(price).Placeholder("2599,00").Fluid(),
				).Label("Precio por unidad ($)"),
				fluidui.Text("IVA incluido.").FontSize(12).Muted(),
			).Gap(4).Grow(1).Basis(fluidui.Px(0)),
			fluidui.FlexColumn(
				fluidui.Field(
					fluidui.Input().ID(productPackFieldID).BindValue(packSize).Placeholder("20").Fluid(),
				).Label("Unidades por caja").Required(),
				fluidui.Text("Se muestra como «caja xN».").FontSize(12).Muted(),
			).Gap(4).Grow(1).Basis(fluidui.Px(0)),
		).Gap(12).Align(fluidui.AlignStart),
		fluidui.FlexRow(
			fluidui.NewButton("Guardar", fluidui.ButtonProps{
				Icons: fluidui.IconSlots{Leading: lucide.Check},
			}).ID("product-save"),
			fluidui.NewButton("Cancelar", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				OnClick: m.backToList,
			}).ID("product-cancel"),
		).Gap(8),
	).Gap(14)

	inner := fluidui.FlexColumn(
		fluidui.NewButton("Productos", fluidui.ButtonProps{
			Variant: fluidui.Ghost,
			Icons:   fluidui.IconSlots{Leading: lucide.ArrowLeft},
			OnClick: m.backToList,
		}).ID("product-back").AlignSelf(fluidui.AlignStart),
		fluidui.FlexColumn(
			fluidui.Text("").BindText(title).FontSize(24).Weight(700),
			fluidui.Text("Completá los datos del producto. El código y el precio se usan en ventas y compras.").
				FontSize(13).Muted(),
		).Gap(4),
		fluidui.NewSeparator(),
		form,
	).Gap(14).Width(fluidui.Px(600))

	return fluidui.FlexColumn(inner).Padding(24, 20).Grow(1).Align(fluidui.AlignStart)
}

func deleteConfirmDialog(m *productsModel) fluidui.Element {
	return fluidui.AlertDialog(
		fluidui.FlexRow(
			fluidui.Button("Cancelar").ID(cancelDeleteID).Variant(fluidui.Outline).CloseTarget(confirmDeleteID),
			fluidui.Button("Eliminar").Variant(fluidui.Destructive).
				CloseTarget(confirmDeleteID).Do(m.deleteProduct),
		),
	).ID(confirmDeleteID).
		Title("¿Eliminar producto?").
		Description("Esta acción no se puede deshacer.").
		CancelID(cancelDeleteID).
		BindOpen(m.deleteOpen)
}

func productDetailDialog(m *productsModel) fluidui.Element {
	title := fluidui.Computed(m.ficha, func(row productRow) string {
		if row.Product.Name == "" {
			return "Producto"
		}
		return row.Product.Name
	})
	code := fluidui.Computed(m.ficha, func(row productRow) string { return row.Product.Code })
	unitPrice := fluidui.Computed(m.ficha, func(row productRow) string { return formatPesos(row.PriceCents) })
	boxPrice := fluidui.Computed(m.ficha, func(row productRow) string {
		return formatPesos(row.PriceCents * int64(row.Product.PackSize))
	})
	presentation := fluidui.Computed(m.ficha, func(row productRow) string {
		return fmt.Sprintf("caja x%d", row.Product.PackSize)
	})
	stock := fluidui.Computed(m.ficha, func(row productRow) string {
		return stockSummary(row.Stock, row.Product.PackSize)
	})

	lots := fluidui.List(m.fichaLots, func(lot farmacia.Lot) fluidui.Element {
		return fluidui.FlexRow(
			fluidui.Text(lot.BatchNumber).FontSize(12).Grow(1).Basis(fluidui.Px(0)),
			fluidui.Text(lotExpiryLabel(lot.ExpiresOn)).FontSize(12).Width(fluidui.Px(110)).NoShrink(),
			fluidui.Text(fmt.Sprintf("%d u.", lot.QuantityOnHand)).FontSize(12).
				TextAlign(fluidui.TextAlignEnd).Width(fluidui.Px(90)).NoShrink(),
		).Gap(8).Align(fluidui.AlignCenter).Padding(4, 0).Fluid()
	}).Key(func(lot farmacia.Lot) string { return strconv.FormatInt(lot.ID, 10) }).
		ID("product-detail-lots").Element

	body := fluidui.FlexColumn(
		fluidui.FlexRow(
			detailFieldHalf("Código", code),
			detailFieldHalf("Presentación", presentation),
		).Gap(20),
		fluidui.FlexRow(
			detailFieldHalf("Precio por unidad", unitPrice),
			detailFieldHalf("Precio por caja", boxPrice),
		).Gap(20),
		detailField("Stock disponible", stock).Fluid(),
		fluidui.NewSeparator(),
		fluidui.Text("STOCK POR LOTE").FontSize(11).Weight(700).Muted(),
		fluidui.FlexRow(
			fluidui.Text("LOTE").FontSize(10.5).Weight(700).Muted().Grow(1).Basis(fluidui.Px(0)),
			fluidui.Text("VENCIMIENTO").FontSize(10.5).Weight(700).Muted().
				Width(fluidui.Px(110)).NoShrink(),
			fluidui.Text("UNIDADES").FontSize(10.5).Weight(700).Muted().
				TextAlign(fluidui.TextAlignEnd).Width(fluidui.Px(90)).NoShrink(),
		).Gap(8).Align(fluidui.AlignCenter),
		fluidui.NewSeparator(),
		lots,
	).Gap(12).Fluid()

	footer := fluidui.FlexRow(
		fluidui.NewButton("Cerrar", fluidui.ButtonProps{
			Variant:     fluidui.Outline,
			CloseTarget: productDetailID,
		}),
		fluidui.NewButton("Editar producto", fluidui.ButtonProps{
			Icons:       fluidui.IconSlots{Leading: lucide.Pencil},
			CloseTarget: productDetailID,
			OnClick:     m.editFromFicha,
		}),
	).Gap(8).Justify(fluidui.JustifyEnd)

	return fluidui.Dialog(body, footer).
		ID(productDetailID).
		BindOpen(m.fichaOpen).
		BindTitle(title)
}

func detailField(label string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(label).FontSize(11).Weight(700).Muted(),
		fluidui.Text("").BindText(value).FontSize(14),
	).Gap(2)
}

func detailFieldHalf(label string, value fluidui.Ref[string]) fluidui.Element {
	return detailField(label, value).Grow(1).Basis(fluidui.Px(0))
}
