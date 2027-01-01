package farmacia

import (
	"errors"
	"testing"
	"time"
)

func TestNewPurchaseOrder(t *testing.T) {
	ordered := date(2026, 4, 10)
	validItem := PurchaseOrderItem{ProductID: 1, QuantityOrdered: 10, UnitCostCents: 1500}
	valid := PurchaseOrder{
		SupplierID: 1,
		BranchID:   1,
		OrderedAt:  ordered,
		Items:      []PurchaseOrderItem{validItem},
	}
	tests := []struct {
		name    string
		mutate  func(*PurchaseOrder)
		wantErr error
	}{
		{name: "valid order defaults to draft"},
		{name: "all statuses valid", mutate: func(o *PurchaseOrder) { o.Status = OrderPartial }},
		{name: "missing supplier", mutate: func(o *PurchaseOrder) { o.SupplierID = 0 }, wantErr: ErrSupplierRequired},
		{name: "missing branch", mutate: func(o *PurchaseOrder) { o.BranchID = 0 }, wantErr: ErrBranchRequired},
		{name: "invalid status", mutate: func(o *PurchaseOrder) { o.Status = "closed" }, wantErr: ErrInvalidOrderStatus},
		{name: "missing date", mutate: func(o *PurchaseOrder) { o.OrderedAt = time.Time{} }, wantErr: ErrDateRequired},
		{name: "no items", mutate: func(o *PurchaseOrder) { o.Items = nil }, wantErr: ErrNoLines},
		{name: "item without product", mutate: func(o *PurchaseOrder) { o.Items[0].ProductID = 0 }, wantErr: ErrProductRequired},
		{name: "item zero quantity", mutate: func(o *PurchaseOrder) { o.Items[0].QuantityOrdered = 0 }, wantErr: ErrQuantityNotPositive},
		{name: "item negative received", mutate: func(o *PurchaseOrder) { o.Items[0].QuantityReceived = -1 }, wantErr: ErrQuantityNegative},
		{name: "item over received", mutate: func(o *PurchaseOrder) { o.Items[0].QuantityReceived = 11 }, wantErr: ErrQuantityExceedsOrdered},
		{name: "item negative cost", mutate: func(o *PurchaseOrder) { o.Items[0].UnitCostCents = -1 }, wantErr: ErrNegativePrice},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := valid
			o.Items = append([]PurchaseOrderItem(nil), valid.Items...)
			if tt.mutate != nil {
				tt.mutate(&o)
			}
			got, err := NewPurchaseOrder(o)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewPurchaseOrder() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && got.Status == "" {
				t.Error("NewPurchaseOrder() left status empty, want draft")
			}
		})
	}
}

func TestPurchaseOrderTotalCents(t *testing.T) {
	o := PurchaseOrder{Items: []PurchaseOrderItem{
		{ProductID: 1, QuantityOrdered: 10, UnitCostCents: 1500},
		{ProductID: 2, QuantityOrdered: 3, UnitCostCents: 2599},
	}}
	if got, want := o.TotalCents(), int64(22797); got != want {
		t.Errorf("TotalCents() = %d, want %d", got, want)
	}
}

func TestNewPurchaseReceipt(t *testing.T) {
	received := date(2026, 4, 10)
	validItem := PurchaseReceiptItem{
		ProductID: 1, BatchNumber: "L-2404", ExpiresOn: date(2027, 3, 31),
		Quantity: 60, UnitCostCents: 150000,
	}
	valid := PurchaseReceipt{
		SupplierID: 1, BranchID: 1, Number: "R-0001", ReceivedAt: received,
		Items: []PurchaseReceiptItem{validItem},
	}
	tests := []struct {
		name    string
		mutate  func(*PurchaseReceipt)
		wantErr error
	}{
		{name: "valid receipt"},
		{name: "missing number", mutate: func(r *PurchaseReceipt) { r.Number = " " }, wantErr: ErrNumberRequired},
		{name: "missing date", mutate: func(r *PurchaseReceipt) { r.ReceivedAt = time.Time{} }, wantErr: ErrDateRequired},
		{name: "missing supplier", mutate: func(r *PurchaseReceipt) { r.SupplierID = 0 }, wantErr: ErrSupplierRequired},
		{name: "missing branch", mutate: func(r *PurchaseReceipt) { r.BranchID = 0 }, wantErr: ErrBranchRequired},
		{name: "no items", mutate: func(r *PurchaseReceipt) { r.Items = nil }, wantErr: ErrNoLines},
		{name: "item without product", mutate: func(r *PurchaseReceipt) { r.Items[0].ProductID = 0 }, wantErr: ErrProductRequired},
		{name: "item without batch", mutate: func(r *PurchaseReceipt) { r.Items[0].BatchNumber = " " }, wantErr: ErrBatchRequired},
		{name: "item without expiry", mutate: func(r *PurchaseReceipt) { r.Items[0].ExpiresOn = time.Time{} }, wantErr: ErrExpiresRequired},
		{name: "item zero quantity", mutate: func(r *PurchaseReceipt) { r.Items[0].Quantity = 0 }, wantErr: ErrQuantityNotPositive},
		{name: "item negative cost", mutate: func(r *PurchaseReceipt) { r.Items[0].UnitCostCents = -1 }, wantErr: ErrNegativePrice},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := valid
			r.Items = append([]PurchaseReceiptItem(nil), valid.Items...)
			if tt.mutate != nil {
				tt.mutate(&r)
			}
			got, err := NewPurchaseReceipt(r)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewPurchaseReceipt() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got.TotalCents != 60*150000 {
				t.Errorf("TotalCents = %d, want %d", got.TotalCents, 60*150000)
			}
			if got.Items[0].SubtotalCents != 60*150000 {
				t.Errorf("SubtotalCents = %d, want %d", got.Items[0].SubtotalCents, 60*150000)
			}
		})
	}
}
