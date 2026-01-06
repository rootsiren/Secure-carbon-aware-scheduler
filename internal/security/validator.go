package security

import (
	"fmt"
	"strings"

	"secure_carbon_aware_scheduler/internal/models"
)

// SecurityValidationResult with UI features
type SecurityValidationResult struct {
	Valid             bool                   `json:"valid"`
	Reasons           []string               `json:"reasons,omitempty"`
	Warnings          []string               `json:"warnings,omitempty"`
	MissingCerts      []string               `json:"missing_certs,omitempty"`
	DataResidencyOK   bool                   `json:"data_residency_ok"`
	EncryptionOK      bool                   `json:"encryption_ok"`
	AuditOK           bool                   `json:"audit_ok"`
	AccessControlOK   bool                   `json:"access_control_ok"`
	SecurityScore     float64                `json:"security_score"`
	Details           map[string]interface{} `json:"details,omitempty"`
	ComplianceResults map[string]bool        `json:"compliance_results,omitempty"`
	UIValidation      *UIValidationResults   `json:"ui_validation,omitempty"`
}

type UIValidationResults struct {
	EncryptionMatch    bool `json:"encryption_match"`
	AuditMatch         bool `json:"audit_match"`
	ResidencyMatch     bool `json:"residency_match"`
	AccessControlMatch bool `json:"access_control_match"`
	TemplateApplied    bool `json:"template_applied"`
	OverrideApplied    bool `json:"override_applied"`
}

// ValidateJobSecurity validates job against node with UI features
func ValidateJobSecurity(job models.Job, node models.Node) SecurityValidationResult {
	result := SecurityValidationResult{
		Valid:             true,
		SecurityScore:     100.0,
		Details:           make(map[string]interface{}),
		ComplianceResults: make(map[string]bool),
		UIValidation:      &UIValidationResults{},
	}

	// Store UI validation results
	result.Details["job_id"] = job.ID
	result.Details["node_id"] = node.ID
	result.Details["industry"] = job.Industry

	// Run all validations
	validations := []func(models.Job, models.Node, *SecurityValidationResult){
		validateBasicSecurity,
		validateUIEncryption,
		validateUIAuditLevel,
		validateUIResidency,
		validateUIAccessControl,
		validateCompliance,
		validateIndustrySupport,
	}

	// Execute all validations
	for _, validate := range validations {
		validate(job, node, &result)
	}

	// Calculate final score
	result.SecurityScore = calculateFinalSecurityScore(result)

	// Check if overall validation passed
	if result.SecurityScore < 70 {
		result.Valid = false
		if len(result.Reasons) == 0 {
			result.Reasons = append(result.Reasons, "Overall security score too low")
		}
	}

	return result
}

// UI Encryption validation
func validateUIEncryption(job models.Job, node models.Node, result *SecurityValidationResult) {
	if job.SecurityConfig == nil {
		return // No UI encryption settings
	}

	jobEncryption := job.SecurityConfig
	result.UIValidation.EncryptionMatch = true

	// Check encryption algorithm
	if jobEncryption.EncryptionAlgorithm != "" {
		if node.EncryptionConfig != nil {
			// Check algorithm match
			if !strings.EqualFold(jobEncryption.EncryptionAlgorithm, node.EncryptionConfig.Algorithm) {
				result.EncryptionOK = false
				result.UIValidation.EncryptionMatch = false
				result.Reasons = append(result.Reasons,
					fmt.Sprintf("Encryption algorithm mismatch: job requires %s, node has %s",
						jobEncryption.EncryptionAlgorithm, node.EncryptionConfig.Algorithm))
				result.SecurityScore -= 20
			}
		} else {
			// Fallback to SecurityFeatures
			nodeFeatures := node.GetSecurityFeatures()
			if !nodeFeatures.EncryptionAtRest || !nodeFeatures.EncryptionInTransit {
				result.EncryptionOK = false
				result.UIValidation.EncryptionMatch = false
				result.Reasons = append(result.Reasons, "Node does not support required encryption")
				result.SecurityScore -= 25
			}
		}
	}

	// Check AES-256 default
	if jobEncryption.IsDefaultEncryption {
		if node.EncryptionConfig == nil || node.EncryptionConfig.KeySize < 256 {
			result.Warnings = append(result.Warnings,
				"AES-256 default encryption may not be fully supported")
			result.SecurityScore -= 5
		}
	}

	if result.UIValidation.EncryptionMatch {
		result.EncryptionOK = true
		result.Details["encryption"] = "AES-256 configured"
	}
}

// UI Audit Level validation
func validateUIAuditLevel(job models.Job, node models.Node, result *SecurityValidationResult) {
	if job.SecurityConfig == nil || job.SecurityConfig.AuditLevel == "" {
		return
	}

	auditLevel := job.SecurityConfig.AuditLevel
	result.UIValidation.AuditMatch = true

	// Check node audit capabilities
	if node.AuditCapabilities != nil {
		nodeCaps := node.AuditCapabilities

		switch strings.ToLower(auditLevel) {
		case "basic":
			if !nodeCaps.BasicLogging {
				result.AuditOK = false
				result.UIValidation.AuditMatch = false
				result.Reasons = append(result.Reasons, "Node does not support basic audit logging")
				result.SecurityScore -= 10
			}
		case "detailed":
			if !nodeCaps.DetailedAudit {
				result.AuditOK = false
				result.UIValidation.AuditMatch = false
				result.Reasons = append(result.Reasons, "Node does not support detailed audit")
				result.SecurityScore -= 15
			}
		case "full":
			if !nodeCaps.FullAuditTrail {
				result.AuditOK = false
				result.UIValidation.AuditMatch = false
				result.Reasons = append(result.Reasons, "Node does not support full audit trail")
				result.SecurityScore -= 20
			}
		}
	} else {
		// Fallback to SecurityFeatures
		nodeFeatures := node.GetSecurityFeatures()
		if !nodeFeatures.AuditLogging {
			result.AuditOK = false
			result.UIValidation.AuditMatch = false
			result.Reasons = append(result.Reasons, "Node does not support audit logging")
			result.SecurityScore -= 15
		}
	}

	if result.UIValidation.AuditMatch {
		result.AuditOK = true
		result.Details["audit_level"] = auditLevel
	}
}

// UI Data Residency validation
func validateUIResidency(job models.Job, node models.Node, result *SecurityValidationResult) {
	if job.SecurityConfig == nil || !job.SecurityConfig.EnforceResidency {
		result.DataResidencyOK = true
		result.UIValidation.ResidencyMatch = true
		return
	}

	residencyType := job.SecurityConfig.ResidencyType
	clientCountry := job.GetClientCountry()
	nodeCountry := node.GetRegionCountry()

	result.UIValidation.ResidencyMatch = true

	switch residencyType {
	case "same-country":
		if clientCountry != nodeCountry {
			result.DataResidencyOK = false
			result.UIValidation.ResidencyMatch = false
			result.Reasons = append(result.Reasons,
				fmt.Sprintf("Data residency violation: job requires %s, node in %s",
					clientCountry, nodeCountry))
			result.SecurityScore -= 30
		}
	case "region":
		if !isSameRegion(clientCountry, nodeCountry) {
			result.DataResidencyOK = false
			result.UIValidation.ResidencyMatch = false
			result.Reasons = append(result.Reasons,
				fmt.Sprintf("Data residency violation: must stay in same region (%s vs %s)",
					clientCountry, nodeCountry))
			result.SecurityScore -= 25
		}
	case "global":
		// No restrictions
		result.DataResidencyOK = true
	}

	if result.UIValidation.ResidencyMatch {
		result.DataResidencyOK = true
		result.Details["data_residency"] = residencyType
	}
}

// UI Access Control validation
func validateUIAccessControl(job models.Job, node models.Node, result *SecurityValidationResult) {
	if job.AccessControlList == "" {
		result.AccessControlOK = true
		result.UIValidation.AccessControlMatch = true
		return
	}

	// Parse access control entries
	aclEntries := job.ParseAccessControl()
	if len(aclEntries) == 0 {
		return
	}

	result.UIValidation.AccessControlMatch = true

	// Check if node supports access control
	if node.AccessControl != nil {
		if !node.AccessControl.ACLSupport && !node.AccessControl.RBACSupport {
			result.AccessControlOK = false
			result.UIValidation.AccessControlMatch = false
			result.Reasons = append(result.Reasons, "Node does not support access control lists")
			result.SecurityScore -= 20
		}
	} else {
		result.Warnings = append(result.Warnings,
			"Node access control capabilities unknown")
		result.SecurityScore -= 5
	}

	if result.UIValidation.AccessControlMatch {
		result.AccessControlOK = true
		result.Details["access_control_entries"] = len(aclEntries)
	}
}

// Helper validation functions
func validateBasicSecurity(job models.Job, node models.Node, result *SecurityValidationResult) {
	// Security level compatibility
	if !isSecurityLevelCompatible(job.SecurityReq, node.SecurityLevel) {
		result.Valid = false
		result.Reasons = append(result.Reasons,
			fmt.Sprintf("Security level mismatch: job requires %s, node has %s",
				job.SecurityReq, node.SecurityLevel))
		result.SecurityScore -= 25
	}
}

func validateCompliance(job models.Job, node models.Node, result *SecurityValidationResult) {
	requiredCompliance := job.GetRequiredCompliance()
	if len(requiredCompliance) == 0 {
		return
	}

	// Check UI compliance flag
	if job.SecurityConfig != nil && job.SecurityConfig.RunComplianceChecks {
		for _, compliance := range requiredCompliance {
			passed := node.MeetsCompliance([]string{compliance})
			result.ComplianceResults[compliance] = passed

			if !passed {
				result.MissingCerts = append(result.MissingCerts, compliance)
				result.Reasons = append(result.Reasons,
					fmt.Sprintf("Missing compliance certification: %s", compliance))
				result.SecurityScore -= 15
			}
		}
	}

	result.Details["compliance_check"] = len(result.ComplianceResults) > 0
}

func validateIndustrySupport(job models.Job, node models.Node, result *SecurityValidationResult) {
	if job.Industry != "" && !node.SupportsIndustry(job.Industry) {
		result.Reasons = append(result.Reasons,
			fmt.Sprintf("Node does not support %s industry", job.Industry))
		result.SecurityScore -= 10
	}
}

// Helper functions
func isSecurityLevelCompatible(jobLevel, nodeLevel string) bool {
	levels := map[string]int{
		"low":      1,
		"medium":   2,
		"high":     3,
		"critical": 4,
	}

	jobScore := levels[strings.ToLower(jobLevel)]
	nodeScore := levels[strings.ToLower(nodeLevel)]

	if jobScore == 0 || nodeScore == 0 {
		return true // Unknown levels, assume compatible
	}

	return nodeScore >= jobScore
}

func isSameRegion(country1, country2 string) bool {
	regions := map[string][]string{
		"NA":   {"US", "CA", "MX"},
		"EU":   {"GB", "DE", "FR", "IT", "ES", "NL", "IE", "PL"},
		"APAC": {"JP", "CN", "KR", "SG", "AU", "IN", "TW"},
		"SA":   {"BR", "AR"},
		"ME":   {"AE", "SA", "QA"},
	}

	for _, countries := range regions {
		has1, has2 := false, false
		for _, c := range countries {
			if c == country1 {
				has1 = true
			}
			if c == country2 {
				has2 = true
			}
		}
		if has1 && has2 {
			return true
		}
	}
	return false
}

func calculateFinalSecurityScore(result SecurityValidationResult) float64 {
	score := result.SecurityScore

	// Apply bonuses for UI features
	if result.UIValidation != nil {
		if result.UIValidation.EncryptionMatch {
			score += 5
		}
		if result.UIValidation.AuditMatch {
			score += 5
		}
		if result.UIValidation.ResidencyMatch {
			score += 5
		}
		if result.UIValidation.AccessControlMatch {
			score += 5
		}
	}

	// Ensure score is within bounds
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	return score
}
