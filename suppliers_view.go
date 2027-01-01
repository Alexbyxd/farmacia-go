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
	supplierListPage = "list"
	supplierFormPage = "form"

	supplierNewButtonID    = "supplier-new"
	supplierListID         = "supplier-list"
	supplierNameFieldID    = "supplier-name-field"
	supplierTaxIDFieldID   = "supplier-tax-id-field"
	supplierPhoneFieldID   = "supplier-phone-field"
	supplierEmailFieldID   = "supplier-email-field"
	supplierAddressFieldID = "supplier-address-field"
	supplierActiveFieldID  = "supplier-active-field"
	supplierSaveID         = "supplier-save"
	supplierCancelID       = "supplier-cancel"
	supplierBackID         = "supplier-back"
)

// supplierForm is the editable shape of a supplier.
type supplierForm struct {
	ID       int64
	Name     string
	TaxID    string
	Phone    string
	Email    string
	Address  string
	IsActive bool
}

// suppliersModel holds the list, form and sub-page state of Proveedores.
type suppliersModel struct {
	store    *storage.Store
	products *productsModel
	data     *fluidui.Property[catalogData]

	mode    *fluidui.Property[string]
	editing *fluidui.Property[bool]
	form    *fluidui.Property[supplierForm]
}

// newSuppliersModel builds the Proveedores state over the shared catalogue.
func newSuppliersModel(store *storage.Store, products *productsModel) *suppliersModel {
	return &suppliersModel{
		store:    store,
		products: products,
		data:     products.data,
		mode:     fluidui.NewProperty(supplierListPage),
		editing:  fluidui.NewProperty(false),
		form:     fluidui.NewProperty(supplierForm{}),
	}
}

func (m *suppliersModel) openNewForm() {
	m.editing.Set(false)
	m.form.Set(supplierForm{IsActive: true})
	m.mode.Set(supplierFormPage)
}

func (m *suppliersModel) startEdit(supplier farmacia.Supplier) {
	m.editing.Set(true)
	m.form.Set(supplierForm{
		ID:       supplier.ID,
		Name:     supplier.Name,
		TaxID:    supplier.TaxID,
		Phone:    supplier.Phone,
		Email:    supplier.Email,
		Address:  supplier.Address,
		IsActive: supplier.IsActive,
	})
	m.mode.Set(supplierFormPage)
}

func (m *suppliersModel) backToList() {
	m.editing.Set(false)
	m.form.Set(supplierForm{})
	m.mode.Set(supplierListPage)
}

// saveSupplier validates and stores the supplier, then refreshes the shared
// catalogue so purchasing sees it immediately.
func (m *suppliersModel) saveSupplier(f supplierForm) error {
	supplier, err := farmacia.NewSupplier(farmacia.Supplier{
		ID:       f.ID,
		Name:     strings.TrimSpace(f.Name),
		TaxID:    strings.TrimSpace(f.TaxID),
		Phone:    strings.TrimSpace(f.Phone),
		Email:    strings.TrimSpace(f.Email),
		Address:  strings.TrimSpace(f.Address),
		IsActive: f.IsActive,
	})
	if err != nil {
		return errors.New(userMessage(err))
	}
	if _, err := m.store.SaveSupplier(supplier); err != nil {
		return errors.New(userMessage(err))
	}
	if err := reloadCatalog(m.store, m.products); err != nil {
		return errors.New(userMessage(err))
	}
	m.form.Set(supplierForm{})
	m.editing.Set(false)
	m.mode.Set(supplierListPage)
	return nil
}

// suppliersPage shows the list and the create/edit form as two sub-pages.
func suppliersPage(m *suppliersModel) fluidui.Element {
	return fluidui.Pages(m.mode).
		Page(supplierListPage, supplierListView(m)).
		Page(supplierFormPage, supplierFormView(m)).
		Grow(1)
}

func supplierListView(m *suppliersModel) fluidui.Element {
	rows := fluidui.Computed(m.data, func(data catalogData) []farmacia.Supplier {
		return data.Suppliers
	})
	hasRows := fluidui.Computed(m.data, func(data catalogData) bool { return len(data.Suppliers) > 0 })
	empty := fluidui.Computed(m.data, func(data catalogData) bool { return len(data.Suppliers) == 0 })
	count := fluidui.Computed(m.data, func(data catalogData) string {
		if len(data.Suppliers) == 1 {
			return "1 proveedor"
		}
		return strconv.Itoa(len(data.Suppliers)) + " proveedores"
	})

	header := fluidui.FlexRow(
		fluidui.FlexRow(
			fluidui.Text("Proveedores").FontSize(24).Weight(700),
			fluidui.Text("").BindText(count).FontSize(12).Weight(500).Muted(),
		).Align(fluidui.AlignCenter).Gap(10),
		fluidui.NewButton("Nuevo proveedor", fluidui.ButtonProps{
			Icons:   fluidui.IconSlots{Trailing: lucide.Plus},
			OnClick: m.openNewForm,
		}).ID(supplierNewButtonID),
	).Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Padding(16, 20, 12, 20).NoShrink()

	tableHeader := fluidui.FlexRow(
		headerCell("NOMBRE", 0, fluidui.TextAlignStart).Grow(1).Basis(fluidui.Px(0)).MinWidth(fluidui.Px(0)),
		headerCell("NIT", 125, fluidui.TextAlignStart),
		headerCell("TELÉFONO", 130, fluidui.TextAlignStart),
		headerCell("CORREO", 190, fluidui.TextAlignStart),
		headerCell("DIRECCIÓN", 210, fluidui.TextAlignStart),
		headerCell("ESTADO", 95, fluidui.TextAlignStart),
		headerCell("ACCIONES", 90, fluidui.TextAlignEnd),
	).Align(fluidui.AlignCenter).Padding(11, 10).Fluid().NoShrink()

	list := fluidui.List(rows, func(supplier farmacia.Supplier) fluidui.Element {
		return supplierListRow(m, supplier)
	}).Key(func(supplier farmacia.Supplier) string { return strconv.FormatInt(supplier.ID, 10) }).
		ID(supplierListID).Grow(1).MinHeight(fluidui.Px(0))

	emptyState := fluidui.FlexColumn(
		fluidui.NewIcon(lucide.Truck, fluidui.IconOptions{Color: fluidui.ColorMutedForeground}),
		fluidui.Text("Todavía no hay proveedores.").FontSize(14).Weight(600),
		fluidui.Text("Cargá las droguerías o distribuidores para registrar recepciones de compra.").
			FontSize(12).Muted().TextAlign(fluidui.TextAlignCenter),
		fluidui.NewButton("Nuevo proveedor", fluidui.ButtonProps{
			Variant: fluidui.Outline,
			Icons:   fluidui.IconSlots{Leading: lucide.Plus},
			OnClick: m.openNewForm,
		}).ID(supplierNewButtonID+"-empty"),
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

func supplierListRow(m *suppliersModel, supplier farmacia.Supplier) fluidui.Element {
	valueOrDash := func(value string) string {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
		return "—"
	}
	status := "Inactivo"
	variant := fluidui.Outline
	if supplier.IsActive {
		status = "Activo"
		variant = fluidui.Secondary
	}
	return fluidui.FlexRow(
		fluidui.Text(supplier.Name).FontSize(13).Weight(500).Truncate().
			Grow(1).Basis(fluidui.Px(0)).MinWidth(fluidui.Px(0)).Padding(0, 8),
		fluidui.Text(valueOrDash(supplier.TaxID)).FontSize(12).Muted().Truncate().
			Width(fluidui.Px(125)).NoShrink().Padding(0, 8),
		fluidui.Text(valueOrDash(supplier.Phone)).FontSize(12).Muted().Truncate().
			Width(fluidui.Px(130)).NoShrink().Padding(0, 8),
		fluidui.Text(valueOrDash(supplier.Email)).FontSize(12).Muted().Truncate().
			Width(fluidui.Px(190)).NoShrink().Padding(0, 8),
		fluidui.Text(valueOrDash(supplier.Address)).FontSize(12).Muted().Truncate().
			Width(fluidui.Px(210)).NoShrink().Padding(0, 8),
		fluidui.FlexRow(fluidui.NewBadge(status, variant)).
			Width(fluidui.Px(95)).NoShrink(),
		fluidui.FlexRow(
			rowActionButton("supplier-edit", "Editar", lucide.Pencil, false, func() { m.startEdit(supplier) }),
		).Justify(fluidui.JustifyEnd).Width(fluidui.Px(90)).NoShrink().Padding(0, 8),
	).Align(fluidui.AlignCenter).Fluid().Padding(5, 0)
}

func supplierFormView(m *suppliersModel) fluidui.Element {
	name := fluidui.FieldOf(m.form, func(f *supplierForm) *string { return &f.Name })
	taxID := fluidui.FieldOf(m.form, func(f *supplierForm) *string { return &f.TaxID })
	phone := fluidui.FieldOf(m.form, func(f *supplierForm) *string { return &f.Phone })
	email := fluidui.FieldOf(m.form, func(f *supplierForm) *string { return &f.Email })
	address := fluidui.FieldOf(m.form, func(f *supplierForm) *string { return &f.Address })
	active := fluidui.FieldOf(m.form, func(f *supplierForm) *bool { return &f.IsActive })

	title := fluidui.Computed(m.editing, func(editing bool) string {
		if editing {
			return "Editar proveedor"
		}
		return "Nuevo proveedor"
	})

	formElement := fluidui.FormOf(m.form, m.saveSupplier,
		fluidui.FlexRow(
			textFieldColumn("Nombre o razón social", supplierNameFieldID, "Ej. Droguería Andina S.R.L.", name, true, ""),
			textFieldColumn("NIT", supplierTaxIDFieldID, "Ej. 1020301024", taxID, false, "Número de identificación tributaria."),
		).Gap(12).Align(fluidui.AlignStart),
		fluidui.FlexRow(
			textFieldColumn("Teléfono", supplierPhoneFieldID, "Ej. 2-222-3333", phone, false, ""),
			textFieldColumn("Correo", supplierEmailFieldID, "Ej. ventas@proveedor.bo", email, false, ""),
		).Gap(12).Align(fluidui.AlignStart),
		textFieldColumn("Dirección", supplierAddressFieldID, "Ej. Zona Central, calle 5", address, false, ""),
		fluidui.FlexRow(
			fluidui.Text("Proveedor activo").FontSize(13).Weight(500),
			fluidui.Switch().ID(supplierActiveFieldID).BindChecked(active),
		).Gap(10).Align(fluidui.AlignCenter),
		fluidui.Text("Los proveedores inactivos quedan ocultos para nuevas compras.").FontSize(11.5).Muted(),
		fluidui.FlexRow(
			fluidui.NewButton("Guardar", fluidui.ButtonProps{
				Icons: fluidui.IconSlots{Leading: lucide.Check},
			}).ID(supplierSaveID),
			fluidui.NewButton("Cancelar", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				OnClick: m.backToList,
			}).ID(supplierCancelID),
		).Gap(8),
	).Gap(12)

	inner := fluidui.FlexColumn(
		fluidui.NewButton("Proveedores", fluidui.ButtonProps{
			Variant: fluidui.Ghost,
			Icons:   fluidui.IconSlots{Leading: lucide.ArrowLeft},
			OnClick: m.backToList,
		}).ID(supplierBackID).AlignSelf(fluidui.AlignStart),
		fluidui.FlexColumn(
			fluidui.Text("").BindText(title).FontSize(24).Weight(700),
			fluidui.Text("Cargá los datos del proveedor para asociarlo a las recepciones de compra.").
				FontSize(13).Muted(),
		).Gap(4),
		fluidui.NewSeparator(),
		formElement,
	).Gap(14).Width(fluidui.Px(760))

	return fluidui.FlexColumn(inner).Padding(24, 20).Grow(1).Align(fluidui.AlignStart)
}
