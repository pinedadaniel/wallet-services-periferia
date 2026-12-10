package domain

import (
	"errors"
	"testing"
)

func TestValidateTransfer(t *testing.T) {
	tests := []struct {
		name    string
		fromID  string
		toID    string
		amount  int64
		wantErr error
	}{
		{name: "valid", fromID: "acc_1", toID: "acc_2", amount: 1},
		{name: "missing both ids", fromID: "", toID: "", amount: 10, wantErr: ErrMissingAccountID},
		{name: "missing source id", fromID: "", toID: "acc_2", amount: 10, wantErr: ErrMissingAccountID},
		{name: "blank destination id", fromID: "acc_1", toID: "  ", amount: 10, wantErr: ErrMissingAccountID},
		{name: "zero amount", fromID: "acc_1", toID: "acc_2", amount: 0, wantErr: ErrNonPositiveAmount},
		{name: "same account", fromID: "acc_1", toID: "acc_1", amount: 10, wantErr: ErrSameAccount},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateTransfer(tt.fromID, tt.toID, tt.amount); !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
