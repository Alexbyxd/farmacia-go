package farmacia

import "time"

// Transfer moves quantities of existing lots from one branch to another.
type Transfer struct {
	ID           int64
	FromBranchID int64
	ToBranchID   int64
	At           time.Time
	UserID       int64
	Note         string
	Lines        []TransferLine
}

// TransferLine is the quantity of one source lot moved by a transfer.
type TransferLine struct {
	ID         int64
	TransferID int64
	LotID      int64
	Quantity   int
}

// NewTransfer validates the branches, date and every line.
func NewTransfer(t Transfer) (Transfer, error) {
	if t.FromBranchID <= 0 || t.ToBranchID <= 0 {
		return Transfer{}, ErrBranchRequired
	}
	if t.FromBranchID == t.ToBranchID {
		return Transfer{}, ErrSameBranch
	}
	if t.At.IsZero() {
		return Transfer{}, ErrDateRequired
	}
	if len(t.Lines) == 0 {
		return Transfer{}, ErrNoLines
	}
	for _, line := range t.Lines {
		if line.LotID <= 0 {
			return Transfer{}, ErrLotRequired
		}
		if line.Quantity <= 0 {
			return Transfer{}, ErrQuantityNotPositive
		}
	}
	return t, nil
}
