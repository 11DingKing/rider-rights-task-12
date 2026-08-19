package domain

import "testing"

func TestCancellationRequiresReason(t *testing.T) {
	if err := ValidateCancellation("   ", "prosecutor-1"); err == nil {
		t.Fatal("blank cancellation reason was accepted")
	}
	if err := ValidateCancellation("当事人撤回诉求", "prosecutor-1"); err != nil {
		t.Fatalf("valid cancellation rejected: %v", err)
	}
}
