// internal/security/compliance.go
package security

// ComplianceRule defines a specific compliance requirement
type ComplianceRule struct {
	Standard     string   `json:"standard"`
	Description  string   `json:"description"`
	Industries   []string `json:"industries"`
	Requirements []string `json:"requirements"`
	DataTypes    []string `json:"data_types"`
}

// GetComplianceRules returns all compliance rules
func GetComplianceRules() map[string]ComplianceRule {
	return map[string]ComplianceRule{
		"HIPAA": {
			Standard:     "HIPAA",
			Description:  "Health Insurance Portability and Accountability Act",
			Industries:   []string{"healthcare", "insurance", "pharmaceutical"},
			Requirements: []string{"encryption_at_rest", "encryption_in_transit", "audit_logging", "access_controls"},
			DataTypes:    []string{"PHI", "medical", "patient"},
		},
		"PCI-DSS": {
			Standard:     "PCI-DSS",
			Description:  "Payment Card Industry Data Security Standard",
			Industries:   []string{"finance", "banking", "retail", "ecommerce"},
			Requirements: []string{"encryption_in_transit", "network_segmentation", "regular_testing", "access_controls"},
			DataTypes:    []string{"credit_card", "payment", "financial"},
		},
		"GDPR": {
			Standard:     "GDPR",
			Description:  "General Data Protection Regulation (EU)",
			Industries:   []string{"all"},
			Requirements: []string{"data_protection", "right_to_erasure", "data_portability", "privacy_by_design"},
			DataTypes:    []string{"PII", "personal"},
		},
		"SOC2": {
			Standard:     "SOC2",
			Description:  "Service Organization Control 2",
			Industries:   []string{"technology", "cloud", "saas"},
			Requirements: []string{"security", "availability", "processing_integrity", "confidentiality", "privacy"},
			DataTypes:    []string{"all"},
		},
		"FERPA": {
			Standard:     "FERPA",
			Description:  "Family Educational Rights and Privacy Act",
			Industries:   []string{"education"},
			Requirements: []string{"student_privacy", "access_controls", "consent_management"},
			DataTypes:    []string{"student", "educational", "grades"},
		},
		"FEDRAMP": {
			Standard:     "FEDRAMP",
			Description:  "Federal Risk and Authorization Management Program",
			Industries:   []string{"government"},
			Requirements: []string{"encryption", "continuous_monitoring", "incident_response", "security_assessments"},
			DataTypes:    []string{"government", "classified", "sensitive"},
		},
	}
}

// GetIndustryCompliance returns compliance standards for an industry
func GetIndustryCompliance(industry string) []string {
	industryMap := map[string][]string{
		"healthcare":     {"HIPAA", "HITECH", "GDPR"},
		"finance":        {"PCI-DSS", "SOX", "GDPR"},
		"banking":        {"PCI-DSS", "BASEL III", "AML"},
		"insurance":      {"HIPAA", "SOX", "GDPR"},
		"government":     {"FEDRAMP", "NIST", "ITAR"},
		"education":      {"FERPA", "COPPA", "GDPR"},
		"retail":         {"PCI-DSS", "GDPR", "CCPA"},
		"pharmaceutical": {"HIPAA", "FDA", "GDPR"},
		"legal":          {"GDPR", "ABA", "client-confidentiality"},
		"energy":         {"NERC-CIP", "NIST"},
	}

	if comp, exists := industryMap[industry]; exists {
		return comp
	}
	return []string{}
}
