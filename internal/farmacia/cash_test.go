package farmacia

import (
	"errors"
	"testing"
	"time"
)

func TestCashSessionStatusAndMovementKind(t *testing.T) {
	for _, text := range []string{"open", "closed"} {
		if _, err := ParseCashSessionStatus(text); err != nil {
			t.Errorf("ParseCashSessionStatus(%q) error = %v", text, err)
		}
	}
	for _, text := range []string{"", "pending"} {
		if _, err := ParseCashSessionStatus(text); !errors.Is(err, ErrInvalidCashSessionStatus) {
			t.Errorf("ParseCashSessionStatus(%q) error = %v", text, err)
		}
	}
	for _, text := range []string{"in", "out"} {
		if _, err := ParseCashMovementKind(text); err != nil {
			t.Errorf("ParseCashMovementKind(%q) error = %v", text, err)
		}
	}
	for _, text := range []string{"", "transfer"} {
		if _, err := ParseCashMovementKind(text); !errors.Is(err, ErrInvalidCashMovementKind) {
			t.Errorf("ParseCashMovementKind(%q) error = %v", text, err)
		}
	}
}

func TestNewCashSession(t *testing.T) {
	at := time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)
	valid := CashSession{PointOfSaleID: 1, OpenedBy: 2, OpenedAt: at, OpeningCents: 10000}
	tests := []struct {
		name     string
		mutate   func(*CashSession)
		wantErr  error
		wantStat CashSessionStatus
	}{
		{name: "valid defaults open", wantStat: CashOpen},
		{name: "closed session status valid", mutate: func(c *CashSession) {
			c.Status, c.ClosedBy, c.ClosedAt = CashClosed, 2, at.Add(8*time.Hour)
		}, wantStat: CashClosed},
		{name: "missing point of sale", mutate: func(c *CashSession) { c.PointOfSaleID = 0 }, wantErr: ErrPointOfSaleRequired},
		{name: "missing opened at", mutate: func(c *CashSession) { c.OpenedAt = time.Time{} }, wantErr: ErrDateRequired},
		{name: "negative opening", mutate: func(c *CashSession) { c.OpeningCents = -1 }, wantErr: ErrNegativeAmount},
		{name: "negative closing", mutate: func(c *CashSession) { c.ClosingCents = -1 }, wantErr: ErrNegativeAmount},
		{name: "invalid status", mutate: func(c *CashSession) { c.Status = "pending" }, wantErr: ErrInvalidCashSessionStatus},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := valid
			if tt.mutate != nil {
				tt.mutate(&c)
			}
			got, err := NewCashSession(c)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewCashSession() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got.Status != tt.wantStat {
				t.Errorf("status = %q, want %q", got.Status, tt.wantStat)
			}
		})
	}
}

func TestNewCashMovement(t *testing.T) {
	at := time.Date(2026, 6, 1, 9, 0, 0, 0, time.UTC)
	valid := CashMovement{SessionID: 1, Kind: CashIn, AmountCents: 500, Reason: "aporte", At: at}
	tests := []struct {
		name    string
		mutate  func(*CashMovement)
		wantErr error
	}{
		{name: "valid in"},
		{name: "valid out", mutate: func(m *CashMovement) { m.Kind = CashOut }},
		{name: "missing session", mutate: func(m *CashMovement) { m.SessionID = 0 }, wantErr: ErrCashSessionRequired},
		{name: "invalid kind", mutate: func(m *CashMovement) { m.Kind = "transfer" }, wantErr: ErrInvalidCashMovementKind},
		{name: "zero amount", mutate: func(m *CashMovement) { m.AmountCents = 0 }, wantErr: ErrInvalidAmount},
		{name: "negative amount", mutate: func(m *CashMovement) { m.AmountCents = -1 }, wantErr: ErrInvalidAmount},
		{name: "missing date", mutate: func(m *CashMovement) { m.At = time.Time{} }, wantErr: ErrDateRequired},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := valid
			if tt.mutate != nil {
				tt.mutate(&m)
			}
			_, err := NewCashMovement(m)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewCashMovement() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestExpectedCashCents(t *testing.T) {
	movements := []CashMovement{
		{Kind: CashIn, AmountCents: 2000},
		{Kind: CashOut, AmountCents: 500},
		{Kind: CashIn, AmountCents: 300},
	}
	tests := []struct {
		name      string
		opening   int64
		movements []CashMovement
		cashSales int64
		want      int64
	}{
		{name: "opening only", opening: 10000, want: 10000},
		{name: "in and out plus cash sales", opening: 10000, movements: movements, cashSales: 2500, want: 14300},
		{name: "out can reduce", opening: 1000, movements: []CashMovement{{Kind: CashOut, AmountCents: 300}}, cashSales: 100, want: 800},
		{name: "zero", want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ExpectedCashCents(tt.opening, tt.movements, tt.cashSales); got != tt.want {
				t.Errorf("ExpectedCashCents() = %d, want %d", got, tt.want)
			}
		})
	}
}
