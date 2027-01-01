package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"farmacia-go/internal/farmacia"
	"farmacia-go/internal/storage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	purchaseListPage   = "list"
	purchaseFormPage   = "form"
	purchaseDetailPage = "detail"

	purchaseNewButtonID     = "purchase-new"
	purchaseBackID          = "purchase-back"
	purchaseSaveID          = "purchase-save"
	purchaseCancelID        = "purchase-cancel"
	purchaseAddLineID       = "purchase-add-line"
	purchaseBranchFieldID   = "purchase-branch-field"
	purchaseSupplierFieldID = "purchase-supplier-field"
	purchaseNumberFieldID   = "purchase-number-field"
	purchaseDateFieldID     = "purchase-date-field"
	purchaseNoteFieldID     = "purchase-note-field"
	purchaseLinesListID     = "purchase-lines"
	purchaseReceiptListID   = "purchase-receipt-list"
	purchaseDetailItemsID   = "purchase-detail-items"
	purchaseBranchLotsID    = "purchase-branch-lots"
	purchaseDetailBackID    = "purchase-detail-back"
)

// purchaseHeaderForm is the editable header of a purchase receipt.
var purchaseColumns = struct {
	number, date, branch, supplier, total, actions tableColumn
}{
	number:   tableColumn{ID: "purchases-col-number", Basis: 130, Min: 90},
	date:     tableColumn{ID: "purchases-col-date", Basis: 110, Min: 90},
	branch:   tableColumn{ID: "purchases-col-branch", Basis: 160, Min: 100, Grow: true},
	supplier: tableColumn{ID: "purchases-col-supplier", Basis: 180, Min: 100, Grow: true},
	total:    tableColumn{ID: "purchases-col-total", Basis: 130, Min: 90},
	actions:  tableColumn{ID: "purchases-col-actions", Basis: 90, Min: 90},
}

var purchaseLineColumns = struct {
	product, lot, expires, quantity, cost, remove tableColumn
}{
	product:  tableColumn{ID: "purchase-line-col-product", Basis: 200, Min: 160, Grow: true},
	lot:      tableColumn{ID: "purchase-line-col-lot", Basis: 120, Min: 90},
	expires:  tableColumn{ID: "purchase-line-col-expires", Basis: 150, Min: 105},
	quantity: tableColumn{ID: "purchase-line-col-quantity", Basis: 85, Min: 60},
	cost:     tableColumn{ID: "purchase-line-col-cost", Basis: 115, Min: 80},
	remove:   tableColumn{ID: "purchase-line-col-remove", Basis: 32, Min: 32},
}

var receiptItemColumns = struct {
	product, lot, expires, quantity, cost, subtotal tableColumn
}{
	product:  tableColumn{ID: "receipt-item-col-product", Basis: 200, Min: 120, Grow: true},
	lot:      tableColumn{ID: "receipt-item-col-lot", Basis: 130, Min: 80},
	expires:  tableColumn{ID: "receipt-item-col-expires", Basis: 120, Min: 90},
	quantity: tableColumn{ID: "receipt-item-col-quantity", Basis: 90, Min: 60},
	cost:     tableColumn{ID: "receipt-item-col-cost", Basis: 130, Min: 85},
	subtotal: tableColumn{ID: "receipt-item-col-subtotal", Basis: 140, Min: 90},
}

var branchLotColumns = struct {
	product, lot, expires, status, stock tableColumn
}{
	product: tableColumn{ID: "branch-lot-col-product", Basis: 180, Min: 110, Grow: true},
	lot:     tableColumn{ID: "branch-lot-col-lot", Basis: 130, Min: 80},
	expires: tableColumn{ID: "branch-lot-col-expires", Basis: 140, Min: 100},
	status:  tableColumn{ID: "branch-lot-col-status", Basis: 110, Min: 90},
	stock:   tableColumn{ID: "branch-lot-col-stock", Basis: 90, Min: 65},
}

type purchaseHeaderForm struct {
	BranchID   string
	SupplierID string
	Number     string
	ReceivedOn string
	Note       string
}

// purchaseLineForm is the editable shape of one received line.
type purchaseLineForm struct {
	ProductID   string
	BatchNumber string
	ExpiresOn   string
	Quantity    string
	UnitCost    string
}

// purchaseLine keeps one editable line and its stable list key.
type purchaseLine struct {
	ID   int64
	form *fluidui.Property[purchaseLineForm]
}

// receiptItemRow joins a receipt line with its product name for display.
type receiptItemRow struct {
	Item        farmacia.PurchaseReceiptItem
	ProductName string
}

// branchLotRow joins a lot with its product name for display.
type branchLotRow struct {
	Lot         farmacia.Lot
	ProductName string
}

// purchaseReceiptRow joins a receipt with branch and supplier names.
type purchaseReceiptRow struct {
	Receipt      farmacia.PurchaseReceipt
	BranchName   string
	SupplierName string
}

// purchasesModel holds the Compras list, receipt form and receipt detail.
type purchasesModel struct {
	store    *storage.Store
	products *productsModel
	data     *fluidui.Property[catalogData]

	mode    *fluidui.Property[string]
	header  *fluidui.Property[purchaseHeaderForm]
	lines   *fluidui.Property[[]*purchaseLine]
	receipt *fluidui.Property[farmacia.PurchaseReceipt]

	receiptItems  *fluidui.Property[[]receiptItemRow]
	branchLots    *fluidui.Property[[]farmacia.Lot]
	branchLotRows *fluidui.Property[[]branchLotRow]

	nextLineID int64
}

// newPurchasesModel builds the Compras state over the shared catalogue.
func newPurchasesModel(store *storage.Store, products *productsModel) *purchasesModel {
	return &purchasesModel{
		store:         store,
		products:      products,
		data:          products.data,
		mode:          fluidui.NewProperty(purchaseListPage),
		header:        fluidui.NewProperty(purchaseHeaderForm{}),
		lines:         fluidui.NewProperty([]*purchaseLine{}),
		receipt:       fluidui.NewProperty(farmacia.PurchaseReceipt{}),
		receiptItems:  fluidui.NewProperty([]receiptItemRow{}),
		branchLots:    fluidui.NewProperty([]farmacia.Lot{}),
		branchLotRows: fluidui.NewProperty([]branchLotRow{}),
	}
}

func (m *purchasesModel) newLine() *purchaseLine {
	m.nextLineID++
	return &purchaseLine{ID: m.nextLineID, form: fluidui.NewProperty(purchaseLineForm{})}
}

func (m *purchasesModel) openNewForm() {
	branchID := ""
	if branches := m.data.Get().Branches; len(branches) > 0 {
		branchID = strconv.FormatInt(branches[0].ID, 10)
	}
	m.header.Set(purchaseHeaderForm{
		BranchID:   branchID,
		ReceivedOn: time.Now().Format("2006-01-02"),
	})
	m.lines.Set([]*purchaseLine{m.newLine()})
	m.mode.Set(purchaseFormPage)
}

func (m *purchasesModel) addLine() {
	m.lines.Update(func(lines []*purchaseLine) []*purchaseLine {
		return append(lines, m.newLine())
	})
}

func (m *purchasesModel) removeLine(id int64) {
	m.lines.Update(func(lines []*purchaseLine) []*purchaseLine {
		out := make([]*purchaseLine, 0, len(lines))
		for _, line := range lines {
			if line.ID != id {
				out = append(out, line)
			}
		}
		return out
	})
}

func (m *purchasesModel) backToList() {
	m.mode.Set(purchaseListPage)
}

// parseDateInput accepts the ISO date of the date picker or the Bolivian
// day-first form, and returns the calendar day in UTC.
func parseDateInput(text string) (time.Time, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return time.Time{}, errors.New("la fecha es obligatoria")
	}
	for _, layout := range []string{"2006-01-02", "02/01/2006"} {
		if parsed, err := time.Parse(layout, trimmed); err == nil {
			return time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.UTC), nil
		}
	}
	return time.Time{}, fmt.Errorf("fecha inválida: %q", text)
}

// savePurchase validates the header and lines and calls ReceivePurchase, so the
// lots and receipt kardex movements are written in one transaction. On success
// it opens the detail with the stored receipt and the branch's lots.
func (m *purchasesModel) savePurchase(h purchaseHeaderForm) error {
	branchID := parseBranchID(h.BranchID)
	if branchID <= 0 {
		return errors.New(userMessage(farmacia.ErrBranchRequired))
	}
	supplierID, err := strconv.ParseInt(strings.TrimSpace(h.SupplierID), 10, 64)
	if err != nil || supplierID <= 0 {
		return errors.New(userMessage(farmacia.ErrSupplierRequired))
	}
	number := strings.TrimSpace(h.Number)
	if number == "" {
		return errors.New(userMessage(farmacia.ErrNumberRequired))
	}
	receivedText := strings.TrimSpace(h.ReceivedOn)
	if receivedText == "" {
		return errors.New(userMessage(farmacia.ErrDateRequired))
	}
	receivedAt, err := parseDateInput(receivedText)
	if err != nil {
		return errors.New("Fecha de recepción inválida: usá AAAA-MM-DD o DD/MM/AAAA.")
	}

	lines := m.lines.Get()
	if len(lines) == 0 {
		return errors.New(userMessage(farmacia.ErrNoLines))
	}
	items := make([]farmacia.PurchaseReceiptItem, 0, len(lines))
	for i, line := range lines {
		f := line.form.Get()
		productID, err := strconv.ParseInt(strings.TrimSpace(f.ProductID), 10, 64)
		if err != nil || productID <= 0 {
			return errors.New(userMessage(farmacia.ErrProductRequired))
		}
		batch := strings.TrimSpace(f.BatchNumber)
		if batch == "" {
			return errors.New(userMessage(farmacia.ErrBatchRequired))
		}
		expiresText := strings.TrimSpace(f.ExpiresOn)
		if expiresText == "" {
			return errors.New(userMessage(farmacia.ErrExpiresRequired))
		}
		expiresOn, err := parseDateInput(expiresText)
		if err != nil {
			return errors.New("Fecha de vencimiento inválida: usá AAAA-MM-DD o DD/MM/AAAA.")
		}
		quantity, err := strconv.Atoi(strings.TrimSpace(f.Quantity))
		if err != nil {
			return fmt.Errorf("Cantidad inválida en el ítem %d: usá un número entero.", i+1)
		}
		if quantity <= 0 {
			return errors.New(userMessage(farmacia.ErrQuantityNotPositive))
		}
		cost, err := parsePesosToCents(f.UnitCost)
		if err != nil {
			return fmt.Errorf("Costo unitario inválido en el ítem %d.", i+1)
		}
		if cost < 0 {
			return errors.New(userMessage(farmacia.ErrNegativePrice))
		}
		items = append(items, farmacia.PurchaseReceiptItem{
			ProductID:     productID,
			BatchNumber:   batch,
			ExpiresOn:     expiresOn,
			Quantity:      quantity,
			UnitCostCents: cost,
		})
	}

	saved, err := m.store.ReceivePurchase(farmacia.PurchaseReceipt{
		SupplierID: supplierID,
		BranchID:   branchID,
		Number:     number,
		ReceivedAt: receivedAt,
		Note:       strings.TrimSpace(h.Note),
		Items:      items,
	})
	if err != nil {
		return errors.New(userMessage(err))
	}
	if err := reloadCatalog(m.store, m.products); err != nil {
		return errors.New(userMessage(err))
	}
	if err := m.showReceipt(saved); err != nil {
		return err
	}
	m.header.Set(purchaseHeaderForm{})
	m.lines.Set([]*purchaseLine{})
	return nil
}

func (m *purchasesModel) openReceipt(id int64) error {
	receipt, err := m.store.PurchaseReceipt(id)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return errors.New("La recepción ya no existe.")
		}
		return errors.New(userMessage(err))
	}
	return m.showReceipt(receipt)
}

func (m *purchasesModel) showReceipt(receipt farmacia.PurchaseReceipt) error {
	lots, err := m.store.LotsByBranch(receipt.BranchID)
	if err != nil {
		return errors.New(userMessage(err))
	}
	names := productNames(m.data.Get().Products)
	items := make([]receiptItemRow, 0, len(receipt.Items))
	for _, item := range receipt.Items {
		items = append(items, receiptItemRow{Item: item, ProductName: productNameOrID(names, item.ProductID)})
	}
	lotRows := make([]branchLotRow, 0, len(lots))
	for _, lot := range lots {
		lotRows = append(lotRows, branchLotRow{Lot: lot, ProductName: productNameOrID(names, lot.ProductID)})
	}
	m.receipt.Set(receipt)
	m.receiptItems.Set(items)
	m.branchLots.Set(lots)
	m.branchLotRows.Set(lotRows)
	m.mode.Set(purchaseDetailPage)
	return nil
}

func productNameOrID(names map[int64]string, id int64) string {
	if name := strings.TrimSpace(names[id]); name != "" {
		return name
	}
	return fmt.Sprintf("Producto #%d", id)
}

func buildPurchaseReceiptRows(receipts []farmacia.PurchaseReceipt, branches []farmacia.Branch, suppliers []farmacia.Supplier) []purchaseReceiptRow {
	branchByID := branchNames(branches)
	supplierByID := supplierNames(suppliers)
	rows := make([]purchaseReceiptRow, 0, len(receipts))
	for _, receipt := range receipts {
		branchName := branchByID[receipt.BranchID]
		if branchName == "" {
			branchName = "—"
		}
		supplierName := supplierByID[receipt.SupplierID]
		if supplierName == "" {
			supplierName = "—"
		}
		rows = append(rows, purchaseReceiptRow{Receipt: receipt, BranchName: branchName, SupplierName: supplierName})
	}
	return rows
}

// purchasesPage shows the receipts list, the receipt form and the detail.
func purchasesPage(m *purchasesModel) fluidui.Element {
	return fluidui.Pages(m.mode).
		Page(purchaseListPage, purchaseListView(m)).
		Page(purchaseFormPage, purchaseFormView(m)).
		Page(purchaseDetailPage, purchaseDetailView(m)).
		Grow(1)
}

func purchaseListView(m *purchasesModel) fluidui.Element {
	rows := fluidui.Computed(m.data, func(data catalogData) []purchaseReceiptRow {
		return buildPurchaseReceiptRows(data.Receipts, data.Branches, data.Suppliers)
	})
	hasRows := fluidui.Computed(m.data, func(data catalogData) bool { return len(data.Receipts) > 0 })
	empty := fluidui.Computed(m.data, func(data catalogData) bool { return len(data.Receipts) == 0 })
	count := fluidui.Computed(m.data, func(data catalogData) string {
		if len(data.Receipts) == 1 {
			return "1 recepción"
		}
		return strconv.Itoa(len(data.Receipts)) + " recepciones"
	})

	header := fluidui.FlexRow(
		fluidui.FlexRow(
			fluidui.Text("Recepciones de compra").FontSize(24).Weight(700),
			fluidui.Text("").BindText(count).FontSize(12).Weight(500).Muted().Truncate(),
		).Align(fluidui.AlignCenter).Gap(10).Grow(1).Basis(fluidui.Px(220)).MinWidth(fluidui.Px(0)),
		fluidui.NewButton("Nueva recepción", fluidui.ButtonProps{
			Icons:   fluidui.IconSlots{Trailing: lucide.Plus},
			OnClick: m.openNewForm,
		}).ID(purchaseNewButtonID).NoShrink(),
	).Wrap().Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(8).Padding(16, 20, 12, 20).NoShrink()

	tableHeader := responsiveRow("purchases-table-header",
		purchaseColumns.number.header("NÚMERO", fluidui.TextAlignStart),
		purchaseColumns.date.header("FECHA", fluidui.TextAlignStart),
		purchaseColumns.branch.header("SUCURSAL", fluidui.TextAlignStart),
		purchaseColumns.supplier.header("PROVEEDOR", fluidui.TextAlignStart),
		purchaseColumns.total.header("TOTAL", fluidui.TextAlignEnd),
		purchaseColumns.actions.header("ACCIONES", fluidui.TextAlignEnd),
	).Align(fluidui.AlignCenter).Padding(11, 10).Fluid().NoShrink()

	list := fluidui.List(rows, func(row purchaseReceiptRow) fluidui.Element {
		return purchaseReceiptListRow(m, row)
	}).Key(func(row purchaseReceiptRow) string {
		return strconv.FormatInt(row.Receipt.ID, 10)
	}).ID(purchaseReceiptListID).Grow(1).MinHeight(fluidui.Px(0))

	emptyState := fluidui.FlexColumn(
		fluidui.NewIcon(lucide.ReceiptText, fluidui.IconOptions{Color: fluidui.ColorMutedForeground}),
		fluidui.Text("Todavía no hay recepciones de compra.").FontSize(14).Weight(600),
		fluidui.Text("Registrá la entrega de un proveedor para crear los lotes y sumar stock al kardex.").
			FontSize(12).Muted().TextAlign(fluidui.TextAlignCenter),
		fluidui.NewButton("Nueva recepción", fluidui.ButtonProps{
			Variant: fluidui.Outline,
			Icons:   fluidui.IconSlots{Leading: lucide.Plus},
			OnClick: m.openNewForm,
		}).ID(purchaseNewButtonID+"-empty"),
	).Center().Gap(8).Padding(32).Grow(1).BindVisible(empty)

	body := fluidui.FlexColumn(
		list.BindVisible(hasRows),
		emptyState,
	).Grow(1).MinHeight(fluidui.Px(0))

	return fluidui.FlexColumn(
		header,
		fluidui.NewSeparator(),
		tableHeader,
		fluidui.NewSeparator(),
		fluidui.FlexColumn(body).Padding(0, 20).Grow(1).MinHeight(fluidui.Px(0)),
	).Fluid().Grow(1).MinHeight(fluidui.Px(0))
}

func purchaseReceiptListRow(m *purchasesModel, row purchaseReceiptRow) fluidui.Element {
	return responsiveRow("purchases-row",
		purchaseColumns.number.cell(fluidui.Text(row.Receipt.Number).FontSize(12).Weight(600).Truncate().Padding(0, 8)),
		purchaseColumns.date.cell(fluidui.Text(lotExpiryLabel(row.Receipt.ReceivedAt)).FontSize(12).Muted().Truncate().Padding(0, 8)),
		purchaseColumns.branch.cell(fluidui.Text(row.BranchName).FontSize(12).Truncate().Padding(0, 8)),
		purchaseColumns.supplier.cell(fluidui.Text(row.SupplierName).FontSize(12).Muted().Truncate().Padding(0, 8)),
		purchaseColumns.total.cell(fluidui.Text(formatPesos(row.Receipt.TotalCents)).FontSize(12).Weight(600).
			TextAlign(fluidui.TextAlignEnd).Truncate().Padding(0, 8)),
		purchaseColumns.actions.cell(fluidui.FlexRow(purchaseViewActionButton(m, row.Receipt.ID)).
			Justify(fluidui.JustifyEnd).Padding(0, 8)),
	).Align(fluidui.AlignCenter).Fluid().Padding(5, 0)
}

func purchaseViewActionButton(m *purchasesModel, receiptID int64) fluidui.Element {
	button := fluidui.NewButton("Ver", fluidui.ButtonProps{
		Variant: fluidui.Outline,
		Icons:   fluidui.IconSlots{Leading: lucide.Eye},
	}).ID("purchase-view").Height(fluidui.Px(26)).Width(fluidui.Px(74)).NoShrink().
		Do(func() error { return m.openReceipt(receiptID) })
	button.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		paintRowAction(r, w, s, false)
		return true
	}
	return button
}

func purchaseFormView(m *purchasesModel) fluidui.Element {
	branch := fluidui.FieldOf(m.header, func(h *purchaseHeaderForm) *string { return &h.BranchID })
	supplier := fluidui.FieldOf(m.header, func(h *purchaseHeaderForm) *string { return &h.SupplierID })
	number := fluidui.FieldOf(m.header, func(h *purchaseHeaderForm) *string { return &h.Number })
	receivedOn := fluidui.FieldOf(m.header, func(h *purchaseHeaderForm) *string { return &h.ReceivedOn })
	note := fluidui.FieldOf(m.header, func(h *purchaseHeaderForm) *string { return &h.Note })

	branchOptions := fluidui.Computed(m.data, func(data catalogData) []fluidui.SelectOption {
		out := []fluidui.SelectOption{{Value: "0", Label: "Elegí una sucursal"}}
		for _, b := range data.Branches {
			label := b.Name
			if !b.IsActive {
				label += " (inactiva)"
			}
			out = append(out, fluidui.SelectOption{Value: strconv.FormatInt(b.ID, 10), Label: label})
		}
		return out
	})
	supplierOptions := fluidui.Computed(m.data, func(data catalogData) []fluidui.SelectOption {
		out := []fluidui.SelectOption{{Value: "0", Label: "Elegí un proveedor"}}
		for _, s := range data.Suppliers {
			label := s.Name
			if strings.TrimSpace(s.TaxID) != "" {
				label += " · NIT " + s.TaxID
			}
			if !s.IsActive {
				label += " (inactivo)"
			}
			out = append(out, fluidui.SelectOption{Value: strconv.FormatInt(s.ID, 10), Label: label})
		}
		return out
	})
	productOptions := fluidui.Computed(m.data, func(data catalogData) []fluidui.SelectOption {
		out := []fluidui.SelectOption{{Value: "0", Label: "Elegí un producto"}}
		for _, p := range data.Products {
			label := p.Name
			if strings.TrimSpace(p.Code) != "" {
				label += " · " + p.Code
			}
			out = append(out, fluidui.SelectOption{Value: strconv.FormatInt(p.ID, 10), Label: label})
		}
		return out
	})
	noLines := fluidui.Computed(m.lines, func(lines []*purchaseLine) bool { return len(lines) == 0 })

	formElement := fluidui.FormOf(m.header, m.savePurchase,
		formRow(
			fluidui.Field(
				fluidui.Select().ID(purchaseBranchFieldID).BindOptions(branchOptions).BindValue(branch).Fluid(),
			).Label("Sucursal").Required().Grow(1).Basis(fluidui.Px(0)),
			fluidui.Field(
				fluidui.Select().ID(purchaseSupplierFieldID).BindOptions(supplierOptions).BindValue(supplier).Fluid(),
			).Label("Proveedor").Required().Grow(1).Basis(fluidui.Px(0)),
		),
		formRow(
			textFieldColumn("Número de comprobante", purchaseNumberFieldID, "Ej. REC-0001", number, true, ""),
			textFieldColumn("Fecha de recepción", purchaseDateFieldID, "AAAA-MM-DD", receivedOn, true,
				"También acepta DD/MM/AAAA."),
		),
		fluidui.Field(
			fluidui.Textarea().ID(purchaseNoteFieldID).BindValue(note).
				Placeholder("Observaciones de la entrega (opcional)").Fluid(),
		).Label("Nota"),
		fluidui.NewSeparator(),
		fluidui.FlexRow(
			fluidui.Text("Ítems recibidos").FontSize(14).Weight(700),
			fluidui.NewButton("Agregar ítem", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				Icons:   fluidui.IconSlots{Leading: lucide.Plus},
				OnClick: m.addLine,
			}).ID(purchaseAddLineID).NoShrink(),
		).Wrap().Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(8),
		purchaseLineHeader(),
		fluidui.List(m.lines, func(line *purchaseLine) fluidui.Element {
			return purchaseLineRow(m, line, productOptions)
		}).Key(func(line *purchaseLine) string {
			return strconv.FormatInt(line.ID, 10)
		}).ID(purchaseLinesListID).Height(fluidui.Px(160)),
		fluidui.Text("No hay ítems. Agregá uno para continuar.").FontSize(12).Muted().BindVisible(noLines),
		fluidui.NewSeparator(),
		fluidui.FlexRow(
			fluidui.NewButton("Guardar recepción", fluidui.ButtonProps{
				Icons: fluidui.IconSlots{Leading: lucide.Check},
			}).ID(purchaseSaveID),
			fluidui.NewButton("Cancelar", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				OnClick: m.backToList,
			}).ID(purchaseCancelID),
		).Gap(8),
	).Gap(12)

	inner := fluidui.FlexColumn(
		fluidui.NewButton("Compras", fluidui.ButtonProps{
			Variant: fluidui.Ghost,
			Icons:   fluidui.IconSlots{Leading: lucide.ArrowLeft},
			OnClick: m.backToList,
		}).ID(purchaseBackID).AlignSelf(fluidui.AlignStart),
		fluidui.FlexColumn(
			fluidui.Text("Nueva recepción de compra").FontSize(24).Weight(700),
			fluidui.Text("Al guardar, cada ítem crea o reutiliza su lote y registra el ingreso en el kardex de la sucursal.").
				FontSize(13).Muted(),
		).Gap(4),
		fluidui.NewSeparator(),
		formElement,
	).Gap(14).Fluid().MaxWidth(fluidui.Px(1060))

	return scrollableFormPage(inner, 24, 20)
}

func purchaseLineHeader() fluidui.Element {
	return responsiveRow("purchase-line-header",
		purchaseLineColumns.product.header("PRODUCTO", fluidui.TextAlignStart),
		purchaseLineColumns.lot.header("LOTE", fluidui.TextAlignStart),
		purchaseLineColumns.expires.header("VENCIMIENTO", fluidui.TextAlignStart),
		purchaseLineColumns.quantity.header("CANTIDAD", fluidui.TextAlignStart),
		purchaseLineColumns.cost.header("COSTO UNIT.", fluidui.TextAlignStart),
		purchaseLineColumns.remove.cell(fluidui.FlexRow()),
	).Gap(8).Align(fluidui.AlignCenter).Padding(4, 0)
}

func purchaseLineRow(m *purchasesModel, line *purchaseLine, productOptions fluidui.Ref[[]fluidui.SelectOption]) fluidui.Element {
	product := fluidui.FieldOf(line.form, func(f *purchaseLineForm) *string { return &f.ProductID })
	batch := fluidui.FieldOf(line.form, func(f *purchaseLineForm) *string { return &f.BatchNumber })
	expires := fluidui.FieldOf(line.form, func(f *purchaseLineForm) *string { return &f.ExpiresOn })
	quantity := fluidui.FieldOf(line.form, func(f *purchaseLineForm) *string { return &f.Quantity })
	unitCost := fluidui.FieldOf(line.form, func(f *purchaseLineForm) *string { return &f.UnitCost })

	return responsiveRow("purchase-line-row",
		purchaseLineColumns.product.cell(fluidui.Select().BindOptions(productOptions).BindValue(product)),
		purchaseLineColumns.lot.cell(fluidui.Input().BindValue(batch).Placeholder("Ej. L-2027")),
		purchaseLineColumns.expires.cell(fluidui.Input().BindValue(expires).Placeholder("AAAA-MM-DD")),
		purchaseLineColumns.quantity.cell(fluidui.Input().BindValue(quantity).Placeholder("0")),
		purchaseLineColumns.cost.cell(fluidui.Input().BindValue(unitCost).Placeholder("0,00")),
		purchaseLineColumns.remove.cell(fluidui.NewButton("Quitar ítem", fluidui.ButtonProps{
			IconOnly: true,
			Variant:  fluidui.Ghost,
			Icons:    fluidui.IconSlots{Leading: lucide.X},
			OnClick:  func() { m.removeLine(line.ID) },
		}).Size(32, 32).NoShrink().WithTooltip("Quitar ítem")),
	).Gap(8).Align(fluidui.AlignCenter).Fluid().Padding(4, 0)
}

func purchaseDetailView(m *purchasesModel) fluidui.Element {
	title := fluidui.Computed(m.receipt, func(receipt farmacia.PurchaseReceipt) string {
		if strings.TrimSpace(receipt.Number) == "" {
			return "Recepción de compra"
		}
		return "Recepción " + receipt.Number
	})
	branchName := fluidui.Computed2(m.data, m.receipt, func(data catalogData, receipt farmacia.PurchaseReceipt) string {
		if name := branchNames(data.Branches)[receipt.BranchID]; name != "" {
			return name
		}
		return "—"
	})
	supplierName := fluidui.Computed2(m.data, m.receipt, func(data catalogData, receipt farmacia.PurchaseReceipt) string {
		if name := supplierNames(data.Suppliers)[receipt.SupplierID]; name != "" {
			return name
		}
		return "—"
	})
	receivedAt := fluidui.Computed(m.receipt, func(receipt farmacia.PurchaseReceipt) string {
		return lotExpiryLabel(receipt.ReceivedAt)
	})
	number := fluidui.Computed(m.receipt, func(receipt farmacia.PurchaseReceipt) string {
		if strings.TrimSpace(receipt.Number) == "" {
			return "—"
		}
		return receipt.Number
	})
	total := fluidui.Computed(m.receipt, func(receipt farmacia.PurchaseReceipt) string {
		return formatPesos(receipt.TotalCents)
	})
	note := fluidui.Computed(m.receipt, func(receipt farmacia.PurchaseReceipt) string {
		if trimmed := strings.TrimSpace(receipt.Note); trimmed != "" {
			return trimmed
		}
		return "—"
	})
	noLots := fluidui.Computed(m.branchLots, func(lots []farmacia.Lot) bool { return len(lots) == 0 })
	hasLots := fluidui.Computed(m.branchLots, func(lots []farmacia.Lot) bool { return len(lots) > 0 })

	items := fluidui.List(m.receiptItems, func(row receiptItemRow) fluidui.Element {
		return responsiveRow("receipt-item-row",
			receiptItemColumns.product.cell(fluidui.Text(row.ProductName).FontSize(12).Weight(500).Truncate().Padding(0, 8)),
			receiptItemColumns.lot.cell(fluidui.Text(row.Item.BatchNumber).FontSize(12).Muted().Truncate().Padding(0, 8)),
			receiptItemColumns.expires.cell(fluidui.Text(lotExpiryLabel(row.Item.ExpiresOn)).FontSize(12).Muted().Truncate().Padding(0, 8)),
			receiptItemColumns.quantity.cell(fluidui.Text(strconv.Itoa(row.Item.Quantity)+" u.").FontSize(12).
				TextAlign(fluidui.TextAlignEnd).Truncate().Padding(0, 8)),
			receiptItemColumns.cost.cell(fluidui.Text(formatPesos(row.Item.UnitCostCents)).FontSize(12).
				TextAlign(fluidui.TextAlignEnd).Truncate().Padding(0, 8)),
			receiptItemColumns.subtotal.cell(fluidui.Text(formatPesos(row.Item.SubtotalCents)).FontSize(12).Weight(600).
				TextAlign(fluidui.TextAlignEnd).Truncate().Padding(0, 8)),
		).Align(fluidui.AlignCenter).Fluid().Padding(4, 0)
	}).Key(func(row receiptItemRow) string {
		return strconv.FormatInt(row.Item.ID, 10)
	}).ID(purchaseDetailItemsID).Height(fluidui.Px(170))

	now := time.Now()
	branchLots := fluidui.List(m.branchLotRows, func(row branchLotRow) fluidui.Element {
		variant := fluidui.Secondary
		switch row.Lot.Status {
		case farmacia.LotExpired, farmacia.LotWrittenOff:
			variant = fluidui.Destructive
		case farmacia.LotQuarantine:
			variant = fluidui.Outline
		}
		return responsiveRow("branch-lot-row",
			branchLotColumns.product.cell(fluidui.Text(row.ProductName).FontSize(12).Weight(500).Truncate().Padding(0, 8)),
			branchLotColumns.lot.cell(fluidui.Text(row.Lot.BatchNumber).FontSize(12).Muted().Truncate().Padding(0, 8)),
			branchLotColumns.expires.cell(fluidui.FlexColumn(
				fluidui.Text(lotExpiryLabel(row.Lot.ExpiresOn)).FontSize(12).Truncate(),
				fluidui.Text(lotDaysToExpiryLabel(row.Lot.ExpiresOn, now)).FontSize(10.5).Muted().Truncate(),
			).Gap(1)),
			branchLotColumns.status.cell(fluidui.FlexRow(fluidui.NewBadge(lotStatusLabel(row.Lot.Status), variant))),
			branchLotColumns.stock.cell(fluidui.Text(strconv.Itoa(row.Lot.QuantityOnHand)+" u.").FontSize(12).Weight(500).
				TextAlign(fluidui.TextAlignEnd).Truncate().Padding(0, 8)),
		).Align(fluidui.AlignCenter).Fluid().Padding(4, 0)
	}).Key(func(row branchLotRow) string {
		return strconv.FormatInt(row.Lot.ID, 10)
	}).ID(purchaseBranchLotsID).Height(fluidui.Px(160)).BindVisible(hasLots)

	inner := fluidui.FlexColumn(
		fluidui.NewButton("Compras", fluidui.ButtonProps{
			Variant: fluidui.Ghost,
			Icons:   fluidui.IconSlots{Leading: lucide.ArrowLeft},
			OnClick: m.backToList,
		}).ID(purchaseDetailBackID).AlignSelf(fluidui.AlignStart),
		fluidui.FlexRow(
			fluidui.Text("").BindText(title).FontSize(24).Weight(700),
			fluidui.NewBadge("Recibida", fluidui.Secondary),
		).Align(fluidui.AlignCenter).Gap(10),
		fluidui.Text("La recepción y sus movimientos de kardex quedaron registrados.").FontSize(13).Muted(),
		fluidui.Card(
			fluidui.FlexColumn(
				fluidui.FlexRow(
					detailFieldHalf("Sucursal", branchName),
					detailFieldHalf("Proveedor", supplierName),
				).Wrap().GapXY(10, 20).Align(fluidui.AlignStart),
				fluidui.FlexRow(
					detailFieldHalf("Comprobante", number),
					detailFieldHalf("Fecha de recepción", receivedAt),
				).Wrap().GapXY(10, 20).Align(fluidui.AlignStart),
				fluidui.FlexRow(
					detailFieldHalf("Total", total),
					detailFieldHalf("Nota", note),
				).Wrap().GapXY(10, 20).Align(fluidui.AlignStart),
			).Gap(11).Fluid(),
		).Padding(16).Fluid(),
		fluidui.Text("ÍTEMS RECIBIDOS").FontSize(11).Weight(700).Muted(),
		fluidui.FlexColumn(
			responsiveRow("receipt-item-header",
				receiptItemColumns.product.header("PRODUCTO", fluidui.TextAlignStart),
				receiptItemColumns.lot.header("LOTE", fluidui.TextAlignStart),
				receiptItemColumns.expires.header("VENCIMIENTO", fluidui.TextAlignStart),
				receiptItemColumns.quantity.header("CANTIDAD", fluidui.TextAlignEnd),
				receiptItemColumns.cost.header("COSTO UNIT.", fluidui.TextAlignEnd),
				receiptItemColumns.subtotal.header("SUBTOTAL", fluidui.TextAlignEnd),
			).Gap(8).Align(fluidui.AlignCenter).Padding(4, 8),
			fluidui.NewSeparator(),
			items,
		).Gap(4).Fluid(),
		fluidui.Text("LOTES DE LA SUCURSAL").FontSize(11).Weight(700).Muted(),
		fluidui.FlexColumn(
			responsiveRow("branch-lot-header",
				branchLotColumns.product.header("PRODUCTO", fluidui.TextAlignStart),
				branchLotColumns.lot.header("LOTE", fluidui.TextAlignStart),
				branchLotColumns.expires.header("VENCIMIENTO", fluidui.TextAlignStart),
				branchLotColumns.status.header("ESTADO", fluidui.TextAlignStart),
				branchLotColumns.stock.header("STOCK", fluidui.TextAlignEnd),
			).Gap(8).Align(fluidui.AlignCenter).Padding(4, 8),
			fluidui.NewSeparator(),
			branchLots,
			fluidui.Text("No hay lotes registrados en esta sucursal.").FontSize(12).Muted().
				BindVisible(noLots).Padding(8, 0),
		).Gap(4).Fluid(),
	).Gap(14).Fluid().MaxWidth(fluidui.Px(1080))

	return scrollableFormPage(inner, 24, 20)
}
