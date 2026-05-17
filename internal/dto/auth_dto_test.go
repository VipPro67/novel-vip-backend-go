package dto

import "testing"

func TestChangePasswordRequestPasswordsMatch(t *testing.T) {
	req := ChangePasswordRequest{
		OldPassword:     "old",
		NewPassword:     "new",
		ConfirmPassword: "new",
	}
	if !req.PasswordsMatch() {
		t.Fatal("expected passwords to match")
	}

	req.ConfirmPassword = "different"
	if req.PasswordsMatch() {
		t.Fatal("expected passwords mismatch")
	}
}
