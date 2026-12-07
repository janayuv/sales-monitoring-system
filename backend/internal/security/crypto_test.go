package security_test

import (
	"bytes"
	"strings"
	"testing"

	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
	"salesmonitor/backend/internal/domain/validation"
	"salesmonitor/backend/internal/security"
)

func TestArgon2idPasswordHashingAndVerification(t *testing.T) {
	hash, err := security.HashPassword("StrongP@ssword2026!")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$") {
		t.Fatalf("unexpected hash prefix: %s", hash)
	}

	ok, err := security.VerifyPassword("StrongP@ssword2026!", hash)
	if err != nil || !ok {
		t.Fatalf("expected valid password to verify, ok=%v err=%v", ok, err)
	}

	okWrong, err := security.VerifyPassword("WrongPassword123", hash)
	if err != nil {
		t.Fatalf("unexpected verify error on wrong password: %v", err)
	}
	if okWrong {
		t.Fatalf("expected wrong password verification to fail")
	}

	if _, err := security.HashPassword("short"); !apperrors.HasCode(err, apperrors.CodeValidation) {
		t.Fatalf("expected CodeValidation for short password, got %v", err)
	}
}

func TestAES256GCMBackupEnvelopeRoundtripAndTamperDetection(t *testing.T) {
	meta := []byte(`{"company_code":"TEST","schema_version":1}`)
	payload := bytes.Repeat([]byte("ENCRYPTED_SQLCIPHER_PAGE_DATA"), 256)
	pass := "BackupPass#2026!"

	env, err := security.EncryptBackupAES256GCM(pass, meta, payload)
	if err != nil {
		t.Fatalf("EncryptBackupAES256GCM failed: %v", err)
	}

	gotMeta, gotPayload, err := security.DecryptBackupAES256GCM(pass, env)
	if err != nil {
		t.Fatalf("DecryptBackupAES256GCM failed: %v", err)
	}
	if !bytes.Equal(gotMeta, meta) || !bytes.Equal(gotPayload, payload) {
		t.Fatalf("decrypted content mismatch")
	}

	// Wrong passphrase fails
	if _, _, err := security.DecryptBackupAES256GCM("WrongBackupPass!", env); !apperrors.HasCode(err, apperrors.CodeEncryption) {
		t.Fatalf("expected CodeEncryption on wrong passphrase, got %v", err)
	}

	// Tampered ciphertext fails GCM authentication
	tampered := append([]byte(nil), env...)
	tampered[len(tampered)-5] ^= 0xFF
	if _, _, err := security.DecryptBackupAES256GCM(pass, tampered); !apperrors.HasCode(err, apperrors.CodeEncryption) {
		t.Fatalf("expected CodeEncryption on tampered ciphertext, got %v", err)
	}

	// Tampered AAD metadata fails GCM authentication
	tamperedAAD := append([]byte(nil), env...)
	idx := bytes.Index(tamperedAAD, []byte("TEST"))
	if idx < 0 {
		t.Fatalf("could not locate AAD metadata marker")
	}
	tamperedAAD[idx] = 'X'
	if _, _, err := security.DecryptBackupAES256GCM(pass, tamperedAAD); !apperrors.HasCode(err, apperrors.CodeEncryption) {
		t.Fatalf("expected CodeEncryption on tampered metadata AAD, got %v", err)
	}
}

func TestMinorUnitMoneyAndValidators(t *testing.T) {
	// 12.5000 qty * 100.5500 INR = 1256.875 INR -> half-up = 125688 paise
	assessable := models.ComputeAssessablePaise(125_000, 1_005_500)
	if assessable != 125688 {
		t.Fatalf("expected 125688 paise, got %d", assessable)
	}

	// 9% CGST on 125688 paise = 11311.92 -> 11312 paise
	cgst := models.ComputeTaxPaise(assessable, 900)
	if cgst != 11312 {
		t.Fatalf("expected 11312 paise CGST, got %d", cgst)
	}

	// Valid GSTIN check (from design spec: 33AAACH2364M1ZM)
	if err := validation.ValidateGSTIN("33AAACH2364M1ZM"); err != nil {
		t.Fatalf("expected valid GSTIN 33AAACH2364M1ZM, got %v", err)
	}
	if err := validation.ValidateGSTIN("33AAACH2364M1Z0"); err == nil {
		t.Fatalf("expected bad check-digit GSTIN to fail")
	}
}
