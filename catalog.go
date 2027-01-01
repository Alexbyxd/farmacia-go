package main

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"

	"farmacia-go/internal/farmacia"
)

// productRow is one product with its current price, stock and real lots,
// ready for the list and the detail dialog.
type productRow struct {
	Product    farmacia.Product
	PriceCents int64
	Stock      int
	Lots       []farmacia.Lot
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

// buildProductRows joins products with their lots and price history. Stock
// counts only active lots that are not expired today; every real lot stays for
// the detail.
func buildProductRows(products []farmacia.Product, lots []farmacia.Lot, prices []farmacia.Price, now time.Time) []productRow {
	lotsByProduct := make(map[int64][]farmacia.Lot, len(products))
	for _, lot := range lots {
		lotsByProduct[lot.ProductID] = append(lotsByProduct[lot.ProductID], lot)
	}
	pricesByProduct := make(map[int64][]farmacia.Price, len(products))
	for _, price := range prices {
		pricesByProduct[price.ProductID] = append(pricesByProduct[price.ProductID], price)
	}

	rows := make([]productRow, 0, len(products))
	for _, product := range products {
		productLots := slices.Clone(lotsByProduct[product.ID])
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
			haystack := strings.ToLower(row.Product.Code + " " + row.Product.Name)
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

// isLowStock reports whether fewer units than a whole box are left.
func isLowStock(stock, pack int) bool {
	return stock < pack
}

// lotExpiryLabel shows an expiry month and year, for example "03/2027".
func lotExpiryLabel(expires time.Time) string {
	return expires.Format("01/2006")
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
