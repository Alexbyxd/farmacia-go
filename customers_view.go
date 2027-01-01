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
	customerListPage = "list"
	customerFormPage = "form"

	customerNewButtonID    = "customer-new"
	customerListID         = "customer-list"
	customerDocTypeFieldID = "customer-doc-type-field"
	customerDocFieldID     = "customer-doc-field"
	customerNameFieldID    = "customer-name-field"
	customerPhoneFieldID   = "customer-phone-field"
	customerAddressFieldID = "customer-address-field"
	customerSaveID         = "customer-save"
	customerCancelID       = "customer-cancel"
	customerBackID         = "customer-back"
)

var customerColumns = struct {
	name, document, phone, address, actions tableColumn
}{
	name:     tableColumn{ID: "customers-col-name", Basis: 200, Min: 120, Grow: true},
	document: tableColumn{ID: "customers-col-document", Basis: 170, Min: 120},
	phone:    tableColumn{ID: "customers-col-phone", Basis: 140, Min: 100},
	address:  tableColumn{ID: "customers-col-address", Basis: 200, Min: 110, Grow: true},
	actions:  tableColumn{ID: "customers-col-actions", Basis: 90, Min: 90},
}

// customerForm is the editable shape of a customer.
type customerForm struct {
	ID        int64
	DocType   string
	DocNumber string
	Name      string
	Phone     string
	Address   string
}

// customersModel holds the Clientes list and form inside Ventas.
type customersModel struct {
	store    *storage.Store
	products *productsModel
	data     *fluidui.Property[catalogData]

	mode    *fluidui.Property[string]
	editing *fluidui.Property[bool]
	form    *fluidui.Property[customerForm]
}

func newCustomersModel(store *storage.Store, products *productsModel) *customersModel {
	return &customersModel{
		store:    store,
		products: products,
		data:     products.data,
		mode:     fluidui.NewProperty(customerListPage),
		editing:  fluidui.NewProperty(false),
		form:     fluidui.NewProperty(customerForm{}),
	}
}

// customerDocTypeOptions lists the Bolivian identity documents a customer can show.
func customerDocTypeOptions() []fluidui.SelectOption {
	return []fluidui.SelectOption{
		{Value: string(farmacia.CustomerCI), Label: "CI — Cédula de identidad"},
		{Value: string(farmacia.CustomerCE), Label: "CE — Cédula de extranjería"},
		{Value: string(farmacia.CustomerNIT), Label: "NIT — Número de identificación tributaria"},
		{Value: string(farmacia.CustomerPassport), Label: "Pasaporte"},
	}
}

// customerDocTypeLabel is the short name shown beside a customer document.
func customerDocTypeLabel(docType farmacia.CustomerDocType) string {
	switch docType {
	case farmacia.CustomerCI:
		return "CI"
	case farmacia.CustomerCE:
		return "CE"
	case farmacia.CustomerNIT:
		return "NIT"
	case farmacia.CustomerPassport:
		return "Pasaporte"
	default:
		return string(docType)
	}
}

func (m *customersModel) openNewForm() {
	m.editing.Set(false)
	m.form.Set(customerForm{DocType: string(farmacia.CustomerCI)})
	m.mode.Set(customerFormPage)
}

func (m *customersModel) startEdit(customer farmacia.Customer) {
	m.editing.Set(true)
	m.form.Set(customerForm{
		ID:        customer.ID,
		DocType:   string(customer.DocType),
		DocNumber: customer.DocNumber,
		Name:      customer.Name,
		Phone:     customer.Phone,
		Address:   customer.Address,
	})
	m.mode.Set(customerFormPage)
}

func (m *customersModel) backToList() {
	m.editing.Set(false)
	m.form.Set(customerForm{})
	m.mode.Set(customerListPage)
}

// saveCustomer validates and stores a customer, then refreshes the shared
// catalogue so the sale screen can pick it immediately.
func (m *customersModel) saveCustomer(f customerForm) error {
	customer, err := farmacia.NewCustomer(farmacia.Customer{
		ID:        f.ID,
		Name:      strings.TrimSpace(f.Name),
		DocType:   farmacia.CustomerDocType(strings.TrimSpace(f.DocType)),
		DocNumber: strings.TrimSpace(f.DocNumber),
		Phone:     strings.TrimSpace(f.Phone),
		Address:   strings.TrimSpace(f.Address),
	})
	if err != nil {
		return errors.New(userMessage(err))
	}
	for _, existing := range m.data.Get().Customers {
		if existing.ID != customer.ID &&
			existing.DocType == customer.DocType &&
			strings.EqualFold(strings.TrimSpace(existing.DocNumber), customer.DocNumber) {
			return errors.New("Ya existe un cliente con ese documento.")
		}
	}
	if _, err := m.store.SaveCustomer(customer); err != nil {
		return errors.New(userMessage(err))
	}
	if err := reloadCatalog(m.store, m.products); err != nil {
		return errors.New(userMessage(err))
	}
	m.form.Set(customerForm{})
	m.editing.Set(false)
	m.mode.Set(customerListPage)
	return nil
}

func customersTabView(m *customersModel) fluidui.Element {
	return fluidui.Pages(m.mode).
		Page(customerListPage, customerListView(m)).
		Page(customerFormPage, customerFormView(m)).
		Grow(1)
}

func customerListView(m *customersModel) fluidui.Element {
	rows := fluidui.Computed(m.data, func(data catalogData) []farmacia.Customer {
		return data.Customers
	})
	hasRows := fluidui.Computed(m.data, func(data catalogData) bool { return len(data.Customers) > 0 })
	empty := fluidui.Computed(m.data, func(data catalogData) bool { return len(data.Customers) == 0 })
	count := fluidui.Computed(m.data, func(data catalogData) string {
		if len(data.Customers) == 1 {
			return "1 cliente"
		}
		return strconv.Itoa(len(data.Customers)) + " clientes"
	})

	header := fluidui.FlexRow(
		fluidui.FlexRow(
			fluidui.Text("Clientes").FontSize(24).Weight(700),
			fluidui.Text("").BindText(count).FontSize(12).Weight(500).Muted().Truncate(),
		).Align(fluidui.AlignCenter).Gap(10).Grow(1).Basis(fluidui.Px(220)).MinWidth(fluidui.Px(0)),
		fluidui.NewButton("Nuevo cliente", fluidui.ButtonProps{
			Icons:   fluidui.IconSlots{Trailing: lucide.Plus},
			OnClick: m.openNewForm,
		}).ID(customerNewButtonID).NoShrink(),
	).Wrap().Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(8).Padding(4, 0, 12, 0).NoShrink()

	tableHeader := responsiveRow("customers-table-header",
		customerColumns.name.header("NOMBRE", fluidui.TextAlignStart),
		customerColumns.document.header("DOCUMENTO", fluidui.TextAlignStart),
		customerColumns.phone.header("TELÉFONO", fluidui.TextAlignStart),
		customerColumns.address.header("DIRECCIÓN", fluidui.TextAlignStart),
		customerColumns.actions.header("ACCIONES", fluidui.TextAlignEnd),
	).Align(fluidui.AlignCenter).Padding(11, 10).Fluid().NoShrink()

	list := fluidui.List(rows, func(customer farmacia.Customer) fluidui.Element {
		return customerListRow(m, customer)
	}).Key(func(customer farmacia.Customer) string { return strconv.FormatInt(customer.ID, 10) }).
		ID(customerListID).Grow(1).MinHeight(fluidui.Px(0))

	emptyState := fluidui.FlexColumn(
		fluidui.NewIcon(lucide.Users, fluidui.IconOptions{Color: fluidui.ColorMutedForeground}),
		fluidui.Text("Todavía no hay clientes cargados.").FontSize(14).Weight(600),
		fluidui.Text("Cargá un cliente para asociarlo a una venta y guardar su documento.").
			FontSize(12).Muted().TextAlign(fluidui.TextAlignCenter),
		fluidui.NewButton("Nuevo cliente", fluidui.ButtonProps{
			Variant: fluidui.Outline,
			Icons:   fluidui.IconSlots{Leading: lucide.Plus},
			OnClick: m.openNewForm,
		}).ID(customerNewButtonID+"-empty"),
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
		fluidui.FlexColumn(body).Padding(16, 20, 12, 20).Grow(1).MinHeight(fluidui.Px(0)),
	).Fluid().Grow(1).MinHeight(fluidui.Px(0))
}

func customerListRow(m *customersModel, customer farmacia.Customer) fluidui.Element {
	valueOrDash := func(value string) string {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
		return "—"
	}
	document := customerDocTypeLabel(customer.DocType) + " " + customer.DocNumber
	return responsiveRow("customers-row",
		customerColumns.name.cell(fluidui.Text(customer.Name).FontSize(13).Weight(500).Truncate().Padding(0, 8)),
		customerColumns.document.cell(fluidui.Text(document).FontSize(12).Muted().Truncate().Padding(0, 8)),
		customerColumns.phone.cell(fluidui.Text(valueOrDash(customer.Phone)).FontSize(12).Muted().Truncate().Padding(0, 8)),
		customerColumns.address.cell(fluidui.Text(valueOrDash(customer.Address)).FontSize(12).Muted().Truncate().Padding(0, 8)),
		customerColumns.actions.cell(fluidui.FlexRow(
			rowActionButton("customer-edit", "Editar", lucide.Pencil, false, func() { m.startEdit(customer) }),
		).Justify(fluidui.JustifyEnd).Padding(0, 8)),
	).Align(fluidui.AlignCenter).Fluid().Padding(5, 0)
}

func customerFormView(m *customersModel) fluidui.Element {
	docType := fluidui.FieldOf(m.form, func(f *customerForm) *string { return &f.DocType })
	docNumber := fluidui.FieldOf(m.form, func(f *customerForm) *string { return &f.DocNumber })
	name := fluidui.FieldOf(m.form, func(f *customerForm) *string { return &f.Name })
	phone := fluidui.FieldOf(m.form, func(f *customerForm) *string { return &f.Phone })
	address := fluidui.FieldOf(m.form, func(f *customerForm) *string { return &f.Address })

	title := fluidui.Computed(m.editing, func(editing bool) string {
		if editing {
			return "Editar cliente"
		}
		return "Nuevo cliente"
	})

	formElement := fluidui.FormOf(m.form, m.saveCustomer,
		formRow(
			fluidui.Field(
				fluidui.NewSelect(fluidui.SelectProps{Options: customerDocTypeOptions()}).
					ID(customerDocTypeFieldID).BindValue(docType).Fluid(),
			).Label("Tipo de documento").Required().Grow(1).Basis(fluidui.Px(0)),
			fluidui.Field(
				fluidui.Input().ID(customerDocFieldID).BindValue(docNumber).
					Placeholder("Ej. 1234567").Fluid(),
			).Label("Número de documento").Required().Grow(1).Basis(fluidui.Px(0)),
		),
		formRow(textFieldColumn("Nombre o razón social", customerNameFieldID, "Ej. Ana Pérez", name, true, "")),
		formRow(
			textFieldColumn("Teléfono", customerPhoneFieldID, "Ej. 777-12345", phone, false, ""),
			textFieldColumn("Dirección", customerAddressFieldID, "Ej. Av. 16 de Julio 1234", address, false, ""),
		),
		fluidui.FlexRow(
			fluidui.NewButton("Guardar", fluidui.ButtonProps{
				Icons: fluidui.IconSlots{Leading: lucide.Check},
			}).ID(customerSaveID),
			fluidui.NewButton("Cancelar", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				OnClick: m.backToList,
			}).ID(customerCancelID),
		).Gap(8),
	).Gap(12)

	inner := fluidui.FlexColumn(
		fluidui.NewButton("Clientes", fluidui.ButtonProps{
			Variant: fluidui.Ghost,
			Icons:   fluidui.IconSlots{Leading: lucide.ArrowLeft},
			OnClick: m.backToList,
		}).ID(customerBackID).AlignSelf(fluidui.AlignStart),
		fluidui.FlexColumn(
			fluidui.Text("").BindText(title).FontSize(24).Weight(700),
			fluidui.Text("El documento del cliente queda guardado como respaldo en la venta.").
				FontSize(13).Muted(),
		).Gap(4),
		fluidui.NewSeparator(),
		formElement,
	).Gap(14).Fluid().MaxWidth(fluidui.Px(780))

	return scrollableFormPage(inner, 16, 20)
}
