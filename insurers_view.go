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
	insurerListPage = "list"
	insurerFormPage = "form"

	policyListPage = "list"
	policyFormPage = "form"

	coberturasTabPolicies = "policies"
	coberturasTabInsurers = "insurers"

	coberturasTabsID        = "coberturas-tabs"
	coberturasTabPoliciesID = "coberturas-tab-policies"
	coberturasTabInsurersID = "coberturas-tab-insurers"

	insurerNewID    = "insurer-new"
	insurerListID   = "insurer-list"
	insurerNameID   = "insurer-name-field"
	insurerKindID   = "insurer-kind-field"
	insurerActiveID = "insurer-active-field"
	insurerSaveID   = "insurer-save"
	insurerCancelID = "insurer-cancel"
	insurerBackID   = "insurer-back"

	policyNewID       = "policy-new"
	policyListID      = "policy-list"
	policyCustomerID  = "policy-customer-field"
	policyInsurerID   = "policy-insurer-field"
	policyAffiliateID = "policy-affiliate-field"
	policyPercentID   = "policy-percent-field"
	policyValidFromID = "policy-valid-from-field"
	policyValidToID   = "policy-valid-to-field"
	policySaveID      = "policy-save"
	policyCancelID    = "policy-cancel"
	policyBackID      = "policy-back"
)

var insurerColumns = struct {
	name, kind, status, actions tableColumn
}{
	name:    tableColumn{ID: "insurers-col-name", Basis: 200, Min: 120, Grow: true},
	kind:    tableColumn{ID: "insurers-col-kind", Basis: 150, Min: 100},
	status:  tableColumn{ID: "insurers-col-status", Basis: 110, Min: 85},
	actions: tableColumn{ID: "insurers-col-actions", Basis: 90, Min: 90},
}

var policyColumns = struct {
	patient, insurer, affiliate, coverage, validity, actions tableColumn
}{
	patient:   tableColumn{ID: "policies-col-patient", Basis: 180, Min: 110, Grow: true},
	insurer:   tableColumn{ID: "policies-col-insurer", Basis: 180, Min: 110, Grow: true},
	affiliate: tableColumn{ID: "policies-col-affiliate", Basis: 130, Min: 90},
	coverage:  tableColumn{ID: "policies-col-coverage", Basis: 100, Min: 80},
	validity:  tableColumn{ID: "policies-col-validity", Basis: 210, Min: 130, HideBelow: 1000},
	actions:   tableColumn{ID: "policies-col-actions", Basis: 90, Min: 90},
}

// coberturasModel holds the Coberturas tabs: patient policies and insurers.
type coberturasModel struct {
	tab      *fluidui.Property[string]
	insurers *insurersModel
	policies *policiesModel
}

func newCoberturasModel(store *storage.Store, products *productsModel) *coberturasModel {
	return &coberturasModel{
		tab:      fluidui.NewProperty(coberturasTabPolicies),
		insurers: newInsurersModel(store, products),
		policies: newPoliciesModel(store, products),
	}
}

func (m *coberturasModel) backToList() {
	m.insurers.backToList()
	m.policies.backToList()
}

type insurerForm struct {
	ID       int64
	Name     string
	Kind     string
	IsActive bool
}

// insurersModel holds the Aseguradoras list and form.
type insurersModel struct {
	store    *storage.Store
	products *productsModel
	data     *fluidui.Property[catalogData]

	mode    *fluidui.Property[string]
	editing *fluidui.Property[bool]
	form    *fluidui.Property[insurerForm]
}

func newInsurersModel(store *storage.Store, products *productsModel) *insurersModel {
	return &insurersModel{
		store:    store,
		products: products,
		data:     products.data,
		mode:     fluidui.NewProperty(insurerListPage),
		editing:  fluidui.NewProperty(false),
		form:     fluidui.NewProperty(insurerForm{}),
	}
}

func insurerKindLabel(kind farmacia.InsurerKind) string {
	switch kind {
	case farmacia.InsurerSeguro:
		return "Seguro"
	case farmacia.InsurerCaja:
		return "Caja"
	case farmacia.InsurerSUS:
		return "SUS"
	default:
		return string(kind)
	}
}

func insurerKindOptions() []fluidui.SelectOption {
	return []fluidui.SelectOption{
		{Value: string(farmacia.InsurerSeguro), Label: "Seguro"},
		{Value: string(farmacia.InsurerCaja), Label: "Caja"},
		{Value: string(farmacia.InsurerSUS), Label: "SUS"},
	}
}

func (m *insurersModel) openNewForm() {
	m.editing.Set(false)
	m.form.Set(insurerForm{Kind: string(farmacia.InsurerCaja), IsActive: true})
	m.mode.Set(insurerFormPage)
}

func (m *insurersModel) startEdit(i farmacia.Insurer) {
	m.editing.Set(true)
	m.form.Set(insurerForm{
		ID:       i.ID,
		Name:     i.Name,
		Kind:     string(i.Kind),
		IsActive: i.IsActive,
	})
	m.mode.Set(insurerFormPage)
}

func (m *insurersModel) backToList() {
	m.editing.Set(false)
	m.form.Set(insurerForm{})
	m.mode.Set(insurerListPage)
}

func (m *insurersModel) saveInsurer(f insurerForm) error {
	insurer, err := farmacia.NewInsurer(farmacia.Insurer{
		ID:       f.ID,
		Name:     strings.TrimSpace(f.Name),
		Kind:     farmacia.InsurerKind(strings.TrimSpace(f.Kind)),
		IsActive: f.IsActive,
	})
	if err != nil {
		return errors.New(userMessage(err))
	}
	if _, err := m.store.SaveInsurer(insurer); err != nil {
		return errors.New(userMessage(err))
	}
	if err := reloadCatalog(m.store, m.products); err != nil {
		return errors.New(userMessage(err))
	}
	m.form.Set(insurerForm{})
	m.editing.Set(false)
	m.mode.Set(insurerListPage)
	return nil
}

type policyForm struct {
	ID              int64
	CustomerID      string
	InsurerID       string
	AffiliateNumber string
	CoveragePercent string
	ValidFrom       string
	ValidTo         string
}

// policiesModel holds the patient policies list and form.
type policiesModel struct {
	store    *storage.Store
	products *productsModel
	data     *fluidui.Property[catalogData]

	mode    *fluidui.Property[string]
	editing *fluidui.Property[bool]
	form    *fluidui.Property[policyForm]
	visible *fluidui.Property[[]policyListRow]
}

func newPoliciesModel(store *storage.Store, products *productsModel) *policiesModel {
	m := &policiesModel{
		store:    store,
		products: products,
		data:     products.data,
		mode:     fluidui.NewProperty(policyListPage),
		editing:  fluidui.NewProperty(false),
		form:     fluidui.NewProperty(policyForm{}),
		visible:  fluidui.NewProperty([]policyListRow{}),
	}
	m.data.Watch(func(data catalogData) { m.visible.Set(buildPolicyRows(data)) })
	m.visible.Set(buildPolicyRows(products.data.Get()))
	return m
}

func (m *policiesModel) openNewForm() {
	customerID := "0"
	if customers := m.data.Get().Customers; len(customers) > 0 {
		customerID = strconv.FormatInt(customers[0].ID, 10)
	}
	insurerID := "0"
	if insurers := m.data.Get().Insurers; len(insurers) > 0 {
		insurerID = strconv.FormatInt(insurers[0].ID, 10)
	}
	m.editing.Set(false)
	m.form.Set(policyForm{
		CustomerID: customerID,
		InsurerID:  insurerID,
		ValidFrom:  time.Now().UTC().Format("2006-01-02"),
	})
	m.mode.Set(policyFormPage)
}

func (m *policiesModel) startEdit(p farmacia.PatientPolicy) {
	m.editing.Set(true)
	m.form.Set(policyForm{
		ID:              p.ID,
		CustomerID:      strconv.FormatInt(p.CustomerID, 10),
		InsurerID:       strconv.FormatInt(p.InsurerID, 10),
		AffiliateNumber: p.AffiliateNumber,
		CoveragePercent: strconv.Itoa(p.CoveragePercent),
		ValidFrom:       dateInputLabel(p.ValidFrom),
		ValidTo:         dateInputLabel(p.ValidTo),
	})
	m.mode.Set(policyFormPage)
}

func (m *policiesModel) backToList() {
	m.editing.Set(false)
	m.form.Set(policyForm{})
	m.mode.Set(policyListPage)
}

func (m *policiesModel) savePolicy(f policyForm) error {
	customerID := parseBranchID(f.CustomerID)
	if customerID <= 0 {
		return errors.New(userMessage(farmacia.ErrCustomerRequired))
	}
	insurerID := parseBranchID(f.InsurerID)
	if insurerID <= 0 {
		return errors.New(userMessage(farmacia.ErrInsurerRequired))
	}
	percentText := strings.TrimSpace(f.CoveragePercent)
	percent, err := strconv.Atoi(percentText)
	if err != nil {
		return errors.New("El porcentaje de cobertura debe ser un número entre 0 y 100.")
	}
	if percent < 0 || percent > 100 {
		return errors.New(userMessage(farmacia.ErrInvalidCoveragePercent))
	}
	if strings.TrimSpace(f.ValidFrom) == "" {
		return errors.New("La fecha de inicio es obligatoria.")
	}
	validFrom, err := parseDateInput(f.ValidFrom)
	if err != nil {
		return errors.New("Fecha de inicio inválida: usá AAAA-MM-DD o DD/MM/AAAA.")
	}
	var validTo time.Time
	if strings.TrimSpace(f.ValidTo) != "" {
		validTo, err = parseDateInput(f.ValidTo)
		if err != nil {
			return errors.New("Fecha de fin inválida: usá AAAA-MM-DD o DD/MM/AAAA.")
		}
	}
	policy, err := farmacia.NewPatientPolicy(farmacia.PatientPolicy{
		ID:              f.ID,
		CustomerID:      customerID,
		InsurerID:       insurerID,
		AffiliateNumber: strings.TrimSpace(f.AffiliateNumber),
		CoveragePercent: percent,
		ValidFrom:       validFrom,
		ValidTo:         validTo,
	})
	if err != nil {
		return errors.New(userMessage(err))
	}
	if _, err := m.store.SavePatientPolicy(policy); err != nil {
		return errors.New(userMessage(err))
	}
	if err := reloadCatalog(m.store, m.products); err != nil {
		return errors.New(userMessage(err))
	}
	m.form.Set(policyForm{})
	m.editing.Set(false)
	m.mode.Set(policyListPage)
	return nil
}

type policyListRow struct {
	Policy         farmacia.PatientPolicy
	CustomerName   string
	InsurerName    string
	InsurerKind    string
	CoverageLabel  string
	ValidityLabel  string
	AffiliateLabel string
}

func policyValidityLabel(p farmacia.PatientPolicy) string {
	from := dateFieldLabel(p.ValidFrom)
	if p.ValidTo.IsZero() {
		return "Desde " + from
	}
	return from + " – " + dateFieldLabel(p.ValidTo)
}

func buildPolicyRows(data catalogData) []policyListRow {
	customers := make(map[int64]string, len(data.Customers))
	for _, c := range data.Customers {
		customers[c.ID] = c.Name
	}
	insurers := make(map[int64]farmacia.Insurer, len(data.Insurers))
	for _, i := range data.Insurers {
		insurers[i.ID] = i
	}
	rows := make([]policyListRow, 0, len(data.PatientPolicies))
	for _, p := range data.PatientPolicies {
		customerName := customers[p.CustomerID]
		if customerName == "" {
			customerName = fmt.Sprintf("Cliente #%d", p.CustomerID)
		}
		insurerName := fmt.Sprintf("Aseguradora #%d", p.InsurerID)
		insurerKind := "—"
		if insurer, ok := insurers[p.InsurerID]; ok {
			insurerName = insurer.Name
			insurerKind = insurerKindLabel(insurer.Kind)
		}
		affiliate := strings.TrimSpace(p.AffiliateNumber)
		if affiliate == "" {
			affiliate = "—"
		}
		rows = append(rows, policyListRow{
			Policy:         p,
			CustomerName:   customerName,
			InsurerName:    insurerName,
			InsurerKind:    insurerKind,
			CoverageLabel:  fmt.Sprintf("%d%%", p.CoveragePercent),
			ValidityLabel:  policyValidityLabel(p),
			AffiliateLabel: affiliate,
		})
	}
	return rows
}

func coberturasPage(m *coberturasModel) fluidui.Element {
	tabBar := fluidui.FlexRow(
		ventasTabButton(m.tab, coberturasTabPolicies, "Pólizas de pacientes", coberturasTabPoliciesID),
		ventasTabButton(m.tab, coberturasTabInsurers, "Aseguradoras", coberturasTabInsurersID),
	).ID(coberturasTabsID).Gap(4).Padding(3).Radius(8).
		Background(fluidui.Solid(fluidui.ColorMuted)).Fluid().NoShrink()

	pages := fluidui.Pages(m.tab).
		Page(coberturasTabPolicies, policiesPage(m.policies)).
		Page(coberturasTabInsurers, insurersPage(m.insurers)).
		Grow(1).MinHeight(fluidui.Px(0))

	return fluidui.FlexColumn(tabBar, pages).
		Gap(10).Fluid().Grow(1).MinHeight(fluidui.Px(0)).Padding(8, 12)
}

func insurersPage(m *insurersModel) fluidui.Element {
	return fluidui.Pages(m.mode).
		Page(insurerListPage, insurerListView(m)).
		Page(insurerFormPage, insurerFormView(m)).
		Grow(1)
}

func insurerListView(m *insurersModel) fluidui.Element {
	rows := fluidui.Computed(m.data, func(data catalogData) []farmacia.Insurer {
		return data.Insurers
	})
	hasRows := fluidui.Computed(m.data, func(data catalogData) bool { return len(data.Insurers) > 0 })
	empty := fluidui.Computed(m.data, func(data catalogData) bool { return len(data.Insurers) == 0 })
	count := fluidui.Computed(m.data, func(data catalogData) string {
		if len(data.Insurers) == 1 {
			return "1 aseguradora"
		}
		return strconv.Itoa(len(data.Insurers)) + " aseguradoras"
	})

	header := fluidui.FlexRow(
		fluidui.FlexRow(
			fluidui.Text("Aseguradoras y obras sociales").FontSize(24).Weight(700),
			fluidui.Text("").BindText(count).FontSize(12).Weight(500).Muted().Truncate(),
		).Align(fluidui.AlignCenter).Gap(10).Grow(1).Basis(fluidui.Px(260)).MinWidth(fluidui.Px(0)),
		fluidui.NewButton("Nueva aseguradora", fluidui.ButtonProps{
			Icons:   fluidui.IconSlots{Trailing: lucide.Plus},
			OnClick: m.openNewForm,
		}).ID(insurerNewID).NoShrink(),
	).Wrap().Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(8).Padding(16, 20, 12, 20).NoShrink()

	tableHeader := responsiveRow("insurers-table-header",
		insurerColumns.name.header("NOMBRE", fluidui.TextAlignStart),
		insurerColumns.kind.header("TIPO", fluidui.TextAlignStart),
		insurerColumns.status.header("ESTADO", fluidui.TextAlignStart),
		insurerColumns.actions.header("ACCIONES", fluidui.TextAlignEnd),
	).Align(fluidui.AlignCenter).Padding(11, 10).Fluid().NoShrink()

	list := fluidui.List(rows, func(i farmacia.Insurer) fluidui.Element {
		status := "Inactiva"
		variant := fluidui.Outline
		if i.IsActive {
			status = "Activa"
			variant = fluidui.Secondary
		}
		return responsiveRow("insurers-row",
			insurerColumns.name.cell(fluidui.Text(i.Name).FontSize(13).Weight(500).Truncate().Padding(0, 8)),
			insurerColumns.kind.cell(fluidui.Text(insurerKindLabel(i.Kind)).FontSize(12).Truncate().Padding(0, 8)),
			insurerColumns.status.cell(fluidui.FlexRow(fluidui.NewBadge(status, variant))),
			insurerColumns.actions.cell(fluidui.FlexRow(
				rowActionButton("insurer-edit", "Editar", lucide.Pencil, false, func() { m.startEdit(i) }),
			).Justify(fluidui.JustifyEnd).Padding(0, 8)),
		).Align(fluidui.AlignCenter).Fluid().Padding(5, 0)
	}).Key(func(i farmacia.Insurer) string { return strconv.FormatInt(i.ID, 10) }).
		ID(insurerListID).Grow(1).MinHeight(fluidui.Px(0))

	emptyState := fluidui.FlexColumn(
		fluidui.NewIcon(lucide.ShieldCheck, fluidui.IconOptions{Color: fluidui.ColorMutedForeground}),
		fluidui.Text("Todavía no hay aseguradoras cargadas.").FontSize(14).Weight(600),
		fluidui.Text("Cargá un seguro, una caja o el SUS para asociar pólizas a los pacientes.").
			FontSize(12).Muted().TextAlign(fluidui.TextAlignCenter),
		fluidui.NewButton("Nueva aseguradora", fluidui.ButtonProps{
			Variant: fluidui.Outline,
			Icons:   fluidui.IconSlots{Leading: lucide.Plus},
			OnClick: m.openNewForm,
		}).ID(insurerNewID+"-empty"),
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

func insurerFormView(m *insurersModel) fluidui.Element {
	name := fluidui.FieldOf(m.form, func(f *insurerForm) *string { return &f.Name })
	kind := fluidui.FieldOf(m.form, func(f *insurerForm) *string { return &f.Kind })
	active := fluidui.FieldOf(m.form, func(f *insurerForm) *bool { return &f.IsActive })

	title := fluidui.Computed(m.editing, func(editing bool) string {
		if editing {
			return "Editar aseguradora"
		}
		return "Nueva aseguradora"
	})

	formElement := fluidui.FormOf(m.form, m.saveInsurer,
		formRow(
			textFieldColumn("Nombre", insurerNameID, "Ej. Caja Nacional de Salud", name, true, ""),
			fluidui.Field(
				fluidui.NewSelect(fluidui.SelectProps{Options: insurerKindOptions()}).
					ID(insurerKindID).BindValue(kind).Fluid(),
			).Label("Tipo").Required().Grow(1).Basis(fluidui.Px(0)),
		),
		fluidui.FlexRow(
			fluidui.Text("Aseguradora activa").FontSize(13).Weight(500),
			fluidui.Switch().ID(insurerActiveID).BindChecked(active),
		).Gap(10).Align(fluidui.AlignCenter),
		fluidui.Text("Las entidades inactivas no se ofrecen para nuevas pólizas.").FontSize(11.5).Muted(),
		fluidui.FlexRow(
			fluidui.NewButton("Guardar", fluidui.ButtonProps{
				Icons: fluidui.IconSlots{Leading: lucide.Check},
			}).ID(insurerSaveID),
			fluidui.NewButton("Cancelar", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				OnClick: m.backToList,
			}).ID(insurerCancelID),
		).Gap(8),
	).Gap(12)

	inner := fluidui.FlexColumn(
		fluidui.NewButton("Aseguradoras", fluidui.ButtonProps{
			Variant: fluidui.Ghost,
			Icons:   fluidui.IconSlots{Leading: lucide.ArrowLeft},
			OnClick: m.backToList,
		}).ID(insurerBackID).AlignSelf(fluidui.AlignStart),
		fluidui.FlexColumn(
			fluidui.Text("").BindText(title).FontSize(24).Weight(700),
			fluidui.Text("Seguros, cajas y SUS que cubren total o parcialmente una venta.").
				FontSize(13).Muted(),
		).Gap(4),
		fluidui.NewSeparator(),
		formElement,
	).Gap(14).Fluid().MaxWidth(fluidui.Px(760))

	return scrollableFormPage(inner, 16, 20)
}

func policiesPage(m *policiesModel) fluidui.Element {
	return fluidui.Pages(m.mode).
		Page(policyListPage, policyListView(m)).
		Page(policyFormPage, policyFormView(m)).
		Grow(1)
}

func policyListView(m *policiesModel) fluidui.Element {
	hasRows := fluidui.Computed(m.visible, func(rows []policyListRow) bool { return len(rows) > 0 })
	empty := fluidui.Computed(m.visible, func(rows []policyListRow) bool { return len(rows) == 0 })
	count := fluidui.Computed(m.visible, func(rows []policyListRow) string {
		if len(rows) == 1 {
			return "1 póliza"
		}
		return strconv.Itoa(len(rows)) + " pólizas"
	})

	header := fluidui.FlexRow(
		fluidui.FlexRow(
			fluidui.Text("Pólizas de pacientes").FontSize(24).Weight(700),
			fluidui.Text("").BindText(count).FontSize(12).Weight(500).Muted().Truncate(),
		).Align(fluidui.AlignCenter).Gap(10).Grow(1).Basis(fluidui.Px(220)).MinWidth(fluidui.Px(0)),
		fluidui.NewButton("Nueva póliza", fluidui.ButtonProps{
			Icons:   fluidui.IconSlots{Trailing: lucide.Plus},
			OnClick: m.openNewForm,
		}).ID(policyNewID).NoShrink(),
	).Wrap().Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(8).Padding(16, 20, 12, 20).NoShrink()

	tableHeader := responsiveRow("policies-table-header",
		policyColumns.patient.header("PACIENTE", fluidui.TextAlignStart),
		policyColumns.insurer.header("ASEGURADORA", fluidui.TextAlignStart),
		policyColumns.affiliate.header("AFILIADO", fluidui.TextAlignStart),
		policyColumns.coverage.header("COBERTURA", fluidui.TextAlignEnd),
		policyColumns.validity.header("VIGENCIA", fluidui.TextAlignStart),
		policyColumns.actions.header("ACCIONES", fluidui.TextAlignEnd),
	).Align(fluidui.AlignCenter).Padding(11, 10).Fluid().NoShrink()

	list := fluidui.List(m.visible, func(row policyListRow) fluidui.Element {
		return responsiveRow("policies-row",
			policyColumns.patient.cell(fluidui.Text(row.CustomerName).FontSize(13).Weight(500).Truncate().Padding(0, 8)),
			policyColumns.insurer.cell(fluidui.FlexColumn(
				fluidui.Text(row.InsurerName).FontSize(12).Truncate(),
				fluidui.Text(row.InsurerKind).FontSize(10.5).Muted().Truncate(),
			).Gap(1).Padding(0, 8)),
			policyColumns.affiliate.cell(fluidui.Text(row.AffiliateLabel).FontSize(12).Muted().Truncate().Padding(0, 8)),
			policyColumns.coverage.cell(fluidui.Text(row.CoverageLabel).FontSize(12).Weight(600).
				TextAlign(fluidui.TextAlignEnd).Truncate().Padding(0, 8)),
			policyColumns.validity.cell(fluidui.Text(row.ValidityLabel).FontSize(11.5).Muted().Truncate().Padding(0, 8)),
			policyColumns.actions.cell(fluidui.FlexRow(
				rowActionButton("policy-edit", "Editar", lucide.Pencil, false, func() { m.startEdit(row.Policy) }),
			).Justify(fluidui.JustifyEnd).Padding(0, 8)),
		).Align(fluidui.AlignCenter).Fluid().Padding(5, 0)
	}).Key(func(row policyListRow) string {
		return strconv.FormatInt(row.Policy.ID, 10)
	}).ID(policyListID).Grow(1).MinHeight(fluidui.Px(0))

	emptyState := fluidui.FlexColumn(
		fluidui.NewIcon(lucide.HeartPulse, fluidui.IconOptions{Color: fluidui.ColorMutedForeground}),
		fluidui.Text("Todavía no hay pólizas cargadas.").FontSize(14).Weight(600),
		fluidui.Text("Asociá un paciente a una aseguradora con su porcentaje de cobertura y vigencia.").
			FontSize(12).Muted().TextAlign(fluidui.TextAlignCenter),
		fluidui.NewButton("Nueva póliza", fluidui.ButtonProps{
			Variant: fluidui.Outline,
			Icons:   fluidui.IconSlots{Leading: lucide.Plus},
			OnClick: m.openNewForm,
		}).ID(policyNewID+"-empty"),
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

func policyFormView(m *policiesModel) fluidui.Element {
	customer := fluidui.FieldOf(m.form, func(f *policyForm) *string { return &f.CustomerID })
	insurer := fluidui.FieldOf(m.form, func(f *policyForm) *string { return &f.InsurerID })
	affiliate := fluidui.FieldOf(m.form, func(f *policyForm) *string { return &f.AffiliateNumber })
	percent := fluidui.FieldOf(m.form, func(f *policyForm) *string { return &f.CoveragePercent })
	validFrom := fluidui.FieldOf(m.form, func(f *policyForm) *string { return &f.ValidFrom })
	validTo := fluidui.FieldOf(m.form, func(f *policyForm) *string { return &f.ValidTo })

	customerOptions := fluidui.Computed(m.data, func(data catalogData) []fluidui.SelectOption {
		out := []fluidui.SelectOption{{Value: "0", Label: "Elegí un cliente"}}
		for _, c := range data.Customers {
			out = append(out, fluidui.SelectOption{
				Value: strconv.FormatInt(c.ID, 10),
				Label: c.Name + " · " + customerDocTypeLabel(c.DocType) + " " + c.DocNumber,
			})
		}
		return out
	})
	insurerOptions := fluidui.Computed(m.data, func(data catalogData) []fluidui.SelectOption {
		out := []fluidui.SelectOption{{Value: "0", Label: "Elegí una aseguradora"}}
		for _, i := range data.Insurers {
			label := i.Name + " · " + insurerKindLabel(i.Kind)
			if !i.IsActive {
				label += " (inactiva)"
			}
			out = append(out, fluidui.SelectOption{Value: strconv.FormatInt(i.ID, 10), Label: label})
		}
		return out
	})
	title := fluidui.Computed(m.editing, func(editing bool) string {
		if editing {
			return "Editar póliza"
		}
		return "Nueva póliza"
	})

	formElement := fluidui.FormOf(m.form, m.savePolicy,
		formRow(
			fluidui.Field(
				fluidui.Select().ID(policyCustomerID).BindOptions(customerOptions).
					BindValue(customer).Fluid(),
			).Label("Paciente").Required().Grow(1).Basis(fluidui.Px(0)),
			fluidui.Field(
				fluidui.Select().ID(policyInsurerID).BindOptions(insurerOptions).
					BindValue(insurer).Fluid(),
			).Label("Aseguradora").Required().Grow(1).Basis(fluidui.Px(0)),
		),
		formRow(
			textFieldColumn("Número de afiliado", policyAffiliateID, "Ej. AFF-0001", affiliate, false, ""),
			textFieldColumn("Cobertura (%)", policyPercentID, "Ej. 80", percent, true,
				"Porcentaje que cubre la aseguradora sobre el total."),
		),
		formRow(
			textFieldColumn("Vigente desde", policyValidFromID, "AAAA-MM-DD", validFrom, true,
				"También acepta DD/MM/AAAA."),
			textFieldColumn("Vigente hasta", policyValidToID, "AAAA-MM-DD", validTo, false,
				"Dejala vacía si no vence."),
		),
		fluidui.FlexRow(
			fluidui.NewButton("Guardar póliza", fluidui.ButtonProps{
				Icons: fluidui.IconSlots{Leading: lucide.Check},
			}).ID(policySaveID),
			fluidui.NewButton("Cancelar", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				OnClick: m.backToList,
			}).ID(policyCancelID),
		).Gap(8),
	).Gap(12)

	inner := fluidui.FlexColumn(
		fluidui.NewButton("Pólizas", fluidui.ButtonProps{
			Variant: fluidui.Ghost,
			Icons:   fluidui.IconSlots{Leading: lucide.ArrowLeft},
			OnClick: m.backToList,
		}).ID(policyBackID).AlignSelf(fluidui.AlignStart),
		fluidui.FlexColumn(
			fluidui.Text("").BindText(title).FontSize(24).Weight(700),
			fluidui.Text("La cobertura se aplica en la venta cuando la póliza pertenece al cliente y está vigente.").
				FontSize(13).Muted(),
		).Gap(4),
		fluidui.NewSeparator(),
		formElement,
	).Gap(14).Fluid().MaxWidth(fluidui.Px(820))

	return scrollableFormPage(inner, 16, 20)
}
