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
	prescriberListPage = "list"
	prescriberFormPage = "form"

	prescriptionListPage = "list"
	prescriptionFormPage = "form"

	recetasTabPrescriptions = "prescriptions"
	recetasTabPrescribers   = "prescribers"
	recetasTabDispensings   = "dispensings"

	recetasTabsID             = "recetas-tabs"
	recetasTabPrescriptionsID = "recetas-tab-prescriptions"
	recetasTabPrescribersID   = "recetas-tab-prescribers"
	recetasTabDispensingsID   = "recetas-tab-dispensings"

	prescriberNewID          = "prescriber-new"
	prescriberListID         = "prescriber-list"
	prescriberNameFieldID    = "prescriber-name-field"
	prescriberLicenseFieldID = "prescriber-license-field"
	prescriberSpecialtyID    = "prescriber-specialty-field"
	prescriberActiveID       = "prescriber-active"
	prescriberSaveID         = "prescriber-save"
	prescriberCancelID       = "prescriber-cancel"
	prescriberBackID         = "prescriber-back"

	prescriptionNewID          = "prescription-new"
	prescriptionListID         = "prescription-list"
	prescriptionKindFilterID   = "prescription-kind-filter"
	prescriptionKindFieldID    = "prescription-kind-field"
	prescriptionCustomerID     = "prescription-customer-field"
	prescriptionPrescriberID   = "prescription-prescriber-field"
	prescriptionIssuedID       = "prescription-issued-field"
	prescriptionValidID        = "prescription-valid-field"
	prescriptionRecetarioID    = "prescription-recetario-field"
	prescriptionFolioID        = "prescription-folio-field"
	prescriptionPatientDocID   = "prescription-patient-doc-field"
	prescriptionPatientAddrID  = "prescription-patient-address-field"
	prescriptionPatientPhoneID = "prescription-patient-phone-field"
	prescriptionNotesID        = "prescription-notes-field"
	prescriptionAddItemID      = "prescription-add-item"
	prescriptionItemsListID    = "prescription-items-list"
	prescriptionSaveID         = "prescription-save"
	prescriptionCancelID       = "prescription-cancel"
	prescriptionBackID         = "prescription-back"
	prescriptionDetailID       = "prescription-detail-dialog"
	prescriptionDetailItemsID  = "prescription-detail-items"
	prescriptionDetailCloseID  = "prescription-detail-close"

	dispensingsListID = "dispensings-list"
)

// recetasModel holds the Recetas tabs: prescriptions, prescribers and the
// controlled-drugs dispensing book.
type recetasModel struct {
	tab           *fluidui.Property[string]
	prescriptions *prescriptionsModel
	prescribers   *prescribersModel
}

func newRecetasModel(store *storage.Store, products *productsModel) *recetasModel {
	return &recetasModel{
		tab:           fluidui.NewProperty(recetasTabPrescriptions),
		prescriptions: newPrescriptionsModel(store, products),
		prescribers:   newPrescribersModel(store, products),
	}
}

func (m *recetasModel) backToList() {
	m.prescriptions.backToList()
	m.prescribers.backToList()
}

// prescriberForm is the editable shape of a prescriber.
var prescriberColumns = struct {
	name, license, specialty, status, actions tableColumn
}{
	name:      tableColumn{ID: "prescribers-col-name", Basis: 200, Min: 120, Grow: true},
	license:   tableColumn{ID: "prescribers-col-license", Basis: 150, Min: 100},
	specialty: tableColumn{ID: "prescribers-col-specialty", Basis: 200, Min: 120},
	status:    tableColumn{ID: "prescribers-col-status", Basis: 100, Min: 84},
	actions:   tableColumn{ID: "prescribers-col-actions", Basis: 90, Min: 90},
}

var prescriptionColumns = struct {
	date, kind, patient, prescriber, validity, archive, actions tableColumn
}{
	date:       tableColumn{ID: "prescriptions-col-date", Basis: 95, Min: 75},
	kind:       tableColumn{ID: "prescriptions-col-kind", Basis: 140, Min: 105},
	patient:    tableColumn{ID: "prescriptions-col-patient", Basis: 160, Min: 110, Grow: true},
	prescriber: tableColumn{ID: "prescriptions-col-prescriber", Basis: 150, Min: 100, Grow: true, HideBelow: 940},
	validity:   tableColumn{ID: "prescriptions-col-validity", Basis: 150, Min: 110, HideBelow: 1000},
	archive:    tableColumn{ID: "prescriptions-col-archive", Basis: 115, Min: 95},
	actions:    tableColumn{ID: "prescriptions-col-actions", Basis: 90, Min: 90},
}

var prescriptionItemColumns = struct {
	product, name, quantity, instructions, remove tableColumn
}{
	product:      tableColumn{ID: "prescription-item-col-product", Basis: 180, Min: 140, Grow: true},
	name:         tableColumn{ID: "prescription-item-col-name", Basis: 160, Min: 110, Grow: true},
	quantity:     tableColumn{ID: "prescription-item-col-quantity", Basis: 72, Min: 60},
	instructions: tableColumn{ID: "prescription-item-col-instructions", Basis: 160, Min: 110, Grow: true},
	remove:       tableColumn{ID: "prescription-item-col-remove", Basis: 28, Min: 28},
}

var dispensingColumns = struct {
	date, kind, folio, prescription, product, lot, quantity, dispensedBy tableColumn
}{
	date:         tableColumn{ID: "dispensing-col-date", Basis: 132, Min: 85},
	kind:         tableColumn{ID: "dispensing-col-kind", Basis: 128, Min: 95},
	folio:        tableColumn{ID: "dispensing-col-folio", Basis: 68, Min: 55},
	prescription: tableColumn{ID: "dispensing-col-prescription", Basis: 120, Min: 90, Grow: true},
	product:      tableColumn{ID: "dispensing-col-product", Basis: 130, Min: 100, Grow: true},
	lot:          tableColumn{ID: "dispensing-col-lot", Basis: 100, Min: 75, HideBelow: 1000},
	quantity:     tableColumn{ID: "dispensing-col-quantity", Basis: 66, Min: 55},
	dispensedBy:  tableColumn{ID: "dispensing-col-dispensed-by", Basis: 120, Min: 90, Grow: true, HideBelow: 960},
}

type prescriberForm struct {
	ID            int64
	Name          string
	LicenseNumber string
	Specialty     string
	IsActive      bool
}

// prescribersModel holds the Médicos list and form inside Recetas.
type prescribersModel struct {
	store    *storage.Store
	products *productsModel
	data     *fluidui.Property[catalogData]

	mode    *fluidui.Property[string]
	editing *fluidui.Property[bool]
	form    *fluidui.Property[prescriberForm]
}

func newPrescribersModel(store *storage.Store, products *productsModel) *prescribersModel {
	return &prescribersModel{
		store:    store,
		products: products,
		data:     products.data,
		mode:     fluidui.NewProperty(prescriberListPage),
		editing:  fluidui.NewProperty(false),
		form:     fluidui.NewProperty(prescriberForm{}),
	}
}

func (m *prescribersModel) openNewForm() {
	m.editing.Set(false)
	m.form.Set(prescriberForm{IsActive: true})
	m.mode.Set(prescriberFormPage)
}

func (m *prescribersModel) startEdit(p farmacia.Prescriber) {
	m.editing.Set(true)
	m.form.Set(prescriberForm{
		ID:            p.ID,
		Name:          p.Name,
		LicenseNumber: p.LicenseNumber,
		Specialty:     p.Specialty,
		IsActive:      p.IsActive,
	})
	m.mode.Set(prescriberFormPage)
}

func (m *prescribersModel) backToList() {
	m.editing.Set(false)
	m.form.Set(prescriberForm{})
	m.mode.Set(prescriberListPage)
}

func (m *prescribersModel) savePrescriber(f prescriberForm) error {
	prescriber, err := farmacia.NewPrescriber(farmacia.Prescriber{
		ID:            f.ID,
		Name:          strings.TrimSpace(f.Name),
		LicenseNumber: strings.TrimSpace(f.LicenseNumber),
		Specialty:     strings.TrimSpace(f.Specialty),
		IsActive:      f.IsActive,
	})
	if err != nil {
		return errors.New(userMessage(err))
	}
	for _, existing := range m.data.Get().Prescribers {
		if existing.ID != prescriber.ID &&
			strings.EqualFold(strings.TrimSpace(existing.LicenseNumber), prescriber.LicenseNumber) {
			return errors.New("Ya existe un médico con esa matrícula.")
		}
	}
	if _, err := m.store.SavePrescriber(prescriber); err != nil {
		return errors.New(userMessage(err))
	}
	if err := reloadCatalog(m.store, m.products); err != nil {
		return errors.New(userMessage(err))
	}
	m.form.Set(prescriberForm{})
	m.editing.Set(false)
	m.mode.Set(prescriberListPage)
	return nil
}

// prescriptionKindLabel is the Spanish name shown for a prescription kind.
func prescriptionKindLabel(kind farmacia.PrescriptionKind) string {
	switch kind {
	case farmacia.PrescriptionMedica:
		return "Receta médica"
	case farmacia.PrescriptionArchivada:
		return "Receta archivada"
	case farmacia.PrescriptionValorada:
		return "Receta valorada"
	default:
		return string(kind)
	}
}

func prescriptionKindOptions() []fluidui.SelectOption {
	return []fluidui.SelectOption{
		{Value: string(farmacia.PrescriptionMedica), Label: "Receta médica"},
		{Value: string(farmacia.PrescriptionArchivada), Label: "Receta archivada (psicotrópico)"},
		{Value: string(farmacia.PrescriptionValorada), Label: "Receta valorada (estupefaciente)"},
	}
}

func prescriptionRetainedLabel(retained bool) string {
	if retained {
		return "Retenida"
	}
	return "No retenida"
}

func prescriptionFilterOptions() []fluidui.SelectOption {
	return []fluidui.SelectOption{
		{Value: "all", Label: "Todas las recetas"},
		{Value: string(farmacia.PrescriptionMedica), Label: "Receta médica"},
		{Value: string(farmacia.PrescriptionArchivada), Label: "Receta archivada"},
		{Value: string(farmacia.PrescriptionValorada), Label: "Receta valorada"},
	}
}

func dateFieldLabel(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.Format("02/01/2006")
}

func dateInputLabel(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

func filterPrescriptions(all []farmacia.Prescription, kind string) []farmacia.Prescription {
	out := make([]farmacia.Prescription, 0, len(all))
	for _, p := range all {
		if kind != "" && kind != "all" && string(p.Kind) != kind {
			continue
		}
		out = append(out, p)
	}
	return out
}

type prescriptionListRow struct {
	Prescription   farmacia.Prescription
	KindLabel      string
	CustomerName   string
	PrescriberName string
	IssuedLabel    string
	ValidLabel     string
	Retained       bool
	RetainedLabel  string
	ItemCount      int
}

func buildPrescriptionRows(data catalogData, filterKind string) []prescriptionListRow {
	customers := make(map[int64]string, len(data.Customers))
	for _, c := range data.Customers {
		customers[c.ID] = c.Name
	}
	prescribers := make(map[int64]string, len(data.Prescribers))
	for _, p := range data.Prescribers {
		prescribers[p.ID] = p.Name
	}
	filtered := filterPrescriptions(data.Prescriptions, filterKind)
	rows := make([]prescriptionListRow, 0, len(filtered))
	for _, p := range filtered {
		customerName := "Sin paciente"
		if p.CustomerID > 0 {
			if name := customers[p.CustomerID]; name != "" {
				customerName = name
			} else {
				customerName = fmt.Sprintf("Cliente #%d", p.CustomerID)
			}
		}
		prescriberName := prescribers[p.PrescriberID]
		if prescriberName == "" {
			prescriberName = fmt.Sprintf("Médico #%d", p.PrescriberID)
		}
		rows = append(rows, prescriptionListRow{
			Prescription:   p,
			KindLabel:      prescriptionKindLabel(p.Kind),
			CustomerName:   customerName,
			PrescriberName: prescriberName,
			IssuedLabel:    dateFieldLabel(p.IssuedOn),
			ValidLabel:     dateFieldLabel(p.ValidUntil),
			Retained:       p.Retained,
			RetainedLabel:  prescriptionRetainedLabel(p.Retained),
			ItemCount:      len(p.Items),
		})
	}
	return rows
}

type prescriptionItemRow struct {
	Item               farmacia.PrescriptionItem
	ProductName        string
	DispensedLabel     string
	QuantityPrescribed int
	QuantityDispensed  int
}

func prescriptionItemRows(p farmacia.Prescription, products []farmacia.Product) []prescriptionItemRow {
	byID := productIndex(products)
	rows := make([]prescriptionItemRow, 0, len(p.Items))
	for _, item := range p.Items {
		name := strings.TrimSpace(item.PrescribedName)
		if item.ProductID > 0 {
			if product, ok := byID[item.ProductID]; ok && strings.TrimSpace(product.Name) != "" {
				if name == "" {
					name = product.Name
				} else if !strings.EqualFold(strings.TrimSpace(name), strings.TrimSpace(product.Name)) {
					name = product.Name + " · " + name
				}
			}
		}
		if name == "" {
			name = fmt.Sprintf("Producto #%d", item.ProductID)
		}
		rows = append(rows, prescriptionItemRow{
			Item:               item,
			ProductName:        name,
			DispensedLabel:     fmt.Sprintf("%d / %d", item.QuantityDispensed, item.QuantityPrescribed),
			QuantityPrescribed: item.QuantityPrescribed,
			QuantityDispensed:  item.QuantityDispensed,
		})
	}
	return rows
}

// prescriptionItemForm is one editable line of a new prescription.
type prescriptionItemForm struct {
	ProductID      string
	PrescribedName string
	Quantity       string
	Instructions   string
}

type prescriptionItemDraft struct {
	ID   int64
	form *fluidui.Property[prescriptionItemForm]
}

// prescriptionForm is the editable header of a new prescription.
type prescriptionForm struct {
	Kind            string
	CustomerID      string
	PrescriberID    string
	IssuedOn        string
	ValidUntil      string
	RecetarioNumber string
	Folio           string
	PatientDoc      string
	PatientAddress  string
	PatientPhone    string
	Notes           string
}

// prescriptionsModel holds the Recetas list, new prescription form and detail.
type prescriptionsModel struct {
	store    *storage.Store
	products *productsModel
	data     *fluidui.Property[catalogData]

	mode       *fluidui.Property[string]
	filterKind *fluidui.Property[string]
	visible    *fluidui.Property[[]prescriptionListRow]
	form       *fluidui.Property[prescriptionForm]
	items      *fluidui.Property[[]*prescriptionItemDraft]

	detailOpen *fluidui.Property[bool]
	detail     *fluidui.Property[farmacia.Prescription]
	detailRows *fluidui.Property[[]prescriptionItemRow]

	nextItemID int64
}

func newPrescriptionsModel(store *storage.Store, products *productsModel) *prescriptionsModel {
	m := &prescriptionsModel{
		store:      store,
		products:   products,
		data:       products.data,
		mode:       fluidui.NewProperty(prescriptionListPage),
		filterKind: fluidui.NewProperty("all"),
		visible:    fluidui.NewProperty([]prescriptionListRow{}),
		form:       fluidui.NewProperty(prescriptionForm{}),
		items:      fluidui.NewProperty([]*prescriptionItemDraft{}),
		detailOpen: fluidui.NewProperty(false),
		detail:     fluidui.NewProperty(farmacia.Prescription{}),
		detailRows: fluidui.NewProperty([]prescriptionItemRow{}),
	}
	m.data.Watch(func(catalogData) {
		m.refreshVisible()
		m.refreshDetail()
	})
	m.filterKind.Watch(func(string) { m.refreshVisible() })
	m.refreshVisible()
	return m
}

func (m *prescriptionsModel) refreshVisible() {
	m.visible.Set(buildPrescriptionRows(m.data.Get(), m.filterKind.Get()))
}

func (m *prescriptionsModel) refreshDetail() {
	m.detailRows.Set(prescriptionItemRows(m.detail.Get(), m.data.Get().Products))
}

func (m *prescriptionsModel) newItemDraft() *prescriptionItemDraft {
	m.nextItemID++
	return &prescriptionItemDraft{
		ID:   m.nextItemID,
		form: fluidui.NewProperty(prescriptionItemForm{ProductID: "0"}),
	}
}

func (m *prescriptionsModel) openNewForm() {
	today := time.Now().UTC()
	data := m.data.Get()
	prescriberID := "0"
	for _, p := range data.Prescribers {
		if p.IsActive {
			prescriberID = strconv.FormatInt(p.ID, 10)
			break
		}
	}
	m.form.Set(prescriptionForm{
		Kind:         string(farmacia.PrescriptionMedica),
		CustomerID:   "0",
		PrescriberID: prescriberID,
		IssuedOn:     today.Format("2006-01-02"),
		ValidUntil:   today.AddDate(0, 0, 30).Format("2006-01-02"),
	})
	m.items.Set([]*prescriptionItemDraft{m.newItemDraft()})
	m.mode.Set(prescriptionFormPage)
}

func (m *prescriptionsModel) addItem() {
	m.items.Update(func(items []*prescriptionItemDraft) []*prescriptionItemDraft {
		return append(items, m.newItemDraft())
	})
}

func (m *prescriptionsModel) removeItem(id int64) {
	m.items.Update(func(items []*prescriptionItemDraft) []*prescriptionItemDraft {
		out := make([]*prescriptionItemDraft, 0, len(items))
		for _, item := range items {
			if item.ID != id {
				out = append(out, item)
			}
		}
		return out
	})
}

func (m *prescriptionsModel) backToList() {
	m.form.Set(prescriptionForm{})
	m.items.Set([]*prescriptionItemDraft{})
	m.mode.Set(prescriptionListPage)
}

func (m *prescriptionsModel) savePrescription(f prescriptionForm) error {
	kind, err := farmacia.ParsePrescriptionKind(strings.TrimSpace(f.Kind))
	if err != nil {
		return errors.New(userMessage(err))
	}
	var customerID int64
	if trimmed := strings.TrimSpace(f.CustomerID); trimmed != "" && trimmed != "0" {
		parsed, err := strconv.ParseInt(trimmed, 10, 64)
		if err != nil || parsed <= 0 {
			return errors.New("Elegí un cliente válido.")
		}
		customerID = parsed
	}
	prescriberID, err := strconv.ParseInt(strings.TrimSpace(f.PrescriberID), 10, 64)
	if err != nil || prescriberID <= 0 {
		return errors.New(userMessage(farmacia.ErrPrescriberRequired))
	}
	if strings.TrimSpace(f.IssuedOn) == "" {
		return errors.New("La fecha de emisión es obligatoria.")
	}
	issuedOn, err := parseDateInput(f.IssuedOn)
	if err != nil {
		return errors.New("Fecha de emisión inválida: usá AAAA-MM-DD o DD/MM/AAAA.")
	}
	if strings.TrimSpace(f.ValidUntil) == "" {
		return errors.New("La fecha de vigencia es obligatoria.")
	}
	validUntil, err := parseDateInput(f.ValidUntil)
	if err != nil {
		return errors.New("Fecha de vigencia inválida: usá AAAA-MM-DD o DD/MM/AAAA.")
	}

	drafts := m.items.Get()
	if len(drafts) == 0 {
		return errors.New(userMessage(farmacia.ErrNoLines))
	}
	products := productIndex(m.data.Get().Products)
	items := make([]farmacia.PrescriptionItem, 0, len(drafts))
	for i, draft := range drafts {
		itemForm := draft.form.Get()
		productID := parseBranchID(itemForm.ProductID)
		name := strings.TrimSpace(itemForm.PrescribedName)
		if productID <= 0 {
			productID = 0
		} else if product, ok := products[productID]; ok {
			if name == "" {
				name = strings.TrimSpace(product.Name)
			}
		} else {
			return fmt.Errorf("El producto del ítem %d ya no existe.", i+1)
		}
		if productID == 0 && name == "" {
			return errors.New(userMessage(farmacia.ErrPrescribedNameRequired))
		}
		quantity, err := strconv.Atoi(strings.TrimSpace(itemForm.Quantity))
		if err != nil {
			return fmt.Errorf("Cantidad inválida en el ítem %d: usá un número entero.", i+1)
		}
		if quantity <= 0 {
			return errors.New(userMessage(farmacia.ErrQuantityNotPositive))
		}
		items = append(items, farmacia.PrescriptionItem{
			ProductID:          productID,
			PrescribedName:     name,
			QuantityPrescribed: quantity,
			Instructions:       strings.TrimSpace(itemForm.Instructions),
		})
	}

	_, err = m.store.CreatePrescription(farmacia.Prescription{
		CustomerID:      customerID,
		PrescriberID:    prescriberID,
		Kind:            kind,
		IssuedOn:        issuedOn,
		ValidUntil:      validUntil,
		RecetarioNumber: strings.TrimSpace(f.RecetarioNumber),
		Folio:           strings.TrimSpace(f.Folio),
		PatientDoc:      strings.TrimSpace(f.PatientDoc),
		PatientAddress:  strings.TrimSpace(f.PatientAddress),
		PatientPhone:    strings.TrimSpace(f.PatientPhone),
		Notes:           strings.TrimSpace(f.Notes),
		Items:           items,
	})
	if err != nil {
		return errors.New(userMessage(err))
	}
	if err := reloadCatalog(m.store, m.products); err != nil {
		return errors.New(userMessage(err))
	}
	m.form.Set(prescriptionForm{})
	m.items.Set([]*prescriptionItemDraft{})
	m.mode.Set(prescriptionListPage)
	return nil
}

func (m *prescriptionsModel) openDetail(p farmacia.Prescription) {
	m.detail.Set(p)
	m.detailRows.Set(prescriptionItemRows(p, m.data.Get().Products))
	m.detailOpen.Set(true)
}

func recetasPage(m *recetasModel) fluidui.Element {
	tabBar := fluidui.FlexRow(
		ventasTabButton(m.tab, recetasTabPrescriptions, "Recetas", recetasTabPrescriptionsID),
		ventasTabButton(m.tab, recetasTabPrescribers, "Médicos", recetasTabPrescribersID),
		ventasTabButton(m.tab, recetasTabDispensings, "Libro de dispensaciones", recetasTabDispensingsID),
	).ID(recetasTabsID).Gap(4).Padding(3).Radius(8).
		Background(fluidui.Solid(fluidui.ColorMuted)).Fluid().NoShrink()

	pages := fluidui.Pages(m.tab).
		Page(recetasTabPrescriptions, prescriptionsPage(m.prescriptions)).
		Page(recetasTabPrescribers, prescribersPage(m.prescribers)).
		Page(recetasTabDispensings, dispensingsPage(m.prescriptions)).
		Grow(1).MinHeight(fluidui.Px(0))

	return fluidui.FlexColumn(tabBar, pages).
		Gap(10).Fluid().Grow(1).MinHeight(fluidui.Px(0)).Padding(8, 12)
}

func prescribersPage(m *prescribersModel) fluidui.Element {
	return fluidui.Pages(m.mode).
		Page(prescriberListPage, prescriberListView(m)).
		Page(prescriberFormPage, prescriberFormView(m)).
		Grow(1)
}

func prescriberListView(m *prescribersModel) fluidui.Element {
	rows := fluidui.Computed(m.data, func(data catalogData) []farmacia.Prescriber {
		return data.Prescribers
	})
	hasRows := fluidui.Computed(m.data, func(data catalogData) bool { return len(data.Prescribers) > 0 })
	empty := fluidui.Computed(m.data, func(data catalogData) bool { return len(data.Prescribers) == 0 })
	count := fluidui.Computed(m.data, func(data catalogData) string {
		if len(data.Prescribers) == 1 {
			return "1 médico"
		}
		return strconv.Itoa(len(data.Prescribers)) + " médicos"
	})

	header := fluidui.FlexRow(
		fluidui.FlexRow(
			fluidui.Text("Médicos prescriptores").FontSize(24).Weight(700),
			fluidui.Text("").BindText(count).FontSize(12).Weight(500).Muted().Truncate(),
		).Align(fluidui.AlignCenter).Gap(10).Grow(1).Basis(fluidui.Px(240)).MinWidth(fluidui.Px(0)),
		fluidui.NewButton("Nuevo médico", fluidui.ButtonProps{
			Icons:   fluidui.IconSlots{Trailing: lucide.Plus},
			OnClick: m.openNewForm,
		}).ID(prescriberNewID).NoShrink(),
	).Wrap().Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(8).Padding(16, 20, 12, 20).NoShrink()

	tableHeader := responsiveRow("prescribers-table-header",
		prescriberColumns.name.header("NOMBRE", fluidui.TextAlignStart),
		prescriberColumns.license.header("MATRÍCULA", fluidui.TextAlignStart),
		prescriberColumns.specialty.header("ESPECIALIDAD", fluidui.TextAlignStart),
		prescriberColumns.status.header("ESTADO", fluidui.TextAlignStart),
		prescriberColumns.actions.header("ACCIONES", fluidui.TextAlignEnd),
	).Align(fluidui.AlignCenter).Padding(11, 10).Fluid().NoShrink()

	list := fluidui.List(rows, func(p farmacia.Prescriber) fluidui.Element {
		specialty := strings.TrimSpace(p.Specialty)
		if specialty == "" {
			specialty = "—"
		}
		status := "Inactivo"
		variant := fluidui.Outline
		if p.IsActive {
			status = "Activo"
			variant = fluidui.Secondary
		}
		return responsiveRow("prescribers-row",
			prescriberColumns.name.cell(fluidui.Text(p.Name).FontSize(13).Weight(500).Truncate().Padding(0, 8)),
			prescriberColumns.license.cell(fluidui.Text(p.LicenseNumber).FontSize(12).Weight(600).Truncate().Padding(0, 8)),
			prescriberColumns.specialty.cell(fluidui.Text(specialty).FontSize(12).Muted().Truncate().Padding(0, 8)),
			prescriberColumns.status.cell(fluidui.FlexRow(fluidui.NewBadge(status, variant))),
			prescriberColumns.actions.cell(fluidui.FlexRow(
				rowActionButton("prescriber-edit", "Editar", lucide.Pencil, false, func() { m.startEdit(p) }),
			).Justify(fluidui.JustifyEnd).Padding(0, 8)),
		).Align(fluidui.AlignCenter).Fluid().Padding(5, 0)
	}).Key(func(p farmacia.Prescriber) string { return strconv.FormatInt(p.ID, 10) }).
		ID(prescriberListID).Grow(1).MinHeight(fluidui.Px(0))

	emptyState := fluidui.FlexColumn(
		fluidui.NewIcon(lucide.Stethoscope, fluidui.IconOptions{Color: fluidui.ColorMutedForeground}),
		fluidui.Text("Todavía no hay médicos prescriptores.").FontSize(14).Weight(600),
		fluidui.Text("Cargá un médico con su matrícula para poder registrar recetas.").FontSize(12).Muted().
			TextAlign(fluidui.TextAlignCenter),
		fluidui.NewButton("Nuevo médico", fluidui.ButtonProps{
			Variant: fluidui.Outline,
			Icons:   fluidui.IconSlots{Leading: lucide.Plus},
			OnClick: m.openNewForm,
		}).ID(prescriberNewID+"-empty"),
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

func prescriberFormView(m *prescribersModel) fluidui.Element {
	name := fluidui.FieldOf(m.form, func(f *prescriberForm) *string { return &f.Name })
	license := fluidui.FieldOf(m.form, func(f *prescriberForm) *string { return &f.LicenseNumber })
	specialty := fluidui.FieldOf(m.form, func(f *prescriberForm) *string { return &f.Specialty })
	active := fluidui.FieldOf(m.form, func(f *prescriberForm) *bool { return &f.IsActive })

	title := fluidui.Computed(m.editing, func(editing bool) string {
		if editing {
			return "Editar médico"
		}
		return "Nuevo médico"
	})

	formElement := fluidui.FormOf(m.form, m.savePrescriber,
		formRow(
			textFieldColumn("Nombre", prescriberNameFieldID, "Ej. Dra. María Pérez", name, true, ""),
			textFieldColumn("Matrícula profesional", prescriberLicenseFieldID, "Ej. MP-12345", license, true,
				"Registro profesional del médico (art. 55)."),
		),
		formRow(textFieldColumn("Especialidad", prescriberSpecialtyID, "Ej. Cardiología", specialty, false, "")),
		fluidui.FlexRow(
			fluidui.Text("Médico activo").FontSize(13).Weight(500),
			fluidui.Switch().ID(prescriberActiveID).BindChecked(active),
		).Gap(10).Align(fluidui.AlignCenter),
		fluidui.Text("Los médicos inactivos no se ofrecen para nuevas recetas.").FontSize(11.5).Muted(),
		fluidui.FlexRow(
			fluidui.NewButton("Guardar", fluidui.ButtonProps{
				Icons: fluidui.IconSlots{Leading: lucide.Check},
			}).ID(prescriberSaveID),
			fluidui.NewButton("Cancelar", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				OnClick: m.backToList,
			}).ID(prescriberCancelID),
		).Gap(8),
	).Gap(12)

	inner := fluidui.FlexColumn(
		fluidui.NewButton("Médicos", fluidui.ButtonProps{
			Variant: fluidui.Ghost,
			Icons:   fluidui.IconSlots{Leading: lucide.ArrowLeft},
			OnClick: m.backToList,
		}).ID(prescriberBackID).AlignSelf(fluidui.AlignStart),
		fluidui.FlexColumn(
			fluidui.Text("").BindText(title).FontSize(24).Weight(700),
			fluidui.Text("Datos del profesional que emite recetas médicas, archivadas y valoradas.").
				FontSize(13).Muted(),
		).Gap(4),
		fluidui.NewSeparator(),
		formElement,
	).Gap(14).Fluid().MaxWidth(fluidui.Px(780))

	return scrollableFormPage(inner, 16, 20)
}

func prescriptionsPage(m *prescriptionsModel) fluidui.Element {
	return fluidui.Pages(m.mode).
		Page(prescriptionListPage, prescriptionListView(m)).
		Page(prescriptionFormPage, prescriptionFormView(m)).
		Grow(1)
}

func prescriptionListView(m *prescriptionsModel) fluidui.Element {
	kindOptions := fluidui.Computed(m.data, func(catalogData) []fluidui.SelectOption {
		return prescriptionFilterOptions()
	})
	count := fluidui.Computed(m.visible, func(rows []prescriptionListRow) string {
		if len(rows) == 1 {
			return "1 receta"
		}
		return strconv.Itoa(len(rows)) + " recetas"
	})
	hasRows := fluidui.Computed(m.visible, func(rows []prescriptionListRow) bool { return len(rows) > 0 })
	empty := fluidui.Computed(m.visible, func(rows []prescriptionListRow) bool { return len(rows) == 0 })

	header := fluidui.FlexRow(
		fluidui.FlexRow(
			fluidui.Text("Recetas").FontSize(24).Weight(700),
			fluidui.Text("").BindText(count).FontSize(12).Weight(500).Muted().Truncate(),
		).Align(fluidui.AlignCenter).Gap(10).Grow(1).Basis(fluidui.Px(200)).MinWidth(fluidui.Px(0)),
		fluidui.FlexRow(
			fluidui.Select().ID(prescriptionKindFilterID).BindOptions(kindOptions).
				BindValue(m.filterKind).Grow(1).Basis(fluidui.Px(190)).MinWidth(fluidui.Px(150)),
			fluidui.NewButton("Nueva receta", fluidui.ButtonProps{
				Icons:   fluidui.IconSlots{Trailing: lucide.Plus},
				OnClick: m.openNewForm,
			}).ID(prescriptionNewID).NoShrink(),
		).Gap(8).Align(fluidui.AlignCenter).Grow(1).Basis(fluidui.Px(360)).MinWidth(fluidui.Px(260)),
	).Wrap().Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(8).Padding(16, 20, 12, 20).NoShrink()

	tableHeader := responsiveRow("prescriptions-table-header",
		prescriptionColumns.date.header("FECHA", fluidui.TextAlignStart),
		prescriptionColumns.kind.header("TIPO", fluidui.TextAlignStart),
		prescriptionColumns.patient.header("PACIENTE", fluidui.TextAlignStart),
		prescriptionColumns.prescriber.header("PRESCRIPTOR", fluidui.TextAlignStart),
		prescriptionColumns.validity.header("VIGENCIA", fluidui.TextAlignStart),
		prescriptionColumns.archive.header("ARCHIVO", fluidui.TextAlignStart),
		prescriptionColumns.actions.header("ACCIONES", fluidui.TextAlignEnd),
	).Align(fluidui.AlignCenter).Padding(11, 10).Fluid().NoShrink()

	list := fluidui.List(m.visible, func(row prescriptionListRow) fluidui.Element {
		variant := fluidui.Outline
		if row.Retained {
			variant = fluidui.Secondary
		}
		return responsiveRow("prescriptions-row",
			prescriptionColumns.date.cell(fluidui.Text(row.IssuedLabel).FontSize(12).Muted().Truncate().Padding(0, 8)),
			prescriptionColumns.kind.cell(fluidui.Text(row.KindLabel).FontSize(12).Weight(600).Truncate().Padding(0, 8)),
			prescriptionColumns.patient.cell(fluidui.Text(row.CustomerName).FontSize(13).Weight(500).Truncate().Padding(0, 8)),
			prescriptionColumns.prescriber.cell(fluidui.Text(row.PrescriberName).FontSize(12).Muted().Truncate().Padding(0, 8)),
			prescriptionColumns.validity.cell(fluidui.Text(row.ValidLabel).FontSize(12).Muted().Truncate().Padding(0, 8)),
			prescriptionColumns.archive.cell(fluidui.FlexRow(fluidui.NewBadge(row.RetainedLabel, variant))),
			prescriptionColumns.actions.cell(fluidui.FlexRow(
				rowActionButton("prescription-view", "Ver", lucide.Eye, false, func() { m.openDetail(row.Prescription) }),
			).Justify(fluidui.JustifyEnd).Padding(0, 8)),
		).Align(fluidui.AlignCenter).Fluid().Padding(5, 0)
	}).Key(func(row prescriptionListRow) string {
		return strconv.FormatInt(row.Prescription.ID, 10)
	}).ID(prescriptionListID).Grow(1).MinHeight(fluidui.Px(0))

	emptyState := fluidui.FlexColumn(
		fluidui.NewIcon(lucide.ClipboardList, fluidui.IconOptions{Color: fluidui.ColorMutedForeground}),
		fluidui.Text("Todavía no hay recetas cargadas.").FontSize(14).Weight(600),
		fluidui.Text("Cargá una receta médica, archivada o valorada para controlar su dispensa.").
			FontSize(12).Muted().TextAlign(fluidui.TextAlignCenter),
		fluidui.NewButton("Nueva receta", fluidui.ButtonProps{
			Variant: fluidui.Outline,
			Icons:   fluidui.IconSlots{Leading: lucide.Plus},
			OnClick: m.openNewForm,
		}).ID(prescriptionNewID+"-empty"),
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
		prescriptionDetailDialog(m),
	).Fluid().Grow(1).MinHeight(fluidui.Px(0))
}

func prescriptionFormView(m *prescriptionsModel) fluidui.Element {
	kind := fluidui.FieldOf(m.form, func(f *prescriptionForm) *string { return &f.Kind })
	customer := fluidui.FieldOf(m.form, func(f *prescriptionForm) *string { return &f.CustomerID })
	prescriber := fluidui.FieldOf(m.form, func(f *prescriptionForm) *string { return &f.PrescriberID })
	issuedOn := fluidui.FieldOf(m.form, func(f *prescriptionForm) *string { return &f.IssuedOn })
	validUntil := fluidui.FieldOf(m.form, func(f *prescriptionForm) *string { return &f.ValidUntil })
	recetario := fluidui.FieldOf(m.form, func(f *prescriptionForm) *string { return &f.RecetarioNumber })
	folio := fluidui.FieldOf(m.form, func(f *prescriptionForm) *string { return &f.Folio })
	patientDoc := fluidui.FieldOf(m.form, func(f *prescriptionForm) *string { return &f.PatientDoc })
	patientAddress := fluidui.FieldOf(m.form, func(f *prescriptionForm) *string { return &f.PatientAddress })
	patientPhone := fluidui.FieldOf(m.form, func(f *prescriptionForm) *string { return &f.PatientPhone })
	notes := fluidui.FieldOf(m.form, func(f *prescriptionForm) *string { return &f.Notes })

	customerOptions := fluidui.Computed(m.data, func(data catalogData) []fluidui.SelectOption {
		out := []fluidui.SelectOption{{Value: "0", Label: "Sin paciente / cliente"}}
		for _, c := range data.Customers {
			out = append(out, fluidui.SelectOption{
				Value: strconv.FormatInt(c.ID, 10),
				Label: c.Name + " · " + customerDocTypeLabel(c.DocType) + " " + c.DocNumber,
			})
		}
		return out
	})
	prescriberOptions := fluidui.Computed(m.data, func(data catalogData) []fluidui.SelectOption {
		out := []fluidui.SelectOption{{Value: "0", Label: "Elegí un médico"}}
		for _, p := range data.Prescribers {
			label := p.Name + " · Mat. " + p.LicenseNumber
			if !p.IsActive {
				label += " (inactivo)"
			}
			out = append(out, fluidui.SelectOption{Value: strconv.FormatInt(p.ID, 10), Label: label})
		}
		return out
	})
	productOptions := fluidui.Computed(m.data, func(data catalogData) []fluidui.SelectOption {
		out := []fluidui.SelectOption{{Value: "0", Label: "Texto libre (sin producto)"}}
		for _, p := range data.Products {
			label := p.Name
			if strings.TrimSpace(p.Code) != "" {
				label += " · " + p.Code
			}
			out = append(out, fluidui.SelectOption{Value: strconv.FormatInt(p.ID, 10), Label: label})
		}
		return out
	})
	noItems := fluidui.Computed(m.items, func(items []*prescriptionItemDraft) bool { return len(items) == 0 })

	itemHeader := responsiveRow("prescription-item-header",
		prescriptionItemColumns.product.header("PRODUCTO", fluidui.TextAlignStart),
		prescriptionItemColumns.name.header("NOMBRE PRESCRIPTO", fluidui.TextAlignStart),
		prescriptionItemColumns.quantity.header("CANT.", fluidui.TextAlignStart),
		prescriptionItemColumns.instructions.header("INDICACIONES", fluidui.TextAlignStart),
		prescriptionItemColumns.remove.cell(fluidui.FlexRow()),
	).Gap(8).Align(fluidui.AlignCenter).Padding(4, 0)

	formElement := fluidui.FormOf(m.form, m.savePrescription,
		formRow(
			fluidui.Field(
				fluidui.NewSelect(fluidui.SelectProps{Options: prescriptionKindOptions()}).
					ID(prescriptionKindFieldID).BindValue(kind).Fluid(),
			).Label("Tipo de receta").Required().Grow(1).Basis(fluidui.Px(0)),
			fluidui.Field(
				fluidui.Select().ID(prescriptionPrescriberID).BindOptions(prescriberOptions).
					BindValue(prescriber).Fluid(),
			).Label("Médico prescriptor").Required().Grow(1).Basis(fluidui.Px(0)),
		),
		formRow(
			fluidui.Field(
				fluidui.Select().ID(prescriptionCustomerID).BindOptions(customerOptions).
					BindValue(customer).Fluid(),
			).Label("Paciente / cliente").Grow(1).Basis(fluidui.Px(0)),
			textFieldColumn("Recetario N°", prescriptionRecetarioID, "Ej. REC-0001", recetario, false, ""),
			textFieldColumn("Folio", prescriptionFolioID, "Ej. 001234", folio, false, ""),
		),
		formRow(
			textFieldColumn("Fecha de emisión", prescriptionIssuedID, "AAAA-MM-DD", issuedOn, true,
				"También acepta DD/MM/AAAA."),
			textFieldColumn("Vigente hasta", prescriptionValidID, "AAAA-MM-DD", validUntil, true,
				"La emisión y el vencimiento incluyen el día."),
		),
		fluidui.FlexColumn(
			formRow(
				textFieldColumn("Documento del paciente", prescriptionPatientDocID, "Ej. CI 1234567", patientDoc, false, ""),
				textFieldColumn("Domicilio del paciente", prescriptionPatientAddrID, "Ej. Calle 1 #234", patientAddress, false, ""),
				textFieldColumn("Teléfono del paciente", prescriptionPatientPhoneID, "Ej. 77712345", patientPhone, false, ""),
			),
			fluidui.Text("Documento, domicilio y teléfono son obligatorios para recetas archivadas (psicotrópicos) y valoradas (estupefacientes).").
				FontSize(11.5).Muted(),
		).Gap(4),
		fluidui.Field(
			fluidui.Textarea().ID(prescriptionNotesID).BindValue(notes).
				Placeholder("Observaciones (opcional)").Fluid(),
		).Label("Notas"),
		fluidui.NewSeparator(),
		fluidui.FlexRow(
			fluidui.Text("Ítems recetados").FontSize(14).Weight(700),
			fluidui.NewButton("Agregar ítem", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				Icons:   fluidui.IconSlots{Leading: lucide.Plus},
				OnClick: m.addItem,
			}).ID(prescriptionAddItemID).NoShrink(),
		).Wrap().Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(8),
		itemHeader,
		fluidui.List(m.items, func(draft *prescriptionItemDraft) fluidui.Element {
			return prescriptionItemRowView(m, draft, productOptions)
		}).Key(func(draft *prescriptionItemDraft) string {
			return strconv.FormatInt(draft.ID, 10)
		}).ID(prescriptionItemsListID).Height(fluidui.Px(150)),
		fluidui.Text("No hay ítems. Agregá al menos uno para guardar la receta.").FontSize(12).Muted().
			BindVisible(noItems),
		fluidui.NewSeparator(),
		fluidui.FlexRow(
			fluidui.NewButton("Guardar receta", fluidui.ButtonProps{
				Icons: fluidui.IconSlots{Leading: lucide.Check},
			}).ID(prescriptionSaveID),
			fluidui.NewButton("Cancelar", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				OnClick: m.backToList,
			}).ID(prescriptionCancelID),
		).Gap(8),
	).Gap(12)

	inner := fluidui.FlexColumn(
		fluidui.NewButton("Recetas", fluidui.ButtonProps{
			Variant: fluidui.Ghost,
			Icons:   fluidui.IconSlots{Leading: lucide.ArrowLeft},
			OnClick: m.backToList,
		}).ID(prescriptionBackID).AlignSelf(fluidui.AlignStart),
		fluidui.FlexColumn(
			fluidui.Text("Nueva receta").FontSize(24).Weight(700),
			fluidui.Text("Cargá los datos de la receta y sus ítems. Si elegís un producto, el nombre se completa solo; también podés indicar un producto por nombre.").
				FontSize(13).Muted(),
		).Gap(4),
		fluidui.NewSeparator(),
		formElement,
	).Gap(14).Fluid().MaxWidth(fluidui.Px(1040))

	return scrollableFormPage(inner, 16, 20)
}

func prescriptionItemRowView(m *prescriptionsModel, draft *prescriptionItemDraft, productOptions fluidui.Ref[[]fluidui.SelectOption]) fluidui.Element {
	product := fluidui.FieldOf(draft.form, func(f *prescriptionItemForm) *string { return &f.ProductID })
	name := fluidui.FieldOf(draft.form, func(f *prescriptionItemForm) *string { return &f.PrescribedName })
	quantity := fluidui.FieldOf(draft.form, func(f *prescriptionItemForm) *string { return &f.Quantity })
	instructions := fluidui.FieldOf(draft.form, func(f *prescriptionItemForm) *string { return &f.Instructions })
	return responsiveRow("prescription-item-row",
		prescriptionItemColumns.product.cell(fluidui.Select().BindOptions(productOptions).BindValue(product)),
		prescriptionItemColumns.name.cell(fluidui.Input().BindValue(name).Placeholder("Nombre prescripto")),
		prescriptionItemColumns.quantity.cell(fluidui.Input().BindValue(quantity).Placeholder("1")),
		prescriptionItemColumns.instructions.cell(fluidui.Input().BindValue(instructions).Placeholder("Ej. cada 8 horas")),
		prescriptionItemColumns.remove.cell(fluidui.NewButton("Quitar ítem", fluidui.ButtonProps{
			IconOnly: true,
			Variant:  fluidui.Ghost,
			Icons:    fluidui.IconSlots{Leading: lucide.X},
			OnClick:  func() { m.removeItem(draft.ID) },
		}).ID("prescription-item-remove").Size(28, 28).NoShrink().WithTooltip("Quitar ítem")),
	).Gap(8).Align(fluidui.AlignCenter).Fluid().Padding(4, 0)
}
func prescriptionDetailDialog(m *prescriptionsModel) fluidui.Element {
	title := fluidui.Computed(m.detail, func(p farmacia.Prescription) string {
		if p.ID == 0 {
			return "Receta"
		}
		return fmt.Sprintf("Receta #%d · %s", p.ID, prescriptionKindLabel(p.Kind))
	})
	kind := fluidui.Computed(m.detail, func(p farmacia.Prescription) string {
		return prescriptionKindLabel(p.Kind)
	})
	customer := fluidui.Computed2(m.detail, m.data, func(p farmacia.Prescription, data catalogData) string {
		if p.CustomerID <= 0 {
			return "Sin paciente"
		}
		for _, c := range data.Customers {
			if c.ID == p.CustomerID {
				return c.Name + " · " + customerDocTypeLabel(c.DocType) + " " + c.DocNumber
			}
		}
		return fmt.Sprintf("Cliente #%d", p.CustomerID)
	})
	prescriber := fluidui.Computed2(m.detail, m.data, func(p farmacia.Prescription, data catalogData) string {
		for _, pr := range data.Prescribers {
			if pr.ID == p.PrescriberID {
				text := pr.Name + " · Mat. " + pr.LicenseNumber
				if strings.TrimSpace(pr.Specialty) != "" {
					text += " · " + pr.Specialty
				}
				return text
			}
		}
		return fmt.Sprintf("Médico #%d", p.PrescriberID)
	})
	issued := fluidui.Computed(m.detail, func(p farmacia.Prescription) string { return dateFieldLabel(p.IssuedOn) })
	valid := fluidui.Computed(m.detail, func(p farmacia.Prescription) string { return dateFieldLabel(p.ValidUntil) })
	retained := fluidui.Computed(m.detail, func(p farmacia.Prescription) string {
		return prescriptionRetainedLabel(p.Retained)
	})
	recetario := fluidui.Computed(m.detail, func(p farmacia.Prescription) string {
		value := strings.TrimSpace(p.RecetarioNumber)
		if value == "" {
			value = "—"
		}
		return value
	})
	folio := fluidui.Computed(m.detail, func(p farmacia.Prescription) string {
		value := strings.TrimSpace(p.Folio)
		if value == "" {
			value = "—"
		}
		return value
	})
	patient := fluidui.Computed(m.detail, func(p farmacia.Prescription) string {
		parts := make([]string, 0, 3)
		if doc := strings.TrimSpace(p.PatientDoc); doc != "" {
			parts = append(parts, "Doc. "+doc)
		}
		if addr := strings.TrimSpace(p.PatientAddress); addr != "" {
			parts = append(parts, addr)
		}
		if phone := strings.TrimSpace(p.PatientPhone); phone != "" {
			parts = append(parts, "Tel. "+phone)
		}
		if len(parts) == 0 {
			return "—"
		}
		return strings.Join(parts, " · ")
	})
	notes := fluidui.Computed(m.detail, func(p farmacia.Prescription) string {
		if strings.TrimSpace(p.Notes) == "" {
			return "—"
		}
		return p.Notes
	})

	items := fluidui.List(m.detailRows, func(row prescriptionItemRow) fluidui.Element {
		remaining := row.QuantityPrescribed - row.QuantityDispensed
		return fluidui.FlexRow(
			fluidui.FlexColumn(
				fluidui.Text(row.ProductName).FontSize(12.5).Weight(600).Truncate(),
				fluidui.Text(row.Item.Instructions).FontSize(11).Muted().Truncate(),
			).Gap(1).Grow(1).Basis(fluidui.Px(0)).MinWidth(fluidui.Px(0)),
			fluidui.Text("Dispensado "+row.DispensedLabel).FontSize(12).Weight(500).
				Width(fluidui.Px(150)).NoShrink(),
			fluidui.Text(fmt.Sprintf("Faltan %d u.", remaining)).FontSize(11).Muted().
				TextAlign(fluidui.TextAlignEnd).Width(fluidui.Px(110)).NoShrink(),
		).Gap(8).Align(fluidui.AlignCenter).Fluid().Padding(4, 0)
	}).Key(func(row prescriptionItemRow) string {
		return strconv.FormatInt(row.Item.ID, 10)
	}).ID(prescriptionDetailItemsID).Height(fluidui.Px(150))

	body := fluidui.FlexColumn(
		fluidui.FlexRow(
			detailFieldHalf("Tipo", kind),
			detailFieldHalf("Paciente", customer),
		).Wrap().GapXY(10, 20).Align(fluidui.AlignStart),
		fluidui.FlexRow(
			detailFieldHalf("Prescriptor", prescriber),
			detailFieldHalf("Estado de archivo", retained),
		).Wrap().GapXY(10, 20).Align(fluidui.AlignStart),
		fluidui.FlexRow(
			detailFieldHalf("Emisión", issued),
			detailFieldHalf("Vigencia hasta", valid),
		).Wrap().GapXY(10, 20).Align(fluidui.AlignStart),
		fluidui.FlexRow(
			detailFieldHalf("Recetario", recetario),
			detailFieldHalf("Folio", folio),
		).Wrap().GapXY(10, 20).Align(fluidui.AlignStart),
		detailField("Datos del paciente", patient),
		detailField("Notas", notes),
		fluidui.NewSeparator(),
		fluidui.Text("ÍTEMS: DISPENSADO / PRESCRIPTO").FontSize(11).Weight(700).Muted(),
		items,
	).Gap(10).Fluid()

	footer := fluidui.FlexRow(
		fluidui.NewButton("Cerrar", fluidui.ButtonProps{
			Variant:     fluidui.Outline,
			CloseTarget: prescriptionDetailID,
		}).ID(prescriptionDetailCloseID),
	).Gap(8).Justify(fluidui.JustifyEnd)

	return fluidui.Dialog(body, footer).
		ID(prescriptionDetailID).
		BindOpen(m.detailOpen).
		BindTitle(title)
}

type dispensingRow struct {
	Dispensing        farmacia.Dispensing
	DateLabel         string
	KindLabel         string
	FolioLabel        string
	PrescriptionLabel string
	ProductName       string
	LotLabel          string
	QuantityLabel     string
	DispensedBy       string
}

func buildDispensingRows(data catalogData) []dispensingRow {
	prescriptions := make(map[int64]farmacia.Prescription, len(data.Prescriptions))
	for _, p := range data.Prescriptions {
		prescriptions[p.ID] = p
	}
	products := productIndex(data.Products)
	lots := make(map[int64]farmacia.Lot, len(data.Lots))
	for _, lot := range data.Lots {
		lots[lot.ID] = lot
	}
	users := make(map[int64]string, len(data.Users))
	for _, u := range data.Users {
		users[u.ID] = u.Name
	}
	rows := make([]dispensingRow, 0, len(data.Dispensings))
	for _, d := range data.Dispensings {
		dateLabel := "—"
		if !d.At.IsZero() {
			dateLabel = d.At.Format("02/01/2006 15:04")
		}
		kindLabel := "—"
		prescriptionLabel := fmt.Sprintf("Receta #%d", d.PrescriptionID)
		if p, ok := prescriptions[d.PrescriptionID]; ok {
			kindLabel = prescriptionKindLabel(p.Kind)
			parts := []string{fmt.Sprintf("Receta #%d", p.ID)}
			if recetario := strings.TrimSpace(p.RecetarioNumber); recetario != "" {
				parts = append(parts, recetario)
			}
			if folio := strings.TrimSpace(p.Folio); folio != "" {
				parts = append(parts, "Folio "+folio)
			}
			prescriptionLabel = strings.Join(parts, " · ")
		}
		productName := fmt.Sprintf("Producto #%d", d.ProductID)
		if product, ok := products[d.ProductID]; ok && strings.TrimSpace(product.Name) != "" {
			productName = product.Name
		}
		lotLabel := fmt.Sprintf("Lote #%d", d.LotID)
		if lot, ok := lots[d.LotID]; ok && strings.TrimSpace(lot.BatchNumber) != "" {
			lotLabel = lot.BatchNumber
		}
		who := users[d.DispensedBy]
		if strings.TrimSpace(who) == "" {
			who = "—"
		}
		rows = append(rows, dispensingRow{
			Dispensing:        d,
			DateLabel:         dateLabel,
			KindLabel:         kindLabel,
			FolioLabel:        fmt.Sprintf("#%d", d.Folio),
			PrescriptionLabel: prescriptionLabel,
			ProductName:       productName,
			LotLabel:          lotLabel,
			QuantityLabel:     fmt.Sprintf("%d u.", d.Quantity),
			DispensedBy:       who,
		})
	}
	return rows
}

func dispensingsPage(m *prescriptionsModel) fluidui.Element {
	rows := fluidui.Computed(m.data, func(data catalogData) []dispensingRow {
		return buildDispensingRows(data)
	})
	hasRows := fluidui.Computed(m.data, func(data catalogData) bool { return len(data.Dispensings) > 0 })
	empty := fluidui.Computed(m.data, func(data catalogData) bool { return len(data.Dispensings) == 0 })
	count := fluidui.Computed(m.data, func(data catalogData) string {
		if len(data.Dispensings) == 1 {
			return "1 dispensa"
		}
		return strconv.Itoa(len(data.Dispensings)) + " dispensas"
	})

	header := fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.FlexRow(
				fluidui.Text("Libro de dispensaciones").FontSize(24).Weight(700),
				fluidui.Text("").BindText(count).FontSize(12).Weight(500).Muted(),
			).Align(fluidui.AlignCenter).Gap(10),
			fluidui.Text("Registro inmutable de controlados con folio por tipo de receta (D.S. 25235 arts. 85-86).").
				FontSize(12).Muted(),
		).Gap(2),
	).Padding(16, 20, 12, 20).Fluid().NoShrink()

	tableHeader := responsiveRow("dispensings-table-header",
		dispensingColumns.date.header("FECHA", fluidui.TextAlignStart),
		dispensingColumns.kind.header("TIPO", fluidui.TextAlignStart),
		dispensingColumns.folio.header("FOLIO", fluidui.TextAlignStart),
		dispensingColumns.prescription.header("RECETA", fluidui.TextAlignStart),
		dispensingColumns.product.header("PRODUCTO", fluidui.TextAlignStart),
		dispensingColumns.lot.header("LOTE", fluidui.TextAlignStart),
		dispensingColumns.quantity.header("CANT.", fluidui.TextAlignEnd),
		dispensingColumns.dispensedBy.header("DISPENSÓ", fluidui.TextAlignStart),
	).Align(fluidui.AlignCenter).Padding(11, 10).Fluid().NoShrink()

	list := fluidui.List(rows, func(row dispensingRow) fluidui.Element {
		return responsiveRow("dispensings-row",
			dispensingColumns.date.cell(fluidui.Text(row.DateLabel).FontSize(11.5).Muted().Truncate().Padding(0, 8)),
			dispensingColumns.kind.cell(fluidui.Text(row.KindLabel).FontSize(12).Weight(600).Truncate().Padding(0, 8)),
			dispensingColumns.folio.cell(fluidui.Text(row.FolioLabel).FontSize(12).Weight(700).Truncate().Padding(0, 8)),
			dispensingColumns.prescription.cell(fluidui.Text(row.PrescriptionLabel).FontSize(12).Truncate().Padding(0, 8)),
			dispensingColumns.product.cell(fluidui.Text(row.ProductName).FontSize(12.5).Weight(500).Truncate().Padding(0, 8)),
			dispensingColumns.lot.cell(fluidui.Text(row.LotLabel).FontSize(12).Muted().Truncate().Padding(0, 8)),
			dispensingColumns.quantity.cell(fluidui.Text(row.QuantityLabel).FontSize(12).Weight(600).
				TextAlign(fluidui.TextAlignEnd).Truncate().Padding(0, 8)),
			dispensingColumns.dispensedBy.cell(fluidui.Text(row.DispensedBy).FontSize(12).Muted().Truncate().Padding(0, 8)),
		).Align(fluidui.AlignCenter).Fluid().Padding(5, 0)
	}).Key(func(row dispensingRow) string {
		return strconv.FormatInt(row.Dispensing.ID, 10)
	}).ID(dispensingsListID).Grow(1).MinHeight(fluidui.Px(0))

	emptyState := fluidui.FlexColumn(
		fluidui.NewIcon(lucide.ScrollText, fluidui.IconOptions{Color: fluidui.ColorMutedForeground}),
		fluidui.Text("Todavía no hay dispensaciones de controlados.").FontSize(14).Weight(600),
		fluidui.Text("Cada venta con receta archivada, valorada o de expendio restringido queda registrada acá con su folio.").
			FontSize(12).Muted().TextAlign(fluidui.TextAlignCenter),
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
