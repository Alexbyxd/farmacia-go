package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"farmacia-go/internal/farmacia"
	"farmacia-go/internal/storage"
)

const (
	dbEnvName    = "FARMACIA_DB"
	seedBase     = 20270101
	defaultDays  = 24 // months of simulated history
	dayLayoutISO = "2006-01-02"
)

var errDatabaseHasProducts = errors.New("database already contains products")

func main() {
	reset := flag.Bool("reset", false, "archive the existing database next to it and start from an empty one")
	flag.Parse()

	if err := run(*reset, time.Now(), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(reset bool, now time.Time, out io.Writer) error {
	path, err := databasePath()
	if err != nil {
		return err
	}
	store, backup, err := prepareDatabase(path, reset, now)
	if backup != "" {
		fmt.Fprintf(out, "Base de datos anterior archivada en: %s\n", backup)
	}
	if err != nil {
		return err
	}

	started := time.Now()
	if err := seedDatabase(store, now); err != nil {
		_ = store.Close()
		return err
	}
	if err := store.Close(); err != nil {
		return err
	}
	elapsed := time.Since(started)
	fmt.Fprintf(out, "Siembra completada en %s (%s)\n", elapsed.Round(time.Millisecond), path)
	return printSummary(path, civilDay(now), out, elapsed)
}

// databasePath mirrors the application's resolution: FARMACIA_DB when set,
// otherwise <user config dir>/farmacia-go/farmacia.db.
func databasePath() (string, error) {
	if path := os.Getenv(dbEnvName); path != "" {
		if dir := filepath.Dir(path); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return "", err
			}
		}
		return path, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dataDir := filepath.Join(dir, "farmacia-go")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dataDir, "farmacia.db"), nil
}

func prepareDatabase(path string, reset bool, now time.Time) (*storage.Store, string, error) {
	backup := ""
	if reset {
		b, err := archiveExistingDatabase(path, now)
		if err != nil {
			return nil, "", err
		}
		backup = b
	}
	store, err := storage.Open(path)
	if err != nil {
		return nil, backup, err
	}
	if !reset {
		products, err := store.Products()
		if err != nil {
			_ = store.Close()
			return nil, backup, err
		}
		if len(products) > 0 {
			_ = store.Close()
			return nil, backup, fmt.Errorf("%w: %s tiene %d productos; use -reset para archivarla y empezar de nuevo", errDatabaseHasProducts, path, len(products))
		}
	}
	return store, backup, nil
}

func archiveExistingDatabase(path string, now time.Time) (string, error) {
	if path == "" || strings.HasPrefix(path, ":memory:") || strings.HasPrefix(path, "file::memory:") {
		return "", nil
	}
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", err
	}
	stamp := now.UTC().Format("20060102T150405")
	backup := path + ".pre-seed-" + stamp
	for i := 2; ; i++ {
		if _, err := os.Stat(backup); errors.Is(err, os.ErrNotExist) {
			break
		}
		backup = fmt.Sprintf("%s.pre-seed-%s-%d", path, stamp, i)
	}
	if err := os.Rename(path, backup); err != nil {
		return "", err
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		if _, err := os.Stat(path + suffix); err == nil {
			if err := os.Rename(path+suffix, backup+suffix); err != nil {
				return "", err
			}
		}
	}
	return backup, nil
}

type productDef struct {
	Code              string
	Name              string
	GenericName       string
	Barcode           string
	LabIdx            int
	SupplierIdx       int
	Form              string
	Strength          string
	PackSize          int
	Unit              string
	Category          farmacia.DispenseCategory
	RegistroSanitario string
	MinStock          int
	BasePriceCents    int64
	IntroDaysAgo      int
}

func productDefs() []productDef {
	defs := []productDef{
		{Code: "FAR-001", Name: "Paracetamol 500 mg", GenericName: "Paracetamol", LabIdx: 0, SupplierIdx: 0, Form: "Tableta", Strength: "500 mg", PackSize: 20, Unit: "tableta", Category: farmacia.DispenseOTC, MinStock: 30, BasePriceCents: 100, IntroDaysAgo: 0},
		{Code: "FAR-002", Name: "Ibuprofeno 400 mg", GenericName: "Ibuprofeno", LabIdx: 0, SupplierIdx: 0, Form: "Tableta", Strength: "400 mg", PackSize: 20, Unit: "tableta", Category: farmacia.DispenseOTC, MinStock: 30, BasePriceCents: 150, IntroDaysAgo: 0},
		{Code: "FAR-003", Name: "Loratadina 10 mg", GenericName: "Loratadina", LabIdx: 1, SupplierIdx: 0, Form: "Tableta", Strength: "10 mg", PackSize: 10, Unit: "tableta", Category: farmacia.DispenseOTC, MinStock: 20, BasePriceCents: 250, IntroDaysAgo: 0},
		{Code: "FAR-004", Name: "Vitamina C 1000 mg", GenericName: "Ácido ascórbico", LabIdx: 1, SupplierIdx: 0, Form: "Tableta masticable", Strength: "1000 mg", PackSize: 30, Unit: "tableta", Category: farmacia.DispenseOTC, MinStock: 20, BasePriceCents: 150, IntroDaysAgo: 0},
		{Code: "FAR-005", Name: "Sales de rehidratación oral", GenericName: "Sales de rehidratación oral (OMS)", LabIdx: 2, SupplierIdx: 0, Form: "Sobre", Strength: "20.5 g", PackSize: 1, Unit: "sobre", Category: farmacia.DispenseOTC, MinStock: 40, BasePriceCents: 500, IntroDaysAgo: 0},
		{Code: "FAR-006", Name: "Diclofenaco gel 1%", GenericName: "Diclofenaco sódico", LabIdx: 0, SupplierIdx: 0, Form: "Gel", Strength: "1% 50 g", PackSize: 1, Unit: "tubo", Category: farmacia.DispenseOTC, MinStock: 12, BasePriceCents: 3500, IntroDaysAgo: 0},
		{Code: "FAR-007", Name: "Alcohol en gel 70%", GenericName: "Alcohol etílico", LabIdx: 2, SupplierIdx: 0, Form: "Gel", Strength: "70% 250 ml", PackSize: 1, Unit: "frasco", Category: farmacia.DispenseOTC, MinStock: 15, BasePriceCents: 2500, IntroDaysAgo: 0},
		{Code: "FAR-008", Name: "Omeprazol 20 mg", GenericName: "Omeprazol", LabIdx: 3, SupplierIdx: 1, Form: "Cápsula", Strength: "20 mg", PackSize: 30, Unit: "cápsula", Category: farmacia.DispenseReceta, MinStock: 20, BasePriceCents: 200, IntroDaysAgo: 0},
		{Code: "FAR-009", Name: "Amoxicilina 500 mg", GenericName: "Amoxicilina", LabIdx: 0, SupplierIdx: 1, Form: "Cápsula", Strength: "500 mg", PackSize: 21, Unit: "cápsula", Category: farmacia.DispenseReceta, MinStock: 20, BasePriceCents: 300, IntroDaysAgo: 0},
		{Code: "FAR-010", Name: "Azitromicina 500 mg", GenericName: "Azitromicina", LabIdx: 1, SupplierIdx: 1, Form: "Tableta", Strength: "500 mg", PackSize: 3, Unit: "tableta", Category: farmacia.DispenseReceta, MinStock: 10, BasePriceCents: 2200, IntroDaysAgo: 200},
		{Code: "FAR-011", Name: "Enalapril 10 mg", GenericName: "Enalapril", LabIdx: 2, SupplierIdx: 1, Form: "Tableta", Strength: "10 mg", PackSize: 30, Unit: "tableta", Category: farmacia.DispenseReceta, MinStock: 25, BasePriceCents: 120, IntroDaysAgo: 0},
		{Code: "FAR-012", Name: "Metformina 850 mg", GenericName: "Metformina", LabIdx: 0, SupplierIdx: 1, Form: "Tableta", Strength: "850 mg", PackSize: 30, Unit: "tableta", Category: farmacia.DispenseReceta, MinStock: 25, BasePriceCents: 160, IntroDaysAgo: 0},
		{Code: "FAR-013", Name: "Losartán 50 mg", GenericName: "Losartán", LabIdx: 1, SupplierIdx: 1, Form: "Tableta", Strength: "50 mg", PackSize: 30, Unit: "tableta", Category: farmacia.DispenseReceta, MinStock: 20, BasePriceCents: 180, IntroDaysAgo: 280},
		{Code: "FAR-014", Name: "Salbutamol inhalador 100 mcg", GenericName: "Salbutamol", LabIdx: 2, SupplierIdx: 1, Form: "Inhalador", Strength: "100 mcg/dosis", PackSize: 1, Unit: "inhalador", Category: farmacia.DispenseReceta, MinStock: 8, BasePriceCents: 4200, IntroDaysAgo: 0},
		{Code: "FAR-015", Name: "Insulina glargina 100 UI/ml", GenericName: "Insulina glargina", LabIdx: 3, SupplierIdx: 1, Form: "Solución inyectable", Strength: "100 UI/ml", PackSize: 1, Unit: "lapicero", Category: farmacia.DispenseReceta, MinStock: 5, BasePriceCents: 12500, IntroDaysAgo: 470},
		{Code: "FAR-016", Name: "Clonazepam 2 mg", GenericName: "Clonazepam", LabIdx: 3, SupplierIdx: 2, Form: "Tableta", Strength: "2 mg", PackSize: 30, Unit: "tableta", Category: farmacia.DispenseArchivada, MinStock: 8, BasePriceCents: 200, IntroDaysAgo: 0},
		{Code: "FAR-017", Name: "Alprazolam 0.5 mg", GenericName: "Alprazolam", LabIdx: 3, SupplierIdx: 2, Form: "Tableta", Strength: "0.5 mg", PackSize: 30, Unit: "tableta", Category: farmacia.DispenseArchivada, MinStock: 8, BasePriceCents: 150, IntroDaysAgo: 0},
		{Code: "FAR-018", Name: "Diazepam 5 mg", GenericName: "Diazepam", LabIdx: 3, SupplierIdx: 2, Form: "Tableta", Strength: "5 mg", PackSize: 20, Unit: "tableta", Category: farmacia.DispenseArchivada, MinStock: 8, BasePriceCents: 120, IntroDaysAgo: 390},
		{Code: "FAR-019", Name: "Morfina 10 mg/ml", GenericName: "Morfina", LabIdx: 3, SupplierIdx: 2, Form: "Solución inyectable", Strength: "10 mg/ml", PackSize: 1, Unit: "ampolla", Category: farmacia.DispenseValorada, MinStock: 5, BasePriceCents: 3500, IntroDaysAgo: 0},
		{Code: "FAR-020", Name: "Tramadol 50 mg", GenericName: "Tramadol", LabIdx: 3, SupplierIdx: 2, Form: "Cápsula", Strength: "50 mg", PackSize: 10, Unit: "cápsula", Category: farmacia.DispenseValorada, MinStock: 6, BasePriceCents: 800, IntroDaysAgo: 0},
		{Code: "FAR-021", Name: "Isotretinoína 20 mg", GenericName: "Isotretinoína", LabIdx: 3, SupplierIdx: 2, Form: "Cápsula", Strength: "20 mg", PackSize: 30, Unit: "cápsula", Category: farmacia.DispenseRestringido, MinStock: 4, BasePriceCents: 900, IntroDaysAgo: 95},
		{Code: "FAR-022", Name: "Misoprostol 200 mcg", GenericName: "Misoprostol", LabIdx: 2, SupplierIdx: 2, Form: "Tableta", Strength: "200 mcg", PackSize: 4, Unit: "tableta", Category: farmacia.DispenseRestringido, MinStock: 4, BasePriceCents: 1500, IntroDaysAgo: 125},
	}
	for i := range defs {
		defs[i].Barcode = fmt.Sprintf("77501234%04d", i+1)
		defs[i].RegistroSanitario = fmt.Sprintf("RS-BO-%04d-2024", i+1)
	}
	return defs
}

type simLot struct {
	ID        int64
	ProductID int64
	BranchID  int64
	ExpiresOn time.Time
	Batch     string
	Qty       int
}

type simProduct struct {
	def     productDef
	ID      int64
	Created bool
	IntroOn time.Time
	Prices  []farmacia.Price
}

type simBranch struct {
	record      farmacia.Branch
	pos         farmacia.PointOfSale
	openingCash int64
	openerID    int64
	closerID    int64
	recentSales []farmacia.Sale
}

type supplierState struct {
	nextDate      time.Time
	deliveryCount int
}

type daySession struct {
	branchIdx      int
	branch         *simBranch
	session        farmacia.CashSession
	openingCents   int64
	movements      []farmacia.CashMovement
	cashSalesCents int64
}

type simulation struct {
	store *storage.Store
	start time.Time
	today time.Time

	supplyRng *rand.Rand
	dailyRng  *rand.Rand

	branches []*simBranch
	users    struct {
		admin      farmacia.User
		pharmacist farmacia.User
		cashier    farmacia.User
	}
	labs        []farmacia.Laboratory
	suppliers   []farmacia.Supplier
	customers   []farmacia.Customer
	prescribers []farmacia.Prescriber
	insurers    []farmacia.Insurer
	policies    []farmacia.PatientPolicy

	products []*simProduct
	lots     map[int64]*simLot

	supplierStates []supplierState

	receiptSeq          int
	saleSerial          int
	prescriptionSeq     int
	returnSeq           int
	adjustmentSeq       int
	receivedPOCreated   bool
	draftPOCreated      bool
	draftPODay          time.Time
	returnedSaleIDs     map[int64]bool
	expiryWriteoffCount int
}

func seedDatabase(store *storage.Store, today time.Time) error {
	return seedSimulation(store, today, defaultDays, seedBase)
}

func seedSimulation(store *storage.Store, today time.Time, months int, rngSeed int64) error {
	end := civilDay(today)
	start := end.AddDate(0, -months, 0)
	sim := &simulation{
		store:           store,
		start:           start,
		today:           end,
		supplyRng:       rand.New(rand.NewSource(rngSeed)),
		dailyRng:        rand.New(rand.NewSource(rngSeed + 1)),
		lots:            make(map[int64]*simLot),
		returnedSaleIDs: make(map[int64]bool),
	}
	if err := sim.setupOrganisation(); err != nil {
		return err
	}
	sim.draftPODay = end.AddDate(0, 0, -2)
	if sim.draftPODay.Before(start) {
		sim.draftPODay = start
	}
	if err := sim.runTimeline(); err != nil {
		return err
	}
	return nil
}

func (s *simulation) setupOrganisation() error {
	b1, err := s.store.SaveBranch(farmacia.Branch{Code: "CC", Name: "Casa Central", Address: "Av. 16 de Julio N° 1420, La Paz", Phone: "2-2314567", IsActive: true})
	if err != nil {
		return err
	}
	b2, err := s.store.SaveBranch(farmacia.Branch{Code: "ACH", Name: "Sucursal Achumani", Address: "Av. Alexander N° 3120, Achumani, La Paz", Phone: "2-2745890", IsActive: true})
	if err != nil {
		return err
	}
	pos1, err := s.store.SavePointOfSale(farmacia.PointOfSale{BranchID: b1.ID, Code: "C-01", Name: "Caja Central", IsActive: true})
	if err != nil {
		return err
	}
	pos2, err := s.store.SavePointOfSale(farmacia.PointOfSale{BranchID: b2.ID, Code: "C-01", Name: "Caja Achumani", IsActive: true})
	if err != nil {
		return err
	}
	admin, err := s.store.SaveUser(farmacia.User{Name: "Lic. Ana Quispe Mamani", Role: farmacia.RoleAdmin, IsActive: true})
	if err != nil {
		return err
	}
	pharmacist, err := s.store.SaveUser(farmacia.User{Name: "Dr. Carlos Mamani Loza", Role: farmacia.RolePharmacist, LicenseNumber: "REG-04512", IsActive: true})
	if err != nil {
		return err
	}
	cashier, err := s.store.SaveUser(farmacia.User{Name: "María Flores Choque", Role: farmacia.RoleCashier, IsActive: true})
	if err != nil {
		return err
	}
	s.users.admin, s.users.pharmacist, s.users.cashier = admin, pharmacist, cashier
	s.branches = []*simBranch{
		{record: b1, pos: pos1, openingCash: 40000, openerID: cashier.ID, closerID: cashier.ID},
		{record: b2, pos: pos2, openingCash: 30000, openerID: admin.ID, closerID: admin.ID},
	}

	labNames := []string{"Laboratorios Vifa S.A.", "Laboratorios Inti", "Farmacéutica Boliviana", "Laboratorios Life"}
	for _, name := range labNames {
		lab, err := s.store.SaveLaboratory(farmacia.Laboratory{Name: name})
		if err != nil {
			return err
		}
		s.labs = append(s.labs, lab)
	}

	supplierDefs := []farmacia.Supplier{
		{Name: "Droguería Nacional S.R.L.", TaxID: "1023456011", Phone: "2-2441122", Email: "ventas@droguerianacional.bo", Address: "Calle Potosí N° 1150, La Paz", IsActive: true},
		{Name: "Distribuidora Andina S.A.", TaxID: "2034567012", Phone: "2-2334455", Email: "pedidos@distribuidoraandina.bo", Address: "Av. Montes N° 840, La Paz", IsActive: true},
		{Name: "Importadora Farmacéutica del Sur", TaxID: "3045678013", Phone: "2-2767788", Email: "contacto@farmacosur.bo", Address: "Zona Obrajes, Av. Hernando Siles, La Paz", IsActive: true},
	}
	for _, def := range supplierDefs {
		sp, err := s.store.SaveSupplier(def)
		if err != nil {
			return err
		}
		s.suppliers = append(s.suppliers, sp)
	}

	customerDefs := []farmacia.Customer{
		{Name: "Rosa Mamani Quispe", DocType: farmacia.CustomerCI, DocNumber: "6734521", BirthDate: civilDate(1984, 3, 12), Phone: "71234567", Address: "Villa Fátima, Calle 12 N° 45", Notes: "Paciente asegurada CNS"},
		{Name: "Juan Carlos Choque Huanca", DocType: farmacia.CustomerCI, DocNumber: "4521987", BirthDate: civilDate(1978, 8, 24), Phone: "72098456", Address: "Sopocachi, Av. 6 de Agosto N° 2210", Notes: "Paciente asegurado SSU"},
		{Name: "María Elena Vargas", DocType: farmacia.CustomerCE, DocNumber: "E-7654321", BirthDate: civilDate(1991, 11, 5), Phone: "69874123", Address: "San Miguel, Calle 21 N° 310", Notes: "Cliente frecuente"},
		{Name: "Pedro Antonio Rojas", DocType: farmacia.CustomerCI, DocNumber: "7892341", BirthDate: civilDate(1965, 1, 18), Phone: "70561234", Address: "Miraflores, Av. Busch N° 1440", Notes: "Paciente crónico"},
		{Name: "Lucía Fernández Campos", DocType: farmacia.CustomerCI, DocNumber: "5987123", BirthDate: civilDate(1997, 6, 30), Phone: "76543210", Address: "Calacoto, Calle 15 N° 78", Notes: "Cliente eventual"},
	}
	for _, def := range customerDefs {
		c, err := s.store.SaveCustomer(def)
		if err != nil {
			return err
		}
		s.customers = append(s.customers, c)
	}

	prescriberDefs := []farmacia.Prescriber{
		{Name: "Dra. Elena Torres", LicenseNumber: "MP-1234", Specialty: "Medicina General", IsActive: true},
		{Name: "Dr. Marco Antonio Salazar", LicenseNumber: "MP-4567", Specialty: "Cardiología", IsActive: true},
		{Name: "Dra. Patricia Céspedes", LicenseNumber: "MP-7890", Specialty: "Psiquiatría", IsActive: true},
	}
	for _, def := range prescriberDefs {
		p, err := s.store.SavePrescriber(def)
		if err != nil {
			return err
		}
		s.prescribers = append(s.prescribers, p)
	}

	insurerDefs := []farmacia.Insurer{
		{Name: "Caja Nacional de Salud", Kind: farmacia.InsurerCaja, IsActive: true},
		{Name: "Seguro Social Universitario", Kind: farmacia.InsurerSeguro, IsActive: true},
		{Name: "Sistema Único de Salud", Kind: farmacia.InsurerSUS, IsActive: true},
	}
	for _, def := range insurerDefs {
		ins, err := s.store.SaveInsurer(def)
		if err != nil {
			return err
		}
		s.insurers = append(s.insurers, ins)
	}
	policyDefs := []farmacia.PatientPolicy{
		{CustomerID: s.customers[0].ID, InsurerID: s.insurers[0].ID, AffiliateNumber: "CNS-001234", CoveragePercent: 50, ValidFrom: s.start.AddDate(0, 0, -30)},
		{CustomerID: s.customers[1].ID, InsurerID: s.insurers[1].ID, AffiliateNumber: "SSU-778899", CoveragePercent: 70, ValidFrom: s.start.AddDate(0, 0, -30)},
	}
	for _, def := range policyDefs {
		pol, err := s.store.SavePatientPolicy(def)
		if err != nil {
			return err
		}
		s.policies = append(s.policies, pol)
	}

	defs := productDefs()
	for i, def := range defs {
		intro := s.start
		if def.IntroDaysAgo > 0 {
			intro = s.today.AddDate(0, 0, -def.IntroDaysAgo)
			if intro.Before(s.start) {
				intro = s.start
			}
			if intro.After(s.today) {
				intro = s.today
			}
		}
		p := &simProduct{def: def, IntroOn: civilDay(intro)}
		spanDays := int(s.today.Sub(p.IntroOn).Hours() / 24)
		rows := 2
		if spanDays >= 540 {
			rows = 4
		} else if spanDays >= 300 {
			rows = 3
		}
		if spanDays < 1 {
			rows = 1
		} else if rows > spanDays+1 {
			rows = spanDays + 1
		}
		growth := int64(6 + (i%4)*2)
		for r := 0; r < rows; r++ {
			offset := 0
			if rows > 1 {
				offset = spanDays * r / rows
			}
			validFrom := p.IntroOn.AddDate(0, 0, offset)
			price := p.def.BasePriceCents * (100 + growth*int64(r)) / 100
			if price <= 0 {
				price = 1
			}
			p.Prices = append(p.Prices, farmacia.Price{PriceCents: price, ValidFrom: validFrom})
		}
		s.products = append(s.products, p)
	}
	return nil
}

func civilDate(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func civilDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func dayTime(day time.Time, hour, minute int) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), hour, minute, 0, 0, time.UTC)
}

func sameDay(a, b time.Time) bool {
	return civilDay(a).Equal(civilDay(b))
}

func (s *simulation) createProduct(p *simProduct, day time.Time) error {
	prod, err := s.store.SaveProduct(farmacia.Product{
		Code: p.def.Code, Barcode: p.def.Barcode, Name: p.def.Name, GenericName: p.def.GenericName,
		LaboratoryID: s.labs[p.def.LabIdx].ID, Form: p.def.Form, Strength: p.def.Strength,
		PackSize: p.def.PackSize, Unit: p.def.Unit, DispenseCategory: p.def.Category,
		RegistroSanitario: p.def.RegistroSanitario, MinStock: p.def.MinStock, IsActive: true,
	})
	if err != nil {
		return fmt.Errorf("create product %s: %w", p.def.Code, err)
	}
	p.ID = prod.ID
	p.Created = true
	for i := range p.Prices {
		p.Prices[i].ProductID = prod.ID
		stored, err := s.store.AddPrice(p.Prices[i])
		if err != nil {
			return fmt.Errorf("add price %s: %w", p.def.Code, err)
		}
		p.Prices[i] = stored
	}
	_, err = s.store.RecordAudit(farmacia.AuditEntry{
		At: dayTime(day, 7, 45), UserID: s.users.admin.ID, Entity: "product", EntityID: prod.Code,
		Action: "create", Reason: "Alta de producto en catálogo",
	})
	return err
}

func (s *simulation) priceAt(p *simProduct, at time.Time) int64 {
	var best farmacia.Price
	found := false
	for _, pr := range p.Prices {
		if pr.ValidFrom.After(at) {
			continue
		}
		if !found || pr.ValidFrom.After(best.ValidFrom) || (pr.ValidFrom.Equal(best.ValidFrom) && pr.ID > best.ID) {
			best = pr
			found = true
		}
	}
	if !found {
		return p.def.BasePriceCents
	}
	return best.PriceCents
}

func (s *simulation) stockAt(branchID, productID int64, at time.Time) int {
	total := 0
	for _, lot := range s.lots {
		if lot.BranchID != branchID || lot.ProductID != productID || lot.Qty <= 0 {
			continue
		}
		if (farmacia.Lot{ExpiresOn: lot.ExpiresOn}).Expired(at) {
			continue
		}
		total += lot.Qty
	}
	return total
}

func (s *simulation) runTimeline() error {
	for day := s.start; !day.After(s.today); day = day.AddDate(0, 0, 1) {
		dayOffset := int(day.Sub(s.start).Hours() / 24)
		for _, p := range s.products {
			if !p.Created && !day.Before(p.IntroOn) {
				if err := s.createProduct(p, day); err != nil {
					return err
				}
			}
		}
		if day.Equal(s.start) {
			s.supplierStates = make([]supplierState, len(s.suppliers))
			for supplierIdx := range s.suppliers {
				for branchIdx := range s.branches {
					if err := s.deliverSupplier(supplierIdx, branchIdx, day, true); err != nil {
						return err
					}
				}
				s.supplierStates[supplierIdx].nextDate = day.AddDate(0, 0, 14+s.supplyRng.Intn(12))
			}
		} else {
			for supplierIdx := range s.suppliers {
				st := &s.supplierStates[supplierIdx]
				if !day.Before(st.nextDate) {
					branchIdx := st.deliveryCount % len(s.branches)
					if err := s.deliverSupplier(supplierIdx, branchIdx, day, false); err != nil {
						return err
					}
					st.deliveryCount++
					st.nextDate = day.AddDate(0, 0, 14+s.supplyRng.Intn(12))
				}
			}
		}
		if dayOffset > 20 && dayOffset%55 == 25 {
			if err := s.performTransfer(day, dayOffset); err != nil {
				return err
			}
		}

		sessions := make([]*daySession, len(s.branches))
		for branchIdx, branch := range s.branches {
			openedAt := dayTime(day, 8, 30+branchIdx*10)
			cs, err := s.store.OpenCashSession(farmacia.CashSession{
				PointOfSaleID: branch.pos.ID, OpenedBy: branch.openerID, OpenedAt: openedAt,
				OpeningCents: branch.openingCash,
			})
			if err != nil {
				return fmt.Errorf("open cash session %s %s: %w", branch.record.Code, day.Format(dayLayoutISO), err)
			}
			sessions[branchIdx] = &daySession{
				branchIdx: branchIdx, branch: branch, session: cs, openingCents: branch.openingCash,
			}
			if dayOffset > 5 && dayOffset%13 == branchIdx*5 {
				cycle := (dayOffset / 13) % 3
				kind := farmacia.CashOut
				amount := int64(15000)
				reason := "Pago a proveedor"
				switch cycle {
				case 0:
					kind, amount, reason = farmacia.CashOut, 20000, "Depósito bancario"
				case 1:
					kind, amount, reason = farmacia.CashIn, 10000, "Cambio de sencillo"
				case 2:
					kind, amount, reason = farmacia.CashOut, 15000, "Pago a proveedor"
				}
				movement, err := s.store.CashMovement(farmacia.CashMovement{
					SessionID: cs.ID, Kind: kind, AmountCents: amount, Reason: reason,
					UserID: branch.openerID, At: dayTime(day, 8, 50),
				})
				if err != nil {
					return fmt.Errorf("cash movement %s %s: %w", branch.record.Code, day.Format(dayLayoutISO), err)
				}
				sessions[branchIdx].movements = append(sessions[branchIdx].movements, movement)
			}
		}

		type plannedSale struct {
			branchIdx int
			at        time.Time
		}
		var plans []plannedSale
		for branchIdx := range s.branches {
			count := dailySaleCount(day, s.dailyRng, day.Equal(s.today))
			for i := 0; i < count; i++ {
				minutes := 9*60 + s.dailyRng.Intn(11*60+30)
				plans = append(plans, plannedSale{
					branchIdx: branchIdx,
					at:        dayTime(day, minutes/60, minutes%60),
				})
			}
		}
		sort.SliceStable(plans, func(i, j int) bool {
			if plans[i].at.Equal(plans[j].at) {
				return plans[i].branchIdx < plans[j].branchIdx
			}
			return plans[i].at.Before(plans[j].at)
		})
		for _, pl := range plans {
			if _, ok, err := s.simulateSale(pl.branchIdx, sessions[pl.branchIdx], pl.at); err != nil {
				return err
			} else {
				_ = ok
			}
		}

		if err := s.maybeReturns(day, dayOffset); err != nil {
			return err
		}
		if err := s.writeOffExpiredLots(day); err != nil {
			return err
		}
		if err := s.runAdjustments(day, dayOffset); err != nil {
			return err
		}

		for branchIdx, sess := range sessions {
			if day.Equal(s.today) && branchIdx == 0 {
				continue
			}
			closeAt := dayTime(day, 21, branchIdx*10)
			closedBy := sess.branch.closerID
			if s.dailyRng.Intn(100) < 11 {
				expected := farmacia.ExpectedCashCents(sess.openingCents, sess.movements, sess.cashSalesCents)
				diff := int64(10 + s.dailyRng.Intn(391))
				if s.dailyRng.Intn(2) == 0 {
					diff = -diff
				}
				if expected+diff < 0 {
					diff = 0
				}
				if _, err := s.store.CloseCashSessionCounted(sess.session.ID, closedBy, closeAt, expected+diff); err != nil {
					return fmt.Errorf("close counted session %s %s: %w", sess.branch.record.Code, day.Format(dayLayoutISO), err)
				}
			} else {
				if _, err := s.store.CloseCashSession(sess.session.ID, closedBy, closeAt); err != nil {
					return fmt.Errorf("close session %s %s: %w", sess.branch.record.Code, day.Format(dayLayoutISO), err)
				}
			}
		}
		if day.Equal(s.draftPODay) && !s.draftPOCreated {
			if err := s.createDraftPurchaseOrder(day); err != nil {
				return err
			}
		}
	}
	if !s.draftPOCreated {
		if err := s.createDraftPurchaseOrder(s.today); err != nil {
			return err
		}
	}
	if !s.receivedPOCreated {
		if err := s.createFallbackReceivedPurchaseOrder(s.today); err != nil {
			return err
		}
	}
	return nil
}

func dailySaleCount(day time.Time, rng *rand.Rand, isToday bool) int {
	var n int
	switch day.Weekday() {
	case time.Sunday:
		n = rng.Intn(2)
	case time.Saturday:
		n = 1 + rng.Intn(3)
	default:
		n = 2 + rng.Intn(2)
	}
	if isToday {
		if n > 2 {
			n = 2
		}
		if n < 1 {
			n = 1
		}
	}
	return n
}

func targetStock(p *simProduct) int {
	base := p.def.MinStock * 2
	switch p.def.Category {
	case farmacia.DispenseOTC:
		if base < 120 {
			base = 120
		}
	case farmacia.DispenseReceta:
		if base < 50 {
			base = 50
		}
	case farmacia.DispenseArchivada:
		if base < 25 {
			base = 25
		}
	case farmacia.DispenseValorada:
		if base < 18 {
			base = 18
		}
	case farmacia.DispenseRestringido:
		if base < 14 {
			base = 14
		}
	}
	return base
}

func initialPurchaseQty(p *simProduct, rng *rand.Rand) int {
	switch p.def.Category {
	case farmacia.DispenseOTC:
		return 90 + rng.Intn(41)
	case farmacia.DispenseReceta:
		return 45 + rng.Intn(26)
	case farmacia.DispenseArchivada:
		return 25 + rng.Intn(16)
	case farmacia.DispenseValorada:
		return 15 + rng.Intn(11)
	default:
		return 12 + rng.Intn(9)
	}
}

func scheduledPurchaseQty(p *simProduct, stock int, rng *rand.Rand) int {
	target := targetStock(p)
	deficit := target - stock
	var minQ, maxQ int
	switch p.def.Category {
	case farmacia.DispenseOTC:
		minQ, maxQ = 25, 95
	case farmacia.DispenseReceta:
		minQ, maxQ = 15, 50
	case farmacia.DispenseArchivada:
		minQ, maxQ = 10, 28
	case farmacia.DispenseValorada:
		minQ, maxQ = 8, 20
	default:
		minQ, maxQ = 6, 16
	}
	if deficit <= 0 {
		return 2 + rng.Intn(4)
	}
	q := deficit + rng.Intn(maxQ/2+1)
	if q < minQ {
		q = minQ
	}
	if q > maxQ {
		q = maxQ
	}
	return q
}

func (s *simulation) deliverSupplier(supplierIdx, branchIdx int, day time.Time, initial bool) error {
	supplier := s.suppliers[supplierIdx]
	branch := s.branches[branchIdx]
	receiptNumber := fmt.Sprintf("REC-%05d", s.receiptSeq+1)
	s.receiptSeq++
	items := s.buildReceiptItems(supplierIdx, branch.record.ID, day, initial, receiptNumber)
	if len(items) == 0 {
		return nil
	}
	at := dayTime(day, 7, 50+supplierIdx)
	if !initial {
		at = dayTime(day, 7, 55)
	}
	poID := int64(0)
	if !initial && !s.receivedPOCreated && supplierIdx == 0 && !day.Before(s.start.AddDate(0, 0, 120)) && len(items) >= 2 {
		poItems := make([]farmacia.PurchaseOrderItem, len(items))
		for i, it := range items {
			poItems[i] = farmacia.PurchaseOrderItem{
				ProductID: it.ProductID, QuantityOrdered: it.Quantity,
				QuantityReceived: it.Quantity, UnitCostCents: it.UnitCostCents,
			}
		}
		order, err := s.store.CreatePurchaseOrder(farmacia.PurchaseOrder{
			SupplierID: supplier.ID, BranchID: branch.record.ID, Status: farmacia.OrderReceived,
			OrderedAt: dayTime(day.AddDate(0, 0, -2), 10, 0), ExpectedAt: at,
			UserID: s.users.admin.ID, Notes: "Orden de reposición recibida", Items: poItems,
		})
		if err != nil {
			return fmt.Errorf("create received purchase order: %w", err)
		}
		poID = order.ID
		s.receivedPOCreated = true
		if _, err := s.store.RecordAudit(farmacia.AuditEntry{
			At: at, UserID: s.users.admin.ID, Entity: "purchase_order", EntityID: strconv.FormatInt(order.ID, 10),
			Action: "received", Reason: "Pedido recibido en sucursal",
		}); err != nil {
			return err
		}
	}
	receipt, err := s.store.ReceivePurchase(farmacia.PurchaseReceipt{
		PurchaseOrderID: poID, SupplierID: supplier.ID, BranchID: branch.record.ID,
		Number: receiptNumber, ReceivedAt: at, UserID: s.users.admin.ID,
		Note: "Recepción de mercadería", Items: items,
	})
	if err != nil {
		return fmt.Errorf("receive purchase %s: %w", receiptNumber, err)
	}
	for _, item := range receipt.Items {
		s.lots[item.LotID] = &simLot{
			ID: item.LotID, ProductID: item.ProductID, BranchID: receipt.BranchID,
			ExpiresOn: civilDay(item.ExpiresOn), Batch: item.BatchNumber, Qty: item.Quantity,
		}
	}
	return nil
}

func (s *simulation) buildReceiptItems(supplierIdx int, branchID int64, day time.Time, initial bool, receiptNumber string) []farmacia.PurchaseReceiptItem {
	type candidate struct {
		p     *simProduct
		stock int
	}
	var active []candidate
	for _, p := range s.products {
		if !p.Created || p.def.SupplierIdx != supplierIdx {
			continue
		}
		active = append(active, candidate{p: p, stock: s.stockAt(branchID, p.ID, day)})
	}
	if len(active) == 0 {
		return nil
	}
	var selected []candidate
	if initial {
		selected = active
	} else {
		var below []candidate
		for _, c := range active {
			if c.stock < targetStock(c.p) {
				below = append(below, c)
			}
		}
		sort.SliceStable(below, func(i, j int) bool {
			if below[i].stock != below[j].stock {
				return below[i].stock < below[j].stock
			}
			return below[i].p.def.Code < below[j].p.def.Code
		})
		if len(below) == 0 {
			sorted := append([]candidate(nil), active...)
			sort.SliceStable(sorted, func(i, j int) bool {
				if sorted[i].stock != sorted[j].stock {
					return sorted[i].stock < sorted[j].stock
				}
				return sorted[i].p.def.Code < sorted[j].p.def.Code
			})
			selected = append(selected, sorted[0])
		} else {
			n := 1 + s.supplyRng.Intn(4)
			if n > len(below) {
				n = len(below)
			}
			selected = below[:n]
		}
	}
	items := make([]farmacia.PurchaseReceiptItem, 0, len(selected))
	for _, c := range selected {
		var qty int
		if initial {
			qty = initialPurchaseQty(c.p, s.supplyRng)
		} else {
			qty = scheduledPurchaseQty(c.p, c.stock, s.supplyRng)
		}
		if qty <= 0 {
			continue
		}
		price := s.priceAt(c.p, day)
		pct := int64(55 + s.supplyRng.Intn(21))
		cost := price * pct / 100
		if cost < 1 {
			cost = 1
		}
		months := 12 + s.supplyRng.Intn(12)
		extraDays := s.supplyRng.Intn(28)
		expires := civilDay(day.AddDate(0, months, extraDays))
		manufactured := civilDay(day.AddDate(0, -(4 + s.supplyRng.Intn(5)), 0))
		batch := fmt.Sprintf("%s-%02d", receiptNumber, len(items)+1)
		items = append(items, farmacia.PurchaseReceiptItem{
			ProductID: c.p.ID, BatchNumber: batch, ExpiresOn: expires,
			ManufacturedOn: manufactured, Quantity: qty, UnitCostCents: cost,
		})
	}
	return items
}

func (s *simulation) performTransfer(day time.Time, dayOffset int) error {
	at := dayTime(day, 8, 20)
	fromIdx, toIdx := 0, 1
	if (dayOffset/55)%2 == 1 {
		fromIdx, toIdx = 1, 0
	}
	from := s.branches[fromIdx]
	to := s.branches[toIdx]
	var best *simProduct
	bestScore := -1
	for _, p := range s.products {
		if !p.Created {
			continue
		}
		fromStock := s.stockAt(from.record.ID, p.ID, at)
		if fromStock < 5 {
			continue
		}
		toStock := s.stockAt(to.record.ID, p.ID, at)
		score := fromStock - toStock
		if score > bestScore {
			best = p
			bestScore = score
		}
	}
	if best == nil {
		return nil
	}
	var lots []*simLot
	for _, lot := range s.lots {
		if lot.BranchID == from.record.ID && lot.ProductID == best.ID && lot.Qty > 0 && !(farmacia.Lot{ExpiresOn: lot.ExpiresOn}).Expired(at) {
			lots = append(lots, lot)
		}
	}
	sort.Slice(lots, func(i, j int) bool {
		if !lots[i].ExpiresOn.Equal(lots[j].ExpiresOn) {
			return lots[i].ExpiresOn.Before(lots[j].ExpiresOn)
		}
		return lots[i].ID < lots[j].ID
	})
	if len(lots) == 0 {
		return nil
	}
	source := lots[0]
	maxQty := source.Qty
	if maxQty > 25 {
		maxQty = 25
	}
	qty := 1 + s.dailyRng.Intn(maxQty)
	note := fmt.Sprintf("Transferencia de refuerzo: %s → %s", from.record.Name, to.record.Name)
	transfer, err := s.store.TransferStock(farmacia.Transfer{
		FromBranchID: from.record.ID, ToBranchID: to.record.ID, At: at,
		UserID: s.users.admin.ID, Note: note,
		Lines: []farmacia.TransferLine{{LotID: source.ID, Quantity: qty}},
	})
	if err != nil {
		return fmt.Errorf("transfer stock %s: %w", day.Format(dayLayoutISO), err)
	}
	if err := s.syncBranchLots(from.record.ID); err != nil {
		return err
	}
	if err := s.syncBranchLots(to.record.ID); err != nil {
		return err
	}
	_, err = s.store.RecordAudit(farmacia.AuditEntry{
		At: at, UserID: s.users.admin.ID, Entity: "stock_transfer", EntityID: strconv.FormatInt(transfer.ID, 10),
		Action: "transfer", Reason: note,
	})
	return err
}

func (s *simulation) syncBranchLots(branchID int64) error {
	lots, err := s.store.LotsByBranch(branchID)
	if err != nil {
		return err
	}
	for _, l := range lots {
		s.lots[l.ID] = &simLot{
			ID: l.ID, ProductID: l.ProductID, BranchID: l.BranchID,
			ExpiresOn: civilDay(l.ExpiresOn), Batch: l.BatchNumber, Qty: l.QuantityOnHand,
		}
	}
	return nil
}

func (s *simulation) pickProducts(cat farmacia.DispenseCategory, count int, branchID int64, at time.Time, rng *rand.Rand, exclude map[int64]bool) []*simProduct {
	var available []*simProduct
	for _, p := range s.products {
		if !p.Created || p.def.Category != cat || exclude[p.ID] {
			continue
		}
		if s.stockAt(branchID, p.ID, at) > 0 {
			available = append(available, p)
		}
	}
	if count > len(available) {
		count = len(available)
	}
	var picked []*simProduct
	for len(picked) < count && len(available) > 0 {
		idx := rng.Intn(len(available))
		picked = append(picked, available[idx])
		available = append(available[:idx], available[idx+1:]...)
	}
	return picked
}

func saleQuantity(p *simProduct, stock int, rng *rand.Rand) int {
	maxQty := 1
	if p.def.PackSize > 1 {
		maxQty = p.def.PackSize
		if maxQty > 6 {
			maxQty = 6
		}
	}
	qty := 1
	if maxQty > 1 {
		qty = 1 + rng.Intn(maxQty)
	}
	if qty > stock {
		qty = stock
	}
	return qty
}

func (s *simulation) simulateSale(branchIdx int, sess *daySession, soldAt time.Time) (farmacia.Sale, bool, error) {
	rng := s.dailyRng
	branch := s.branches[branchIdx]
	branchID := branch.record.ID

	categoryPick := rng.Intn(100)
	primaryCat := farmacia.DispenseOTC
	needRx := false
	kind := farmacia.PrescriptionKind("")
	switch {
	case categoryPick < 55:
		primaryCat = farmacia.DispenseOTC
	case categoryPick < 78:
		primaryCat = farmacia.DispenseReceta
		needRx, kind = true, farmacia.PrescriptionMedica
	case categoryPick < 87:
		primaryCat = farmacia.DispenseArchivada
		needRx, kind = true, farmacia.PrescriptionArchivada
	case categoryPick < 92:
		primaryCat = farmacia.DispenseValorada
		needRx, kind = true, farmacia.PrescriptionValorada
	default:
		primaryCat = farmacia.DispenseRestringido
		needRx, kind = true, farmacia.PrescriptionMedica
	}

	exclude := make(map[int64]bool)
	nProducts := 1
	if primaryCat == farmacia.DispenseOTC {
		if rng.Intn(100) < 25 {
			nProducts = 2
		}
	} else if rng.Intn(100) < 15 {
		nProducts = 2
	}
	picked := s.pickProducts(primaryCat, nProducts, branchID, soldAt, rng, exclude)
	if len(picked) == 0 && primaryCat != farmacia.DispenseOTC {
		primaryCat = farmacia.DispenseOTC
		needRx = false
		kind = ""
		picked = s.pickProducts(primaryCat, nProducts, branchID, soldAt, rng, exclude)
	}
	if len(picked) == 0 {
		return farmacia.Sale{}, false, nil
	}

	type rxLine struct {
		p *simProduct
		q int
	}
	var rxLines []rxLine
	var lines []farmacia.SaleLine
	for _, p := range picked {
		stock := s.stockAt(branchID, p.ID, soldAt)
		if stock <= 0 {
			continue
		}
		qty := saleQuantity(p, stock, rng)
		if qty <= 0 {
			continue
		}
		price := s.priceAt(p, soldAt)
		lines = append(lines, farmacia.SaleLine{ProductID: p.ID, Quantity: qty, UnitPriceCents: price})
		exclude[p.ID] = true
		if needRx {
			rxLines = append(rxLines, rxLine{p: p, q: qty})
		}
	}
	if primaryCat == farmacia.DispenseReceta && needRx && rng.Intn(100) < 30 {
		otcPicked := s.pickProducts(farmacia.DispenseOTC, 1, branchID, soldAt, rng, exclude)
		for _, p := range otcPicked {
			stock := s.stockAt(branchID, p.ID, soldAt)
			if stock <= 0 {
				continue
			}
			qty := saleQuantity(p, stock, rng)
			if qty <= 0 {
				continue
			}
			lines = append(lines, farmacia.SaleLine{ProductID: p.ID, Quantity: qty, UnitPriceCents: s.priceAt(p, soldAt)})
			exclude[p.ID] = true
		}
	}
	if len(lines) == 0 {
		return farmacia.Sale{}, false, nil
	}
	if needRx && len(rxLines) == 0 {
		needRx = false
		kind = ""
	}

	var total int64
	for _, line := range lines {
		total += int64(line.Quantity) * line.UnitPriceCents
	}

	customerIdx := -1
	if needRx && kind.RequiresRetention() {
		customerIdx = rng.Intn(len(s.customers))
	} else {
		c := rng.Intn(100)
		switch {
		case c < 12:
			customerIdx = 0
		case c < 22:
			customerIdx = 1
		case c < 55:
			customerIdx = 2 + rng.Intn(len(s.customers)-2)
		default:
			customerIdx = -1
		}
	}
	customerID := int64(0)
	var customer farmacia.Customer
	if customerIdx >= 0 {
		customer = s.customers[customerIdx]
		customerID = customer.ID
	}

	saleSerial := s.saleSerial + 1
	applyCoverage := false
	policyPercent := 0
	policyID := int64(0)
	if customerIdx >= 0 && customerIdx < len(s.policies) {
		policy := s.policies[customerIdx]
		if policy.ValidOn(soldAt) && rng.Intn(100) < 75 {
			applyCoverage = true
			policyPercent = policy.CoveragePercent
			policyID = policy.ID
		}
	}

	prescriptionID := int64(0)
	if needRx {
		s.prescriptionSeq++
		issueDay := civilDay(soldAt).AddDate(0, 0, -rng.Intn(3))
		validDays := 30
		switch kind {
		case farmacia.PrescriptionArchivada:
			validDays = 7
		case farmacia.PrescriptionValorada:
			validDays = 5
		}
		validUntil := issueDay.AddDate(0, 0, validDays-1)
		patientDoc := "CI 5566778"
		patientAddress := "Zona Central, La Paz"
		patientPhone := "71234567"
		if customerIdx >= 0 {
			patientDoc = strings.ToUpper(string(customer.DocType)) + " " + customer.DocNumber
			patientAddress = customer.Address
			patientPhone = customer.Phone
		}
		items := make([]farmacia.PrescriptionItem, 0, len(rxLines))
		for _, rl := range rxLines {
			instruction := "Tomar según indicación médica"
			switch kind {
			case farmacia.PrescriptionArchivada:
				instruction = "Uso nocturno supervisado"
			case farmacia.PrescriptionValorada:
				instruction = "Dosis estricta según receta valorada"
			}
			items = append(items, farmacia.PrescriptionItem{
				ProductID: rl.p.ID, PrescribedName: rl.p.def.Name,
				QuantityPrescribed: rl.q, QuantityDispensed: 0, Instructions: instruction,
			})
		}
		prescriber := s.prescribers[rng.Intn(len(s.prescribers))]
		presc, err := s.store.CreatePrescription(farmacia.Prescription{
			CustomerID: customerID, PrescriberID: prescriber.ID, Kind: kind,
			IssuedOn: issueDay, ValidUntil: validUntil, Retained: false,
			RecetarioNumber: fmt.Sprintf("RC-%06d", s.prescriptionSeq),
			Folio:           fmt.Sprintf("%06d", s.prescriptionSeq),
			PatientDoc:      patientDoc, PatientAddress: patientAddress, PatientPhone: patientPhone,
			Notes: "Receta generada para prueba manual", Items: items,
		})
		if err != nil {
			return farmacia.Sale{}, false, fmt.Errorf("create prescription: %w", err)
		}
		prescriptionID = presc.ID
	}

	var coverage *farmacia.SaleCoverage
	var payments []farmacia.Payment
	if applyCoverage {
		covered, copay, err := farmacia.CoverageSplit(total, policyPercent)
		if err != nil {
			return farmacia.Sale{}, false, err
		}
		auth := fmt.Sprintf("AUT-%06d", saleSerial)
		coverage = &farmacia.SaleCoverage{
			PolicyID: policyID, CoveredCents: covered, CopayCents: copay, AuthorizationNumber: auth,
		}
		payments = makePatientPayments(copay, saleSerial, rng)
		if covered > 0 {
			payments = append(payments, farmacia.Payment{
				Method: farmacia.PaymentCoverage, AmountCents: covered, Reference: auth,
			})
		}
	} else {
		payments = makePatientPayments(total, saleSerial, rng)
	}
	var paymentSum int64
	for _, p := range payments {
		paymentSum += p.AmountCents
	}
	if paymentSum != total {
		return farmacia.Sale{}, false, fmt.Errorf("payments sum %d != total %d", paymentSum, total)
	}

	docType := farmacia.DocRecibo
	if rng.Intn(100) < 16 {
		docType = farmacia.DocNota
	}
	userID := s.users.cashier.ID
	if needRx {
		userID = s.users.pharmacist.ID
	}
	req := farmacia.Sale{
		BranchID: branchID, PointOfSaleID: branch.pos.ID, CashSessionID: sess.session.ID,
		CustomerID: customerID, UserID: userID, SoldAt: soldAt, DocType: docType,
		PrescriptionID: prescriptionID, Coverage: coverage,
		Lines: lines, Payments: payments,
	}
	s.saleSerial = saleSerial
	var saved farmacia.Sale
	var err error
	if prescriptionID > 0 {
		saved, err = s.store.SellWithPrescription(req)
	} else {
		saved, err = s.store.Sell(req)
	}
	if err != nil {
		return farmacia.Sale{}, false, fmt.Errorf("sale %s %s: %w", branch.record.Code, soldAt.Format(time.RFC3339), err)
	}
	for _, payment := range saved.Payments {
		if payment.Method == farmacia.PaymentCash {
			sess.cashSalesCents += payment.AmountCents
		}
	}
	for _, line := range saved.Lines {
		lot := s.lots[line.LotID]
		if lot == nil {
			return farmacia.Sale{}, false, fmt.Errorf("sale %d references unknown lot %d", saved.ID, line.LotID)
		}
		lot.Qty -= line.Quantity
		if lot.Qty < 0 {
			return farmacia.Sale{}, false, fmt.Errorf("lot %d negative after sale %d", lot.ID, saved.ID)
		}
	}
	branch.recentSales = append(branch.recentSales, saved)
	if len(branch.recentSales) > 160 {
		branch.recentSales = branch.recentSales[len(branch.recentSales)-160:]
	}
	return saved, true, nil
}

func makePatientPayments(amount int64, saleSerial int, rng *rand.Rand) []farmacia.Payment {
	if amount <= 0 {
		return nil
	}
	forceMixed := saleSerial%23 == 0
	mixed := forceMixed || (amount >= 2 && rng.Intn(100) < 9)
	if !mixed || amount < 2 {
		method := farmacia.PaymentCash
		pick := rng.Intn(100)
		switch {
		case pick < 72:
			method = farmacia.PaymentCash
		case pick < 82:
			method = farmacia.PaymentCard
		case pick < 93:
			method = farmacia.PaymentQR
		default:
			method = farmacia.PaymentTransfer
		}
		ref := ""
		if method != farmacia.PaymentCash {
			ref = fmt.Sprintf("TX-%06d", saleSerial)
		}
		return []farmacia.Payment{{Method: method, AmountCents: amount, Reference: ref}}
	}
	other := farmacia.PaymentQR
	if !forceMixed {
		switch rng.Intn(3) {
		case 0:
			other = farmacia.PaymentQR
		case 1:
			other = farmacia.PaymentCard
		default:
			other = farmacia.PaymentTransfer
		}
	}
	cashPart := amount * int64(40+rng.Intn(21)) / 100
	if cashPart <= 0 {
		cashPart = 1
	}
	if cashPart >= amount {
		cashPart = amount - 1
	}
	otherPart := amount - cashPart
	otherRef := fmt.Sprintf("TX-%06d", saleSerial)
	return []farmacia.Payment{
		{Method: farmacia.PaymentCash, AmountCents: cashPart},
		{Method: other, AmountCents: otherPart, Reference: otherRef},
	}
}

func (s *simulation) maybeReturns(day time.Time, dayOffset int) error {
	for branchIdx := range s.branches {
		trigger := false
		if branchIdx == 0 {
			trigger = dayOffset > 10 && dayOffset%47 == 15
		} else {
			trigger = dayOffset > 17 && dayOffset%53 == 21
		}
		if !trigger {
			continue
		}
		if err := s.performReturn(branchIdx, day); err != nil {
			return err
		}
	}
	return nil
}

func (s *simulation) performReturn(branchIdx int, day time.Time) error {
	branch := s.branches[branchIdx]
	returnedAt := dayTime(day, 20, 35)
	type candidate struct {
		sale farmacia.Sale
		line farmacia.SaleLine
	}
	var candidates []candidate
	for _, sale := range branch.recentSales {
		if s.returnedSaleIDs[sale.ID] {
			continue
		}
		for _, line := range sale.Lines {
			lot := s.lots[line.LotID]
			if lot == nil {
				continue
			}
			if (farmacia.Lot{ExpiresOn: lot.ExpiresOn}).Expired(returnedAt) {
				continue
			}
			candidates = append(candidates, candidate{sale: sale, line: line})
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	chosen := candidates[s.dailyRng.Intn(len(candidates))]
	returnSeq := s.returnSeq
	s.returnSeq++
	restock := true
	writeoff := farmacia.MovementDamage
	reason := "Devolución por compra incorrecta"
	switch returnSeq % 3 {
	case 0:
		restock, writeoff, reason = true, farmacia.MovementDamage, "Devolución por compra incorrecta"
	case 1:
		restock, writeoff, reason = false, farmacia.MovementDamage, "Producto dañado por el cliente"
	case 2:
		restock, writeoff, reason = false, farmacia.MovementExpiryWriteoff, "Producto vencido devuelto"
	}
	ret, err := s.store.SaleReturn(farmacia.SaleReturn{
		SaleID: chosen.sale.ID, BranchID: chosen.sale.BranchID, UserID: s.users.cashier.ID,
		ReturnedAt: returnedAt, Reason: reason, Restock: restock, WriteoffKind: writeoff,
		Lines: []farmacia.SaleReturnLine{{
			SaleLineID: chosen.line.ID, ProductID: chosen.line.ProductID,
			LotID: chosen.line.LotID, Quantity: 1, UnitPriceCents: chosen.line.UnitPriceCents,
		}},
	})
	if err != nil {
		return fmt.Errorf("sale return %s: %w", day.Format(dayLayoutISO), err)
	}
	s.returnedSaleIDs[chosen.sale.ID] = true
	if restock {
		if lot := s.lots[chosen.line.LotID]; lot != nil {
			lot.Qty++
		}
	}
	_, err = s.store.RecordAudit(farmacia.AuditEntry{
		At: returnedAt, UserID: s.users.cashier.ID, Entity: "sale_return", EntityID: strconv.FormatInt(ret.ID, 10),
		Action: "return", Reason: reason,
	})
	return err
}

func (s *simulation) writeOffExpiredLots(day time.Time) error {
	at := dayTime(day, 20, 45)
	var ids []int64
	for id, lot := range s.lots {
		if lot.Qty > 0 && sameDay(lot.ExpiresOn, day) {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		actual, err := s.store.Lot(id)
		if err != nil {
			return err
		}
		if actual.QuantityOnHand <= 0 || !sameDay(actual.ExpiresOn, day) {
			if lot := s.lots[id]; lot != nil {
				lot.Qty = actual.QuantityOnHand
			}
			continue
		}
		qty := actual.QuantityOnHand
		if _, err := s.store.AdjustStock(storage.Adjustment{
			LotID: id, Quantity: -qty,
			Reason:  fmt.Sprintf("Write-off por vencimiento lote %s", actual.BatchNumber),
			RefType: "expiry_writeoff", RefID: strconv.FormatInt(id, 10),
			UserID: s.users.admin.ID, At: at,
		}); err != nil {
			return fmt.Errorf("expiry writeoff lot %d: %w", id, err)
		}
		if lot := s.lots[id]; lot != nil {
			lot.Qty = 0
		}
		s.expiryWriteoffCount++
		if _, err := s.store.RecordAudit(farmacia.AuditEntry{
			At: at, UserID: s.users.admin.ID, Entity: "lot", EntityID: strconv.FormatInt(id, 10),
			Action: "expiry_writeoff", Reason: fmt.Sprintf("Vencimiento lote %s", actual.BatchNumber),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *simulation) runAdjustments(day time.Time, dayOffset int) error {
	if dayOffset > 25 && dayOffset%83 == 37 {
		if err := s.performAdjustment(0, day, false); err != nil {
			return err
		}
	}
	if dayOffset > 35 && dayOffset%97 == 51 {
		if err := s.performAdjustment(1, day, false); err != nil {
			return err
		}
	}
	if dayOffset > 100 && dayOffset%211 == 111 {
		if err := s.performAdjustment(dayOffset%2, day, true); err != nil {
			return err
		}
	}
	return nil
}

func (s *simulation) performAdjustment(branchIdx int, day time.Time, positive bool) error {
	branch := s.branches[branchIdx]
	at := dayTime(day, 20, 50)
	var ids []int64
	for id, lot := range s.lots {
		if lot.BranchID != branch.record.ID || lot.Qty <= 0 {
			continue
		}
		if (farmacia.Lot{ExpiresOn: lot.ExpiresOn}).Expired(at) {
			continue
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	lots := append([]int64(nil), ids...)
	for len(lots) > 0 {
		idx := s.dailyRng.Intn(len(lots))
		id := lots[idx]
		lots = append(lots[:idx], lots[idx+1:]...)
		actual, err := s.store.Lot(id)
		if err != nil {
			return err
		}
		if actual.QuantityOnHand <= 0 {
			continue
		}
		if (farmacia.Lot{ExpiresOn: actual.ExpiresOn}).Expired(at) {
			continue
		}
		s.adjustmentSeq++
		ref := fmt.Sprintf("ADJ-%04d", s.adjustmentSeq)
		var delta int
		var reason string
		if positive {
			delta = 1 + s.dailyRng.Intn(3)
			reason = "Ajuste por conteo físico"
		} else {
			delta = -(1 + s.dailyRng.Intn(2))
			if actual.QuantityOnHand+delta < 0 {
				delta = -actual.QuantityOnHand
			}
			reason = "Producto dañado en estantería"
		}
		if delta == 0 {
			continue
		}
		if _, err := s.store.AdjustStock(storage.Adjustment{
			LotID: id, Quantity: delta, Reason: reason, RefType: "adjustment", RefID: ref,
			UserID: s.users.admin.ID, At: at,
		}); err != nil {
			return fmt.Errorf("adjust lot %d: %w", id, err)
		}
		if lot := s.lots[id]; lot != nil {
			lot.Qty = actual.QuantityOnHand + delta
		}
		_, err = s.store.RecordAudit(farmacia.AuditEntry{
			At: at, UserID: s.users.admin.ID, Entity: "lot", EntityID: strconv.FormatInt(id, 10),
			Action: "adjustment", Reason: reason,
		})
		return err
	}
	return nil
}

func (s *simulation) createFallbackReceivedPurchaseOrder(day time.Time) error {
	supplier := s.suppliers[0]
	branch := s.branches[0]
	var items []farmacia.PurchaseOrderItem
	for _, p := range s.products {
		if !p.Created || p.def.SupplierIdx != 0 {
			continue
		}
		price := s.priceAt(p, day)
		cost := price * 60 / 100
		if cost < 1 {
			cost = 1
		}
		items = append(items, farmacia.PurchaseOrderItem{
			ProductID: p.ID, QuantityOrdered: 20, QuantityReceived: 20, UnitCostCents: cost,
		})
		if len(items) == 2 {
			break
		}
	}
	if len(items) == 0 {
		return nil
	}
	order, err := s.store.CreatePurchaseOrder(farmacia.PurchaseOrder{
		SupplierID: supplier.ID, BranchID: branch.record.ID, Status: farmacia.OrderReceived,
		OrderedAt: dayTime(day, 21, 20), ExpectedAt: dayTime(day, 21, 30),
		UserID: s.users.admin.ID, Notes: "Orden de reposición recibida (cierre de simulación)", Items: items,
	})
	if err != nil {
		return fmt.Errorf("create fallback received purchase order: %w", err)
	}
	s.receivedPOCreated = true
	_, err = s.store.RecordAudit(farmacia.AuditEntry{
		At: dayTime(day, 21, 20), UserID: s.users.admin.ID, Entity: "purchase_order",
		EntityID: strconv.FormatInt(order.ID, 10), Action: "received", Reason: "Pedido recibido",
	})
	return err
}

func (s *simulation) createDraftPurchaseOrder(day time.Time) error {
	supplier := s.suppliers[1]
	branch := s.branches[1]
	var items []farmacia.PurchaseOrderItem
	for _, p := range s.products {
		if !p.Created || p.def.SupplierIdx != 1 {
			continue
		}
		price := s.priceAt(p, day)
		cost := price * 60 / 100
		if cost < 1 {
			cost = 1
		}
		items = append(items, farmacia.PurchaseOrderItem{
			ProductID: p.ID, QuantityOrdered: 20 + len(items)*10, QuantityReceived: 0, UnitCostCents: cost,
		})
		if len(items) == 3 {
			break
		}
	}
	if len(items) == 0 {
		return nil
	}
	order, err := s.store.CreatePurchaseOrder(farmacia.PurchaseOrder{
		SupplierID: supplier.ID, BranchID: branch.record.ID, Status: farmacia.OrderDraft,
		OrderedAt: dayTime(day, 21, 15), ExpectedAt: dayTime(day.AddDate(0, 0, 10), 9, 0),
		UserID: s.users.admin.ID, Notes: "Pedido pendiente de confirmación", Items: items,
	})
	if err != nil {
		return fmt.Errorf("create draft purchase order: %w", err)
	}
	s.draftPOCreated = true
	_, err = s.store.RecordAudit(farmacia.AuditEntry{
		At: dayTime(day, 21, 15), UserID: s.users.admin.ID, Entity: "purchase_order",
		EntityID: strconv.FormatInt(order.ID, 10), Action: "draft", Reason: "Pedido borrador",
	})
	return err
}

func formatBs(cents int64) string {
	return fmt.Sprintf("Bs %.2f", float64(cents)/100)
}

func printSummary(path string, today time.Time, out io.Writer, elapsed time.Duration) error {
	store, err := storage.Open(path)
	if err != nil {
		return err
	}
	defer store.Close()

	branches, err := store.Branches()
	if err != nil {
		return err
	}
	users, err := store.Users()
	if err != nil {
		return err
	}
	audits, err := store.AuditLog()
	if err != nil {
		return err
	}
	labs, err := store.Laboratories()
	if err != nil {
		return err
	}
	products, err := store.Products()
	if err != nil {
		return err
	}
	prices, err := store.Prices()
	if err != nil {
		return err
	}
	suppliers, err := store.Suppliers()
	if err != nil {
		return err
	}
	lots, err := store.Lots()
	if err != nil {
		return err
	}
	movements, err := store.StockMovements()
	if err != nil {
		return err
	}
	orders, err := store.PurchaseOrders()
	if err != nil {
		return err
	}
	receipts, err := store.PurchaseReceipts()
	if err != nil {
		return err
	}
	pos, err := store.PointsOfSale()
	if err != nil {
		return err
	}
	sessions, err := store.CashSessions()
	if err != nil {
		return err
	}
	cashMovementsCount := 0
	for _, cs := range sessions {
		ms, err := store.CashMovementsBySession(cs.ID)
		if err != nil {
			return err
		}
		cashMovementsCount += len(ms)
	}
	customers, err := store.Customers()
	if err != nil {
		return err
	}
	sales, err := store.Sales()
	if err != nil {
		return err
	}
	returns, err := store.SaleReturns()
	if err != nil {
		return err
	}
	prescribers, err := store.Prescribers()
	if err != nil {
		return err
	}
	prescriptions, err := store.Prescriptions()
	if err != nil {
		return err
	}
	dispensings, err := store.Dispensings()
	if err != nil {
		return err
	}
	insurers, err := store.Insurers()
	if err != nil {
		return err
	}
	policies, err := store.PatientPolicies()
	if err != nil {
		return err
	}
	coverages, err := store.SaleCoverages()
	if err != nil {
		return err
	}

	orderItemsCount := 0
	for _, o := range orders {
		orderItemsCount += len(o.Items)
	}
	receiptItemsCount := 0
	for _, r := range receipts {
		receiptItemsCount += len(r.Items)
	}
	saleLinesCount := 0
	paymentsCount := 0
	for _, sale := range sales {
		saleLinesCount += len(sale.Lines)
		paymentsCount += len(sale.Payments)
	}
	returnLinesCount := 0
	for _, ret := range returns {
		returnLinesCount += len(ret.Lines)
	}
	prescriptionItemsCount := 0
	for _, p := range prescriptions {
		prescriptionItemsCount += len(p.Items)
	}
	transferRows := 0
	expiryWriteoffs := 0
	returnExpiryWriteoffs := 0
	for _, m := range movements {
		if m.Kind == farmacia.MovementTransferOut {
			transferRows++
		}
		if strings.HasPrefix(m.Reason, "Write-off por vencimiento") {
			expiryWriteoffs++
		}
		if m.Kind == farmacia.MovementExpiryWriteoff {
			returnExpiryWriteoffs++
		}
	}

	counts := []struct {
		name string
		n    int
	}{
		{"branches", len(branches)},
		{"users", len(users)},
		{"audit_log", len(audits)},
		{"laboratories", len(labs)},
		{"products", len(products)},
		{"product_prices", len(prices)},
		{"suppliers", len(suppliers)},
		{"lots", len(lots)},
		{"stock_movements", len(movements)},
		{"stock_transfers", transferRows},
		{"stock_transfer_lines", transferRows},
		{"purchase_orders", len(orders)},
		{"purchase_order_items", orderItemsCount},
		{"purchase_receipts", len(receipts)},
		{"purchase_receipt_items", receiptItemsCount},
		{"points_of_sale", len(pos)},
		{"cash_sessions", len(sessions)},
		{"cash_movements", cashMovementsCount},
		{"customers", len(customers)},
		{"sales", len(sales)},
		{"sale_lines", saleLinesCount},
		{"payments", paymentsCount},
		{"sale_returns", len(returns)},
		{"sale_return_lines", returnLinesCount},
		{"prescribers", len(prescribers)},
		{"prescriptions", len(prescriptions)},
		{"prescription_items", prescriptionItemsCount},
		{"dispensings", len(dispensings)},
		{"insurers", len(insurers)},
		{"patient_policies", len(policies)},
		{"sale_coverages", len(coverages)},
	}

	fmt.Fprintln(out, "\n=== Conteos por tabla ===")
	for _, c := range counts {
		fmt.Fprintf(out, "%-24s %d\n", c.name, c.n)
	}

	type periodStat struct {
		count int
		total int64
	}
	byYear := make(map[int]*periodStat)
	byMonth := make(map[string]*periodStat)
	var totalSold int64
	completed := 0
	voided := 0
	for _, sale := range sales {
		if sale.Status == farmacia.SaleCompleted {
			completed++
		} else if sale.Status == farmacia.SaleVoided {
			voided++
		}
		totalSold += sale.TotalCents
		y := sale.SoldAt.Year()
		if byYear[y] == nil {
			byYear[y] = &periodStat{}
		}
		byYear[y].count++
		byYear[y].total += sale.TotalCents
		key := sale.SoldAt.Format("2006-01")
		if byMonth[key] == nil {
			byMonth[key] = &periodStat{}
		}
		byMonth[key].count++
		byMonth[key].total += sale.TotalCents
	}
	years := make([]int, 0, len(byYear))
	for y := range byYear {
		years = append(years, y)
	}
	sort.Ints(years)
	monthsKeys := make([]string, 0, len(byMonth))
	for m := range byMonth {
		monthsKeys = append(monthsKeys, m)
	}
	sort.Strings(monthsKeys)

	fmt.Fprintln(out, "\n=== Ventas ===")
	fmt.Fprintf(out, "Total vendido: %s (%d ventas, %d completadas, %d anuladas)\n", formatBs(totalSold), len(sales), completed, voided)
	for _, y := range years {
		st := byYear[y]
		fmt.Fprintf(out, "Año %d: %d ventas, %s\n", y, st.count, formatBs(st.total))
	}
	fmt.Fprintln(out, "Por mes:")
	for _, key := range monthsKeys {
		st := byMonth[key]
		fmt.Fprintf(out, "  %s: %d ventas, %s\n", key, st.count, formatBs(st.total))
	}

	activeProducts := 0
	for _, p := range products {
		if p.IsActive {
			activeProducts++
		}
	}
	expiredLots := 0
	expiredWithStock := 0
	expiringSoon := make([]int, 4)
	healthyQty := 0
	for _, lot := range lots {
		if lot.Expired(today) {
			expiredLots++
			if lot.QuantityOnHand > 0 {
				expiredWithStock++
			}
			continue
		}
		healthyQty += lot.QuantityOnHand
		daysToExpiry := int(civilDay(lot.ExpiresOn).Sub(today).Hours() / 24)
		if daysToExpiry <= 30 {
			expiringSoon[0]++
		}
		if daysToExpiry <= 60 {
			expiringSoon[1]++
		}
		if daysToExpiry <= 90 {
			expiringSoon[2]++
		}
	}
	fmt.Fprintln(out, "\n=== Inventario y catálogo ===")
	fmt.Fprintf(out, "Productos activos: %d de %d; presentaciones con precio: %d filas\n", activeProducts, len(products), len(prices))
	fmt.Fprintf(out, "Lotes vencidos (fecha anterior a %s): %d (con stock: %d)\n", today.Format(dayLayoutISO), expiredLots, expiredWithStock)
	fmt.Fprintf(out, "Lotes que vencen en <=30/60/90 días: %d / %d / %d; unidades sanas en stock: %d\n", expiringSoon[0], expiringSoon[1], expiringSoon[2], healthyQty)
	fmt.Fprintf(out, "Write-offs de lotes vencidos: %d movimientos; devoluciones con write-off por vencimiento: %d\n", expiryWriteoffs, returnExpiryWriteoffs)

	openSessions := 0
	for _, cs := range sessions {
		if cs.Status == farmacia.CashOpen {
			openSessions++
			posName := ""
			branchName := ""
			for _, p := range pos {
				if p.ID == cs.PointOfSaleID {
					posName = p.Name
					for _, b := range branches {
						if b.ID == p.BranchID {
							branchName = b.Name
						}
					}
				}
			}
			fmt.Fprintf(out, "Sesión de caja ABIERTA: id=%d, %s / %s, apertura=%s, fondo=%s\n",
				cs.ID, branchName, posName, cs.OpenedAt.Format(time.RFC3339), formatBs(cs.OpeningCents))
		}
	}
	fmt.Fprintf(out, "Sesiones de caja: %d total, %d abiertas, %d cerradas\n", len(sessions), openSessions, len(sessions)-openSessions)

	fmt.Fprintln(out, "\n=== Pedidos (purchase_orders) ===")
	statusCounts := make(map[string]int)
	for _, o := range orders {
		statusCounts[string(o.Status)]++
		supplierName := ""
		branchName := ""
		for _, sp := range suppliers {
			if sp.ID == o.SupplierID {
				supplierName = sp.Name
			}
		}
		for _, b := range branches {
			if b.ID == o.BranchID {
				branchName = b.Name
			}
		}
		fmt.Fprintf(out, "  id=%d estado=%s proveedor=%s sucursal=%s items=%d total=%s\n",
			o.ID, o.Status, supplierName, branchName, len(o.Items), formatBs(o.TotalCents()))
	}
	fmt.Fprintf(out, "Pedidos por estado: draft=%d received=%d\n", statusCounts["draft"], statusCounts["received"])

	fmt.Fprintln(out, "\n=== Folios de dispensa por tipo ===")
	kindOrder := []farmacia.PrescriptionKind{farmacia.PrescriptionMedica, farmacia.PrescriptionArchivada, farmacia.PrescriptionValorada}
	prescByKind := make(map[farmacia.PrescriptionKind]int)
	for _, p := range prescriptions {
		prescByKind[p.Kind]++
	}
	for _, kind := range kindOrder {
		ds, err := store.DispensingsByKind(kind)
		if err != nil {
			return err
		}
		maxFolio := 0
		for _, d := range ds {
			if d.Folio > maxFolio {
				maxFolio = d.Folio
			}
		}
		fmt.Fprintf(out, "  %-10s recetas=%d dispensas=%d max_folio=%d\n", kind, prescByKind[kind], len(ds), maxFolio)
	}

	fmt.Fprintln(out, "\n=== Muestra de productos ===")
	productByID := make(map[int64]farmacia.Product, len(products))
	for _, p := range products {
		productByID[p.ID] = p
	}
	shown := 0
	for _, p := range products {
		if shown >= 8 {
			break
		}
		price, err := store.CurrentPrice(p.ID)
		if err != nil {
			return err
		}
		hist, err := store.PriceHistory(p.ID)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "  %s | %s (%s) | cat=%s | pack=%d %s | precio actual=%s (%d filas de precio)\n",
			p.Code, p.Name, p.GenericName, p.DispenseCategory, p.PackSize, p.Unit,
			formatBs(price.PriceCents), len(hist))
		shown++
	}

	fmt.Fprintln(out, "\n=== Muestra de lotes ===")
	shown = 0
	for _, lot := range lots {
		if shown >= 5 {
			break
		}
		prod := productByID[lot.ProductID]
		fmt.Fprintf(out, "  lote %s | %s | vence=%s | stock=%d/%d | estado=%s\n",
			lot.BatchNumber, prod.Name, lot.ExpiresOn.Format(dayLayoutISO),
			lot.QuantityOnHand, lot.InitialQuantity, lot.Status)
		shown++
	}

	fmt.Fprintf(out, "\nTiempo total reportado: %s\n", elapsed.Round(time.Millisecond))
	return nil
}
