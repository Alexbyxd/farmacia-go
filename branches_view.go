package main

import (
	"errors"
	"strconv"
	"strings"

	"farmacia-go/internal/farmacia"
	"farmacia-go/internal/storage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	branchListPage = "list"
	branchFormPage = "form"

	branchNewButtonID    = "branch-new"
	branchListID         = "branch-list"
	branchCodeFieldID    = "branch-code-field"
	branchNameFieldID    = "branch-name-field"
	branchAddressFieldID = "branch-address-field"
	branchPhoneFieldID   = "branch-phone-field"
	branchActiveFieldID  = "branch-active-field"
	branchSaveID         = "branch-save"
	branchCancelID       = "branch-cancel"
	branchBackID         = "branch-back"
)

var branchColumns = struct {
	code, name, address, phone, status, actions tableColumn
}{
	code:    tableColumn{ID: "branches-col-code", Basis: 90, Min: 64},
	name:    tableColumn{ID: "branches-col-name", Basis: 180, Min: 120, Grow: true},
	address: tableColumn{ID: "branches-col-address", Basis: 220, Min: 140},
	phone:   tableColumn{ID: "branches-col-phone", Basis: 120, Min: 90},
	status:  tableColumn{ID: "branches-col-status", Basis: 96, Min: 84},
	actions: tableColumn{ID: "branches-col-actions", Basis: 90, Min: 90},
}

// branchForm is the editable shape of a branch.
type branchForm struct {
	ID       int64
	Code     string
	Name     string
	Address  string
	Phone    string
	IsActive bool
}

// branchesModel holds the list, form and sub-page state of Sucursales.
type branchesModel struct {
	store    *storage.Store
	products *productsModel
	data     *fluidui.Property[catalogData]

	mode    *fluidui.Property[string]
	editing *fluidui.Property[bool]
	form    *fluidui.Property[branchForm]
}

// newBranchesModel builds the Sucursales state over the shared catalogue.
func newBranchesModel(store *storage.Store, products *productsModel) *branchesModel {
	return &branchesModel{
		store:    store,
		products: products,
		data:     products.data,
		mode:     fluidui.NewProperty(branchListPage),
		editing:  fluidui.NewProperty(false),
		form:     fluidui.NewProperty(branchForm{}),
	}
}

func (m *branchesModel) openNewForm() {
	m.editing.Set(false)
	m.form.Set(branchForm{IsActive: true})
	m.mode.Set(branchFormPage)
}

func (m *branchesModel) startEdit(branch farmacia.Branch) {
	m.editing.Set(true)
	m.form.Set(branchForm{
		ID:       branch.ID,
		Code:     branch.Code,
		Name:     branch.Name,
		Address:  branch.Address,
		Phone:    branch.Phone,
		IsActive: branch.IsActive,
	})
	m.mode.Set(branchFormPage)
}

func (m *branchesModel) backToList() {
	m.editing.Set(false)
	m.form.Set(branchForm{})
	m.mode.Set(branchListPage)
}

// saveBranch validates and stores the branch, then refreshes every screen that
// shows branches, such as the Products branch selector.
func (m *branchesModel) saveBranch(f branchForm) error {
	code := strings.TrimSpace(f.Code)
	name := strings.TrimSpace(f.Name)
	branch, err := farmacia.NewBranch(farmacia.Branch{
		ID:       f.ID,
		Code:     code,
		Name:     name,
		Address:  strings.TrimSpace(f.Address),
		Phone:    strings.TrimSpace(f.Phone),
		IsActive: f.IsActive,
	})
	if err != nil {
		return errors.New(userMessage(err))
	}
	for _, existing := range m.data.Get().Branches {
		if existing.ID != branch.ID && strings.EqualFold(strings.TrimSpace(existing.Code), branch.Code) {
			return errors.New("Ya existe una sucursal con ese código.")
		}
	}
	if _, err := m.store.SaveBranch(branch); err != nil {
		return errors.New(userMessage(err))
	}
	if err := reloadCatalog(m.store, m.products); err != nil {
		return errors.New(userMessage(err))
	}
	m.form.Set(branchForm{})
	m.editing.Set(false)
	m.mode.Set(branchListPage)
	return nil
}

// branchesPage shows the list and the create/edit form as two sub-pages.
func branchesPage(m *branchesModel) fluidui.Element {
	return fluidui.Pages(m.mode).
		Page(branchListPage, branchListView(m)).
		Page(branchFormPage, branchFormView(m)).
		Grow(1)
}

func branchListView(m *branchesModel) fluidui.Element {
	rows := fluidui.Computed(m.data, func(data catalogData) []farmacia.Branch {
		return data.Branches
	})
	hasRows := fluidui.Computed(m.data, func(data catalogData) bool { return len(data.Branches) > 0 })
	empty := fluidui.Computed(m.data, func(data catalogData) bool { return len(data.Branches) == 0 })
	count := fluidui.Computed(m.data, func(data catalogData) string {
		if len(data.Branches) == 1 {
			return "1 sucursal"
		}
		return strconv.Itoa(len(data.Branches)) + " sucursales"
	})

	header := fluidui.FlexRow(
		fluidui.FlexRow(
			fluidui.Text("Sucursales").FontSize(24).Weight(700),
			fluidui.Text("").BindText(count).FontSize(12).Weight(500).Muted().Truncate(),
		).Align(fluidui.AlignCenter).Gap(10).Grow(1).Basis(fluidui.Px(220)).MinWidth(fluidui.Px(0)),
		fluidui.NewButton("Nueva sucursal", fluidui.ButtonProps{
			Icons:   fluidui.IconSlots{Trailing: lucide.Plus},
			OnClick: m.openNewForm,
		}).ID(branchNewButtonID).NoShrink(),
	).Wrap().Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(8).Padding(16, 20, 12, 20).NoShrink()

	tableHeader := responsiveRow("branches-table-header",
		branchColumns.code.header("CÓDIGO", fluidui.TextAlignStart),
		branchColumns.name.header("NOMBRE", fluidui.TextAlignStart),
		branchColumns.address.header("DIRECCIÓN", fluidui.TextAlignStart),
		branchColumns.phone.header("TELÉFONO", fluidui.TextAlignStart),
		branchColumns.status.header("ESTADO", fluidui.TextAlignStart),
		branchColumns.actions.header("ACCIONES", fluidui.TextAlignEnd),
	).Align(fluidui.AlignCenter).Padding(11, 10).Fluid().NoShrink()

	list := fluidui.List(rows, func(branch farmacia.Branch) fluidui.Element {
		return branchListRow(m, branch)
	}).Key(func(branch farmacia.Branch) string { return strconv.FormatInt(branch.ID, 10) }).
		ID(branchListID).Grow(1).MinHeight(fluidui.Px(0))

	emptyState := fluidui.FlexColumn(
		fluidui.NewIcon(lucide.Building, fluidui.IconOptions{Color: fluidui.ColorMutedForeground}),
		fluidui.Text("Todavía no hay sucursales.").FontSize(14).Weight(600),
		fluidui.Text("Creá la primera para separar stock, caja y compras por sucursal.").FontSize(12).Muted().
			TextAlign(fluidui.TextAlignCenter),
		fluidui.NewButton("Nueva sucursal", fluidui.ButtonProps{
			Variant: fluidui.Outline,
			Icons:   fluidui.IconSlots{Leading: lucide.Plus},
			OnClick: m.openNewForm,
		}).ID(branchNewButtonID+"-empty"),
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

func branchListRow(m *branchesModel, branch farmacia.Branch) fluidui.Element {
	address := strings.TrimSpace(branch.Address)
	if address == "" {
		address = "—"
	}
	phone := strings.TrimSpace(branch.Phone)
	if phone == "" {
		phone = "—"
	}
	status := "Inactiva"
	variant := fluidui.Outline
	if branch.IsActive {
		status = "Activa"
		variant = fluidui.Secondary
	}
	return responsiveRow("branches-row",
		branchColumns.code.cell(fluidui.Text(branch.Code).FontSize(12).Weight(600).Truncate().Padding(0, 8)),
		branchColumns.name.cell(fluidui.Text(branch.Name).FontSize(13).Weight(500).Truncate().Padding(0, 8)),
		branchColumns.address.cell(fluidui.Text(address).FontSize(12).Muted().Truncate().Padding(0, 8)),
		branchColumns.phone.cell(fluidui.Text(phone).FontSize(12).Muted().Truncate().Padding(0, 8)),
		branchColumns.status.cell(fluidui.FlexRow(fluidui.NewBadge(status, variant))),
		branchColumns.actions.cell(fluidui.FlexRow(
			rowActionButton("branch-edit", "Editar", lucide.Pencil, false, func() { m.startEdit(branch) }),
		).Justify(fluidui.JustifyEnd).Padding(0, 8)),
	).Align(fluidui.AlignCenter).Fluid().Padding(5, 0)
}

func branchFormView(m *branchesModel) fluidui.Element {
	code := fluidui.FieldOf(m.form, func(f *branchForm) *string { return &f.Code })
	name := fluidui.FieldOf(m.form, func(f *branchForm) *string { return &f.Name })
	address := fluidui.FieldOf(m.form, func(f *branchForm) *string { return &f.Address })
	phone := fluidui.FieldOf(m.form, func(f *branchForm) *string { return &f.Phone })
	active := fluidui.FieldOf(m.form, func(f *branchForm) *bool { return &f.IsActive })

	notEditing := fluidui.Computed(m.editing, func(editing bool) bool { return !editing })
	title := fluidui.Computed(m.editing, func(editing bool) string {
		if editing {
			return "Editar sucursal"
		}
		return "Nueva sucursal"
	})

	codeField := fluidui.Field(
		fluidui.Input().ID(branchCodeFieldID).BindValue(code).BindEnabled(notEditing).
			Placeholder("Ej. CASA").Fluid(),
	).Label("Código").Required().Grow(1).Basis(fluidui.Px(0))
	codeColumn := fluidui.FlexColumn(
		codeField,
		fluidui.Text("Código corto único. No se puede cambiar una vez guardado.").
			FontSize(11.5).Muted().BindVisible(m.editing),
	).Gap(4).Grow(1).Basis(fluidui.Px(0))

	nameField := fluidui.Field(
		fluidui.Input().ID(branchNameFieldID).BindValue(name).
			Placeholder("Ej. Casa central").Fluid(),
	).Label("Nombre").Required().Grow(1).Basis(fluidui.Px(0))

	formElement := fluidui.FormOf(m.form, m.saveBranch,
		formRow(
			codeColumn,
			nameField,
		),
		formRow(
			textFieldColumn("Dirección", branchAddressFieldID, "Ej. Av. 16 de Julio 1234", address, false, ""),
			textFieldColumn("Teléfono", branchPhoneFieldID, "Ej. 2-222-3333", phone, false, ""),
		),
		fluidui.FlexRow(
			fluidui.Text("Sucursal activa").FontSize(13).Weight(500),
			fluidui.Switch().ID(branchActiveFieldID).BindChecked(active),
		).Gap(10).Align(fluidui.AlignCenter),
		fluidui.Text("Las sucursales inactivas quedan ocultas para nuevas operaciones.").FontSize(11.5).Muted(),
		fluidui.FlexRow(
			fluidui.NewButton("Guardar", fluidui.ButtonProps{
				Icons: fluidui.IconSlots{Leading: lucide.Check},
			}).ID(branchSaveID),
			fluidui.NewButton("Cancelar", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				OnClick: m.backToList,
			}).ID(branchCancelID),
		).Gap(8),
	).Gap(12)

	inner := fluidui.FlexColumn(
		fluidui.NewButton("Sucursales", fluidui.ButtonProps{
			Variant: fluidui.Ghost,
			Icons:   fluidui.IconSlots{Leading: lucide.ArrowLeft},
			OnClick: m.backToList,
		}).ID(branchBackID).AlignSelf(fluidui.AlignStart),
		fluidui.FlexColumn(
			fluidui.Text("").BindText(title).FontSize(24).Weight(700),
			fluidui.Text("Cada sucursal o depósito tiene su propio stock, caja y compras.").
				FontSize(13).Muted(),
		).Gap(4),
		fluidui.NewSeparator(),
		formElement,
	).Gap(14).Fluid().MaxWidth(fluidui.Px(760))

	return scrollableFormPage(inner, 24, 20)
}
