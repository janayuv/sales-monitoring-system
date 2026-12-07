package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"strconv"
	"strings"

	apperrors "salesmonitor/backend/internal/domain/errors"

	"golang.org/x/crypto/argon2"
)

const (
	argonMemoryKiB uint32 = 64 * 1024 // 64 MiB
	argonTime      uint32 = 2
	argonThreads   uint8  = 4
	argonKeyLen    uint32 = 32
	saltLen               = 16
	gcmNonceLen           = 12
)

var backupMagic = [8]byte{'S', 'M', 'S', 'B', 'A', 'K', '0', '1'}

// HashPassword hashes a plaintext password with Argon2id and a unique 16-byte salt
// using standard PHC string encoding.
func HashPassword(password string) (string, error) {
	if len(password) < 8 {
		return "", apperrors.New(apperrors.CodeValidation, "password must be at least 8 characters")
	}
	salt := make([]byte, saltLen)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return "", apperrors.Wrap(apperrors.CodeInternal, "failed to generate password salt", err)
	}
	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemoryKiB, argonThreads, argonKeyLen)
	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		argonMemoryKiB,
		argonTime,
		argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

// VerifyPassword verifies a plaintext password against a PHC-formatted Argon2id hash in constant time.
func VerifyPassword(password, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, apperrors.New(apperrors.CodeValidation, "invalid password hash format")
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, apperrors.New(apperrors.CodeValidation, "unsupported argon2 version")
	}

	var memory uint32
	var timeCost uint32
	var threads uint8
	for _, kv := range strings.Split(parts[3], ",") {
		pair := strings.SplitN(kv, "=", 2)
		if len(pair) != 2 {
			continue
		}
		v, err := strconv.ParseUint(pair[1], 10, 32)
		if err != nil {
			return false, apperrors.Wrap(apperrors.CodeValidation, "invalid argon2 parameter", err)
		}
		switch pair[0] {
		case "m":
			memory = uint32(v)
		case "t":
			timeCost = uint32(v)
		case "p":
			threads = uint8(v)
		}
	}
	if memory == 0 || timeCost == 0 || threads == 0 {
		return false, apperrors.New(apperrors.CodeValidation, "incomplete argon2 parameters")
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, apperrors.Wrap(apperrors.CodeValidation, "invalid base64 salt", err)
	}
	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, apperrors.Wrap(apperrors.CodeValidation, "invalid base64 hash", err)
	}

	derived := argon2.IDKey([]byte(password), salt, timeCost, memory, threads, uint32(len(expectedHash)))
	match := subtle.ConstantTimeCompare(derived, expectedHash) == 1
	return match, nil
}

// EncryptBackupAES256GCM encrypts a database snapshot and its metadata manifest into a
// self-contained AES-256-GCM envelope using an Argon2id-derived key from passphrase.
//
// Binary layout:
//
//	[8B magic "SMSBAK01"] [16B salt] [12B nonce] [4B metadata len BE] [metadata JSON] [ciphertext + 16B GCM tag]
//
// The 8B magic + salt + nonce + metadata length + metadata JSON are bound as GCM AAD.
func EncryptBackupAES256GCM(passphrase string, metadataJSON, payload []byte) ([]byte, error) {
	if len(passphrase) < 8 {
		return nil, apperrors.New(apperrors.CodeValidation, "backup passphrase must be at least 8 characters")
	}
	salt := make([]byte, saltLen)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed to generate backup salt", err)
	}
	nonce := make([]byte, gcmNonceLen)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed to generate backup nonce", err)
	}

	key := argon2.IDKey([]byte(passphrase), salt, argonTime, argonMemoryKiB, argonThreads, 32)
	defer ZeroBytes(key)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed to initialize AES cipher", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed to initialize AES-GCM", err)
	}

	headerLen := 8 + saltLen + gcmNonceLen + 4 + len(metadataJSON)
	header := make([]byte, headerLen)
	copy(header[0:8], backupMagic[:])
	copy(header[8:8+saltLen], salt)
	copy(header[8+saltLen:8+saltLen+gcmNonceLen], nonce)
	binary.BigEndian.PutUint32(header[8+saltLen+gcmNonceLen:8+saltLen+gcmNonceLen+4], uint32(len(metadataJSON)))
	copy(header[8+saltLen+gcmNonceLen+4:], metadataJSON)

	sealed := aead.Seal(nil, nonce, payload, header)
	out := make([]byte, headerLen+len(sealed))
	copy(out, header)
	copy(out[headerLen:], sealed)
	return out, nil
}

// DecryptBackupAES256GCM authenticates and decrypts an AES-256-GCM .smsbak envelope.
func DecryptBackupAES256GCM(passphrase string, envelope []byte) (metadataJSON, payload []byte, err error) {
	minHeader := 8 + saltLen + gcmNonceLen + 4
	if len(envelope) < minHeader+16 {
		return nil, nil, apperrors.New(apperrors.CodeBackup, "backup file is truncated or corrupt")
	}
	if subtle.ConstantTimeCompare(envelope[0:8], backupMagic[:]) != 1 {
		return nil, nil, apperrors.New(apperrors.CodeBackup, "unrecognized backup file format")
	}

	salt := envelope[8 : 8+saltLen]
	nonce := envelope[8+saltLen : 8+saltLen+gcmNonceLen]
	metaLen := int(binary.BigEndian.Uint32(envelope[8+saltLen+gcmNonceLen : minHeader]))
	if metaLen < 0 || minHeader+metaLen+16 > len(envelope) {
		return nil, nil, apperrors.New(apperrors.CodeBackup, "corrupt backup metadata length")
	}

	headerEnd := minHeader + metaLen
	aad := envelope[:headerEnd]
	meta := append([]byte(nil), envelope[minHeader:headerEnd]...)
	ciphertext := envelope[headerEnd:]

	key := argon2.IDKey([]byte(passphrase), salt, argonTime, argonMemoryKiB, argonThreads, 32)
	defer ZeroBytes(key)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, apperrors.Wrap(apperrors.CodeBackup, "failed to initialize AES cipher", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, apperrors.Wrap(apperrors.CodeBackup, "failed to initialize AES-GCM", err)
	}

	plain, err := aead.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		return nil, nil, apperrors.Wrap(apperrors.CodeEncryption, "backup authentication failed: wrong passphrase or tampered file", err)
	}
	return meta, plain, nil
}

// ZeroBytes overwrites sensitive key material in memory.
func ZeroBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// RandomURLSafeToken returns a cryptographically random base64url token of n raw bytes.
func RandomURLSafeToken(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// PKCEChallengeS256 derives an RFC 7636 S256 code challenge from a verifier string.
func PKCEChallengeS256(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
