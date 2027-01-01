package farmacia

import (
	"errors"
	"testing"
	"time"
)

func TestNewTransfer(t *testing.T) {
	at := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	valid := Transfer{
		FromBranchID: 1,
		ToBranchID:   2,
		At:           at,
		Lines:        []TransferLine{{LotID: 1, Quantity: 5}},
	}
	tests := []struct {
		name    string
		mutate  func(*Transfer)
		wantErr error
	}{
		{name: "valid transfer"},
		{name: "missing from branch", mutate: func(t *Transfer) { t.FromBranchID = 0 }, wantErr: ErrBranchRequired},
		{name: "missing to branch", mutate: func(t *Transfer) { t.ToBranchID = 0 }, wantErr: ErrBranchRequired},
		{name: "same branch", mutate: func(t *Transfer) { t.ToBranchID = t.FromBranchID }, wantErr: ErrSameBranch},
		{name: "missing date", mutate: func(t *Transfer) { t.At = time.Time{} }, wantErr: ErrDateRequired},
		{name: "no lines", mutate: func(t *Transfer) { t.Lines = nil }, wantErr: ErrNoLines},
		{name: "missing lot", mutate: func(t *Transfer) { t.Lines[0].LotID = 0 }, wantErr: ErrLotRequired},
		{name: "zero quantity", mutate: func(t *Transfer) { t.Lines[0].Quantity = 0 }, wantErr: ErrQuantityNotPositive},
		{name: "negative quantity", mutate: func(t *Transfer) { t.Lines[0].Quantity = -1 }, wantErr: ErrQuantityNotPositive},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := valid
			tr.Lines = append([]TransferLine(nil), valid.Lines...)
			if tt.mutate != nil {
				tt.mutate(&tr)
			}
			_, err := NewTransfer(tr)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewTransfer() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
