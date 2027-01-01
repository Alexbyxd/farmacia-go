package main

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"farmacia-go/internal/farmacia"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// catalogData is the loaded catalogue: products, their lots, price history,
// branches and laboratories.
type catalogData struct {
	Products        []farmacia.Product
	Lots            []farmacia.Lot
	Prices          []farmacia.Price
	Branches        []farmacia.Branch
	Laboratories    []farmacia.Laboratory
	Suppliers       []farmacia.Supplier
	Receipts        []farmacia.PurchaseReceipt
	Customers       []farmacia.Customer
	PointsOfSale    []farmacia.PointOfSale
	CashSessions    []farmacia.CashSession
	CashMovements   []farmacia.CashMovement
	Sales           []farmacia.Sale
	Users           []farmacia.User
	Prescribers     []farmacia.Prescriber
	Prescriptions   []farmacia.Prescription
	Dispensings     []farmacia.Dispensing
	Insurers        []farmacia.Insurer
	PatientPolicies []farmacia.PatientPolicy
	Coverages       []farmacia.SaleCoverage
}

// productRow is one product with its current price, branch stock, real lots
// and display names, ready for the list and the detail dialog.
type productRow struct {
	Product        farmacia.Product
	PriceCents     int64
	Stock          int
	Lots           []farmacia.Lot
	LaboratoryName string
	BranchName     string
}

// catalogFilters is the filter, sort and paging state of the product list.
type catalogFilters struct {
	Query    string
	PackSize string
	Sort     string
	PageSize int
	Page     int
}

// catalogResult is what the list shows after applying catalogFilters.
type catalogResult struct {
	Rows      []productRow
	Total     int
	Matches   int
	Page      int
	PageCount int
	First     int
	Last      int
}

// buildProductRows joins products with the selected branch's lots and their
// price history. Stock counts only active lots that are not expired today;
// every lot of that branch stays for the detail.
func buildProductRows(products []farmacia.Product, lots []farmacia.Lot, prices []farmacia.Price, now time.Time, branchID int64) []productRow {
	lotsByProduct := make(map[int64][]farmacia.Lot, len(products))
	for _, lot := range lots {
		if lot.BranchID != branchID {
			continue
		}
		lotsByProduct[lot.ProductID] = append(lotsByProduct[lot.ProductID], lot)
	}
	pricesByProduct := make(map[int64][]farmacia.Price, len(products))
	for _, price := range prices {
		pricesByProduct[price.ProductID] = append(pricesByProduct[price.ProductID], price)
	}

	rows := make([]productRow, 0, len(products))
	for _, product := range products {
		productLots := slices.Clone(lotsByProduct[product.ID])
		slices.SortFunc(productLots, func(a, b farmacia.Lot) int {
			if c := calendarDay(a.ExpiresOn).Compare(calendarDay(b.ExpiresOn)); c != 0 {
				return c
			}
			if c := cmp.Compare(a.BatchNumber, b.BatchNumber); c != 0 {
				return c
			}
			return cmp.Compare(a.ID, b.ID)
		})
		stock := 0
		for _, lot := range productLots {
			if (lot.Status == "" || lot.Status == farmacia.LotActive) && !lot.Expired(now) {
				stock += lot.QuantityOnHand
			}
		}
		var unitPrice int64
		if current, ok := farmacia.CurrentPrice(pricesByProduct[product.ID]); ok {
			unitPrice = current.PriceCents
		}
		rows = append(rows, productRow{Product: product, PriceCents: unitPrice, Stock: stock, Lots: productLots})
	}
	return rows
}

// filterCatalog filters, sorts and paginates rows in Go so the list shows only
// one page while Total still counts every product.
func filterCatalog(rows []productRow, f catalogFilters) catalogResult {
	query := strings.ToLower(strings.TrimSpace(f.Query))
	pack := strings.TrimSpace(f.PackSize)

	matches := make([]productRow, 0, len(rows))
	for _, row := range rows {
		if query != "" {
			haystack := strings.ToLower(strings.Join([]string{
				row.Product.Code,
				row.Product.Name,
				row.Product.GenericName,
				row.LaboratoryName,
			}, " "))
			if !strings.Contains(haystack, query) {
				continue
			}
		}
		if pack != "" && strconv.Itoa(row.Product.PackSize) != pack {
			continue
		}
		matches = append(matches, row)
	}

	sortRows(matches, f.Sort)

	pageSize := f.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	pageCount := max(1, (len(matches)+pageSize-1)/pageSize)
	page := f.Page
	if page < 1 {
		page = 1
	}
	if page > pageCount {
		page = pageCount
	}

	result := catalogResult{
		Total:     len(rows),
		Matches:   len(matches),
		Page:      page,
		PageCount: pageCount,
	}
	if len(matches) == 0 {
		result.Rows = []productRow{}
		return result
	}
	start := (page - 1) * pageSize
	end := min(start+pageSize, len(matches))
	result.Rows = matches[start:end]
	result.First = start + 1
	result.Last = end
	return result
}

// sortRows orders rows in place by code, name or price, with a stable tiebreak.
func sortRows(rows []productRow, by string) {
	slices.SortStableFunc(rows, func(a, b productRow) int {
		switch by {
		case "name":
			if c := cmp.Compare(strings.ToLower(a.Product.Name), strings.ToLower(b.Product.Name)); c != 0 {
				return c
			}
		case "price":
			if c := cmp.Compare(a.PriceCents, b.PriceCents); c != 0 {
				return c
			}
		}
		if c := cmp.Compare(strings.ToLower(a.Product.Code), strings.ToLower(b.Product.Code)); c != 0 {
			return c
		}
		return cmp.Compare(strings.ToLower(a.Product.Name), strings.ToLower(b.Product.Name))
	})
}

// dispenseCategoryLabel is the Bolivian Spanish name shown for a dispense
// category, following Ley 1737 and D.S. 25235.
func dispenseCategoryLabel(category farmacia.DispenseCategory) string {
	switch category {
	case farmacia.DispenseOTC:
		return "venta libre"
	case farmacia.DispenseReceta:
		return "receta médica"
	case farmacia.DispenseArchivada:
		return "receta archivada (psicotrópico)"
	case farmacia.DispenseValorada:
		return "receta valorada (estupefaciente)"
	case farmacia.DispenseRestringido:
		return "uso restringido"
	default:
		return string(category)
	}
}

// dispenseCategoryOptions lists every valid category for the form selector.
func dispenseCategoryOptions() []fluidui.SelectOption {
	categories := []farmacia.DispenseCategory{
		farmacia.DispenseOTC,
		farmacia.DispenseReceta,
		farmacia.DispenseArchivada,
		farmacia.DispenseValorada,
		farmacia.DispenseRestringido,
	}
	options := make([]fluidui.SelectOption, 0, len(categories))
	for _, category := range categories {
		options = append(options, fluidui.SelectOption{
			Value: string(category),
			Label: dispenseCategoryLabel(category),
		})
	}
	return options
}

// lotStatusLabel is the Spanish name shown for a lot's status.
func lotStatusLabel(status farmacia.LotStatus) string {
	switch status {
	case farmacia.LotActive, "":
		return "Activo"
	case farmacia.LotQuarantine:
		return "Cuarentena"
	case farmacia.LotExpired:
		return "Vencido"
	case farmacia.LotWrittenOff:
		return "Dado de baja"
	default:
		return string(status)
	}
}

// formatPesos renders cents for display, with thousands dots and two decimals,
// for example 259900 -> "$ 2.599,00".
func formatPesos(cents int64) string {
	raw := formatCentsToPesos(cents)
	sign := ""
	if strings.HasPrefix(raw, "-") {
		sign, raw = "-", raw[1:]
	}
	whole, decimals, _ := strings.Cut(raw, ",")
	return "$ " + sign + groupThousands(whole) + "," + decimals
}

// groupThousands inserts a dot every three digits from the right.
func groupThousands(digits string) string {
	if len(digits) <= 3 {
		return digits
	}
	var b strings.Builder
	first := len(digits) % 3
	if first == 0 {
		first = 3
	}
	b.WriteString(digits[:first])
	for i := first; i < len(digits); i += 3 {
		b.WriteString(".")
		b.WriteString(digits[i : i+3])
	}
	return b.String()
}

// stockSummary describes available units as boxes and loose units, as the
// detail dialog shows them.
func stockSummary(stock, pack int) string {
	if pack <= 0 {
		return strconv.Itoa(stock) + " u."
	}
	boxes, loose := stock/pack, stock%pack
	switch {
	case boxes > 0 && loose > 0:
		return strconv.Itoa(stock) + " u. · " + strconv.Itoa(boxes) + " cajas + " + strconv.Itoa(loose) + " sueltas"
	case boxes > 0:
		return strconv.Itoa(stock) + " u. · " + strconv.Itoa(boxes) + " cajas"
	default:
		return strconv.Itoa(stock) + " u. · " + strconv.Itoa(loose) + " sueltas"
	}
}

// isLowStock reports whether stock is at or below the product's minimum.
func isLowStock(stock, minStock int) bool {
	return stock <= minStock
}

// lotExpiryLabel shows an expiry date, for example "15/03/2027".
func lotExpiryLabel(expires time.Time) string {
	if expires.IsZero() {
		return "—"
	}
	return expires.Format("02/01/2006")
}

// lotDaysToExpiryLabel tells how many calendar days remain before a lot
// expires, or how long ago it expired.
func lotDaysToExpiryLabel(expires, now time.Time) string {
	if expires.IsZero() {
		return ""
	}
	days := int(calendarDay(expires).Sub(calendarDay(now)).Hours() / 24)
	switch {
	case days < -1:
		return fmt.Sprintf("Vencido hace %d días", -days)
	case days == -1:
		return "Venció ayer"
	case days == 0:
		return "Vence hoy"
	case days == 1:
		return "Vence mañana"
	default:
		return fmt.Sprintf("Vence en %d días", days)
	}
}

// calendarDay drops the clock time and timezone, keeping the calendar date.
func calendarDay(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// packSizes returns the presentation choices: the usual box sizes plus any
// other size present in the catalogue, sorted.
func packSizes(products []farmacia.Product) []int {
	present := map[int]bool{6: true, 10: true, 12: true, 14: true, 20: true, 30: true}
	for _, product := range products {
		if product.PackSize > 0 {
			present[product.PackSize] = true
		}
	}
	sizes := make([]int, 0, len(present))
	for size := range present {
		sizes = append(sizes, size)
	}
	slices.Sort(sizes)
	return sizes
}

// laboratoryNames indexes laboratories by id for display and form editing.
func laboratoryNames(laboratories []farmacia.Laboratory) map[int64]string {
	names := make(map[int64]string, len(laboratories))
	for _, lab := range laboratories {
		names[lab.ID] = lab.Name
	}
	return names
}

// branchNames indexes branches by id for display.
func branchNames(branches []farmacia.Branch) map[int64]string {
	names := make(map[int64]string, len(branches))
	for _, branch := range branches {
		names[branch.ID] = branch.Name
	}
	return names
}

// productNames indexes products by id for display in receipts and lots.
func productNames(products []farmacia.Product) map[int64]string {
	names := make(map[int64]string, len(products))
	for _, product := range products {
		names[product.ID] = product.Name
	}
	return names
}

// supplierNames indexes suppliers by id for display.
func supplierNames(suppliers []farmacia.Supplier) map[int64]string {
	names := make(map[int64]string, len(suppliers))
	for _, supplier := range suppliers {
		names[supplier.ID] = supplier.Name
	}
	return names
}

// packagingLabel joins form, strength and pack into one compact list cell.
func packagingLabel(product farmacia.Product) string {
	parts := make([]string, 0, 3)
	if form := strings.TrimSpace(product.Form); form != "" {
		parts = append(parts, form)
	}
	if strength := strings.TrimSpace(product.Strength); strength != "" {
		parts = append(parts, strength)
	}
	if product.PackSize > 0 {
		parts = append(parts, fmt.Sprintf("x%d", product.PackSize))
	}
	if len(parts) == 0 {
		return "—"
	}
	return strings.Join(parts, " · ")
}
