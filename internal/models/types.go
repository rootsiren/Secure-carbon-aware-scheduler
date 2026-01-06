// internal/models/types.go
package models

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// ========== JOB TYPES ==========
type Job struct {
	ID                 string                  `json:"id"`
	Name               string                  `json:"name"`
	Type               string                  `json:"type"`                       // "llm-training", "batch-processing"
	Industry           string                  `json:"industry,omitempty"`         // "healthcare", "finance", "education"
	Priority           string                  `json:"priority"`                   // "critical", "normal", "low"
	SecurityReq        string                  `json:"security_req"`               // "high", "medium", "low"
	Compliance         []string                `json:"compliance,omitempty"`       // ["HIPAA", "PCI-DSS", "GDPR"]
	DataSensitivity    string                  `json:"data_sensitivity,omitempty"` // "PHI", "PII", "financial", "none"
	DataResidency      string                  `json:"data_residency,omitempty"`   // "same-country", "region", "global"
	CPURequest         float64                 `json:"cpu_request"`
	MemoryRequest      float64                 `json:"memory_request"`
	Duration           time.Duration           `json:"duration"`
	SubmittedAt        time.Time               `json:"submitted_at,omitempty"`
	ClientCountry      string                  `json:"client_country"`
	ClientRegion       string                  `json:"client_region,omitempty"`
	AuditRequired      bool                    `json:"audit_required,omitempty"`
	EncryptionRequired *EncryptionRequirements `json:"encryption_required,omitempty"`

	// UI Security Features
	SecurityConfig    *SecurityConfig `json:"security_config,omitempty"`
	AccessControlList string          `json:"access_control_list,omitempty"` // "User1.Read,User2.Write,Admin.Full"
	TemplateID        string          `json:"template_id,omitempty"`         // Industry template ID
}

// ========== SECURITY CONFIG TYPES ==========

// SecurityConfig from UI security settings
type SecurityConfig struct {
	// Data Encryption
	EncryptionAlgorithm string `json:"encryption_algorithm"`  // "AES-256", "AES-128", "RSA-2048"
	EncryptionMode      string `json:"encryption_mode"`       // "GCM", "CBC", "CTR"
	KeySize             int    `json:"key_size"`              // 128, 192, 256
	KeyManagement       string `json:"key_management"`        // "KMS", "HSM", "software"
	IsDefaultEncryption bool   `json:"is_default_encryption"` // AES-256 (Default)

	// Audit Level
	AuditLevel string `json:"audit_level"` // "basic", "detailed", "full"

	// Data Residency
	EnforceResidency bool   `json:"enforce_residency"` // Keep data within specified regions
	ResidencyType    string `json:"residency_type"`    // "same-country", "region", "global"

	// Access Control (optional)
	AccessControlRaw string `json:"access_control_raw,omitempty"` // "User1.Read,User2.Write,Admin.Full"

	// Compliance
	RunComplianceChecks bool `json:"run_compliance_checks"` // Verify regulatory compliance
	OverrideGlobal      bool `json:"override_global"`       // Override global security configurations
}

// ========== NODE TYPES ==========
type Node struct {
	ID                string            `json:"id"`
	Name              string            `json:"name"`
	Region            string            `json:"region"`
	RegionCountry     string            `json:"region_country"`
	SecurityLevel     string            `json:"security_level"` // "high", "medium", "low"
	SecurityFeatures  *SecurityFeatures `json:"security_features,omitempty"`
	AvailableCPU      float64           `json:"available_cpu"`
	TotalCPU          float64           `json:"total_cpu"`
	Memory            float64           `json:"memory"`
	Latency           float64           `json:"latency"`
	LiveData          bool              `json:"live_data"`
	CurrentCarbonData *CarbonIntensity  `json:"current_carbon_data"`
	Certifications    []string          `json:"certifications,omitempty"`   // ["HIPAA", "SOC2", "ISO27001"]
	IndustrySupport   []string          `json:"industry_support,omitempty"` // ["healthcare", "finance"]
	Status            string            `json:"status,omitempty"`           // "active", "inactive", "maintenance"

	// Enhanced security features
	EncryptionConfig  *EncryptionConfig    `json:"encryption_config,omitempty"`
	AuditCapabilities *AuditCapabilities   `json:"audit_capabilities,omitempty"`
	AccessControl     *AccessControlConfig `json:"access_control,omitempty"`
}

// ========== ENHANCED SECURITY TYPES ==========

type EncryptionConfig struct {
	Algorithm      string   `json:"algorithm"`       // "AES-256", "AES-128", "RSA-2048"
	KeySize        int      `json:"key_size"`        // 128, 192, 256
	Mode           string   `json:"mode"`            // "GCM", "CBC", "CTR"
	KeyManagement  string   `json:"key_management"`  // "KMS", "HSM", "software"
	SupportedModes []string `json:"supported_modes"` // Available encryption modes
	FIPS1402       bool     `json:"fips_140_2"`      // FIPS 140-2 compliant
	HSMBacked      bool     `json:"hsm_backed"`      // Hardware Security Module
}

type AuditCapabilities struct {
	BasicLogging       bool `json:"basic_logging"`        // Basic audit logging
	DetailedAudit      bool `json:"detailed_audit"`       // Detailed audit trail
	FullAuditTrail     bool `json:"full_audit_trail"`     // Full audit trail with forensics
	ImmutableLogs      bool `json:"immutable_logs"`       // Write-once read-many logs
	RealTimeMonitoring bool `json:"real_time_monitoring"` // Real-time monitoring
	SIEMIntegration    bool `json:"siem_integration"`     // SIEM system integration
}

type AccessControlConfig struct {
	RBACSupport     bool     `json:"rbac_support"`     // Role-Based Access Control
	ACLSupport      bool     `json:"acl_support"`      // Access Control Lists
	PermissionTypes []string `json:"permission_types"` // ["Read", "Write", "Full", "Admin"]
	MultiTenant     bool     `json:"multi_tenant"`     // Multi-tenant isolation
}

// ========== EXISTING TYPES (Updated) ==========

type SecurityFeatures struct {
	EncryptionAtRest    bool   `json:"encryption_at_rest"`
	EncryptionInTransit bool   `json:"encryption_in_transit"`
	NetworkIsolation    bool   `json:"network_isolation"`
	AuditLogging        bool   `json:"audit_logging"`
	DataResidency       string `json:"data_residency"` // "US", "EU", "country-specific"
	PrivateNetwork      bool   `json:"private_network"`
	FIPS1402Compliant   bool   `json:"fips_140_2_compliant"`
	AirGapped           bool   `json:"air_gapped,omitempty"`
	DLPEnabled          bool   `json:"dlp_enabled,omitempty"`
	SIEMIntegration     bool   `json:"siem_integration,omitempty"`
}

type EncryptionRequirements struct {
	AtRest     bool   `json:"at_rest"`
	InTransit  bool   `json:"in_transit"`
	FIPS1402   bool   `json:"fips_140_2,omitempty"`
	KeyManaged string `json:"key_managed,omitempty"` // "customer", "provider", "hybrid"
	Algorithm  string `json:"algorithm,omitempty"`   // "AES-256", "AES-128"
}

// ========== SCORING TYPES ==========
type NodeScore struct {
	NodeID           string            `json:"node_id"`
	NodeName         string            `json:"node_name"`
	Region           string            `json:"region"`
	CarbonScore      float64           `json:"carbon_score"`
	LatencyScore     float64           `json:"latency_score"`
	LatencyMS        int               `json:"latency_ms"`
	SecurityScore    float64           `json:"security_score"`
	ResourceScore    float64           `json:"resource_score"`
	TotalScore       float64           `json:"total_score"`
	CarbonIntensity  float64           `json:"carbon_intensity"`
	SecurityLevel    string            `json:"security_level"`
	AvailableCPU     float64           `json:"available_cpu"`
	IndustryMatch    bool              `json:"industry_match,omitempty"`
	ComplianceMatch  bool              `json:"compliance_match,omitempty"`
	SecurityFeatures *SecurityFeatures `json:"security_features,omitempty"`
	ModelType        string            `json:"model_type,omitempty"`
	ModelConfidence  string            `json:"model_confidence,omitempty"`
	ModelR2          float64           `json:"model_r2,omitempty"`

	// UI Matching scores
	EncryptionMatch    bool    `json:"encryption_match,omitempty"`
	AuditMatch         bool    `json:"audit_match,omitempty"`
	ResidencyMatch     bool    `json:"residency_match,omitempty"`
	AccessControlMatch bool    `json:"access_control_match,omitempty"`
	UIComplianceScore  float64 `json:"ui_compliance_score,omitempty"`
}

// ========== SCHEDULING DECISION TYPES ==========
type ScheduleDecision struct {
	JobID           string    `json:"job_id"`
	JobName         string    `json:"job_name"`
	NodeID          string    `json:"node_id"`
	NodeName        string    `json:"node_name"`
	Region          string    `json:"region"`
	ScheduledAt     time.Time `json:"scheduled_at"`
	CarbonScore     float64   `json:"carbon_score"`
	LatencyScore    float64   `json:"latency_score"`
	SecurityScore   float64   `json:"security_score"`
	ResourceScore   float64   `json:"resource_score"`
	TotalScore      float64   `json:"total_score"`
	CarbonIntensity float64   `json:"carbon_intensity"`
	CarbonSavings   float64   `json:"carbon_savings"`
	TotalSavings    float64   `json:"total_savings"`
	Message         string    `json:"message"`
	Industry        string    `json:"industry,omitempty"`
	Compliance      []string  `json:"compliance,omitempty"`
	SecurityCheck   string    `json:"security_check,omitempty"` // "passed", "failed", "warning"
	DataResidency   string    `json:"data_residency,omitempty"`
	ModelType       string    `json:"model_type,omitempty"`
	Priority        string    `json:"priority"`

	// UI Security Results
	EncryptionApplied string `json:"encryption_applied,omitempty"` // "AES-256", "AES-128"
	AuditLevel        string `json:"audit_level,omitempty"`        // "basic", "detailed", "full"
	AccessControl     string `json:"access_control,omitempty"`     // Applied access control
}

// ========== JOB ASSIGNMENT TYPES ==========
type JobAssignment struct {
	JobID             string            `json:"job_id"`
	JobName           string            `json:"job_name"`
	NodeID            string            `json:"node_id"`
	NodeName          string            `json:"node_name"`
	Region            string            `json:"region"`
	AssignedAt        time.Time         `json:"assigned_at"`
	CarbonIntensity   float64           `json:"carbon_intensity"`
	CarbonSavings     float64           `json:"carbon_savings"`
	Priority          string            `json:"priority"`
	SecurityLevel     string            `json:"security_level"`
	Industry          string            `json:"industry,omitempty"`
	Compliance        []string          `json:"compliance,omitempty"`
	SecurityFeatures  *SecurityFeatures `json:"security_features,omitempty"`
	EncryptionApplied bool              `json:"encryption_applied,omitempty"`
	AuditEnabled      bool              `json:"audit_enabled,omitempty"`
	DataResidencyMet  bool              `json:"data_residency_met,omitempty"`
	ModelType         string            `json:"model_type"`

	// UI Security Settings Applied
	AppliedSecurity *AppliedSecurityConfig `json:"applied_security,omitempty"`
}

type AppliedSecurityConfig struct {
	Encryption       string   `json:"encryption"`                  // "AES-256-GCM"
	AuditLevel       string   `json:"audit_level"`                 // "detailed"
	DataResidency    string   `json:"data_residency"`              // "same-country"
	AccessControl    []string `json:"access_control,omitempty"`    // ["User1:Read", "Admin:Full"]
	CompliancePassed []string `json:"compliance_passed,omitempty"` // Standards that passed
}

// ========== SECURITY AUDIT TYPES ==========
type SecurityAuditLog struct {
	ID               string          `json:"id"`
	JobID            string          `json:"job_id"`
	NodeID           string          `json:"node_id"`
	Timestamp        time.Time       `json:"timestamp"`
	Action           string          `json:"action"` // "validation", "assignment", "compliance_check"
	Status           string          `json:"status"` // "passed", "failed", "warning"
	Details          string          `json:"details"`
	ComplianceCheck  []string        `json:"compliance_check,omitempty"`
	CompliancePassed []string        `json:"compliance_passed,omitempty"`
	ComplianceFailed []string        `json:"compliance_failed,omitempty"`
	DataResidency    string          `json:"data_residency,omitempty"`
	EncryptionStatus map[string]bool `json:"encryption_status,omitempty"`
	AuditTrailID     string          `json:"audit_trail_id,omitempty"`

	// UI Security Audit
	AuditLevel     string   `json:"audit_level,omitempty"`     // "basic", "detailed", "full"
	EncryptionUsed string   `json:"encryption_used,omitempty"` // "AES-256"
	AccessControl  []string `json:"access_control,omitempty"`  // Applied access control
}

// ========== SECURITY SCORE TYPES ==========
type SecurityScore struct {
	OverallScore    float64                `json:"overall_score"`
	Components      map[string]Component   `json:"components"`
	Recommendations []string               `json:"recommendations"`
	LastCalculated  time.Time              `json:"last_calculated"`
	Trend           string                 `json:"trend"`       // "improving", "stable", "declining"
	Grade           string                 `json:"grade"`       // A, B, C, D, F
	AlertLevel      string                 `json:"alert_level"` // "low", "medium", "high"
	Details         map[string]interface{} `json:"details,omitempty"`

	// UI Security Scoring
	EncryptionScore    float64 `json:"encryption_score,omitempty"`
	AuditScore         float64 `json:"audit_score,omitempty"`
	ResidencyScore     float64 `json:"residency_score,omitempty"`
	AccessControlScore float64 `json:"access_control_score,omitempty"`
}

type Component struct {
	Score       float64  `json:"score"`
	Weight      float64  `json:"weight"`
	Description string   `json:"description"`
	Issues      []string `json:"issues,omitempty"`
	Strengths   []string `json:"strengths,omitempty"`
}

// ========== INDUSTRY TEMPLATE TYPES ==========
type IndustryTemplate struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Industry    string           `json:"industry"`
	Description string           `json:"description"`
	Security    SecurityTemplate `json:"security"`
}

type SecurityTemplate struct {
	Encryption    EncryptionTemplate `json:"encryption"`
	AuditLevel    string             `json:"audit_level"`
	DataResidency string             `json:"data_residency"`
	Compliance    []string           `json:"compliance"`
	AccessControl string             `json:"access_control,omitempty"`
}

type EncryptionTemplate struct {
	Algorithm     string `json:"algorithm"`      // "AES-256"
	IsDefault     bool   `json:"is_default"`     // true for default
	KeyManagement string `json:"key_management"` // "HSM", "KMS"
}

// ========== HELPER METHODS ==========

// Job helper methods
func (j *Job) GetClientCountry() string {
	if j.ClientCountry != "" {
		return j.ClientCountry
	}
	if j.ClientRegion != "" {
		regionToCountry := map[string]string{
			"us-east": "US", "us-west": "US",
			"europe": "DE", "asia": "JP",
			"india": "IN", "brazil": "BR",
			"australia": "AU", "france": "FR",
			"germany": "DE", "japan": "JP",
			"china": "CN", "uk": "GB",
		}
		if country, ok := regionToCountry[j.ClientRegion]; ok {
			return country
		}
	}
	return "US"
}

func (j *Job) GetRequiredCompliance() []string {
	if len(j.Compliance) > 0 {
		return j.Compliance
	}

	industryCompliance := map[string][]string{
		"healthcare":     {"HIPAA", "HITECH", "GDPR"},
		"finance":        {"PCI-DSS", "SOX", "GDPR"},
		"banking":        {"PCI-DSS", "BASEL III", "AML"},
		"government":     {"FEDRAMP", "NIST", "ITAR"},
		"education":      {"FERPA", "COPPA", "GDPR"},
		"retail":         {"PCI-DSS", "GDPR", "CCPA"},
		"legal":          {"GDPR", "ABA"},
		"pharmaceutical": {"HIPAA", "FDA", "GDPR"},
		"energy":         {"NERC-CIP", "NIST"},
		"technology":     {"SOC2", "ISO27001", "GDPR"},
	}

	if comp, exists := industryCompliance[j.Industry]; exists {
		return comp
	}
	return []string{}
}

func (j *Job) ParseAccessControl() []AccessControlEntry {
	if j.AccessControlList == "" {
		return nil
	}

	var entries []AccessControlEntry
	parts := strings.Split(j.AccessControlList, ",")
	for _, part := range parts {
		subparts := strings.Split(part, ".")
		if len(subparts) == 2 {
			entries = append(entries, AccessControlEntry{
				Username:   strings.TrimSpace(subparts[0]),
				Permission: strings.TrimSpace(subparts[1]),
			})
		}
	}
	return entries
}

// Node helper methods
func (n *Node) GetRegionCountry() string {
	if n.RegionCountry != "" {
		return n.RegionCountry
	}
	regionToCountry := map[string]string{
		"France": "FR", "California": "US", "Germany": "DE",
		"Japan": "JP", "India": "IN", "China": "CN",
		"UK": "GB", "Brazil": "BR", "US": "US",
		"Canada": "CA", "Australia": "AU", "Singapore": "SG",
		"Norway": "NO", "Sweden": "SE", "Finland": "FI",
	}
	if country, ok := regionToCountry[n.Region]; ok {
		return country
	}
	return "US"
}

func (n *Node) GetSecurityFeatures() SecurityFeatures {
	if n.SecurityFeatures != nil {
		return *n.SecurityFeatures
	}
	switch n.SecurityLevel {
	case "high":
		return SecurityFeatures{
			EncryptionAtRest:    true,
			EncryptionInTransit: true,
			NetworkIsolation:    true,
			AuditLogging:        true,
			PrivateNetwork:      true,
			FIPS1402Compliant:   true,
		}
	case "medium":
		return SecurityFeatures{
			EncryptionAtRest:    true,
			EncryptionInTransit: true,
			NetworkIsolation:    false,
			AuditLogging:        true,
			PrivateNetwork:      false,
			FIPS1402Compliant:   false,
		}
	default:
		return SecurityFeatures{
			EncryptionAtRest:    false,
			EncryptionInTransit: true,
			NetworkIsolation:    false,
			AuditLogging:        false,
			PrivateNetwork:      false,
			FIPS1402Compliant:   false,
		}
	}
}

func (n *Node) SupportsIndustry(industry string) bool {
	if len(n.IndustrySupport) == 0 {
		return true
	}
	for _, supported := range n.IndustrySupport {
		if strings.EqualFold(supported, industry) || supported == "all" {
			return true
		}
	}
	return false
}

func (n *Node) MeetsCompliance(required []string) bool {
	if len(required) == 0 {
		return true
	}
	nodeCerts := make(map[string]bool)
	for _, cert := range n.Certifications {
		nodeCerts[strings.ToUpper(cert)] = true
	}
	for _, req := range required {
		if !nodeCerts[strings.ToUpper(req)] {
			return false
		}
	}
	return true
}

// SecurityFeatures helper
func (sf SecurityFeatures) ToMap() map[string]bool {
	return map[string]bool{
		"encryption_at_rest":    sf.EncryptionAtRest,
		"encryption_in_transit": sf.EncryptionInTransit,
		"network_isolation":     sf.NetworkIsolation,
		"audit_logging":         sf.AuditLogging,
		"private_network":       sf.PrivateNetwork,
		"fips_140_2_compliant":  sf.FIPS1402Compliant,
		"air_gapped":            sf.AirGapped,
		"dlp_enabled":           sf.DLPEnabled,
		"siem_integration":      sf.SIEMIntegration,
	}
}

// Create default SecurityAuditLog
func CreateSecurityAuditLog(jobID, nodeID, action, status, details string) SecurityAuditLog {
	return SecurityAuditLog{
		ID:        generateID("audit"),
		JobID:     jobID,
		NodeID:    nodeID,
		Timestamp: time.Now(),
		Action:    action,
		Status:    status,
		Details:   details,
	}
}

// Generate ID
func generateID(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

// AccessControlEntry methods
type AccessControlEntry struct {
	Username   string `json:"username"`
	Permission string `json:"permission"` // "Read", "Write", "Full", "Admin"
}

func ParseAccessControlList(raw string) []AccessControlEntry {
	if raw == "" {
		return nil
	}

	var entries []AccessControlEntry
	parts := strings.Split(raw, ",")
	for _, part := range parts {
		subparts := strings.Split(part, ".")
		if len(subparts) == 2 {
			entries = append(entries, AccessControlEntry{
				Username:   strings.TrimSpace(subparts[0]),
				Permission: strings.TrimSpace(subparts[1]),
			})
		}
	}
	return entries
}

// ========== CARBON INTENSITY TYPES (unchanged) ==========
type CarbonIntensity struct {
	Region    string    `json:"region"`
	Timestamp time.Time `json:"timestamp"`
	Intensity int       `json:"intensity"` // gCO2/kWh
	IsLive    bool      `json:"is_live"`
}

type CarbonResponse struct {
	Region    string    `json:"region"`
	Intensity int       `json:"intensity"`
	Unit      string    `json:"unit"`
	Timestamp time.Time `json:"timestamp"`
	IsLive    bool      `json:"is_live"`
}

type CarbonPrediction struct {
	Region    string    `json:"region"`
	Timestamp time.Time `json:"timestamp"`
	Intensity float64   `json:"intensity"`
	ModelType string    `json:"model_type"`
	ModelR2   float64   `json:"model_r2"`
}

type CarbonPrediction24H struct {
	Region      string    `json:"region"`
	Predictions []float64 `json:"predictions"`
	Timestamps  []string  `json:"timestamps"`
	ModelType   string    `json:"model_type"`
	ModelR2     float64   `json:"model_r2"`
	CreatedAt   time.Time `json:"created_at"`
}

type TimeWindow struct {
	Name         string    `json:"name"`
	Start        time.Time `json:"start"`
	End          time.Time `json:"end"`
	AvgIntensity float64   `json:"avg_intensity"`
}

type SchedulingRecommendation struct {
	Region      string     `json:"region"`
	BestWindow  TimeWindow `json:"best_window"`
	WorstWindow TimeWindow `json:"worst_window"`
	OverallAvg  float64    `json:"overall_avg"`
	Improvement float64    `json:"improvement"`
}

type MLPredictionResponse struct {
	Predictions   []float64 `json:"predictions"`
	Dates         []string  `json:"dates"`
	Model         string    `json:"model"`
	R2            float64   `json:"r2"`
	Error         string    `json:"error,omitempty"`
	Country       string    `json:"country,omitempty"`
	BaseIntensity float64   `json:"base_intensity,omitempty"`
	Timestamp     string    `json:"timestamp,omitempty"`
}

type MLPredictionRequest struct {
	Region         string       `json:"region"`
	HistoricalData []CarbonData `json:"historical_data"`
}

type CarbonData struct {
	Value     float64 `json:"value"`
	Timestamp string  `json:"timestamp,omitempty"`
}

type MLBatchPredictionRequest struct {
	Countries []string `json:"countries"`
}

// ========== REPOSITORY TYPES ==========
type MemoryJobStore struct {
	jobs map[string]Job
	mu   sync.RWMutex
}

type MemoryNodeStore struct {
	nodes map[string]Node
	mu    sync.RWMutex
}

func NewMemoryJobStore() *MemoryJobStore {
	return &MemoryJobStore{
		jobs: make(map[string]Job),
	}
}

func NewMemoryNodeStore() *MemoryNodeStore {
	return &MemoryNodeStore{
		nodes: make(map[string]Node),
	}
}

// ========== API RESPONSE TYPES ==========
type SecurityScoreResponse struct {
	Success bool          `json:"success"`
	Score   SecurityScore `json:"score"`
	Message string        `json:"message,omitempty"`
}

type SecurityStatsResponse struct {
	Success bool                   `json:"success"`
	Stats   map[string]interface{} `json:"stats"`
	Message string                 `json:"message,omitempty"`
}

// ZeroTrustPolicy defines Zero Trust policies
type ZeroTrustPolicy struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
	PolicyType  string `json:"policy_type"` // "access", "network", "device", "data"

	// Core Zero Trust Principles
	NeverTrustAlwaysVerify bool `json:"never_trust_always_verify"`
	LeastPrivilege         bool `json:"least_privilege"`
	AssumeBreach           bool `json:"assume_breach"`
	MicroSegmentation      bool `json:"micro_segmentation"`
	ContinuousVerification bool `json:"continuous_verification"`

	// Access Policies
	AccessPolicies      []AccessPolicy         `json:"access_policies,omitempty"`
	DeviceCompliance    []DeviceComplianceRule `json:"device_compliance,omitempty"`
	NetworkRestrictions []NetworkRule          `json:"network_restrictions,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DeviceComplianceRule for device health checks
type DeviceComplianceRule struct {
	ID                string `json:"id"`
	PolicyID          string `json:"policy_id"`
	DeviceType        string `json:"device_type"` // "endpoint", "mobile", "server"
	RequireEncryption bool   `json:"require_encryption"`
	RequireAntivirus  bool   `json:"require_antivirus"`
	RequireFirewall   bool   `json:"require_firewall"`
	OSVersionMin      string `json:"os_version_min,omitempty"`
	PatchLevel        string `json:"patch_level,omitempty"`
	ComplianceScript  string `json:"compliance_script,omitempty"`
}

// NetworkRule for micro-segmentation
type NetworkRule struct {
	ID            string `json:"id"`
	PolicyID      string `json:"policy_id"`
	Source        string `json:"source"` // CIDR, host, tag
	Destination   string `json:"destination"`
	Protocol      string `json:"protocol"` // tcp, udp, icmp
	Ports         []int  `json:"ports"`
	Action        string `json:"action"`    // allow, deny, log
	Direction     string `json:"direction"` // ingress, egress
	ApplicationID string `json:"application_id,omitempty"`
}

// ========== IDENTITY AND ACCESS TYPES ==========

// IdentityContext for Zero Trust identity verification
type IdentityContext struct {
	UserID           string                `json:"user_id"`
	SessionID        string                `json:"session_id"`
	DeviceID         string                `json:"device_id"`
	IPAddress        string                `json:"ip_address"`
	Location         GeoLocation           `json:"location,omitempty"`
	UserAgent        string                `json:"user_agent"`
	Authentication   AuthenticationContext `json:"authentication"`
	RiskScore        int                   `json:"risk_score"` // 0-100
	LastVerification time.Time             `json:"last_verification"`
	ContinuousChecks []ContinuousCheck     `json:"continuous_checks,omitempty"`
}

// AuthenticationContext for MFA and auth methods
type AuthenticationContext struct {
	Methods     []AuthMethod `json:"methods"`
	Strength    string       `json:"strength"` // "single", "multi", "adaptive"
	LastAuth    time.Time    `json:"last_auth"`
	MFARequired bool         `json:"mfa_required"`
	AuthFactors int          `json:"auth_factors"`
}

type AuthMethod struct {
	Type      string    `json:"type"` // "password", "totp", "webauthn", "biometric"
	Timestamp time.Time `json:"timestamp"`
	Provider  string    `json:"provider,omitempty"`
}

// GeoLocation for location-based policies
type GeoLocation struct {
	Country     string `json:"country"`
	Region      string `json:"region,omitempty"`
	City        string `json:"city,omitempty"`
	Coordinates string `json:"coordinates,omitempty"` // "lat,long"
	ISP         string `json:"isp,omitempty"`
	IsVPN       bool   `json:"is_vpn,omitempty"`
	IsTor       bool   `json:"is_tor,omitempty"`
}

// ContinuousCheck for ongoing verification
type ContinuousCheck struct {
	CheckType string    `json:"check_type"` // "behavior", "device", "network"
	Status    string    `json:"status"`     // "pass", "fail", "warning"
	Timestamp time.Time `json:"timestamp"`
	Score     int       `json:"score"`
	Details   string    `json:"details,omitempty"`
}

// ========== ZERO TRUST SESSION TYPES =========

// Anomaly detection in Zero Trust
type Anomaly struct {
	ID          string                 `json:"id"`
	SessionID   string                 `json:"session_id"`
	Type        string                 `json:"type"`     // "behavior", "location", "device", "network"
	Severity    string                 `json:"severity"` // "low", "medium", "high"
	Description string                 `json:"description"`
	DetectedAt  time.Time              `json:"detected_at"`
	ActionTaken string                 `json:"action_taken,omitempty"` // "logged", "alerted", "blocked"
	Evidence    map[string]interface{} `json:"evidence,omitempty"`
}

// ========== MICRO-SEGMENTATION TYPES ==========

// NetworkSegment for Zero Trust networking
type NetworkSegment struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	CIDR         string `json:"cidr"`
	Environment  string `json:"environment"`   // "prod", "dev", "test"
	SecurityZone string `json:"security_zone"` // "dmz", "internal", "restricted"

	// Isolation Controls
	IsIsolated      bool `json:"is_isolated"`
	AllowEastWest   bool `json:"allow_east_west"`   // Traffic within segment
	AllowNorthSouth bool `json:"allow_north_south"` // Traffic to/from outside

	// Access Policies
	DefaultAction   string    `json:"default_action"` // "deny", "allow"
	AllowedServices []Service `json:"allowed_services,omitempty"`

	// Monitoring
	FlowLogsEnabled bool `json:"flow_logs_enabled"`
	ThreatDetection bool `json:"threat_detection"`
}

type Service struct {
	Name        string `json:"name"`
	Protocol    string `json:"protocol"`
	Ports       []int  `json:"ports"`
	Source      string `json:"source,omitempty"`
	Destination string `json:"destination,omitempty"`
	RequireTLS  bool   `json:"require_tls"`
}

// ========== ZERO TRUST ASSESSMENT TYPES ==========

// ========== ZERO TRUST TYPES ==========

// AccessPolicy for Zero Trust access control
type AccessPolicy struct {
	ID            string      `json:"id"`
	PolicyID      string      `json:"policy_id"`
	Name          string      `json:"name"`
	Effect        string      `json:"effect"`     // "allow", "deny"
	Principals    []string    `json:"principals"` // users, roles, groups
	Resources     []string    `json:"resources"`  // what they can access
	Actions       []string    `json:"actions"`    // read, write, execute
	Conditions    []Condition `json:"conditions,omitempty"`
	RequireMFA    bool        `json:"require_mfa"`
	RiskThreshold int         `json:"risk_threshold"` // 0-100
}

type Condition struct {
	Key      string      `json:"key"`      // "ip_address", "time", "location", "risk_score"
	Operator string      `json:"operator"` // "equals", "in", "greater_than", "less_than"
	Value    interface{} `json:"value"`
}

// ZeroTrustSession represents an active Zero Trust session
type ZeroTrustSession struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	JobID          string    `json:"job_id"`
	NodeID         string    `json:"node_id"`
	Token          string    `json:"token,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	ExpiresAt      time.Time `json:"expires_at"`
	LastActivity   time.Time `json:"last_activity"`
	NetworkSegment string    `json:"network_segment,omitempty"`
	RiskLevel      string    `json:"risk_level"`
	Status         string    `json:"status"`
}

// ZeroTrustAssessment evaluates Zero Trust posture
type ZeroTrustAssessment struct {
	ID               string           `json:"id"`
	JobID            string           `json:"job_id"`
	NodeID           string           `json:"node_id"`
	Timestamp        time.Time        `json:"timestamp"`
	IdentityScore    int              `json:"identity_score"`
	DeviceScore      int              `json:"device_score"`
	NetworkScore     int              `json:"network_score"`
	ApplicationScore int              `json:"application_score"`
	DataScore        int              `json:"data_score"`
	OverallScore     int              `json:"overall_score"`
	Recommendations  []Recommendation `json:"recommendations,omitempty"`
	CriticalIssues   []string         `json:"critical_issues,omitempty"`
	Framework        string           `json:"framework,omitempty"`
	ComplianceLevel  string           `json:"compliance_level"`
}

type Recommendation struct {
	Category    string `json:"category"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
	Action      string `json:"action"`
	Effort      string `json:"effort"`
	Impact      string `json:"impact"`
}
