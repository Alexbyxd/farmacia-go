package storage

type prescriberModel struct {
	ID            int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Name          string `gorm:"column:name;not null"`
	LicenseNumber string `gorm:"column:license_number;not null;unique"`
	Specialty     string `gorm:"column:specialty;not null"`
	IsActive      bool   `gorm:"column:is_active;not null"`
}

func (prescriberModel) TableName() string { return "prescribers" }

type prescriptionModel struct {
	ID              int64  `gorm:"column:id;primaryKey;autoIncrement"`
	CustomerID      *int64 `gorm:"column:customer_id"`
	PrescriberID    int64  `gorm:"column:prescriber_id;not null"`
	Kind            string `gorm:"column:kind;not null"`
	IssuedOn        string `gorm:"column:issued_on;not null"`
	ValidUntil      string `gorm:"column:valid_until;not null"`
	Retained        bool   `gorm:"column:retenida;not null"`
	RecetarioNumber string `gorm:"column:recetario_number;not null"`
	Folio           string `gorm:"column:folio;not null"`
	PatientDoc      string `gorm:"column:patient_doc;not null"`
	PatientAddress  string `gorm:"column:patient_address;not null"`
	PatientPhone    string `gorm:"column:patient_phone;not null"`
	Notes           string `gorm:"column:notes;not null"`
}

func (prescriptionModel) TableName() string { return "prescriptions" }

type prescriptionItemModel struct {
	ID                 int64  `gorm:"column:id;primaryKey;autoIncrement"`
	PrescriptionID     int64  `gorm:"column:prescription_id;not null"`
	ProductID          *int64 `gorm:"column:product_id"`
	PrescribedName     string `gorm:"column:prescribed_name;not null"`
	QuantityPrescribed int    `gorm:"column:quantity_prescribed;not null"`
	QuantityDispensed  int    `gorm:"column:quantity_dispensed;not null"`
	Instructions       string `gorm:"column:instructions;not null"`
}

func (prescriptionItemModel) TableName() string { return "prescription_items" }

type dispensingModel struct {
	ID             int64  `gorm:"column:id;primaryKey;autoIncrement"`
	PrescriptionID int64  `gorm:"column:prescription_id;not null"`
	SaleID         int64  `gorm:"column:sale_id;not null"`
	ProductID      int64  `gorm:"column:product_id;not null"`
	LotID          int64  `gorm:"column:lot_id;not null"`
	Quantity       int    `gorm:"column:quantity;not null"`
	Folio          int    `gorm:"column:folio;not null"`
	DispensedBy    *int64 `gorm:"column:dispensed_by"`
	At             string `gorm:"column:at;not null"`
}

func (dispensingModel) TableName() string { return "dispensings" }

type insurerModel struct {
	ID       int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Name     string `gorm:"column:name;not null"`
	Kind     string `gorm:"column:kind;not null"`
	IsActive bool   `gorm:"column:is_active;not null"`
}

func (insurerModel) TableName() string { return "insurers" }

type patientPolicyModel struct {
	ID              int64  `gorm:"column:id;primaryKey;autoIncrement"`
	CustomerID      int64  `gorm:"column:customer_id;not null"`
	InsurerID       int64  `gorm:"column:insurer_id;not null"`
	AffiliateNumber string `gorm:"column:affiliate_number;not null"`
	CoveragePercent int    `gorm:"column:coverage_percent;not null"`
	ValidFrom       string `gorm:"column:valid_from;not null"`
	ValidTo         string `gorm:"column:valid_to;not null"`
}

func (patientPolicyModel) TableName() string { return "patient_policies" }

type saleCoverageModel struct {
	ID                  int64  `gorm:"column:id;primaryKey;autoIncrement"`
	SaleID              int64  `gorm:"column:sale_id;not null"`
	PolicyID            int64  `gorm:"column:policy_id;not null"`
	CoveredCents        int64  `gorm:"column:covered_cents;not null"`
	CopayCents          int64  `gorm:"column:copay_cents;not null"`
	AuthorizationNumber string `gorm:"column:authorization_number;not null"`
}

func (saleCoverageModel) TableName() string { return "sale_coverages" }
