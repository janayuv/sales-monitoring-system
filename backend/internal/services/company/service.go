package company

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/config"
	"salesmonitor/backend/internal/database/connection"
	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
	"salesmonitor/backend/internal/domain/validation"
)

// Service manages the seller Company Profile singleton record (id = 1).
type Service struct {
	dbMgr   *connection.Manager
	authSvc *auth.Service
}

// NewService constructs the company profile service.
func NewService(dbMgr *connection.Manager, authSvc *auth.Service) *Service {
	return &Service{dbMgr: dbMgr, authSvc: authSvc}
}

// GetProfile returns the persisted company profile row (or empty default with ID = 1).
func (s *Service) GetProfile(ctx context.Context) (*models.CompanyProfile, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}

	p := &models.CompanyProfile{ID: 1}
	var cName, lName, gstin, pan, a1, a2, loc, pin, sc, phone, email, logo sql.NullString
	err = handle.DB.QueryRowContext(ctx, `
		SELECT company_name, legal_name, gstin, pan, address1, address2,
		       location, pincode, state_code, phone, email, logo
		FROM company_profile WHERE id = 1;
	`).Scan(&cName, &lName, &gstin, &pan, &a1, &a2, &loc, &pin, &sc, &phone, &email, &logo)
	if err == sql.ErrNoRows {
		return p, nil
	}
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed reading company profile", err)
	}
	p.CompanyName = nullStr(cName)
	p.LegalName = nullStr(lName)
	p.GSTIN = nullStr(gstin)
	p.PAN = nullStr(pan)
	p.Address1 = nullStr(a1)
	p.Address2 = nullStr(a2)
	p.Location = nullStr(loc)
	p.Pincode = nullStr(pin)
	p.StateCode = nullStr(sc)
	p.Phone = nullStr(phone)
	p.Email = nullStr(email)
	p.Logo = nullStr(logo)
	return p, nil
}

// SaveProfile validates and persists the singleton company profile row (id = 1).
func (s *Service) SaveProfile(ctx context.Context, p models.CompanyProfile) (*models.CompanyProfile, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}

	norm := func(v *string) *string {
		if v == nil {
			return nil
		}
		t := strings.TrimSpace(*v)
		if t == "" {
			return nil
		}
		return &t
	}
	p.CompanyName = norm(p.CompanyName)
	p.LegalName = norm(p.LegalName)
	p.GSTIN = norm(p.GSTIN)
	p.PAN = norm(p.PAN)
	p.Address1 = norm(p.Address1)
	p.Address2 = norm(p.Address2)
	p.Location = norm(p.Location)
	p.Pincode = norm(p.Pincode)
	p.StateCode = norm(p.StateCode)
	p.Phone = norm(p.Phone)
	p.Email = norm(p.Email)
	p.Logo = norm(p.Logo)

	if p.GSTIN != nil {
		u := strings.ToUpper(*p.GSTIN)
		p.GSTIN = &u
		if err := validation.ValidateGSTIN(u); err != nil {
			return nil, err
		}
	}
	if p.PAN != nil {
		u := strings.ToUpper(*p.PAN)
		p.PAN = &u
		if err := validation.ValidatePAN(u); err != nil {
			return nil, err
		}
	}
	if p.Pincode != nil {
		if err := validation.ValidatePincode(*p.Pincode); err != nil {
			return nil, err
		}
	}
	if p.StateCode != nil {
		if err := validation.ValidateStateCode(*p.StateCode); err != nil {
			return nil, err
		}
	}
	if p.Email != nil {
		if err := validation.ValidateEmail(*p.Email); err != nil {
			return nil, err
		}
	}
	if p.Logo != nil && len(*p.Logo) > config.MaxLogoBytes*2 {
		return nil, apperrors.New(apperrors.CodeValidation, "company logo exceeds maximum allowed encoded size")
	}

	if _, err := handle.DB.ExecContext(ctx, `
		INSERT INTO company_profile (
			id, company_name, legal_name, gstin, pan, address1, address2,
			location, pincode, state_code, phone, email, logo, updated_at
		) VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, datetime('now'))
		ON CONFLICT(id) DO UPDATE SET
			company_name = excluded.company_name,
			legal_name   = excluded.legal_name,
			gstin        = excluded.gstin,
			pan          = excluded.pan,
			address1     = excluded.address1,
			address2     = excluded.address2,
			location     = excluded.location,
			pincode      = excluded.pincode,
			state_code   = excluded.state_code,
			phone        = excluded.phone,
			email        = excluded.email,
			logo         = excluded.logo,
			updated_at   = datetime('now');
	`, p.CompanyName, p.LegalName, p.GSTIN, p.PAN, p.Address1, p.Address2,
		p.Location, p.Pincode, p.StateCode, p.Phone, p.Email, p.Logo); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed saving company profile", err)
	}

	_, _ = handle.DB.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, new_value)
		VALUES (?, ?, 'COMPANY_PROFILE_UPDATED', 'company_profile', '1', COALESCE(?, ''));
	`, actor.UserID, actor.Username, p.CompanyName)

	p.ID = 1
	return &p, nil
}

// ReadLogoAsDataURL validates an image file (.png, .jpg, .jpeg, .svg) up to 2 MB and converts it to a data URL.
func (s *Service) ReadLogoAsDataURL(filePath string) (string, error) {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant); err != nil {
		return "", err
	}
	clean := filepath.Clean(filePath)
	ext := strings.ToLower(filepath.Ext(clean))
	if ext != ".png" && ext != ".jpg" && ext != ".jpeg" && ext != ".svg" {
		return "", apperrors.New(apperrors.CodeValidation, "logo must be .png, .jpg, .jpeg, or .svg")
	}

	info, err := os.Stat(clean)
	if err != nil {
		return "", apperrors.Wrap(apperrors.CodeNotFound, "logo file not found", err)
	}
	if info.Size() > int64(config.MaxLogoBytes) {
		return "", apperrors.New(apperrors.CodeValidation, "logo file exceeds 2 MB size limit")
	}

	raw, err := os.ReadFile(clean)
	if err != nil {
		return "", apperrors.Wrap(apperrors.CodeInternal, "failed reading logo image", err)
	}

	var mime string
	if ext == ".svg" {
		lower := strings.ToLower(string(raw))
		if !strings.Contains(lower, "<svg") || strings.Contains(lower, "<script") {
			return "", apperrors.New(apperrors.CodeValidation, "invalid or unsafe SVG logo")
		}
		mime = "image/svg+xml"
	} else {
		detected := http.DetectContentType(bytes.TrimSpace(raw))
		if detected != "image/png" && detected != "image/jpeg" {
			return "", apperrors.New(apperrors.CodeValidation, "file contents do not match PNG or JPEG header")
		}
		mime = detected
	}

	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(raw), nil
}

func nullStr(ns sql.NullString) *string {
	if !ns.Valid || strings.TrimSpace(ns.String) == "" {
		return nil
	}
	v := ns.String
	return &v
}
