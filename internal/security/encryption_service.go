package security

import (
	"fmt"
	"secure_carbon_aware_scheduler/internal/models"
	"sync"
	"time"
)

// EncryptionService manages encryption operations
type EncryptionService struct {
	mu          sync.RWMutex
	encryptors  map[string]*AESEncryptor // key: nodeID -> encryptor
	keyManagers map[string]KeyManager
}

// KeyManager interface for different key management systems
type KeyManager interface {
	GenerateKey(keySize int) ([]byte, error)
	Encrypt(keyID string, plaintext []byte) (string, error)
	Decrypt(keyID string, ciphertext string) ([]byte, error)
	SupportsAlgorithm(algorithm string) bool
}

// KMSManager for AWS KMS, Google Cloud KMS, etc.
type KMSManager struct {
	region    string
	keyPrefix string
}

// HSMManager for Hardware Security Modules
type HSMManager struct {
	hsmAddress string
	slotID     int
}

// NewEncryptionService creates encryption service
func NewEncryptionService() *EncryptionService {
	return &EncryptionService{
		encryptors:  make(map[string]*AESEncryptor),
		keyManagers: make(map[string]KeyManager),
	}
}

// SetupNodeEncryption configures encryption for a node
func (es *EncryptionService) SetupNodeEncryption(node models.Node, job models.Job) (*AESEncryptor, error) {
	es.mu.Lock()
	defer es.mu.Unlock()

	var encryptor *AESEncryptor

	// Use job's encryption config if provided
	if job.SecurityConfig != nil && job.SecurityConfig.EncryptionAlgorithm != "" {
		// Determine key size from job
		keySize := job.SecurityConfig.KeySize
		if keySize == 0 {
			keySize = 256 // Default to AES-256
		}

		mode := job.SecurityConfig.EncryptionMode
		if mode == "" {
			mode = "GCM" // Default mode
		}

		encryptor = NewAESEncryptor(keySize, mode)
	} else {
		// Use node's default encryption
		if node.EncryptionConfig != nil {
			encryptor = NewAESEncryptor(node.EncryptionConfig.KeySize, node.EncryptionConfig.Mode)
		} else {
			// Fallback to AES-256-GCM
			encryptor = NewAESEncryptor(256, "GCM")
		}
	}

	es.encryptors[node.ID] = encryptor
	return encryptor, nil
}

// EncryptJobData encrypts job data based on security requirements
func (es *EncryptionService) EncryptJobData(job models.Job, node models.Node, data []byte) (map[string]interface{}, error) {
	result := make(map[string]interface{})

	// Get appropriate encryptor
	encryptor, exists := es.encryptors[node.ID]
	if !exists {
		var err error
		encryptor, err = es.SetupNodeEncryption(node, job)
		if err != nil {
			return nil, err
		}
	}

	// Generate or get encryption key
	var key []byte
	var keyID string

	// Check key management system
	if node.EncryptionConfig != nil && node.EncryptionConfig.KeyManagement != "" {
		km := es.keyManagers[node.EncryptionConfig.KeyManagement]
		if km != nil {
			// Use KMS/HSM
			generatedKey, err := km.GenerateKey(encryptor.KeySize)
			if err != nil {
				return nil, err
			}
			key = generatedKey
			keyID = fmt.Sprintf("%s-key-%d", node.ID, time.Now().Unix())
		}
	}

	// If no KMS/HSM, generate local key
	if key == nil {
		generatedKey, err := encryptor.GenerateKey()
		if err != nil {
			return nil, err
		}
		key = generatedKey
		keyID = "local-generated"
	}

	// Encrypt data based on mode
	var ciphertext string
	var err error

	switch encryptor.Mode {
	case "GCM":
		ciphertext, err = encryptor.EncryptGCM(data, key)
	case "CBC":
		ciphertext, err = encryptor.EncryptCBC(data, key)
	default:
		// Default to GCM
		ciphertext, err = encryptor.EncryptGCM(data, key)
	}

	if err != nil {
		return nil, err
	}

	result["ciphertext"] = ciphertext
	result["key_id"] = keyID
	result["algorithm"] = fmt.Sprintf("AES-%d", encryptor.KeySize)
	result["mode"] = encryptor.Mode
	result["key_size"] = encryptor.KeySize
	result["fips_140_2"] = node.EncryptionConfig != nil && node.EncryptionConfig.FIPS1402

	return result, nil
}

// VerifyEncryptionCompliance verifies if encryption meets compliance standards
func (es *EncryptionService) VerifyEncryptionCompliance(job models.Job, encryptionResult map[string]interface{}) bool {
	// Check HIPAA compliance
	if contains(job.GetRequiredCompliance(), "HIPAA") {
		algo, _ := encryptionResult["algorithm"].(string)
		keySize, _ := encryptionResult["key_size"].(int)
		fips, _ := encryptionResult["fips_140_2"].(bool)

		// HIPAA requires at least AES-128, recommends AES-256
		return (algo == "AES-256" || algo == "AES-128") && keySize >= 128 && fips
	}

	// Check PCI-DSS compliance
	if contains(job.GetRequiredCompliance(), "PCI-DSS") {
		algo, _ := encryptionResult["algorithm"].(string)
		keySize, _ := encryptionResult["key_size"].(int)

		// PCI-DSS requires strong cryptography (AES-128 minimum)
		return (algo == "AES-256" || algo == "AES-128") && keySize >= 128
	}

	// Check GDPR compliance
	if contains(job.GetRequiredCompliance(), "GDPR") {
		// GDPR requires appropriate technical measures
		algo, _ := encryptionResult["algorithm"].(string)
		return algo == "AES-256" || algo == "AES-128"
	}

	return true
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
