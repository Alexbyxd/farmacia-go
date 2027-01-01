package main

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"farmacia-go/internal/farmacia"
	"farmacia-go/internal/storage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	cashBranchFieldID     = "cash-branch-field"
	cashPOSFieldID        = "cash-pos-field"
	cashNewPOSButtonID    = "cash-new-pos"
	cashOpenButtonID      = "cash-open"
	cashOpenAmountFieldID = "cash-open-amount"
	cashOpenCardID        = "cash-open-card"
	cashNoPOSID           = "cash-no-pos"
	cashMovementListID    = "cash-movements-list"
	cashMovementKindID    = "cash-movement-kind"
	cashMovementAmountID  = "cash-movement-amount"
	cashMovementReasonID  = "cash-movement-reason"
	cashMovementAddID     = "cash-movement-add"
	cashCloseButtonID     = "cash-close-button"
	cashCloseDialogID     = "cash-close-dialog"
	cashCloseCountedID    = "cash-close-counted"
	cashCloseConfirmID    = "cash-close-confirm"
	cashCloseCancelID     = "cash-close-cancel"
	cashPOSDialogID       = "cash-pos-dialog"
	cashPOSCodeFieldID    = "cash-pos-code-field"
	cashPOSNameFieldID    = "cash-pos-name-field"
	cashPOSSaveID         = "cash-pos-save"
	cashPOSCancelID       = "cash-pos-cancel"
)

var cashMovementColumns = struct {
	kind, amount, reason, at tableColumn
}{
	kind:   tableColumn{ID: "cash-movement-col-kind", Basis: 96, Min: 96},
	amount: tableColumn{ID: "cash-movement-col-amount", Basis: 130, Min: 95},
	reason: tableColumn{ID: "cash-movement-col-reason", Basis: 180, Min: 100, Grow: true},
	at:     tableColumn{ID: "cash-movement-col-at", Basis: 120, Min: 100, HideBelow: 1000},
}

// posForm is the editable shape of a point of sale while it is being created.
type posForm struct {
	Code string
	Name string
}

// cashModel holds the Caja state inside Ventas.
type cashModel struct {
	store    *storage.Store
	products *productsModel
	data     *fluidui.Property[catalogData]

	branch *fluidui.Property[string]
	pos    *fluidui.Property[string]

	hasPOS            *fluidui.Property[bool]
	posName           *fluidui.Property[string]
	hasSession        *fluidui.Property[bool]
	session           *fluidui.Property[farmacia.CashSession]
	movements         *fluidui.Property[[]farmacia.CashMovement]
	expectedCents     *fluidui.Property[int64]
	expectedText      *fluidui.Property[string]
	cashSalesText     *fluidui.Property[string]
	openingText       *fluidui.Property[string]
	sessionOpenedText *fluidui.Property[string]

	openAmount *fluidui.Property[string]

	movKind   *fluidui.Property[string]
	movAmount *fluidui.Property[string]
	movReason *fluidui.Property[string]

	closeOpen    *fluidui.Property[bool]
	closeCounted *fluidui.Property[string]
	closeMessage *fluidui.Property[string]

	posOpen *fluidui.Property[bool]
	posForm *fluidui.Property[posForm]
}

func newCashModel(store *storage.Store, products *productsModel) *cashModel {
	m := &cashModel{
		store:             store,
		products:          products,
		data:              products.data,
		branch:            fluidui.NewProperty(""),
		pos:               fluidui.NewProperty(""),
		hasPOS:            fluidui.NewProperty(false),
		posName:           fluidui.NewProperty(""),
		hasSession:        fluidui.NewProperty(false),
		session:           fluidui.NewProperty(farmacia.CashSession{}),
		movements:         fluidui.NewProperty([]farmacia.CashMovement{}),
		expectedCents:     fluidui.NewProperty(int64(0)),
		expectedText:      fluidui.NewProperty(formatPesos(0)),
		cashSalesText:     fluidui.NewProperty(formatPesos(0)),
		openingText:       fluidui.NewProperty(formatPesos(0)),
		sessionOpenedText: fluidui.NewProperty("—"),
		openAmount:        fluidui.NewProperty(""),
		movKind:           fluidui.NewProperty(string(farmacia.CashIn)),
		movAmount:         fluidui.NewProperty(""),
		movReason:         fluidui.NewProperty(""),
		closeOpen:         fluidui.NewProperty(false),
		closeCounted:      fluidui.NewProperty(""),
		closeMessage:      fluidui.NewProperty(""),
		posOpen:           fluidui.NewProperty(false),
		posForm:           fluidui.NewProperty(posForm{}),
	}
	m.data.Watch(func(catalogData) {
		m.ensureSelection()
		m.refreshCashState()
	})
	m.branch.Watch(func(string) {
		m.ensurePOS()
		m.refreshCashState()
	})
	m.pos.Watch(func(string) { m.refreshCashState() })
	m.ensureSelection()
	m.refreshCashState()
	return m
}

func (m *cashModel) ensureSelection() {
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

func (m *cashModel) ensurePOS() {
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

func (m *cashModel) refreshCashState() {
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
	if !hasPOS || !ok {
		m.hasSession.Set(false)
		m.session.Set(farmacia.CashSession{})
		m.movements.Set([]farmacia.CashMovement{})
		m.expectedCents.Set(0)
		m.expectedText.Set(formatPesos(0))
		m.cashSalesText.Set(formatPesos(0))
		m.openingText.Set(formatPesos(0))
		m.sessionOpenedText.Set("—")
		return
	}
	movements := make([]farmacia.CashMovement, 0)
	for _, movement := range data.CashMovements {
		if movement.SessionID == session.ID {
			movements = append(movements, movement)
		}
	}
	var cashSales int64
	for _, sale := range data.Sales {
		if sale.CashSessionID != session.ID || sale.Status != farmacia.SaleCompleted {
			continue
		}
		for _, payment := range sale.Payments {
			if payment.Method == farmacia.PaymentCash {
				cashSales += payment.AmountCents
			}
		}
	}
	expected := farmacia.ExpectedCashCents(session.OpeningCents, movements, cashSales)
	m.hasSession.Set(true)
	m.session.Set(session)
	m.movements.Set(movements)
	m.expectedCents.Set(expected)
	m.expectedText.Set(formatPesos(expected))
	m.cashSalesText.Set(formatPesos(cashSales))
	m.openingText.Set(formatPesos(session.OpeningCents))
	m.sessionOpenedText.Set(formatDateTime(session.OpenedAt))
}

func (m *cashModel) openPOSDialog() {
	m.posForm.Set(posForm{})
	m.posOpen.Set(true)
}

func (m *cashModel) savePointOfSale(f posForm) error {
	branchID := parseBranchID(m.branch.Get())
	if branchID <= 0 {
		return errors.New(userMessage(farmacia.ErrBranchRequired))
	}
	saved, err := m.store.SavePointOfSale(farmacia.PointOfSale{
		BranchID: branchID,
		Code:     strings.TrimSpace(f.Code),
		Name:     strings.TrimSpace(f.Name),
		IsActive: true,
	})
	if err != nil {
		return errors.New(userMessage(err))
	}
	if err := reloadCatalog(m.store, m.products); err != nil {
		return errors.New(userMessage(err))
	}
	m.pos.Set(strconv.FormatInt(saved.ID, 10))
	m.posForm.Set(posForm{})
	m.posOpen.Set(false)
	return nil
}

func (m *cashModel) openCashSession() error {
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
	m.closeMessage.Set("")
	return nil
}

func (m *cashModel) addCashMovement() error {
	session := m.session.Get()
	if !m.hasSession.Get() || session.ID == 0 {
		return errors.New(userMessage(farmacia.ErrCashSessionRequired))
	}
	kind := farmacia.CashMovementKind(strings.TrimSpace(m.movKind.Get()))
	if !kind.Valid() {
		return errors.New(userMessage(farmacia.ErrInvalidCashMovementKind))
	}
	amount, err := parseRequiredAmount(m.movAmount.Get())
	if err != nil {
		return err
	}
	if amount <= 0 {
		return errors.New(userMessage(farmacia.ErrInvalidAmount))
	}
	if _, err := m.store.CashMovement(farmacia.CashMovement{
		SessionID:   session.ID,
		Kind:        kind,
		AmountCents: amount,
		Reason:      strings.TrimSpace(m.movReason.Get()),
		At:          time.Now().UTC(),
	}); err != nil {
		return errors.New(userMessage(err))
	}
	if err := reloadCatalog(m.store, m.products); err != nil {
		return errors.New(userMessage(err))
	}
	m.movAmount.Set("")
	m.movReason.Set("")
	return nil
}

func (m *cashModel) openCloseDialog() {
	if !m.hasSession.Get() {
		return
	}
	m.closeCounted.Set("")
	m.closeOpen.Set(true)
}

func (m *cashModel) closeCashSession() error {
	session := m.session.Get()
	if !m.hasSession.Get() || session.ID == 0 {
		return errors.New(userMessage(farmacia.ErrCashSessionRequired))
	}
	countedText := strings.TrimSpace(m.closeCounted.Get())
	if countedText == "" {
		return errors.New("Ingresá el monto contado al cierre.")
	}
	counted, err := parsePesosToCents(countedText)
	if err != nil {
		return errors.New("Monto contado inválido.")
	}
	if counted < 0 {
		return errors.New(userMessage(farmacia.ErrNegativeAmount))
	}
	expected := m.expectedCents.Get()
	if _, err := m.store.CloseCashSessionCounted(session.ID, 0, time.Now().UTC(), counted); err != nil {
		return errors.New(userMessage(err))
	}
	if err := reloadCatalog(m.store, m.products); err != nil {
		return errors.New(userMessage(err))
	}
	diff := counted - expected
	var message string
	switch {
	case diff == 0:
		message = "Turno cerrado. Esperado " + formatPesos(expected) + " · Contado " + formatPesos(counted) + " · Sin diferencias."
	case diff > 0:
		message = "Turno cerrado. Esperado " + formatPesos(expected) + " · Contado " + formatPesos(counted) +
			" · Sobrante " + formatPesos(diff) + "."
	default:
		message = "Turno cerrado. Esperado " + formatPesos(expected) + " · Contado " + formatPesos(counted) +
			" · Faltante " + formatPesos(-diff) + "."
	}
	m.closeMessage.Set(message)
	m.closeOpen.Set(false)
	m.closeCounted.Set("")
	return nil
}

func cashTabView(m *cashModel) fluidui.Element {
	noPOS := fluidui.Computed(m.hasPOS, func(hasPOS bool) bool { return !hasPOS })
	withoutSession := fluidui.Computed2(m.hasPOS, m.hasSession, func(hasPOS, hasSession bool) bool {
		return hasPOS && !hasSession
	})
	withSession := fluidui.Computed(m.hasSession, func(hasSession bool) bool { return hasSession })
	hasMessage := fluidui.Computed(m.closeMessage, func(message string) bool { return strings.TrimSpace(message) != "" })
	noMovements := fluidui.Computed(m.movements, func(movements []farmacia.CashMovement) bool { return len(movements) == 0 })
	hasMovements := fluidui.Computed(m.movements, func(movements []farmacia.CashMovement) bool { return len(movements) > 0 })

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

	cashFilters := fluidui.FlexRow(
		fluidui.FlexRow(
			fluidui.Text("Sucursal").FontSize(12).Muted().NoShrink(),
			fluidui.Select().ID(cashBranchFieldID).BindOptions(branchOptions).
				BindValue(m.branch).Grow(1).Basis(fluidui.Px(140)).MinWidth(fluidui.Px(110)),
		).Gap(8).Align(fluidui.AlignCenter).Grow(1).Basis(fluidui.Px(240)).MinWidth(fluidui.Px(210)),
		fluidui.FlexRow(
			fluidui.Text("Punto de venta").FontSize(12).Muted().NoShrink(),
			fluidui.Select().ID(cashPOSFieldID).BindOptions(posOptions).
				BindValue(m.pos).Grow(1).Basis(fluidui.Px(150)).MinWidth(fluidui.Px(120)),
		).Gap(8).Align(fluidui.AlignCenter).Grow(1).Basis(fluidui.Px(280)).MinWidth(fluidui.Px(230)),
		fluidui.NewButton("Nuevo punto de venta", fluidui.ButtonProps{
			Variant: fluidui.Outline,
			Icons:   fluidui.IconSlots{Leading: lucide.Plus},
			OnClick: m.openPOSDialog,
		}).ID(cashNewPOSButtonID).NoShrink(),
	).Wrap().Gap(8).Align(fluidui.AlignCenter).Grow(1).Basis(fluidui.Px(720)).MinWidth(fluidui.Px(280))

	header := fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Text("Caja").FontSize(24).Weight(700),
			fluidui.Text("Abrí el turno, registrá ingresos y egresos y cerrá contando el efectivo en cajón.").
				FontSize(13).Muted(),
		).Gap(4).Grow(1).Basis(fluidui.Px(240)).MinWidth(fluidui.Px(180)),
		cashFilters,
	).Wrap().Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(12).NoShrink()

	noPOSCard := fluidui.Card(
		fluidui.FlexColumn(
			fluidui.NewIcon(lucide.Store, fluidui.IconOptions{Color: fluidui.ColorMutedForeground}),
			fluidui.Text("Esta sucursal no tiene puntos de venta").FontSize(16).Weight(600),
			fluidui.Text("Creá una caja para esta sucursal y después abrí su turno.").FontSize(13).Muted().
				TextAlign(fluidui.TextAlignCenter),
			fluidui.NewButton("Nuevo punto de venta", fluidui.ButtonProps{
				Icons:   fluidui.IconSlots{Leading: lucide.Plus},
				OnClick: m.openPOSDialog,
			}).ID(cashNewPOSButtonID+"-card"),
		).Center().Gap(8),
	).Padding(24).BindVisible(noPOS)

	openCard := fluidui.Card(
		fluidui.FlexColumn(
			fluidui.FlexRow(
				fluidui.Text("Sin turno abierto").FontSize(16).Weight(600),
				fluidui.Text("").BindText(m.posName).FontSize(13).Muted(),
			).Gap(8).Align(fluidui.AlignCenter),
			fluidui.Text("Abrí un turno de caja en este punto de venta para poder vender.").FontSize(13).Muted(),
			fluidui.FlexRow(
				fluidui.Field(
					fluidui.Input().ID(cashOpenAmountFieldID).BindValue(m.openAmount).
						Placeholder("Ej. 500,00").Width(fluidui.Px(180)),
				).Label("Monto de apertura ($)"),
				fluidui.NewButton("Abrir turno", fluidui.ButtonProps{
					Icons: fluidui.IconSlots{Leading: lucide.LockOpen},
				}).ID(cashOpenButtonID).Do(m.openCashSession),
			).Wrap().Gap(12).Align(fluidui.AlignEnd),
			fluidui.Text("").BindText(m.closeMessage).FontSize(12).Weight(500).
				BindVisible(hasMessage),
		).Gap(10),
	).Padding(18).BindVisible(withoutSession)

	movementRows := fluidui.List(m.movements, func(movement farmacia.CashMovement) fluidui.Element {
		label := "Ingreso"
		badgeVariant := fluidui.Secondary
		sign := "+ "
		if movement.Kind == farmacia.CashOut {
			label = "Egreso"
			badgeVariant = fluidui.Destructive
			sign = "− "
		}
		reason := strings.TrimSpace(movement.Reason)
		if reason == "" {
			reason = "—"
		}
		return responsiveRow("cash-movement-row",
			cashMovementColumns.kind.cell(fluidui.FlexRow(fluidui.NewBadge(label, badgeVariant))),
			cashMovementColumns.amount.cell(fluidui.Text(sign+formatPesos(movement.AmountCents)).FontSize(13).Weight(600).
				Truncate().TextAlign(fluidui.TextAlignEnd)),
			cashMovementColumns.reason.cell(fluidui.Text(reason).FontSize(12).Muted().Truncate().Padding(4, 0)),
			cashMovementColumns.at.cell(fluidui.Text(formatDateTime(movement.At)).FontSize(11.5).Muted().
				Truncate().TextAlign(fluidui.TextAlignEnd)),
		).Gap(8).Align(fluidui.AlignCenter).Fluid().Padding(5, 0)
	}).Key(func(movement farmacia.CashMovement) string { return strconv.FormatInt(movement.ID, 10) }).
		ID(cashMovementListID).Height(fluidui.Px(240)).BindVisible(hasMovements)

	openSessionView := fluidui.FlexColumn(
		fluidui.Card(
			fluidui.FlexColumn(
				fluidui.FlexRow(
					fluidui.FlexColumn(
						fluidui.Text("Turno abierto").FontSize(16).Weight(700),
						fluidui.Text("").BindText(m.posName).FontSize(12).Muted(),
					).Gap(2).Grow(1),
					fluidui.FlexRow(fluidui.NewBadge("Abierto", fluidui.Secondary)),
				).Align(fluidui.AlignCenter),
				fluidui.FlexRow(
					detailFieldHalf("Abierto", fluidui.Computed(m.sessionOpenedText, func(text string) string { return text })),
					detailFieldHalf("Fondo inicial", fluidui.Computed(m.openingText, func(text string) string { return text })),
					detailFieldHalf("Ventas en efectivo", fluidui.Computed(m.cashSalesText, func(text string) string { return text })),
					detailFieldHalf("Total esperado", fluidui.Computed(m.expectedText, func(text string) string { return text })),
				).Gap(18),
			).Gap(10).Fluid(),
		).Padding(16).Fluid(),
		fluidui.FlexRow(
			fluidui.FlexColumn(
				fluidui.Text("Movimientos de caja").FontSize(14).Weight(700),
				fluidui.NewSeparator(),
				movementRows,
				fluidui.Text("Sin movimientos manuales en este turno.").FontSize(12).Muted().
					BindVisible(noMovements).Padding(8, 0),
			).Gap(8).Grow(1).Basis(fluidui.Px(360)).MinWidth(fluidui.Px(280)),
			fluidui.Card(
				fluidui.FlexColumn(
					fluidui.Text("Registrar ingreso o egreso").FontSize(14).Weight(700),
					fluidui.Field(
						fluidui.Select().ID(cashMovementKindID).BindValue(m.movKind).
							Options([]fluidui.SelectOption{
								{Value: string(farmacia.CashIn), Label: "Ingreso a caja"},
								{Value: string(farmacia.CashOut), Label: "Egreso de caja"},
							}).Fluid(),
					).Label("Tipo de movimiento"),
					fluidui.Field(
						fluidui.Input().ID(cashMovementAmountID).BindValue(m.movAmount).
							Placeholder("Ej. 50,00").Fluid(),
					).Label("Importe ($)").Required(),
					fluidui.Field(
						fluidui.Input().ID(cashMovementReasonID).BindValue(m.movReason).
							Placeholder("Ej. aporte de cambio").Fluid(),
					).Label("Motivo"),
					fluidui.NewButton("Registrar movimiento", fluidui.ButtonProps{
						Icons: fluidui.IconSlots{Leading: lucide.Plus},
					}).ID(cashMovementAddID).Do(m.addCashMovement),
					fluidui.NewSeparator(),
					fluidui.NewButton("Cerrar turno", fluidui.ButtonProps{
						Variant: fluidui.Outline,
						Icons:   fluidui.IconSlots{Leading: lucide.Lock},
						OnClick: m.openCloseDialog,
					}).ID(cashCloseButtonID),
				).Gap(10),
			).Padding(16).Basis(fluidui.Px(330)).MinWidth(fluidui.Px(260)),
		).ID("cash-session-split").Wrap().Gap(16).Fluid(),
	).Gap(14).Fluid().BindVisible(withSession)

	root := fluidui.FlexColumn(
		header,
		fluidui.NewSeparator(),
		noPOSCard,
		openCard,
		openSessionView,
	).Gap(14).Padding(16, 20).Fluid()

	body := fluidui.ScrollArea(
		fluidui.FlexColumn(root).Fluid(),
	).Fluid().Grow(1).Basis(fluidui.Px(0)).MinHeight(fluidui.Px(0)).MinWidth(fluidui.Px(0))

	return fluidui.FlexColumn(
		body,
		cashCloseDialog(m),
		cashPOSDialog(m),
	).Grow(1).MinHeight(fluidui.Px(0))
}

func cashCloseDialog(m *cashModel) fluidui.Element {
	body := fluidui.FlexColumn(
		fluidui.Text("Contá el efectivo que hay en el cajón e ingresá el total contado. La diferencia se registra como ajuste de cierre.").
			FontSize(13).Muted(),
		fluidui.Card(
			fluidui.FlexColumn(
				fluidui.Text("TOTAL ESPERADO").FontSize(11).Weight(700).Muted(),
				fluidui.Text("").BindText(m.expectedText).FontSize(24).Weight(700),
			).Gap(2),
		).Padding(14).Fluid(),
		fluidui.Field(
			fluidui.Input().ID(cashCloseCountedID).BindValue(m.closeCounted).
				Placeholder("Ej. 1350,00").Fluid(),
		).Label("Monto contado ($)").Required(),
	).Gap(12).Fluid()

	footer := fluidui.FlexRow(
		fluidui.NewButton("Cancelar", fluidui.ButtonProps{
			Variant:     fluidui.Outline,
			CloseTarget: cashCloseDialogID,
		}).ID(cashCloseCancelID),
		fluidui.NewButton("Confirmar cierre", fluidui.ButtonProps{
			Icons: fluidui.IconSlots{Leading: lucide.Check},
		}).ID(cashCloseConfirmID).Do(m.closeCashSession),
	).Gap(8).Justify(fluidui.JustifyEnd)

	return fluidui.Dialog(body, footer).
		ID(cashCloseDialogID).
		BindOpen(m.closeOpen).
		Title("Cerrar turno de caja")
}

func cashPOSDialog(m *cashModel) fluidui.Element {
	code := fluidui.FieldOf(m.posForm, func(f *posForm) *string { return &f.Code })
	name := fluidui.FieldOf(m.posForm, func(f *posForm) *string { return &f.Name })
	form := fluidui.FormOf(m.posForm, m.savePointOfSale,
		fluidui.Text("El punto de venta pertenece a la sucursal seleccionada en Caja.").FontSize(12).Muted(),
		fluidui.FlexRow(
			textFieldColumn("Código", cashPOSCodeFieldID, "Ej. C1", code, true, ""),
			textFieldColumn("Nombre", cashPOSNameFieldID, "Ej. Caja 1", name, true, ""),
		).Gap(12).Align(fluidui.AlignStart),
		fluidui.FlexRow(
			fluidui.NewButton("Cancelar", fluidui.ButtonProps{
				Variant:     fluidui.Outline,
				CloseTarget: cashPOSDialogID,
			}).ID(cashPOSCancelID),
			fluidui.NewButton("Guardar punto de venta", fluidui.ButtonProps{
				Icons: fluidui.IconSlots{Leading: lucide.Check},
			}).ID(cashPOSSaveID),
		).Gap(8).Justify(fluidui.JustifyEnd),
	).Gap(12).Fluid()
	return fluidui.Dialog(form).
		ID(cashPOSDialogID).
		BindOpen(m.posOpen).
		Title("Nuevo punto de venta")
}

// formatDateTime renders a local timestamp for cash and sale screens.
func formatDateTime(at time.Time) string {
	if at.IsZero() {
		return "—"
	}
	return at.Local().Format("02/01/2006 15:04")
}
