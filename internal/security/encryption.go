package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"secure_carbon_aware_scheduler/internal/models"
)

// AESEncryptor handles AES encryption operations
type AESEncryptor struct {
	KeySize int    // 128, 192, or 256 bits
	Mode    string // "GCM", "CBC", "CTR"
}

// NewAESEncryptor creates a new AES encryptor
func NewAESEncryptor(keySize int, mode string) *AESEncryptor {
	return &AESEncryptor{
		KeySize: keySize,
		Mode:    mode,
	}
}

// GenerateKey generates a new AES key
func (a *AESEncryptor) GenerateKey() ([]byte, error) {
	key := make([]byte, a.KeySize/8)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, fmt.Errorf("failed to generate key: %v", err)
	}
	return key, nil
}

// EncryptGCM encrypts using AES-GCM (recommended)
func (a *AESEncryptor) EncryptGCM(plaintext, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %v", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %v", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("failed to generate nonce: %v", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return hex.EncodeToString(ciphertext), nil
}

// DecryptGCM decrypts using AES-GCM
func (a *AESEncryptor) DecryptGCM(ciphertextHex string, key []byte) ([]byte, error) {
	ciphertext, err := hex.DecodeString(ciphertextHex)
	if err != nil {
		return nil, fmt.Errorf("failed to decode ciphertext: %v", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %v", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %v", err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}

// EncryptCBC encrypts using AES-CBC
func (a *AESEncryptor) EncryptCBC(plaintext, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %v", err)
	}

	// Pad plaintext to block size
	padding := aes.BlockSize - len(plaintext)%aes.BlockSize
	padtext := make([]byte, len(plaintext)+padding)
	copy(padtext, plaintext)
	for i := len(plaintext); i < len(padtext); i++ {
		padtext[i] = byte(padding)
	}

	ciphertext := make([]byte, aes.BlockSize+len(padtext))
	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", fmt.Errorf("failed to generate IV: %v", err)
	}

	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext[aes.BlockSize:], padtext)

	return hex.EncodeToString(ciphertext), nil
}

// GetKeySizeBytes returns key size in bytes
func GetKeySizeBytes(keySize int) int {
	return keySize / 8
}

// IsValidAESKeySize validates key size
func IsValidAESKeySize(keySize int) bool {
	return keySize == 128 || keySize == 192 || keySize == 256
}

// GetDefaultEncryption returns default AES-256-GCM configuration
func GetDefaultEncryption() models.EncryptionConfig {
	return models.EncryptionConfig{
		Algorithm:     "AES-256",
		KeySize:       256,
		Mode:          "GCM",
		KeyManagement: "KMS",
		FIPS1402:      true,
	}
}
