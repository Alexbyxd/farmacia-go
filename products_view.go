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

	confirmDeleteID    = "confirm-delete"
	cancelDeleteID     = "cancel-delete"
	productDetailID    = "product-detail"
	productLotsListID  = "product-detail-lots"
	productSearchID    = "product-search"
	productBranchID    = "product-branch"
	productPackID      = "product-pack-filter"
	productSortID      = "product-sort"
	productPageSizeID  = "product-page-size"
	productNewButtonID = "product-new"
	productPrevID      = "product-prev"
	productNextID      = "product-next"
	productClearID     = "product-clear-filter"

	productCodeFieldID     = "product-code"
	productNameFieldID     = "product-name-field"
	productGenericFieldID  = "product-generic-field"
	productCategoryFieldID = "product-category-field"
	productLabFieldID      = "product-lab-field"
	productFormFieldID     = "product-form-field"
	productStrengthFieldID = "product-strength-field"
	productPackFieldID     = "product-pack-size-field"
	productUnitFieldID     = "product-unit-field"
	productRegistroFieldID = "product-registro-field"
	productMinStockFieldID = "product-min-stock-field"
	productPriceFieldID    = "product-price-field"
	productSaveID          = "product-save"
	productCancelID        = "product-cancel"
	productBackID          = "product-back"

	colCodeWidth     = 88.0
	colCategoryWidth = 190.0
	colLabWidth      = 110.0
	colPackWidth     = 150.0
	colPriceWidth    = 108.0
	colStockWidth    = 92.0
	colActionsWidth  = 184.0
)

// productColumns keeps the list header and every row on the same responsive
// column specs. Secondary columns leave the row on narrow windows.
var productColumns = struct {
	code, name, category, laboratory, presentation, price, stock, actions tableColumn
}{
	code:         tableColumn{ID: "products-col-code", Basis: 94, Min: 84},
	name:         tableColumn{ID: "products-col-name", Basis: 180, Min: 150, Grow: true},
	category:     tableColumn{ID: "products-col-category", Basis: 170, Min: 105, HideBelow: 1000},
	laboratory:   tableColumn{ID: "products-col-laboratory", Basis: 112, Min: 96, HideBelow: 1000},
	presentation: tableColumn{ID: "products-col-presentation", Basis: 130, Min: 92, HideBelow: 1000},
	price:        tableColumn{ID: "products-col-price", Basis: 108, Min: 92},
	stock:        tableColumn{ID: "products-col-stock", Basis: 112, Min: 108},
	actions:      tableColumn{ID: "products-col-actions", Basis: 184, Min: 182},
}

// productsModel holds the observable state of the Productos section.
type productsModel struct {
	store *storage.Store
	data  *fluidui.Property[catalogData]
	rows  *fluidui.Property[[]productRow]

	search   *fluidui.Property[string]
	branch   *fluidui.Property[string]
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
func newProductsModel(store *storage.Store, data catalogData) *productsModel {
	initialBranch := "0"
	if len(data.Branches) > 0 {
		initialBranch = strconv.FormatInt(data.Branches[0].ID, 10)
	}
	m := &productsModel{
		store:        store,
		data:         fluidui.NewProperty(data),
		rows:         fluidui.NewProperty([]productRow{}),
		search:       fluidui.NewProperty(""),
		branch:       fluidui.NewProperty(initialBranch),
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
	m.branch.Watch(func(string) { m.filtersChanged() })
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

// applyFilters reruns filtering, sorting and pagination in Go for the selected
// branch and refreshes every text and control around the table.
func (m *productsModel) applyFilters() {
	data := m.data.Get()
	branchID := parseBranchID(m.branch.Get())
	if !hasBranch(data.Branches, branchID) {
		if len(data.Branches) > 0 {
			branchID = data.Branches[0].ID
		} else {
			branchID = 0
		}
	}
	labNames := laboratoryNames(data.Laboratories)
	branchName := branchNames(data.Branches)[branchID]
	if branchName == "" {
		branchName = "Sin sucursal"
	}
	rows := buildProductRows(data.Products, data.Lots, data.Prices, time.Now(), branchID)
	for i := range rows {
		rows[i].LaboratoryName = labNames[rows[i].Product.LaboratoryID]
		rows[i].BranchName = branchName
	}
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
		if strings.TrimSpace(m.search.Get()) == "" {
			m.pagerInfo.Set("Sin productos cargados")
		} else {
			m.pagerInfo.Set("Ningún producto coincide con el filtro")
		}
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

// parseBranchID reads the selected branch id, falling back to 0.
func parseBranchID(text string) int64 {
	id, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
	if err != nil || id < 0 {
		return 0
	}
	return id
}

// hasBranch reports whether the id names one of the loaded branches.
func hasBranch(branches []farmacia.Branch, id int64) bool {
	if id <= 0 {
		return false
	}
	for _, branch := range branches {
		if branch.ID == id {
			return true
		}
	}
	return false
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
	m.form.Set(productForm{
		DispenseCategory: string(farmacia.DispenseOTC),
		Unit:             "unidad",
		PackSize:         "1",
		MinStock:         "0",
		IsActive:         true,
	})
	m.mode.Set(productFormPage)
}

func (m *productsModel) startEdit(row productRow) {
	m.editing.Set(true)
	m.form.Set(productForm{
		ID:                row.Product.ID,
		IsActive:          row.Product.IsActive,
		Barcode:           row.Product.Barcode,
		Code:              row.Product.Code,
		Name:              row.Product.Name,
		GenericName:       row.Product.GenericName,
		DispenseCategory:  string(row.Product.DispenseCategory),
		Laboratory:        row.LaboratoryName,
		Form:              row.Product.Form,
		Strength:          row.Product.Strength,
		PackSize:          strconv.Itoa(row.Product.PackSize),
		Unit:              row.Product.Unit,
		RegistroSanitario: row.Product.RegistroSanitario,
		MinStock:          strconv.Itoa(row.Product.MinStock),
		Price:             "",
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
			fluidui.Text("").BindText(m.countText).FontSize(12).Weight(500).Muted().Truncate(),
		).Align(fluidui.AlignCenter).Gap(10).Grow(1).Basis(fluidui.Px(220)).MinWidth(fluidui.Px(0)),
		fluidui.NewButton("Nuevo producto", fluidui.ButtonProps{
			Icons:   fluidui.IconSlots{Trailing: lucide.Plus},
			OnClick: m.openNewForm,
		}).ID(productNewButtonID).NoShrink(),
	).Wrap().Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(8).Padding(16, 20, 12, 20).NoShrink()

	filters := fluidui.FlexRow(
		fluidui.Text("Sucursal").FontSize(12).Muted().NoShrink(),
		branchSelect(m),
		packFilterSelect(m),
		sortSelect(m),
	).Wrap().Gap(8).Align(fluidui.AlignCenter).Grow(1).Basis(fluidui.Px(600)).MinWidth(fluidui.Px(280))

	toolbar := fluidui.FlexRow(
		fluidui.Input().
			ID(productSearchID).
			Placeholder("Buscar por nombre, genérico, código o laboratorio…").
			BindValue(m.search).
			Grow(1).Basis(fluidui.Px(280)).MinWidth(fluidui.Px(200)),
		filters,
	).Wrap().Justify(fluidui.JustifyStart).Align(fluidui.AlignCenter).Gap(10).
		Padding(12, 20).Background(fluidui.Solid(fluidui.ColorMuted)).NoShrink()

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

func branchSelect(m *productsModel) fluidui.Element {
	options := fluidui.Computed(m.data, func(data catalogData) []fluidui.SelectOption {
		out := make([]fluidui.SelectOption, 0, len(data.Branches))
		for _, branch := range data.Branches {
			out = append(out, fluidui.SelectOption{
				Value: strconv.FormatInt(branch.ID, 10),
				Label: branch.Name,
			})
		}
		if len(out) == 0 {
			out = append(out, fluidui.SelectOption{Value: "0", Label: "Sin sucursales"})
		}
		return out
	})
	return fluidui.Select().
		ID(productBranchID).
		BindOptions(options).
		BindValue(m.branch).
		Grow(1).Basis(fluidui.Px(170)).MinWidth(fluidui.Px(140))
}

func packFilterSelect(m *productsModel) fluidui.Element {
	options := fluidui.Computed(m.data, func(data catalogData) []fluidui.SelectOption {
		out := []fluidui.SelectOption{{Value: packAllFilter, Label: "Todas las cajas"}}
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
		Grow(1).Basis(fluidui.Px(170)).MinWidth(fluidui.Px(140))
}

func sortSelect(m *productsModel) fluidui.Element {
	return fluidui.NewSelect(fluidui.SelectProps{
		Options: []fluidui.SelectOption{
			{Value: "code", Label: "Ordenar por código"},
			{Value: "name", Label: "Ordenar por nombre"},
			{Value: "price", Label: "Ordenar por precio"},
		},
	}).ID(productSortID).BindValue(m.sortBy).
		Grow(1).Basis(fluidui.Px(190)).MinWidth(fluidui.Px(150))
}

func productTableHeader() fluidui.Element {
	return responsiveRow("products-table-header",
		productColumns.code.header("CÓDIGO", fluidui.TextAlignStart),
		productColumns.name.header("PRODUCTO / DCI", fluidui.TextAlignStart),
		productColumns.category.header("CATEGORÍA", fluidui.TextAlignStart),
		productColumns.laboratory.header("LABORATORIO", fluidui.TextAlignStart),
		productColumns.presentation.header("PRESENTACIÓN", fluidui.TextAlignStart),
		productColumns.price.header("PRECIO", fluidui.TextAlignEnd),
		productColumns.stock.header("STOCK", fluidui.TextAlignEnd),
		productColumns.actions.header("ACCIONES", fluidui.TextAlignEnd),
	).Align(fluidui.AlignCenter).Padding(11, 10).Fluid().NoShrink()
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
	}).Grow(1).Basis(fluidui.Px(0)).MinWidth(fluidui.Px(0)).WithTooltip("Ver detalle y lotes")
	nameButton.Widget.LabelStart = true
	nameButton = nameButton.Height(fluidui.Px(24))

	genericName := strings.TrimSpace(product.GenericName)
	if genericName == "" {
		genericName = "—"
	}
	nameCell := fluidui.FlexColumn(
		fluidui.FlexRow(nameButton).ClipContent().Grow(1).MinWidth(fluidui.Px(0)),
		fluidui.Text(genericName).FontSize(11).Muted().Truncate().Padding(0, 8),
	).Gap(0).Justify(fluidui.JustifyCenter).
		MinWidth(fluidui.Px(0)).Padding(2, 2)

	stockChildren := []fluidui.Element{
		fluidui.Text(fmt.Sprintf("%d u.", row.Stock)).Weight(500).Truncate(),
	}
	if isLowStock(row.Stock, product.MinStock) {
		stockChildren = append(stockChildren, fluidui.NewBadge("Bajo", fluidui.Destructive))
	}
	stockCell := fluidui.FlexRow(stockChildren...).
		Gap(6).Align(fluidui.AlignCenter).Justify(fluidui.JustifyEnd).Padding(0, 8)

	actions := fluidui.FlexRow(
		rowActionButton("product-edit", "Editar", lucide.Pencil, false, func() { m.startEdit(row) }),
		rowActionButton("product-delete", "Eliminar", lucide.Trash, true, func() { m.askDelete(product) }),
	).Gap(6).Justify(fluidui.JustifyEnd).Padding(0, 8)

	laboratory := strings.TrimSpace(row.LaboratoryName)
	if laboratory == "" {
		laboratory = "—"
	}

	return responsiveRow("products-row",
		productColumns.code.cell(fluidui.Text(product.Code).FontSize(12).Muted().Truncate().Padding(0, 8)),
		productColumns.name.cell(nameCell),
		productColumns.category.cell(fluidui.Text(dispenseCategoryLabel(product.DispenseCategory)).FontSize(11.5).Truncate().Padding(0, 8)),
		productColumns.laboratory.cell(fluidui.Text(laboratory).FontSize(12).Muted().Truncate().Padding(0, 8)),
		productColumns.presentation.cell(fluidui.Text(packagingLabel(product)).FontSize(11.5).Muted().Truncate().Padding(0, 8)),
		productColumns.price.cell(fluidui.Text(formatPesos(row.PriceCents)).Weight(600).TextAlign(fluidui.TextAlignEnd).Truncate().Padding(0, 8)),
		productColumns.stock.cell(stockCell),
		productColumns.actions.cell(actions),
	).Align(fluidui.AlignCenter).Fluid().Padding(5, 0)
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
		if query == "" {
			return "Todavía no hay productos cargados. Creá el primero con «Nuevo producto»."
		}
		return fmt.Sprintf("No encontramos productos para «%s». Probá con otro nombre o código.", query)
	})
	hasQuery := fluidui.Computed(m.emptyQuery, func(query string) bool { return query != "" })
	return fluidui.FlexColumn(
		fluidui.NewIcon(lucide.Search, fluidui.IconOptions{Color: fluidui.ColorMutedForeground}),
		fluidui.Text("").BindText(message).FontSize(13).Muted().TextAlign(fluidui.TextAlignCenter),
		fluidui.NewButton("Quitar filtro", fluidui.ButtonProps{
			Variant: fluidui.Outline,
			Icons:   fluidui.IconSlots{Leading: lucide.X},
			OnClick: m.clearFilters,
		}).ID(productClearID).BindVisible(hasQuery),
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
		fluidui.Text("").BindText(m.pagerInfo).FontSize(12).Muted().Truncate(),
		fluidui.FlexRow(
			fluidui.Text("Filas por página").FontSize(12).Muted().NoShrink(),
			pagerSize,
			fluidui.FlexRow(
				prev,
				fluidui.Text("").BindText(m.pageLabel).FontSize(12).Weight(700).
					Width(fluidui.Px(30)).TextAlign(fluidui.TextAlignCenter),
				next,
			).Gap(4).Align(fluidui.AlignCenter),
		).Wrap().Gap(10).Align(fluidui.AlignCenter),
	).Wrap().Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(8).
		Padding(12, 20, 18, 20).NoShrink()
}

func productFormView(m *productsModel) fluidui.Element {
	code := fluidui.FieldOf(m.form, func(f *productForm) *string { return &f.Code })
	name := fluidui.FieldOf(m.form, func(f *productForm) *string { return &f.Name })
	generic := fluidui.FieldOf(m.form, func(f *productForm) *string { return &f.GenericName })
	category := fluidui.FieldOf(m.form, func(f *productForm) *string { return &f.DispenseCategory })
	laboratory := fluidui.FieldOf(m.form, func(f *productForm) *string { return &f.Laboratory })
	form := fluidui.FieldOf(m.form, func(f *productForm) *string { return &f.Form })
	strength := fluidui.FieldOf(m.form, func(f *productForm) *string { return &f.Strength })
	packSize := fluidui.FieldOf(m.form, func(f *productForm) *string { return &f.PackSize })
	unit := fluidui.FieldOf(m.form, func(f *productForm) *string { return &f.Unit })
	registro := fluidui.FieldOf(m.form, func(f *productForm) *string { return &f.RegistroSanitario })
	minStock := fluidui.FieldOf(m.form, func(f *productForm) *string { return &f.MinStock })
	price := fluidui.FieldOf(m.form, func(f *productForm) *string { return &f.Price })

	notEditing := fluidui.Computed(m.editing, func(editing bool) bool { return !editing })
	title := fluidui.Computed(m.editing, func(editing bool) string {
		if editing {
			return "Editar producto"
		}
		return "Nuevo producto"
	})
	priceHelp := fluidui.Computed(m.editing, func(editing bool) string {
		if editing {
			return "Nuevo precio (opcional): dejalo vacío para conservar el actual; si ingresás un valor se agrega al historial con fecha de hoy."
		}
		return "Obligatorio. Se guarda como primera fila del historial de precios."
	})

	codeField := fluidui.Field(
		fluidui.Input().ID(productCodeFieldID).BindValue(code).BindEnabled(notEditing).Fluid(),
	).Label("Código").Required().Grow(1).Basis(fluidui.Px(0))
	codeColumn := fluidui.FlexColumn(
		codeField,
		fluidui.Text("No se puede cambiar una vez guardado.").FontSize(11.5).Muted().
			BindVisible(m.editing),
	).Gap(4).Grow(1).Basis(fluidui.Px(0))

	categoryField := fluidui.Field(
		fluidui.NewSelect(fluidui.SelectProps{Options: dispenseCategoryOptions()}).
			ID(productCategoryFieldID).BindValue(category).Fluid(),
	).Label("Categoría de expendio").Required().Grow(1).Basis(fluidui.Px(0))

	formElement := fluidui.FormOf(m.form, m.saveProduct,
		formRow(
			codeColumn,
			textFieldColumn("Nombre", productNameFieldID, "Ej. Ibuprofeno 400 mg", name, true,
				"Tal como figura en la caja."),
		),
		formRow(
			textFieldColumn("Nombre genérico (DCI)", productGenericFieldID, "Ej. Ibuprofeno", generic, false, ""),
			textFieldColumn("Registro sanitario", productRegistroFieldID, "Ej. RS-12345", registro, false, ""),
		),
		formRow(
			categoryField,
			textFieldColumn("Laboratorio", productLabFieldID, "Ej. Genfar", laboratory, false,
				"Se crea si todavía no existe."),
		),
		formRow(
			textFieldColumn("Forma farmacéutica", productFormFieldID, "Ej. Tableta", form, false, ""),
			textFieldColumn("Concentración", productStrengthFieldID, "Ej. 400 mg", strength, false, ""),
		),
		formRow(
			textFieldColumn("Unidades por caja", productPackFieldID, "Ej. 20", packSize, true,
				"Se usa para mostrar cajas y sueltas."),
			textFieldColumn("Unidad", productUnitFieldID, "Ej. tableta", unit, false, ""),
			textFieldColumn("Stock mínimo", productMinStockFieldID, "Ej. 10", minStock, false, ""),
		),
		fluidui.FlexColumn(
			fluidui.Field(
				fluidui.Input().ID(productPriceFieldID).BindValue(price).Placeholder("2599,00").Fluid(),
			).Label("Precio por unidad ($)"),
			fluidui.Text("").BindText(priceHelp).FontSize(11.5).Muted(),
		).Gap(4).Fluid(),
		fluidui.FlexRow(
			fluidui.NewButton("Guardar", fluidui.ButtonProps{
				Icons: fluidui.IconSlots{Leading: lucide.Check},
			}).ID(productSaveID),
			fluidui.NewButton("Cancelar", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				OnClick: m.backToList,
			}).ID(productCancelID),
		).Gap(8),
	).Gap(12)

	inner := fluidui.FlexColumn(
		fluidui.NewButton("Productos", fluidui.ButtonProps{
			Variant: fluidui.Ghost,
			Icons:   fluidui.IconSlots{Leading: lucide.ArrowLeft},
			OnClick: m.backToList,
		}).ID(productBackID).AlignSelf(fluidui.AlignStart),
		fluidui.FlexColumn(
			fluidui.Text("").BindText(title).FontSize(24).Weight(700),
			fluidui.Text("Completá los datos del producto. El precio se guarda con fecha de vigencia y conserva su historial.").
				FontSize(13).Muted(),
		).Gap(4),
		fluidui.NewSeparator(),
		formElement,
	).Gap(14).Fluid().MaxWidth(fluidui.Px(820))

	return scrollableFormPage(inner, 24, 20)
}

func textFieldColumn(label, id, placeholder string, ref fluidui.Ref[string], required bool, help string) fluidui.Element {
	control := fluidui.Input().ID(id).BindValue(ref).Placeholder(placeholder).Fluid()
	field := fluidui.Field(control).Label(label)
	if required {
		field = field.Required()
	}
	children := []fluidui.Element{field}
	if help != "" {
		children = append(children, fluidui.Text(help).FontSize(11.5).Muted())
	}
	return fluidui.FlexColumn(children...).Gap(4).Grow(1).Basis(fluidui.Px(0))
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
	generic := fluidui.Computed(m.ficha, func(row productRow) string {
		if strings.TrimSpace(row.Product.GenericName) == "" {
			return "—"
		}
		return row.Product.GenericName
	})
	category := fluidui.Computed(m.ficha, func(row productRow) string {
		return dispenseCategoryLabel(row.Product.DispenseCategory)
	})
	laboratory := fluidui.Computed(m.ficha, func(row productRow) string {
		if row.LaboratoryName == "" {
			return "—"
		}
		return row.LaboratoryName
	})
	form := fluidui.Computed(m.ficha, func(row productRow) string {
		if strings.TrimSpace(row.Product.Form) == "" {
			return "—"
		}
		return row.Product.Form
	})
	strength := fluidui.Computed(m.ficha, func(row productRow) string {
		if strings.TrimSpace(row.Product.Strength) == "" {
			return "—"
		}
		return row.Product.Strength
	})
	presentation := fluidui.Computed(m.ficha, func(row productRow) string {
		return packagingLabel(row.Product)
	})
	unit := fluidui.Computed(m.ficha, func(row productRow) string {
		if strings.TrimSpace(row.Product.Unit) == "" {
			return "—"
		}
		return row.Product.Unit
	})
	registro := fluidui.Computed(m.ficha, func(row productRow) string {
		if strings.TrimSpace(row.Product.RegistroSanitario) == "" {
			return "—"
		}
		return row.Product.RegistroSanitario
	})
	minStock := fluidui.Computed(m.ficha, func(row productRow) string {
		return fmt.Sprintf("%d u.", row.Product.MinStock)
	})
	unitPrice := fluidui.Computed(m.ficha, func(row productRow) string { return formatPesos(row.PriceCents) })
	boxPrice := fluidui.Computed(m.ficha, func(row productRow) string {
		return formatPesos(row.PriceCents * int64(row.Product.PackSize))
	})
	branch := fluidui.Computed(m.ficha, func(row productRow) string {
		if row.BranchName == "" {
			return "Sin sucursal"
		}
		return row.BranchName
	})
	stock := fluidui.Computed(m.ficha, func(row productRow) string {
		return stockSummary(row.Stock, row.Product.PackSize)
	})
	hasLots := fluidui.Computed(m.fichaLots, func(lots []farmacia.Lot) bool { return len(lots) > 0 })
	noLots := fluidui.Computed(m.fichaLots, func(lots []farmacia.Lot) bool { return len(lots) == 0 })

	now := time.Now()
	lots := fluidui.List(m.fichaLots, func(lot farmacia.Lot) fluidui.Element {
		variant := fluidui.Secondary
		switch lot.Status {
		case farmacia.LotExpired, farmacia.LotWrittenOff:
			variant = fluidui.Destructive
		case farmacia.LotQuarantine:
			variant = fluidui.Outline
		}
		return fluidui.FlexRow(
			fluidui.Text(lot.BatchNumber).FontSize(12).Weight(600).Grow(1).Basis(fluidui.Px(0)).Truncate(),
			fluidui.FlexColumn(
				fluidui.Text(lotExpiryLabel(lot.ExpiresOn)).FontSize(12),
				fluidui.Text(lotDaysToExpiryLabel(lot.ExpiresOn, now)).FontSize(10.5).Muted(),
			).Gap(1).Width(fluidui.Px(150)).NoShrink(),
			fluidui.FlexRow(fluidui.NewBadge(lotStatusLabel(lot.Status), variant)).
				Width(fluidui.Px(112)).NoShrink(),
			fluidui.Text(fmt.Sprintf("%d u.", lot.QuantityOnHand)).FontSize(12).
				TextAlign(fluidui.TextAlignEnd).Width(fluidui.Px(70)).NoShrink(),
		).Gap(8).Align(fluidui.AlignCenter).Padding(4, 0).Fluid()
	}).Key(func(lot farmacia.Lot) string { return strconv.FormatInt(lot.ID, 10) }).
		ID(productLotsListID).Element

	body := fluidui.FlexColumn(
		fluidui.FlexRow(
			detailFieldHalf("Código", code),
			detailFieldHalf("Categoría de expendio", category),
		).Wrap().GapXY(10, 20).Align(fluidui.AlignStart),
		fluidui.FlexRow(
			detailFieldHalf("Nombre genérico (DCI)", generic),
			detailFieldHalf("Laboratorio", laboratory),
		).Wrap().GapXY(10, 20).Align(fluidui.AlignStart),
		fluidui.FlexRow(
			detailFieldHalf("Forma farmacéutica", form),
			detailFieldHalf("Concentración", strength),
		).Wrap().GapXY(10, 20).Align(fluidui.AlignStart),
		fluidui.FlexRow(
			detailFieldHalf("Presentación", presentation),
			detailFieldHalf("Unidad", unit),
		).Wrap().GapXY(10, 20).Align(fluidui.AlignStart),
		fluidui.FlexRow(
			detailFieldHalf("Registro sanitario", registro),
			detailFieldHalf("Stock mínimo", minStock),
		).Wrap().GapXY(10, 20).Align(fluidui.AlignStart),
		fluidui.FlexRow(
			detailFieldHalf("Precio por unidad", unitPrice),
			detailFieldHalf("Precio por caja", boxPrice),
		).Wrap().GapXY(10, 20).Align(fluidui.AlignStart),
		fluidui.FlexRow(
			detailFieldHalf("Sucursal", branch),
			detailFieldHalf("Stock disponible", stock),
		).Wrap().GapXY(10, 20).Align(fluidui.AlignStart),
		fluidui.NewSeparator(),
		fluidui.Text("LOTES EN LA SUCURSAL").FontSize(11).Weight(700).Muted(),
		fluidui.FlexRow(
			fluidui.Text("LOTE").FontSize(10.5).Weight(700).Muted().Grow(1).Basis(fluidui.Px(0)),
			fluidui.Text("VENCIMIENTO").FontSize(10.5).Weight(700).Muted().
				Width(fluidui.Px(150)).NoShrink(),
			fluidui.Text("ESTADO").FontSize(10.5).Weight(700).Muted().
				Width(fluidui.Px(112)).NoShrink(),
			fluidui.Text("CANTIDAD").FontSize(10.5).Weight(700).Muted().
				TextAlign(fluidui.TextAlignEnd).Width(fluidui.Px(70)).NoShrink(),
		).Gap(8).Align(fluidui.AlignCenter),
		fluidui.NewSeparator(),
		lots.BindVisible(hasLots),
		fluidui.Text("No hay lotes registrados en esta sucursal.").FontSize(12).Muted().
			BindVisible(noLots).Padding(8, 0),
	).Gap(11).Fluid()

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
	return detailField(label, value).Grow(1).Basis(fluidui.Px(190)).MinWidth(fluidui.Px(140))
}
