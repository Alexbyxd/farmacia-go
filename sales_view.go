package main

import (
	"errors"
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
	ventasTabsID       = "ventas-tabs"
	ventasTabSale      = "sale"
	ventasTabCash      = "cash"
	ventasTabCustomers = "customers"

	saleEditPage    = "edit"
	saleReceiptPage = "receipt"

	saleBranchFieldID    = "sale-branch-field"
	salePOSFieldID       = "sale-pos-field"
	saleOpenAmountID     = "sale-open-amount"
	saleOpenSessionID    = "sale-open-session"
	saleSearchFieldID    = "sale-product-search"
	saleProductListID    = "sale-product-list"
	saleAddProductID     = "sale-add-product"
	saleCartListID       = "sale-cart-list"
	saleLineQtyID        = "sale-line-qty"
	saleLineRemoveID     = "sale-line-remove"
	saleDocTypeID        = "sale-doc-type"
	saleCustomerID       = "sale-customer"
	salePrescriptionID   = "sale-prescription-field"
	saleCoveragePolicyID = "sale-coverage-policy-field"
	saleCoverageAuthID   = "sale-coverage-auth-field"
	salePaymentsListID   = "sale-payments-list"
	salePaymentMethodID  = "sale-payment-method"
	salePaymentAmountID  = "sale-payment-amount"
	salePaymentRefID     = "sale-payment-ref"
	salePaymentRemoveID  = "sale-payment-remove"
	saleAddPaymentID     = "sale-add-payment"
	saleSaveID           = "sale-save"
	saleClearID          = "sale-clear"

	saleReceiptNewID      = "sale-receipt-new"
	saleReceiptReturnID   = "sale-receipt-return"
	saleReceiptVoidID     = "sale-receipt-void"
	saleReceiptLinesID    = "sale-receipt-lines"
	saleReceiptPaymentsID = "sale-receipt-payments"

	saleReturnDialogID  = "sale-return-dialog"
	saleReturnConfirmID = "sale-return-confirm"
	saleReturnCancelID  = "sale-return-cancel"
	saleReturnLinesID   = "sale-return-lines"
	saleReturnRestockID = "sale-return-restock"
	saleReturnReasonID  = "sale-return-reason"

	saleVoidDialogID  = "sale-void-dialog"
	saleVoidConfirmID = "sale-void-confirm"
	saleVoidCancelID  = "sale-void-cancel"
)

var saleReceiptColumns = struct {
	product, lot, quantity, price, subtotal tableColumn
}{
	product:  tableColumn{ID: "sale-receipt-col-product", Basis: 220, Min: 140, Grow: true},
	lot:      tableColumn{ID: "sale-receipt-col-lot", Basis: 220, Min: 110},
	quantity: tableColumn{ID: "sale-receipt-col-quantity", Basis: 70, Min: 55},
	price:    tableColumn{ID: "sale-receipt-col-price", Basis: 110, Min: 85},
	subtotal: tableColumn{ID: "sale-receipt-col-subtotal", Basis: 120, Min: 90},
}

// ventasModel groups the three Ventas tabs: sale, cash and customers.
type ventasModel struct {
	tab       *fluidui.Property[string]
	sale      *salesModel
	cash      *cashModel
	customers *customersModel
}

func newVentasModel(store *storage.Store, products *productsModel) *ventasModel {
	return &ventasModel{
		tab:       fluidui.NewProperty(ventasTabSale),
		sale:      newSalesModel(store, products),
		cash:      newCashModel(store, products),
		customers: newCustomersModel(store, products),
	}
}

func (m *ventasModel) showSaleTab() {
	m.tab.Set(ventasTabSale)
}

// saleHeaderForm is the editable header of a sale.
type saleHeaderForm struct {
	DocType             string
	CustomerID          string
	PrescriptionID      string
	PolicyID            string
	AuthorizationNumber string
}

// saleLineForm is one requested product and quantity in the cart. Storage
// turns it into one line per FEFO-allocated lot.
type saleLineForm struct {
	ProductID string
	Quantity  string
}

type saleLineDraft struct {
	ID   int64
	form *fluidui.Property[saleLineForm]
}

type salePaymentForm struct {
	Method    string
	Amount    string
	Reference string
}

type salePaymentDraft struct {
	ID   int64
	form *fluidui.Property[salePaymentForm]
}

type saleProductRow struct {
	Product       farmacia.Product
	PriceCents    int64
	Stock         int
	CategoryLabel string
	Warning       string
}

type saleCartRow struct {
	ID             int64
	Product        farmacia.Product
	Name           string
	Code           string
	CategoryLabel  string
	Warning        string
	Quantity       int
	UnitPriceCents int64
	SubtotalCents  int64
	LotsLabel      string
	StockIssue     bool
	draft          *saleLineDraft
}

type saleReceiptRow struct {
	Line        farmacia.SaleLine
	ProductName string
	LotLabel    string
	Warning     string
}

type saleReturnDraft struct {
	SaleLineID  int64
	ProductName string
	LotLabel    string
	MaxQuantity int
	form        *fluidui.Property[string]
}

// salesModel holds the sale editor and the numbered receipt.
type salesModel struct {
	store    *storage.Store
	products *productsModel
	data     *fluidui.Property[catalogData]

	branch *fluidui.Property[string]
	pos    *fluidui.Property[string]

	hasPOS         *fluidui.Property[bool]
	posName        *fluidui.Property[string]
	hasOpenSession *fluidui.Property[bool]
	openSession    *fluidui.Property[farmacia.CashSession]

	search     *fluidui.Property[string]
	pickerRows *fluidui.Property[[]saleProductRow]

	mode       *fluidui.Property[string]
	lines      *fluidui.Property[[]*saleLineDraft]
	cartRows   *fluidui.Property[[]saleCartRow]
	cartEmpty  *fluidui.Property[bool]
	totalCents *fluidui.Property[int64]
	totalText  *fluidui.Property[string]

	header        *fluidui.Property[saleHeaderForm]
	payments      *fluidui.Property[[]*salePaymentDraft]
	paidText      *fluidui.Property[string]
	remainingText *fluidui.Property[string]
	openAmount    *fluidui.Property[string]

	prescriptionRequired *fluidui.Property[bool]
	prescriptionHint     *fluidui.Property[string]
	prescriptionOptions  *fluidui.Property[[]fluidui.SelectOption]
	coverageAvailable    *fluidui.Property[bool]
	coverageApplied      *fluidui.Property[bool]
	policyOptions        *fluidui.Property[[]fluidui.SelectOption]
	coveredText          *fluidui.Property[string]
	copayText            *fluidui.Property[string]
	dueCents             *fluidui.Property[int64]
	dueText              *fluidui.Property[string]

	receipt         *fluidui.Property[farmacia.Sale]
	receiptRows     *fluidui.Property[[]saleReceiptRow]
	receiptPayments *fluidui.Property[[]farmacia.Payment]
	receiptNotice   *fluidui.Property[string]

	returnOpen    *fluidui.Property[bool]
	returnLines   *fluidui.Property[[]*saleReturnDraft]
	returnRestock *fluidui.Property[bool]
	returnReason  *fluidui.Property[string]
	voidOpen      *fluidui.Property[bool]

	nextLineID    int64
	nextPaymentID int64
}

func newSalesModel(store *storage.Store, products *productsModel) *salesModel {
	m := &salesModel{
		store:                store,
		products:             products,
		data:                 products.data,
		branch:               fluidui.NewProperty(""),
		pos:                  fluidui.NewProperty(""),
		hasPOS:               fluidui.NewProperty(false),
		posName:              fluidui.NewProperty(""),
		hasOpenSession:       fluidui.NewProperty(false),
		openSession:          fluidui.NewProperty(farmacia.CashSession{}),
		search:               fluidui.NewProperty(""),
		pickerRows:           fluidui.NewProperty([]saleProductRow{}),
		mode:                 fluidui.NewProperty(saleEditPage),
		lines:                fluidui.NewProperty([]*saleLineDraft{}),
		cartRows:             fluidui.NewProperty([]saleCartRow{}),
		cartEmpty:            fluidui.NewProperty(true),
		totalCents:           fluidui.NewProperty(int64(0)),
		totalText:            fluidui.NewProperty(formatPesos(0)),
		header:               fluidui.NewProperty(saleHeaderForm{DocType: string(farmacia.DocRecibo), CustomerID: "0"}),
		payments:             fluidui.NewProperty([]*salePaymentDraft{}),
		paidText:             fluidui.NewProperty("Pagado: " + formatPesos(0)),
		remainingText:        fluidui.NewProperty("Falta: " + formatPesos(0)),
		openAmount:           fluidui.NewProperty(""),
		prescriptionRequired: fluidui.NewProperty(false),
		prescriptionHint:     fluidui.NewProperty(""),
		prescriptionOptions:  fluidui.NewProperty([]fluidui.SelectOption{}),
		coverageAvailable:    fluidui.NewProperty(false),
		coverageApplied:      fluidui.NewProperty(false),
		policyOptions:        fluidui.NewProperty([]fluidui.SelectOption{}),
		coveredText:          fluidui.NewProperty(formatPesos(0)),
		copayText:            fluidui.NewProperty(formatPesos(0)),
		dueCents:             fluidui.NewProperty(int64(0)),
		dueText:              fluidui.NewProperty(formatPesos(0)),
		receipt:              fluidui.NewProperty(farmacia.Sale{}),
		receiptRows:          fluidui.NewProperty([]saleReceiptRow{}),
		receiptPayments:      fluidui.NewProperty([]farmacia.Payment{}),
		receiptNotice:        fluidui.NewProperty(""),
		returnOpen:           fluidui.NewProperty(false),
		returnLines:          fluidui.NewProperty([]*saleReturnDraft{}),
		returnRestock:        fluidui.NewProperty(true),
		returnReason:         fluidui.NewProperty(""),
		voidOpen:             fluidui.NewProperty(false),
	}
	m.data.Watch(func(catalogData) {
		m.ensureSelection()
		m.refreshPicker()
		m.refreshSession()
		m.refreshCart()
		m.refreshReceipt()
	})
	m.branch.Watch(func(string) {
		m.ensurePOS()
		m.refreshPicker()
		m.refreshSession()
		m.refreshCart()
	})
	m.pos.Watch(func(string) { m.refreshSession() })
	m.search.Watch(func(string) { m.refreshPicker() })
	m.lines.Watch(func([]*saleLineDraft) { m.refreshCart() })
	m.header.Watch(func(saleHeaderForm) { m.refreshSaleContext() })
	m.payments.Watch(func([]*salePaymentDraft) { m.refreshPayments() })
	m.ensureSelection()
	m.refreshPicker()
	m.refreshSession()
	m.resetEditor()
	m.refreshReceipt()
	return m
}

func (m *salesModel) newPaymentDraft(method, amount, reference string) *salePaymentDraft {
	m.nextPaymentID++
	form := fluidui.NewProperty(salePaymentForm{Method: method, Amount: amount, Reference: reference})
	form.Watch(func(salePaymentForm) { m.refreshPayments() })
	return &salePaymentDraft{ID: m.nextPaymentID, form: form}
}

func (m *salesModel) newLineDraft(productID, quantity string) *saleLineDraft {
	m.nextLineID++
	form := fluidui.NewProperty(saleLineForm{ProductID: productID, Quantity: quantity})
	form.Watch(func(saleLineForm) { m.refreshCart() })
	return &saleLineDraft{ID: m.nextLineID, form: form}
}

func (m *salesModel) ensureSelection() {
	data := m.data.Get()
	branchID := parseBranchID(m.branch.Get())
	if !hasBranch(data.Branches, branchID) {
		if len(data.Branches) > 0 {
			m.branch.Set(strconv.FormatInt(data.Branches[0].ID, 10))
		} else {
			m.branch.Set("0")
		}
	}
	m.ensurePOS()
}

func (m *salesModel) ensurePOS() {
	data := m.data.Get()
	branchID := parseBranchID(m.branch.Get())
	posID := parseBranchID(m.pos.Get())
	if hasPointOfSale(data.PointsOfSale, branchID, posID) {
		return
	}
	points := pointsOfSaleForBranch(data.PointsOfSale, branchID)
	if len(points) > 0 {
		m.pos.Set(strconv.FormatInt(points[0].ID, 10))
	} else {
		m.pos.Set("0")
	}
}

func (m *salesModel) refreshSession() {
	data := m.data.Get()
	branchID := parseBranchID(m.branch.Get())
	posID := parseBranchID(m.pos.Get())
	hasPOS := hasPointOfSale(data.PointsOfSale, branchID, posID)
	m.hasPOS.Set(hasPOS)
	name := ""
	for _, point := range data.PointsOfSale {
		if point.ID == posID {
			name = point.Name
			break
		}
	}
	m.posName.Set(name)
	session, ok := findOpenSession(data.CashSessions, posID)
	if hasPOS && ok {
		m.openSession.Set(session)
		m.hasOpenSession.Set(true)
		return
	}
	m.openSession.Set(farmacia.CashSession{})
	m.hasOpenSession.Set(false)
}

func (m *salesModel) refreshPicker() {
	data := m.data.Get()
	branchID := parseBranchID(m.branch.Get())
	rows := buildProductRows(data.Products, data.Lots, data.Prices, time.Now(), branchID)
	query := strings.ToLower(strings.TrimSpace(m.search.Get()))
	out := make([]saleProductRow, 0, len(rows))
	for _, row := range rows {
		if query != "" {
			haystack := strings.ToLower(strings.Join([]string{
				row.Product.Code, row.Product.Name, row.Product.GenericName,
			}, " "))
			if !strings.Contains(haystack, query) {
				continue
			}
		}
		out = append(out, saleProductRow{
			Product:       row.Product,
			PriceCents:    row.PriceCents,
			Stock:         row.Stock,
			CategoryLabel: dispenseCategoryLabel(row.Product.DispenseCategory),
			Warning:       dispenseSaleWarning(row.Product.DispenseCategory),
		})
		if len(out) == 30 {
			break
		}
	}
	m.pickerRows.Set(out)
}

func (m *salesModel) refreshCart() {
	data := m.data.Get()
	branchID := parseBranchID(m.branch.Get())
	drafts := m.lines.Get()
	products := productIndex(data.Products)
	prices := currentPrices(data.Prices)
	lotBatches := make(map[int64]string, len(data.Lots))
	working := make([]farmacia.Lot, len(data.Lots))
	copy(working, data.Lots)
	for _, lot := range data.Lots {
		lotBatches[lot.ID] = lot.BatchNumber
	}

	rows := make([]saleCartRow, 0, len(drafts))
	var total int64
	for _, draft := range drafts {
		form := draft.form.Get()
		productID := parseBranchID(form.ProductID)
		product, ok := products[productID]
		row := saleCartRow{
			ID:            draft.ID,
			Product:       product,
			Name:          product.Name,
			Code:          product.Code,
			CategoryLabel: dispenseCategoryLabel(product.DispenseCategory),
			Warning:       dispenseSaleWarning(product.DispenseCategory),
			draft:         draft,
		}
		if !ok {
			row.Name = "Producto no encontrado"
		}
		qty, err := strconv.Atoi(strings.TrimSpace(form.Quantity))
		if err != nil || qty <= 0 {
			row.Quantity = 0
			row.LotsLabel = "Ingresá una cantidad mayor a 0."
			rows = append(rows, row)
			continue
		}
		row.Quantity = qty
		row.UnitPriceCents = prices[productID]
		if ok {
			allocations, err := farmacia.AllocateFEFO(working, productID, branchID, qty, time.Now())
			if err != nil {
				row.StockIssue = true
				row.LotsLabel = "Sin stock suficiente en la sucursal."
			} else {
				labels := make([]string, 0, len(allocations))
				for _, allocation := range allocations {
					batch := lotBatches[allocation.LotID]
					if batch == "" {
						batch = "Lote #" + strconv.FormatInt(allocation.LotID, 10)
					}
					labels = append(labels, fmt.Sprintf("%s ×%d", batch, allocation.Quantity))
					for i := range working {
						if working[i].ID == allocation.LotID {
							working[i].QuantityOnHand -= allocation.Quantity
							break
						}
					}
				}
				row.LotsLabel = strings.Join(labels, " · ")
			}
			row.SubtotalCents = row.UnitPriceCents * int64(qty)
			total += row.SubtotalCents
		}
		rows = append(rows, row)
	}

	m.cartRows.Set(rows)
	m.cartEmpty.Set(len(rows) == 0)
	m.totalCents.Set(total)
	m.totalText.Set(formatPesos(total))
	m.refreshSaleContext()
}

// saleRequirement summarizes the prescription rules for the products in the
// cart: whether a prescription is required and which kinds satisfy it.
type saleRequirement struct {
	Required bool
	Kinds    []farmacia.PrescriptionKind
	AnyKind  bool
}

func analyzeSaleRequirements(categories []farmacia.DispenseCategory) (saleRequirement, error) {
	var req saleRequirement
	for _, category := range categories {
		rule, err := farmacia.DispenseRule(category)
		if err != nil {
			return saleRequirement{}, err
		}
		if !rule.Required {
			continue
		}
		req.Required = true
		if rule.Kind == "" {
			req.AnyKind = true
			continue
		}
		present := false
		for _, kind := range req.Kinds {
			if kind == rule.Kind {
				present = true
				break
			}
		}
		if !present {
			req.Kinds = append(req.Kinds, rule.Kind)
		}
	}
	return req, nil
}

func prescriptionRequirementMessage(req saleRequirement) string {
	switch len(req.Kinds) {
	case 1:
		switch req.Kinds[0] {
		case farmacia.PrescriptionArchivada:
			return "Esta venta requiere receta archivada (psicotrópico)."
		case farmacia.PrescriptionValorada:
			return "Esta venta requiere receta valorada (estupefaciente)."
		default:
			return "Esta venta requiere receta médica."
		}
	case 2, 3:
		return "La venta mezcla productos que requieren recetas de distinto tipo."
	default:
		if req.AnyKind {
			return "Esta venta requiere receta médica."
		}
		return "Esta venta requiere una receta."
	}
}

func prescriptionMatchesRequirement(p farmacia.Prescription, req saleRequirement) bool {
	if !p.Kind.Valid() {
		return false
	}
	if len(req.Kinds) == 0 {
		return req.AnyKind
	}
	for _, kind := range req.Kinds {
		if p.Kind != kind {
			return false
		}
	}
	return true
}

func availablePrescriptions(all []farmacia.Prescription, customerID int64, req saleRequirement, at time.Time) []farmacia.Prescription {
	out := make([]farmacia.Prescription, 0)
	if !req.Required {
		return out
	}
	for _, p := range all {
		if p.CustomerID != customerID {
			continue
		}
		if !p.ValidOn(at) {
			continue
		}
		if !prescriptionMatchesRequirement(p, req) {
			continue
		}
		out = append(out, p)
	}
	return out
}

func validPoliciesForCustomer(all []farmacia.PatientPolicy, customerID int64, at time.Time) []farmacia.PatientPolicy {
	out := make([]farmacia.PatientPolicy, 0)
	if customerID <= 0 {
		return out
	}
	for _, policy := range all {
		if policy.CustomerID != customerID || !policy.ValidOn(at) {
			continue
		}
		out = append(out, policy)
	}
	return out
}

func findPrescription(all []farmacia.Prescription, id int64) (farmacia.Prescription, bool) {
	for _, p := range all {
		if p.ID == id {
			return p, true
		}
	}
	return farmacia.Prescription{}, false
}

func findPolicy(all []farmacia.PatientPolicy, id int64) (farmacia.PatientPolicy, bool) {
	for _, policy := range all {
		if policy.ID == id {
			return policy, true
		}
	}
	return farmacia.PatientPolicy{}, false
}

func insurerNameByID(insurers []farmacia.Insurer, id int64) string {
	for _, insurer := range insurers {
		if insurer.ID == id {
			return insurer.Name
		}
	}
	return fmt.Sprintf("Aseguradora #%d", id)
}

func (m *salesModel) refreshSaleContext() {
	data := m.data.Get()
	h := m.header.Get()
	now := time.Now().UTC()
	customerID := parseBranchID(h.CustomerID)

	categories := make([]farmacia.DispenseCategory, 0)
	for _, row := range m.cartRows.Get() {
		if row.Product.ID > 0 {
			categories = append(categories, row.Product.DispenseCategory)
		}
	}
	req, err := analyzeSaleRequirements(categories)
	if err != nil {
		req.Required = true
	}
	m.prescriptionRequired.Set(req.Required)
	if req.Required {
		m.prescriptionHint.Set(prescriptionRequirementMessage(req) + " Elegí una receta vigente del paciente.")
	} else {
		m.prescriptionHint.Set("")
	}

	available := availablePrescriptions(data.Prescriptions, customerID, req, now)
	prescriptionOptions := []fluidui.SelectOption{{Value: "0", Label: "Sin receta"}}
	for _, p := range available {
		label := fmt.Sprintf("Receta #%d · %s", p.ID, prescriptionKindLabel(p.Kind))
		if strings.TrimSpace(p.RecetarioNumber) != "" {
			label += " · " + strings.TrimSpace(p.RecetarioNumber)
		}
		label += " · vence " + dateFieldLabel(p.ValidUntil)
		prescriptionOptions = append(prescriptionOptions, fluidui.SelectOption{
			Value: strconv.FormatInt(p.ID, 10), Label: label,
		})
	}
	m.prescriptionOptions.Set(prescriptionOptions)

	policies := validPoliciesForCustomer(data.PatientPolicies, customerID, now)
	m.coverageAvailable.Set(len(policies) > 0)
	policyOptions := []fluidui.SelectOption{{Value: "0", Label: "Sin cobertura"}}
	for _, policy := range policies {
		label := fmt.Sprintf("%s · %d%%", insurerNameByID(data.Insurers, policy.InsurerID), policy.CoveragePercent)
		if affiliate := strings.TrimSpace(policy.AffiliateNumber); affiliate != "" {
			label += " · " + affiliate
		}
		if !policy.ValidTo.IsZero() {
			label += " · hasta " + dateFieldLabel(policy.ValidTo)
		}
		policyOptions = append(policyOptions, fluidui.SelectOption{
			Value: strconv.FormatInt(policy.ID, 10), Label: label,
		})
	}
	m.policyOptions.Set(policyOptions)
	policyID := parseBranchID(h.PolicyID)

	total := m.totalCents.Get()
	due := total
	if policyID > 0 {
		if policy, ok := findPolicy(data.PatientPolicies, policyID); ok && policy.CustomerID == customerID && policy.ValidOn(now) {
			covered, copay, err := farmacia.CoverageSplit(total, policy.CoveragePercent)
			if err != nil {
				covered, copay = 0, total
			}
			due = copay
			m.coverageApplied.Set(true)
			m.coveredText.Set(formatPesos(covered))
			m.copayText.Set(formatPesos(copay))
		} else {
			m.coverageApplied.Set(false)
			m.coveredText.Set(formatPesos(0))
			m.copayText.Set(formatPesos(total))
		}
	} else {
		m.coverageApplied.Set(false)
		m.coveredText.Set(formatPesos(0))
		m.copayText.Set(formatPesos(total))
	}
	m.dueCents.Set(due)
	m.dueText.Set(formatPesos(due))
	m.refreshPayments()
}

func (m *salesModel) refreshPayments() {
	var paid int64
	for _, draft := range m.payments.Get() {
		text := strings.TrimSpace(draft.form.Get().Amount)
		if text == "" {
			continue
		}
		cents, err := parsePesosToCents(text)
		if err == nil && cents > 0 {
			paid += cents
		}
	}
	total := m.dueCents.Get()
	m.paidText.Set("Pagado: " + formatPesos(paid))
	remaining := total - paid
	switch {
	case remaining > 0:
		m.remainingText.Set("Falta: " + formatPesos(remaining))
	case remaining < 0:
		m.remainingText.Set("Sobra: " + formatPesos(-remaining))
	default:
		m.remainingText.Set("Pago completo")
	}
}

func (m *salesModel) addProduct(product farmacia.Product) {
	m.lines.Update(func(lines []*saleLineDraft) []*saleLineDraft {
		return append(lines, m.newLineDraft(strconv.FormatInt(product.ID, 10), "1"))
	})
}

func (m *salesModel) removeLine(id int64) {
	m.lines.Update(func(lines []*saleLineDraft) []*saleLineDraft {
		out := make([]*saleLineDraft, 0, len(lines))
		for _, line := range lines {
			if line.ID != id {
				out = append(out, line)
			}
		}
		return out
	})
}

func (m *salesModel) addPayment() {
	m.payments.Update(func(payments []*salePaymentDraft) []*salePaymentDraft {
		return append(payments, m.newPaymentDraft(string(farmacia.PaymentCash), "", ""))
	})
}

func (m *salesModel) removePayment(id int64) {
	m.payments.Update(func(payments []*salePaymentDraft) []*salePaymentDraft {
		out := make([]*salePaymentDraft, 0, len(payments))
		for _, payment := range payments {
			if payment.ID != id {
				out = append(out, payment)
			}
		}
		return out
	})
}

func (m *salesModel) resetEditor() {
	m.lines.Set([]*saleLineDraft{})
	m.payments.Set([]*salePaymentDraft{m.newPaymentDraft(string(farmacia.PaymentCash), "", "")})
	m.header.Set(saleHeaderForm{DocType: string(farmacia.DocRecibo), CustomerID: "0"})
	m.search.Set("")
	m.openAmount.Set("")
	m.receiptNotice.Set("")
	m.refreshCart()
}

func (m *salesModel) startNewSale() {
	m.resetEditor()
	m.receipt.Set(farmacia.Sale{})
	m.refreshReceipt()
	m.mode.Set(saleEditPage)
}

func (m *salesModel) openSaleSession() error {
	posID := parseBranchID(m.pos.Get())
	if posID <= 0 {
		return errors.New(userMessage(farmacia.ErrPointOfSaleRequired))
	}
	opening, err := parseOpenAmount(m.openAmount.Get())
	if err != nil {
		return err
	}
	if opening < 0 {
		return errors.New(userMessage(farmacia.ErrNegativeAmount))
	}
	if _, err := m.store.OpenCashSession(farmacia.CashSession{
		PointOfSaleID: posID,
		OpenedAt:      time.Now().UTC(),
		OpeningCents:  opening,
	}); err != nil {
		return errors.New(userMessage(err))
	}
	if err := reloadCatalog(m.store, m.products); err != nil {
		return errors.New(userMessage(err))
	}
	m.openAmount.Set("")
	return nil
}

func (m *salesModel) saveSale(h saleHeaderForm) error {
	data := m.data.Get()
	branchID := parseBranchID(m.branch.Get())
	if branchID <= 0 {
		return errors.New(userMessage(farmacia.ErrBranchRequired))
	}
	posID := parseBranchID(m.pos.Get())
	if posID <= 0 {
		return errors.New(userMessage(farmacia.ErrPointOfSaleRequired))
	}
	session, ok := findOpenSession(data.CashSessions, posID)
	if !ok {
		return errors.New(userMessage(farmacia.ErrCashSessionRequired))
	}
	docType := farmacia.DocType(strings.TrimSpace(h.DocType))
	if docType == "" {
		docType = farmacia.DocRecibo
	}
	if !docType.Valid() {
		return errors.New(userMessage(farmacia.ErrInvalidSaleDocType))
	}
	var customerID int64
	if trimmed := strings.TrimSpace(h.CustomerID); trimmed != "" && trimmed != "0" {
		parsed, err := strconv.ParseInt(trimmed, 10, 64)
		if err != nil || parsed <= 0 {
			return errors.New("Elegí un cliente válido.")
		}
		customerID = parsed
	}

	drafts := m.lines.Get()
	if len(drafts) == 0 {
		return errors.New(userMessage(farmacia.ErrNoLines))
	}
	products := productIndex(data.Products)
	prices := currentPrices(data.Prices)
	lines := make([]farmacia.SaleLine, 0, len(drafts))
	for i, draft := range drafts {
		form := draft.form.Get()
		productID := parseBranchID(form.ProductID)
		if productID <= 0 {
			return errors.New(userMessage(farmacia.ErrProductRequired))
		}
		if _, ok := products[productID]; !ok {
			return fmt.Errorf("El producto de la línea %d ya no existe.", i+1)
		}
		qty, err := strconv.Atoi(strings.TrimSpace(form.Quantity))
		if err != nil {
			return fmt.Errorf("Cantidad inválida en la línea %d: usá un número entero.", i+1)
		}
		if qty <= 0 {
			return errors.New(userMessage(farmacia.ErrQuantityNotPositive))
		}
		lines = append(lines, farmacia.SaleLine{
			ProductID:      productID,
			Quantity:       qty,
			UnitPriceCents: prices[productID],
		})
	}

	now := time.Now().UTC()
	categories := make([]farmacia.DispenseCategory, 0, len(lines))
	for _, line := range lines {
		if product, ok := products[line.ProductID]; ok {
			categories = append(categories, product.DispenseCategory)
		}
	}
	req, err := analyzeSaleRequirements(categories)
	if err != nil {
		return errors.New(userMessage(err))
	}
	var prescriptionID int64
	if req.Required {
		selectedID := parseBranchID(h.PrescriptionID)
		if selectedID <= 0 {
			return errors.New(prescriptionRequirementMessage(req))
		}
		prescription, ok := findPrescription(data.Prescriptions, selectedID)
		if !ok {
			return errors.New("La receta elegida ya no existe.")
		}
		if prescription.CustomerID != customerID {
			return errors.New("La receta elegida no pertenece al cliente de la venta.")
		}
		for _, category := range categories {
			rule, err := farmacia.DispenseRule(category)
			if err != nil {
				return errors.New(userMessage(err))
			}
			if !rule.Required {
				continue
			}
			if _, err := farmacia.ValidateDispense(category, &prescription, now); err != nil {
				return errors.New(userMessage(err))
			}
		}
		prescriptionID = prescription.ID
	}

	var coverage *farmacia.SaleCoverage
	if policyID := parseBranchID(h.PolicyID); policyID > 0 {
		if customerID <= 0 {
			return errors.New("Elegí el cliente de la venta para aplicar la cobertura.")
		}
		policy, ok := findPolicy(data.PatientPolicies, policyID)
		if !ok {
			return errors.New("La póliza elegida ya no existe.")
		}
		if policy.CustomerID != customerID {
			return errors.New(userMessage(storage.ErrPolicyCustomerMismatch))
		}
		if !policy.ValidOn(now) {
			return errors.New(userMessage(farmacia.ErrPolicyNotValid))
		}
		coverage = &farmacia.SaleCoverage{
			PolicyID:            policy.ID,
			AuthorizationNumber: strings.TrimSpace(h.AuthorizationNumber),
		}
	}

	paymentDrafts := m.payments.Get()
	if len(paymentDrafts) == 0 {
		return errors.New(userMessage(farmacia.ErrNoPayments))
	}
	payments := make([]farmacia.Payment, 0, len(paymentDrafts))
	for i, draft := range paymentDrafts {
		form := draft.form.Get()
		method := farmacia.PaymentMethod(strings.TrimSpace(form.Method))
		if !salePaymentMethodValid(method) {
			return errors.New(userMessage(farmacia.ErrInvalidPaymentMethod))
		}
		amountText := strings.TrimSpace(form.Amount)
		if amountText == "" {
			return fmt.Errorf("Ingresá el importe del pago %d.", i+1)
		}
		amount, err := parsePesosToCents(amountText)
		if err != nil {
			return fmt.Errorf("Importe inválido en el pago %d.", i+1)
		}
		if amount <= 0 {
			return errors.New(userMessage(farmacia.ErrInvalidAmount))
		}
		payments = append(payments, farmacia.Payment{
			Method:      method,
			AmountCents: amount,
			Reference:   strings.TrimSpace(form.Reference),
		})
	}

	saved, err := m.store.Sell(farmacia.Sale{
		BranchID:       branchID,
		PointOfSaleID:  posID,
		CashSessionID:  session.ID,
		CustomerID:     customerID,
		SoldAt:         now,
		DocType:        docType,
		Lines:          lines,
		Payments:       payments,
		PrescriptionID: prescriptionID,
		Coverage:       coverage,
	})
	if err != nil {
		return errors.New(userMessage(err))
	}
	if err := reloadCatalog(m.store, m.products); err != nil {
		return errors.New(userMessage(err))
	}
	m.resetEditor()
	m.showReceipt(saved)
	return nil
}

func (m *salesModel) showReceipt(sale farmacia.Sale) {
	m.receipt.Set(sale)
	m.mode.Set(saleReceiptPage)
	m.refreshReceipt()
}

func (m *salesModel) refreshReceipt() {
	sale := m.receipt.Get()
	if sale.ID == 0 {
		m.receiptRows.Set([]saleReceiptRow{})
		m.receiptPayments.Set([]farmacia.Payment{})
		return
	}
	data := m.data.Get()
	products := productIndex(data.Products)
	lotByID := make(map[int64]farmacia.Lot, len(data.Lots))
	for _, lot := range data.Lots {
		lotByID[lot.ID] = lot
	}
	rows := make([]saleReceiptRow, 0, len(sale.Lines))
	for _, line := range sale.Lines {
		product := products[line.ProductID]
		name := strings.TrimSpace(product.Name)
		if name == "" {
			name = fmt.Sprintf("Producto #%d", line.ProductID)
		}
		lot := lotByID[line.LotID]
		lotLabel := fmt.Sprintf("Lote #%d", line.LotID)
		if strings.TrimSpace(lot.BatchNumber) != "" {
			lotLabel = lot.BatchNumber + " · " + lotExpiryLabel(lot.ExpiresOn)
		}
		rows = append(rows, saleReceiptRow{
			Line:        line,
			ProductName: name,
			LotLabel:    lotLabel,
			Warning:     dispenseSaleWarning(product.DispenseCategory),
		})
	}
	m.receiptRows.Set(rows)
	m.receiptPayments.Set(sale.Payments)
}

func (m *salesModel) openReturn() {
	sale := m.receipt.Get()
	if sale.ID == 0 || sale.Status != farmacia.SaleCompleted {
		return
	}
	data := m.data.Get()
	products := productIndex(data.Products)
	lotByID := make(map[int64]farmacia.Lot, len(data.Lots))
	for _, lot := range data.Lots {
		lotByID[lot.ID] = lot
	}
	drafts := make([]*saleReturnDraft, 0, len(sale.Lines))
	for _, line := range sale.Lines {
		product := products[line.ProductID]
		name := strings.TrimSpace(product.Name)
		if name == "" {
			name = fmt.Sprintf("Producto #%d", line.ProductID)
		}
		lotLabel := fmt.Sprintf("Lote #%d", line.LotID)
		if lot, ok := lotByID[line.LotID]; ok && strings.TrimSpace(lot.BatchNumber) != "" {
			lotLabel = lot.BatchNumber
		}
		drafts = append(drafts, &saleReturnDraft{
			SaleLineID:  line.ID,
			ProductName: name,
			LotLabel:    lotLabel,
			MaxQuantity: line.Quantity,
			form:        fluidui.NewProperty(""),
		})
	}
	m.returnLines.Set(drafts)
	m.returnRestock.Set(true)
	m.returnReason.Set("")
	m.returnOpen.Set(true)
}

func (m *salesModel) submitReturn() error {
	sale := m.receipt.Get()
	if sale.ID == 0 {
		return errors.New(userMessage(farmacia.ErrSaleRequired))
	}
	lines := make([]farmacia.SaleReturnLine, 0)
	for i, draft := range m.returnLines.Get() {
		text := strings.TrimSpace(draft.form.Get())
		if text == "" {
			continue
		}
		qty, err := strconv.Atoi(text)
		if err != nil {
			return fmt.Errorf("Cantidad inválida en la línea %d.", i+1)
		}
		if qty < 0 {
			return errors.New(userMessage(farmacia.ErrQuantityNegative))
		}
		if qty == 0 {
			continue
		}
		if qty > draft.MaxQuantity {
			return errors.New(userMessage(farmacia.ErrReturnExceedsSaleLine))
		}
		lines = append(lines, farmacia.SaleReturnLine{SaleLineID: draft.SaleLineID, Quantity: qty})
	}
	if len(lines) == 0 {
		return errors.New(userMessage(farmacia.ErrNoLines))
	}
	ret, err := m.store.SaleReturn(farmacia.SaleReturn{
		SaleID:     sale.ID,
		BranchID:   sale.BranchID,
		ReturnedAt: time.Now().UTC(),
		Reason:     strings.TrimSpace(m.returnReason.Get()),
		Restock:    m.returnRestock.Get(),
		Lines:      lines,
	})
	if err != nil {
		return errors.New(userMessage(err))
	}
	if err := reloadCatalog(m.store, m.products); err != nil {
		return errors.New(userMessage(err))
	}
	destination := "dada de baja"
	if ret.Restock {
		destination = "repuesta a stock"
	}
	m.receiptNotice.Set("Devolución registrada por " + formatPesos(ret.TotalCents) + " (" + destination + ").")
	m.returnOpen.Set(false)
	m.returnLines.Set([]*saleReturnDraft{})
	return nil
}

func (m *salesModel) confirmVoidSale() error {
	sale := m.receipt.Get()
	if sale.ID == 0 {
		return nil
	}
	if err := m.store.VoidSale(sale.ID, 0, time.Now().UTC()); err != nil {
		return errors.New(userMessage(err))
	}
	if err := reloadCatalog(m.store, m.products); err != nil {
		return errors.New(userMessage(err))
	}
	loaded, err := m.store.Sale(sale.ID)
	if err != nil {
		return errors.New(userMessage(err))
	}
	m.voidOpen.Set(false)
	m.receipt.Set(loaded)
	m.refreshReceipt()
	return nil
}

// parseOpenAmount reads the opening float; an empty field means zero.
func parseOpenAmount(text string) (int64, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return 0, nil
	}
	cents, err := parsePesosToCents(trimmed)
	if err != nil {
		return 0, errors.New("Monto de apertura inválido.")
	}
	return cents, nil
}

// parseRequiredAmount reads a cash movement amount.
func parseRequiredAmount(text string) (int64, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return 0, errors.New("Ingresá el importe del movimiento.")
	}
	cents, err := parsePesosToCents(trimmed)
	if err != nil {
		return 0, errors.New("Importe inválido.")
	}
	return cents, nil
}

func hasPointOfSale(all []farmacia.PointOfSale, branchID, posID int64) bool {
	if branchID <= 0 || posID <= 0 {
		return false
	}
	for _, point := range all {
		if point.ID == posID && point.BranchID == branchID && point.IsActive {
			return true
		}
	}
	return false
}

func pointsOfSaleForBranch(all []farmacia.PointOfSale, branchID int64) []farmacia.PointOfSale {
	out := make([]farmacia.PointOfSale, 0)
	for _, point := range all {
		if point.BranchID == branchID && point.IsActive {
			out = append(out, point)
		}
	}
	return out
}

func findOpenSession(sessions []farmacia.CashSession, posID int64) (farmacia.CashSession, bool) {
	var found farmacia.CashSession
	ok := false
	for _, session := range sessions {
		if session.PointOfSaleID == posID && session.Status == farmacia.CashOpen {
			found = session
			ok = true
		}
	}
	return found, ok
}

func productIndex(products []farmacia.Product) map[int64]farmacia.Product {
	index := make(map[int64]farmacia.Product, len(products))
	for _, product := range products {
		index[product.ID] = product
	}
	return index
}

func currentPrices(prices []farmacia.Price) map[int64]int64 {
	byProduct := make(map[int64][]farmacia.Price)
	for _, price := range prices {
		byProduct[price.ProductID] = append(byProduct[price.ProductID], price)
	}
	out := make(map[int64]int64, len(byProduct))
	for productID, history := range byProduct {
		if current, ok := farmacia.CurrentPrice(history); ok {
			out[productID] = current.PriceCents
		}
	}
	return out
}

// dispenseSaleWarning is the visible notice on a sale line for categories that
// will require a prescription in stage 3. Stage 2 still lets them be sold.
func dispenseCategoryPickerLabel(category farmacia.DispenseCategory) string {
	switch category {
	case farmacia.DispenseOTC:
		return "venta libre"
	case farmacia.DispenseReceta:
		return "receta médica"
	case farmacia.DispenseArchivada:
		return "receta archivada"
	case farmacia.DispenseValorada:
		return "receta valorada"
	case farmacia.DispenseRestringido:
		return "restringido"
	default:
		return string(category)
	}
}

func dispenseSaleWarning(category farmacia.DispenseCategory) string {
	switch category {
	case farmacia.DispenseReceta:
		return "Requiere receta médica"
	case farmacia.DispenseArchivada:
		return "Requiere receta archivada (psicotrópico)"
	case farmacia.DispenseValorada:
		return "Requiere receta valorada (estupefaciente)"
	case farmacia.DispenseRestringido:
		return "Requiere receta (expendio restringido)"
	default:
		return ""
	}
}

func salePaymentMethodValid(method farmacia.PaymentMethod) bool {
	switch method {
	case farmacia.PaymentCash, farmacia.PaymentCard, farmacia.PaymentQR, farmacia.PaymentTransfer:
		return true
	}
	return false
}

func paymentMethodOptions() []fluidui.SelectOption {
	return []fluidui.SelectOption{
		{Value: string(farmacia.PaymentCash), Label: "Efectivo"},
		{Value: string(farmacia.PaymentCard), Label: "Tarjeta"},
		{Value: string(farmacia.PaymentQR), Label: "QR"},
		{Value: string(farmacia.PaymentTransfer), Label: "Transferencia"},
	}
}

func paymentMethodLabel(method farmacia.PaymentMethod) string {
	switch method {
	case farmacia.PaymentCash:
		return "Efectivo"
	case farmacia.PaymentCard:
		return "Tarjeta"
	case farmacia.PaymentQR:
		return "QR"
	case farmacia.PaymentTransfer:
		return "Transferencia"
	case farmacia.PaymentCoverage:
		return "Cobertura"
	default:
		return string(method)
	}
}

func saleDocTypeLabel(docType farmacia.DocType) string {
	switch docType {
	case farmacia.DocRecibo:
		return "Recibo"
	case farmacia.DocNota:
		return "Nota de venta"
	default:
		return string(docType)
	}
}

// ventasPage builds the three Ventas tabs inside the main window. A plain
// button tab bar over Pages keeps every panel at full height, which Tabs does
// not grow for horizontal panels.
func ventasPage(m *ventasModel) fluidui.Element {
	tabBar := fluidui.FlexRow(
		ventasTabButton(m.tab, ventasTabSale, "Nueva venta", "ventas-tab-sale"),
		ventasTabButton(m.tab, ventasTabCash, "Caja", "ventas-tab-cash"),
		ventasTabButton(m.tab, ventasTabCustomers, "Clientes", "ventas-tab-customers"),
	).ID(ventasTabsID).Gap(4).Padding(3).Radius(8).
		Background(fluidui.Solid(fluidui.ColorMuted)).Fluid().NoShrink()

	pages := fluidui.Pages(m.tab).
		Page(ventasTabSale, saleTabView(m.sale, func() { m.tab.Set(ventasTabCash) })).
		Page(ventasTabCash, cashTabView(m.cash)).
		Page(ventasTabCustomers, customersTabView(m.customers)).
		Grow(1).MinHeight(fluidui.Px(0))

	return fluidui.FlexColumn(tabBar, pages).
		Gap(10).Fluid().Grow(1).MinHeight(fluidui.Px(0)).Padding(8, 12)
}

func ventasTabButton(tab *fluidui.Property[string], value, label, id string) fluidui.Element {
	button := fluidui.NewButton(label, fluidui.ButtonProps{
		Variant: fluidui.Ghost,
		OnClick: func() { tab.Set(value) },
	}).ID(id).Height(fluidui.Px(32)).Grow(1)
	button.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		t := r.Theme
		b := w.Bounds
		active := tab.Get() == value
		bg := color.NRGBA{}
		fg := t.MutedForeground
		weight := 500
		switch {
		case active:
			bg = t.Card
			fg = t.Foreground
			weight = 600
			if t.Dark {
				bg = t.Secondary
			}
		case s.Hovered && !s.Disabled:
			bg = t.Accent
			fg = t.AccentForeground
		}
		if bg.A != 0 {
			r.Fill(b, 6, bg)
		}
		if s.Focused && !s.Disabled {
			r.Border(b.Inset(-2), 8, 2, t.Ring)
		}
		r.Text(b, w.Text, 12.5, weight, fg, true)
		return true
	}
	return button
}

func saleTabView(m *salesModel, goToCash func()) fluidui.Element {
	branchOptions := fluidui.Computed(m.data, func(data catalogData) []fluidui.SelectOption {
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
	posOptions := fluidui.Computed2(m.data, m.branch, func(data catalogData, branch string) []fluidui.SelectOption {
		branchID := parseBranchID(branch)
		points := pointsOfSaleForBranch(data.PointsOfSale, branchID)
		out := make([]fluidui.SelectOption, 0, len(points))
		for _, point := range points {
			out = append(out, fluidui.SelectOption{
				Value: strconv.FormatInt(point.ID, 10),
				Label: point.Code + " · " + point.Name,
			})
		}
		if len(out) == 0 {
			out = append(out, fluidui.SelectOption{Value: "0", Label: "Sin puntos de venta"})
		}
		return out
	})
	sessionBadge := fluidui.Computed2(m.hasPOS, m.hasOpenSession, func(hasPOS, hasOpen bool) string {
		switch {
		case !hasPOS:
			return "Sin punto de venta"
		case hasOpen:
			return "Turno abierto"
		default:
			return "Sin turno abierto"
		}
	})

	saleFilters := fluidui.FlexRow(
		fluidui.FlexRow(
			fluidui.Text("Sucursal").FontSize(12).Muted().NoShrink(),
			fluidui.Select().ID(saleBranchFieldID).BindOptions(branchOptions).
				BindValue(m.branch).Grow(1).Basis(fluidui.Px(140)).MinWidth(fluidui.Px(110)),
		).Gap(8).Align(fluidui.AlignCenter).Grow(1).Basis(fluidui.Px(260)).MinWidth(fluidui.Px(210)),
		fluidui.FlexRow(
			fluidui.Text("Punto de venta").FontSize(12).Muted().NoShrink(),
			fluidui.Select().ID(salePOSFieldID).BindOptions(posOptions).
				BindValue(m.pos).Grow(1).Basis(fluidui.Px(150)).MinWidth(fluidui.Px(120)),
		).Gap(8).Align(fluidui.AlignCenter).Grow(1).Basis(fluidui.Px(290)).MinWidth(fluidui.Px(230)),
	).Wrap().Gap(8).Align(fluidui.AlignCenter).Grow(1).Basis(fluidui.Px(560)).MinWidth(fluidui.Px(260))

	header := fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Text("Venta").FontSize(24).Weight(700),
			fluidui.Text("").BindText(sessionBadge).FontSize(12).Muted().Truncate(),
		).Gap(2).Grow(1).Basis(fluidui.Px(180)).MinWidth(fluidui.Px(120)),
		saleFilters,
	).Wrap().Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(12).Padding(4, 0, 8, 0).NoShrink()

	return fluidui.FlexColumn(
		header,
		fluidui.NewSeparator(),
		fluidui.Pages(m.mode).
			Page(saleEditPage, saleEditorView(m, goToCash)).
			Page(saleReceiptPage, saleReceiptView(m)).
			Grow(1).MinHeight(fluidui.Px(0)),
		saleReturnDialog(m),
		saleVoidDialog(m),
	).Gap(10).Fluid().Grow(1).MinHeight(fluidui.Px(0)).Padding(4, 4, 12, 4)
}

func saleEditorView(m *salesModel, goToCash func()) fluidui.Element {
	noBranch := fluidui.Computed(m.data, func(data catalogData) bool { return len(data.Branches) == 0 })
	noPOS := fluidui.Computed(m.hasPOS, func(hasPOS bool) bool { return !hasPOS })
	needsSession := fluidui.Computed2(m.hasPOS, m.hasOpenSession, func(hasPOS, hasOpen bool) bool {
		return hasPOS && !hasOpen
	})
	hasSession := fluidui.Computed(m.hasOpenSession, func(hasOpen bool) bool { return hasOpen })
	noPicker := fluidui.Computed(m.pickerRows, func(rows []saleProductRow) bool { return len(rows) == 0 })
	pickerHasRows := fluidui.Computed(m.pickerRows, func(rows []saleProductRow) bool { return len(rows) > 0 })

	noBranchCard := fluidui.Card(
		fluidui.FlexColumn(
			fluidui.Text("Todavía no hay sucursales").FontSize(16).Weight(600),
			fluidui.Text("Cargá una sucursal en Organización para poder vender.").FontSize(13).Muted(),
		).Center().Gap(6),
	).Padding(24).BindVisible(noBranch)

	noPOSCard := fluidui.Card(
		fluidui.FlexColumn(
			fluidui.NewIcon(lucide.ShoppingCart, fluidui.IconOptions{Color: fluidui.ColorMutedForeground}),
			fluidui.Text("Esta sucursal no tiene puntos de venta").FontSize(16).Weight(600),
			fluidui.Text("Creá un punto de venta en la pestaña Caja para abrir un turno y vender.").
				FontSize(13).Muted().TextAlign(fluidui.TextAlignCenter),
			fluidui.NewButton("Ir a Caja", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				Icons:   fluidui.IconSlots{Leading: lucide.Store},
				OnClick: goToCash,
			}),
		).Center().Gap(8),
	).Padding(24).BindVisible(noPOS)

	posNameMessage := fluidui.Computed(m.posName, func(name string) string {
		if strings.TrimSpace(name) == "" {
			return "No hay un turno de caja abierto en este punto de venta."
		}
		return "No hay un turno de caja abierto en " + name + "."
	})
	needsSessionCard := fluidui.Card(
		fluidui.FlexColumn(
			fluidui.NewIcon(lucide.LockOpen, fluidui.IconOptions{Color: fluidui.ColorMutedForeground}),
			fluidui.Text("Sin turno de caja abierto").FontSize(16).Weight(600),
			fluidui.Text("").BindText(posNameMessage).FontSize(13).Muted().
				TextAlign(fluidui.TextAlignCenter),
			fluidui.FlexRow(
				fluidui.Field(
					fluidui.Input().ID(saleOpenAmountID).BindValue(m.openAmount).
						Placeholder("Ej. 500,00").Width(fluidui.Px(180)),
				).Label("Monto de apertura ($)"),
				fluidui.NewButton("Abrir turno", fluidui.ButtonProps{
					Icons: fluidui.IconSlots{Leading: lucide.LockOpen},
				}).ID(saleOpenSessionID).Do(m.openSaleSession),
			).Gap(12).Align(fluidui.AlignEnd),
		).Center().Gap(10),
	).Padding(24).BindVisible(needsSession)

	picker := fluidui.FlexColumn(
		fluidui.Text("Buscar productos").FontSize(14).Weight(700),
		fluidui.Input().ID(saleSearchFieldID).BindValue(m.search).
			Placeholder("Nombre, código o DCI…").Fluid(),
		fluidui.List(m.pickerRows, func(row saleProductRow) fluidui.Element {
			return salePickerRow(m, row)
		}).Key(func(row saleProductRow) string { return strconv.FormatInt(row.Product.ID, 10) }).
			ID(saleProductListID).Grow(1).MinHeight(fluidui.Px(0)).BindVisible(pickerHasRows),
		fluidui.Text("No hay productos que coincidan con la búsqueda.").FontSize(12).Muted().
			BindVisible(noPicker).Padding(8, 0),
	).Gap(8).Width(fluidui.Px(410)).NoShrink().MinHeight(fluidui.Px(0))

	cartArea := fluidui.ScrollArea(
		fluidui.FlexColumn(saleCartView(m)).Fluid(),
	).Fluid().Grow(1).Basis(fluidui.Px(0)).MinHeight(fluidui.Px(0)).MinWidth(fluidui.Px(0))

	editor := fluidui.FlexRow(
		picker,
		cartArea,
	).Gap(16).Grow(1).MinHeight(fluidui.Px(0)).WithBeforeLayout(func(ui *fluidui.UI, w *fluidui.Widget) {
		if w.Flex == nil || picker.Widget == nil || picker.Widget.Flex == nil {
			return
		}
		if ui.Viewport.W > 0 && ui.Viewport.W < saleEditorStackBreakpoint {
			w.Flex.Direction = fluidui.Column
			picker.Widget.Flex.Width = fluidui.Percent(100)
			picker.Widget.Flex.Height = fluidui.Px(190)
			picker.Widget.Flex.NoShrink = true
		} else {
			w.Flex.Direction = fluidui.Row
			picker.Widget.Flex.Width = fluidui.Px(410)
			picker.Widget.Flex.Height = fluidui.Length{}
			picker.Widget.Flex.NoShrink = true
		}
	}).BindVisible(hasSession)

	return fluidui.FlexColumn(
		noBranchCard,
		noPOSCard,
		needsSessionCard,
		editor,
	).Gap(12).Fluid().Grow(1).MinHeight(fluidui.Px(0)).Padding(4, 0)
}

func salePickerRow(m *salesModel, row saleProductRow) fluidui.Element {
	price := formatPesos(row.PriceCents)
	secondLine := row.Product.Code + " · " + dispenseCategoryPickerLabel(row.Product.DispenseCategory) +
		" · " + strconv.Itoa(row.Stock) + " u."
	add := fluidui.NewButton("Agregar", fluidui.ButtonProps{
		Variant: fluidui.Outline,
		OnClick: func() { m.addProduct(row.Product) },
	}).ID(saleAddProductID).Height(fluidui.Px(26)).Width(fluidui.Px(78)).NoShrink()
	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Text(row.Product.Name).FontSize(12.5).Weight(600).Truncate(),
			fluidui.Text(secondLine).FontSize(11).Muted().Truncate(),
		).Gap(1).Grow(1).Basis(fluidui.Px(0)).MinWidth(fluidui.Px(0)),
		fluidui.Text(price).FontSize(12).Weight(600).TextAlign(fluidui.TextAlignEnd).
			Width(fluidui.Px(84)).NoShrink(),
		add,
	).Gap(8).Align(fluidui.AlignCenter).Fluid().Padding(4, 0)
}

func saleCartView(m *salesModel) fluidui.Element {
	docType := fluidui.FieldOf(m.header, func(h *saleHeaderForm) *string { return &h.DocType })
	customer := fluidui.FieldOf(m.header, func(h *saleHeaderForm) *string { return &h.CustomerID })
	prescription := fluidui.FieldOf(m.header, func(h *saleHeaderForm) *string { return &h.PrescriptionID })
	policy := fluidui.FieldOf(m.header, func(h *saleHeaderForm) *string { return &h.PolicyID })
	authorization := fluidui.FieldOf(m.header, func(h *saleHeaderForm) *string { return &h.AuthorizationNumber })
	customerOptions := fluidui.Computed(m.data, func(data catalogData) []fluidui.SelectOption {
		out := []fluidui.SelectOption{{Value: "0", Label: "Sin cliente"}}
		for _, c := range data.Customers {
			out = append(out, fluidui.SelectOption{
				Value: strconv.FormatInt(c.ID, 10),
				Label: c.Name + " · " + customerDocTypeLabel(c.DocType) + " " + c.DocNumber,
			})
		}
		return out
	})

	cartList := fluidui.List(m.cartRows, func(row saleCartRow) fluidui.Element {
		return saleCartRowView(m, row)
	}).Key(func(row saleCartRow) string { return strconv.FormatInt(row.ID, 10) }).
		ID(saleCartListID).Height(fluidui.Px(182))

	paymentList := fluidui.List(m.payments, func(draft *salePaymentDraft) fluidui.Element {
		return salePaymentRowView(m, draft)
	}).Key(func(draft *salePaymentDraft) string { return strconv.FormatInt(draft.ID, 10) }).
		ID(salePaymentsListID).Height(fluidui.Px(88))

	return fluidui.FormOf(m.header, m.saveSale,
		fluidui.Text("Carrito").FontSize(14).Weight(700),
		cartList,
		fluidui.Text("Agregá productos desde la búsqueda.").FontSize(12).Muted().
			BindVisible(m.cartEmpty),
		formRow(
			fluidui.Field(
				fluidui.NewSelect(fluidui.SelectProps{Options: []fluidui.SelectOption{
					{Value: string(farmacia.DocRecibo), Label: "Recibo"},
					{Value: string(farmacia.DocNota), Label: "Nota de venta"},
				}}).ID(saleDocTypeID).BindValue(docType),
			).Label("Comprobante").Required().Width(fluidui.Px(170)).NoShrink(),
			fluidui.Field(
				fluidui.Select().ID(saleCustomerID).BindOptions(customerOptions).BindValue(customer).Fluid(),
			).Label("Cliente (opcional)").Grow(1).Basis(fluidui.Px(0)),
		),
		fluidui.FlexColumn(
			fluidui.Field(
				fluidui.Select().ID(salePrescriptionID).BindOptions(m.prescriptionOptions).
					BindValue(prescription).Fluid(),
			).Label("Receta").Required().Grow(1),
			fluidui.Text("").BindText(m.prescriptionHint).FontSize(11.5).Muted(),
		).Gap(4).Fluid().BindVisible(m.prescriptionRequired),
		fluidui.FlexColumn(
			formRow(
				fluidui.Field(
					fluidui.Select().ID(saleCoveragePolicyID).BindOptions(m.policyOptions).
						BindValue(policy).Fluid(),
				).Label("Cobertura").Grow(1).Basis(fluidui.Px(0)),
				fluidui.Field(
					fluidui.Input().ID(saleCoverageAuthID).BindValue(authorization).
						Placeholder("Ej. AUT-12345").Fluid(),
				).Label("Número de autorización").Grow(1).Basis(fluidui.Px(0)),
			),
			fluidui.FlexRow(
				fluidui.Text("Cubierto:").FontSize(12).Muted(),
				fluidui.Text("").BindText(m.coveredText).FontSize(12).Weight(600),
				fluidui.Text("· Copago a cargo del paciente:").FontSize(12).Muted(),
				fluidui.Text("").BindText(m.copayText).FontSize(12).Weight(600),
			).Wrap().Gap(6).Align(fluidui.AlignCenter),
		).Gap(8).Fluid().BindVisible(m.coverageAvailable),
		fluidui.FlexRow(
			fluidui.Text("Pagos").FontSize(14).Weight(700),
			fluidui.NewButton("Agregar pago", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				Icons:   fluidui.IconSlots{Leading: lucide.Plus},
				OnClick: m.addPayment,
			}).ID(saleAddPaymentID).NoShrink(),
		).Wrap().Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(8),
		paymentList,
		fluidui.FlexRow(
			fluidui.FlexRow(
				fluidui.Text("").BindText(m.paidText).FontSize(12).Muted(),
				fluidui.Text("·").Muted(),
				fluidui.Text("").BindText(m.remainingText).FontSize(12).Weight(600),
			).Wrap().Gap(8).Align(fluidui.AlignCenter),
			fluidui.FlexRow(
				fluidui.FlexRow(
					fluidui.Text("A PAGAR").FontSize(11).Weight(700).Muted().BindVisible(m.coverageApplied),
					fluidui.Text("").BindText(m.dueText).FontSize(14).Weight(700).BindVisible(m.coverageApplied),
				).Gap(6).Align(fluidui.AlignCenter),
				fluidui.Text("TOTAL").FontSize(11).Weight(700).Muted(),
				fluidui.Text("").BindText(m.totalText).FontSize(22).Weight(700),
			).Gap(8).Align(fluidui.AlignCenter),
		).Wrap().Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(8),
		fluidui.FlexRow(
			fluidui.NewButton("Guardar venta", fluidui.ButtonProps{
				Icons: fluidui.IconSlots{Leading: lucide.Check},
			}).ID(saleSaveID),
			fluidui.NewButton("Limpiar carrito", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				OnClick: m.resetEditor,
			}).ID(saleClearID),
		).Gap(8),
	).Gap(8).Fluid().MinWidth(fluidui.Px(0))
}

func saleCartRowView(m *salesModel, row saleCartRow) fluidui.Element {
	quantity := fluidui.FieldOf(row.draft.form, func(f *saleLineForm) *string { return &f.Quantity })
	name := row.Name
	if row.Code != "" {
		name = row.Name
	}
	productInfo := fluidui.FlexColumn(
		fluidui.Text(name).FontSize(12.5).Weight(600).Truncate(),
		fluidui.Text(row.Code+" · "+row.CategoryLabel).FontSize(11).Muted().Truncate(),
	).Gap(1).Grow(1).Basis(fluidui.Px(0)).MinWidth(fluidui.Px(0))

	lowLineChildren := make([]fluidui.Element, 0, 2)
	if row.Warning != "" {
		lowLineChildren = append(lowLineChildren,
			fluidui.NewBadge(row.Warning, fluidui.Destructive).WithTooltip(row.Warning))
	}
	if row.LotsLabel != "" {
		lotsText := "Lotes FEFO: " + row.LotsLabel
		if row.StockIssue {
			lotsText = row.LotsLabel
		}
		lowLineChildren = append(lowLineChildren,
			fluidui.Text(lotsText).FontSize(11).Muted().Truncate().
				Grow(1).Basis(fluidui.Px(0)).MinWidth(fluidui.Px(0)))
	}

	return fluidui.FlexColumn(
		fluidui.FlexRow(
			productInfo,
			fluidui.Input().ID(saleLineQtyID).BindValue(quantity).Width(fluidui.Px(58)).NoShrink(),
			fluidui.Text(formatPesos(row.UnitPriceCents)).FontSize(12).TextAlign(fluidui.TextAlignEnd).
				Width(fluidui.Px(94)).NoShrink(),
			fluidui.Text(formatPesos(row.SubtotalCents)).FontSize(12).Weight(600).
				TextAlign(fluidui.TextAlignEnd).Width(fluidui.Px(100)).NoShrink(),
			fluidui.NewButton("Quitar línea", fluidui.ButtonProps{
				IconOnly: true,
				Variant:  fluidui.Ghost,
				Icons:    fluidui.IconSlots{Leading: lucide.X},
				OnClick:  func() { m.removeLine(row.ID) },
			}).ID(saleLineRemoveID).Size(28, 28).NoShrink().WithTooltip("Quitar línea"),
		).Gap(8).Align(fluidui.AlignCenter).Fluid(),
		fluidui.FlexRow(lowLineChildren...).Gap(8).Align(fluidui.AlignCenter).Fluid(),
	).Gap(3).Padding(4, 2).Fluid()
}

func salePaymentRowView(m *salesModel, draft *salePaymentDraft) fluidui.Element {
	method := fluidui.FieldOf(draft.form, func(f *salePaymentForm) *string { return &f.Method })
	amount := fluidui.FieldOf(draft.form, func(f *salePaymentForm) *string { return &f.Amount })
	reference := fluidui.FieldOf(draft.form, func(f *salePaymentForm) *string { return &f.Reference })
	return fluidui.FlexRow(
		fluidui.NewSelect(fluidui.SelectProps{Options: paymentMethodOptions()}).
			ID(salePaymentMethodID).BindValue(method).Width(fluidui.Px(140)).NoShrink(),
		fluidui.Input().ID(salePaymentAmountID).BindValue(amount).Placeholder("Importe").
			Width(fluidui.Px(110)).NoShrink(),
		fluidui.Input().ID(salePaymentRefID).BindValue(reference).Placeholder("Referencia (opcional)").
			Grow(1).Basis(fluidui.Px(120)).MinWidth(fluidui.Px(90)),
		fluidui.NewButton("Quitar pago", fluidui.ButtonProps{
			IconOnly: true,
			Variant:  fluidui.Ghost,
			Icons:    fluidui.IconSlots{Leading: lucide.X},
			OnClick:  func() { m.removePayment(draft.ID) },
		}).ID(salePaymentRemoveID).Size(28, 28).NoShrink().WithTooltip("Quitar pago"),
	).Gap(8).Align(fluidui.AlignCenter).Fluid().Padding(4, 0)
}

func saleReceiptView(m *salesModel) fluidui.Element {
	title := fluidui.Computed(m.receipt, func(sale farmacia.Sale) string {
		if sale.ID == 0 {
			return "Comprobante"
		}
		return "Comprobante " + sale.DocNumber
	})
	docLabel := fluidui.Computed(m.receipt, func(sale farmacia.Sale) string {
		return saleDocTypeLabel(sale.DocType)
	})
	branchLabel := fluidui.Computed2(m.data, m.receipt, func(data catalogData, sale farmacia.Sale) string {
		if name := branchNames(data.Branches)[sale.BranchID]; name != "" {
			return name
		}
		return "—"
	})
	posLabel := fluidui.Computed2(m.data, m.receipt, func(data catalogData, sale farmacia.Sale) string {
		for _, point := range data.PointsOfSale {
			if point.ID == sale.PointOfSaleID {
				return point.Code + " · " + point.Name
			}
		}
		return "—"
	})
	customerLabel := fluidui.Computed(m.receipt, func(sale farmacia.Sale) string {
		if strings.TrimSpace(sale.CustomerName) == "" {
			return "Sin cliente"
		}
		docNumber := strings.TrimSpace(sale.CustomerDocNumber)
		if strings.TrimSpace(string(sale.CustomerDocType)) == "" || docNumber == "" {
			return sale.CustomerName
		}
		return sale.CustomerName + " · " + customerDocTypeLabel(sale.CustomerDocType) + " " + docNumber
	})
	totalText := fluidui.Computed(m.receipt, func(sale farmacia.Sale) string {
		return formatPesos(sale.TotalCents)
	})
	statusLabel := fluidui.Computed(m.receipt, func(sale farmacia.Sale) string {
		if sale.Status == farmacia.SaleVoided {
			return "Anulada"
		}
		return "Completada"
	})
	completed := fluidui.Computed(m.receipt, func(sale farmacia.Sale) bool {
		return sale.Status == farmacia.SaleCompleted
	})
	hasNotice := fluidui.Computed(m.receiptNotice, func(text string) bool { return strings.TrimSpace(text) != "" })

	lines := fluidui.List(m.receiptRows, func(row saleReceiptRow) fluidui.Element {
		productCellChildren := []fluidui.Element{
			fluidui.Text(row.ProductName).FontSize(12.5).Weight(500).Truncate(),
		}
		if row.Warning != "" {
			productCellChildren = append(productCellChildren,
				fluidui.NewBadge(row.Warning, fluidui.Destructive).WithTooltip(row.Warning))
		}
		return responsiveRow("sale-receipt-line-row",
			saleReceiptColumns.product.cell(fluidui.FlexColumn(productCellChildren...).Gap(2)),
			saleReceiptColumns.lot.cell(fluidui.Text(row.LotLabel).FontSize(12).Muted().Truncate()),
			saleReceiptColumns.quantity.cell(fluidui.Text(strconv.Itoa(row.Line.Quantity)+" u.").FontSize(12).
				TextAlign(fluidui.TextAlignEnd).Truncate()),
			saleReceiptColumns.price.cell(fluidui.Text(formatPesos(row.Line.UnitPriceCents)).FontSize(12).
				TextAlign(fluidui.TextAlignEnd).Truncate()),
			saleReceiptColumns.subtotal.cell(fluidui.Text(formatPesos(row.Line.SubtotalCents)).FontSize(12).Weight(600).
				TextAlign(fluidui.TextAlignEnd).Truncate()),
		).Gap(8).Align(fluidui.AlignCenter).Fluid().Padding(4, 0)
	}).Key(func(row saleReceiptRow) string { return strconv.FormatInt(row.Line.ID, 10) }).
		ID(saleReceiptLinesID).Height(fluidui.Px(190))

	payments := fluidui.List(m.receiptPayments, func(payment farmacia.Payment) fluidui.Element {
		reference := strings.TrimSpace(payment.Reference)
		if reference == "" {
			reference = "—"
		}
		return fluidui.FlexRow(
			fluidui.Text(paymentMethodLabel(payment.Method)).FontSize(12).Weight(500).Width(fluidui.Px(130)),
			fluidui.Text(reference).FontSize(12).Muted().Truncate().Grow(1).Basis(fluidui.Px(0)).MinWidth(fluidui.Px(0)),
			fluidui.Text(formatPesos(payment.AmountCents)).FontSize(12).Weight(600).
				TextAlign(fluidui.TextAlignEnd).Width(fluidui.Px(130)),
		).Gap(8).Align(fluidui.AlignCenter).Fluid().Padding(4, 0)
	}).Key(func(payment farmacia.Payment) string { return strconv.FormatInt(payment.ID, 10) }).
		ID(saleReceiptPaymentsID).Height(fluidui.Px(84))

	inner := fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.NewButton("Nueva venta", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				Icons:   fluidui.IconSlots{Leading: lucide.ArrowLeft},
				OnClick: m.startNewSale,
			}).ID(saleReceiptNewID),
			fluidui.FlexRow(
				fluidui.NewButton("Registrar devolución", fluidui.ButtonProps{
					Variant: fluidui.Outline,
					Icons:   fluidui.IconSlots{Leading: lucide.ReceiptText},
					OnClick: m.openReturn,
				}).ID(saleReceiptReturnID).BindVisible(completed),
				fluidui.NewButton("Anular venta", fluidui.ButtonProps{
					Variant: fluidui.Ghost,
					Icons:   fluidui.IconSlots{Leading: lucide.X},
					OnClick: func() { m.voidOpen.Set(true) },
				}).ID(saleReceiptVoidID).BindVisible(completed),
			).Wrap().Gap(8),
		).Wrap().Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(8),
		fluidui.FlexRow(
			fluidui.Text("").BindText(title).FontSize(24).Weight(700),
			fluidui.NewBadge("Completada", fluidui.Secondary).BindText(statusLabel),
		).Gap(10).Align(fluidui.AlignCenter),
		fluidui.Text("El comprobante interno quedó numerado por sucursal y el stock salió de los lotes asignados por FEFO.").
			FontSize(13).Muted(),
		fluidui.Text("").BindText(m.receiptNotice).FontSize(12.5).Weight(600).
			BindVisible(hasNotice),
		fluidui.Card(
			fluidui.FlexColumn(
				fluidui.FlexRow(
					detailFieldHalf("Sucursal", branchLabel),
					detailFieldHalf("Punto de venta", posLabel),
					detailFieldHalf("Comprobante", docLabel),
				).Wrap().GapXY(10, 18).Align(fluidui.AlignStart),
				fluidui.FlexRow(
					detailFieldHalf("Cliente", customerLabel),
					detailFieldHalf("Total", totalText),
				).Wrap().GapXY(10, 18).Align(fluidui.AlignStart),
			).Gap(10).Fluid(),
		).Padding(16).Fluid(),
		fluidui.Text("LÍNEAS DEL COMPROBANTE").FontSize(11).Weight(700).Muted(),
		fluidui.FlexColumn(
			responsiveRow("sale-receipt-lines-header",
				saleReceiptColumns.product.header("PRODUCTO", fluidui.TextAlignStart),
				saleReceiptColumns.lot.header("LOTE", fluidui.TextAlignStart),
				saleReceiptColumns.quantity.header("CANT.", fluidui.TextAlignEnd),
				saleReceiptColumns.price.header("PRECIO", fluidui.TextAlignEnd),
				saleReceiptColumns.subtotal.header("SUBTOTAL", fluidui.TextAlignEnd),
			).Gap(8).Align(fluidui.AlignCenter).Padding(4, 8),
			fluidui.NewSeparator(),
			lines,
		).Gap(4).Fluid(),
		fluidui.Text("PAGOS").FontSize(11).Weight(700).Muted(),
		fluidui.FlexColumn(fluidui.NewSeparator(), payments).Gap(4).Fluid(),
	).Gap(12).Fluid().MaxWidth(fluidui.Px(980))

	return scrollableFormPage(inner, 4, 0)
}

func saleReturnDialog(m *salesModel) fluidui.Element {
	rows := fluidui.List(m.returnLines, func(draft *saleReturnDraft) fluidui.Element {
		return fluidui.FlexRow(
			fluidui.FlexColumn(
				fluidui.Text(draft.ProductName).FontSize(12.5).Weight(500).Truncate(),
				fluidui.Text(draft.LotLabel+" · vendidas "+strconv.Itoa(draft.MaxQuantity)+" u.").
					FontSize(11).Muted(),
			).Gap(1).Grow(1).Basis(fluidui.Px(0)).MinWidth(fluidui.Px(0)),
			fluidui.Input().BindValue(draft.form).Placeholder("0").
				Width(fluidui.Px(70)).NoShrink(),
		).Gap(8).Align(fluidui.AlignCenter).Fluid().Padding(4, 0)
	}).Key(func(draft *saleReturnDraft) string { return strconv.FormatInt(draft.SaleLineID, 10) }).
		ID(saleReturnLinesID).Height(fluidui.Px(170))

	body := fluidui.FlexColumn(
		fluidui.Text("Escribí las cantidades a devolver. Dejá vacías las líneas que no se devuelven.").
			FontSize(13).Muted(),
		rows,
		fluidui.FlexRow(
			fluidui.Text("Reponer en stock").FontSize(13).Weight(500),
			fluidui.Switch().ID(saleReturnRestockID).BindChecked(m.returnRestock),
		).Gap(10).Align(fluidui.AlignCenter),
		fluidui.Text("Si no se repone, las unidades se dan de baja por vencimiento o daño.").
			FontSize(11.5).Muted(),
		fluidui.Field(
			fluidui.Input().ID(saleReturnReasonID).BindValue(m.returnReason).
				Placeholder("Ej. producto en mal estado").Fluid(),
		).Label("Motivo"),
	).Gap(10).Fluid()

	footer := fluidui.FlexRow(
		fluidui.NewButton("Cancelar", fluidui.ButtonProps{
			Variant:     fluidui.Outline,
			CloseTarget: saleReturnDialogID,
		}).ID(saleReturnCancelID),
		fluidui.NewButton("Registrar devolución", fluidui.ButtonProps{}).
			ID(saleReturnConfirmID).Do(m.submitReturn),
	).Gap(8).Justify(fluidui.JustifyEnd)

	return fluidui.Dialog(body, footer).
		ID(saleReturnDialogID).
		BindOpen(m.returnOpen).
		Title("Registrar devolución")
}

func saleVoidDialog(m *salesModel) fluidui.Element {
	return fluidui.AlertDialog(
		fluidui.FlexRow(
			fluidui.Button("Cancelar").ID(saleVoidCancelID).Variant(fluidui.Outline).
				CloseTarget(saleVoidDialogID),
			fluidui.Button("Anular venta").Variant(fluidui.Destructive).
				CloseTarget(saleVoidDialogID).Do(m.confirmVoidSale),
		),
	).ID(saleVoidDialogID).
		Title("¿Anular venta?").
		Description("La venta se marca como anulada y las unidades vuelven a su lote.").
		CancelID(saleVoidCancelID).
		BindOpen(m.voidOpen)
}
