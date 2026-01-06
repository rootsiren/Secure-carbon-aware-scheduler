package security

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"secure_carbon_aware_scheduler/internal/models"
)

type AuditEntry struct {
	ID        string                 `json:"id"`
	Timestamp time.Time              `json:"timestamp"`
	User      string                 `json:"user"`
	Action    string                 `json:"action"`
	Resource  string                 `json:"resource"`
	IPAddress string                 `json:"ip_address"`
	Status    string                 `json:"status"`
	Details   map[string]interface{} `json:"details"`
	JobID     string                 `json:"job_id,omitempty"`
	NodeID    string                 `json:"node_id,omitempty"`
	Region    string                 `json:"region,omitempty"`
}

type AuditLogger struct {
	mu   sync.RWMutex
	logs []AuditEntry
	max  int
}

type AuditLog struct {
	ID            int          `db:"id" json:"id"`
	Timestamp     time.Time    `db:"timestamp" json:"timestamp"`
	LogType       string       `db:"log_type" json:"log_type"`     // security, job, scheduling, system
	EventType     string       `db:"event_type" json:"event_type"` // job_submitted, job_scheduled, security_check, etc.
	UserName      string       `db:"user_name" json:"user_name"`
	ServiceName   string       `db:"service_name" json:"service_name"`
	Action        string       `db:"action" json:"action"`
	ResourceType  string       `db:"resource_type" json:"resource_type"`
	ResourceID    string       `db:"resource_id" json:"resource_id"`
	ResourceName  string       `db:"resource_name" json:"resource_name"`
	IPAddress     string       `db:"ip_address" json:"ip_address"`
	Status        string       `db:"status" json:"status"`
	Details       AuditDetails `db:"details" json:"details"`
	CarbonImpact  float64      `db:"carbon_impact" json:"carbon_impact,omitempty"`
	SecurityLevel string       `db:"security_level" json:"security_level,omitempty"`
	Region        string       `db:"region" json:"region,omitempty"`
	NodeID        string       `db:"node_id" json:"node_id,omitempty"`
	JobID         string       `db:"job_id" json:"job_id,omitempty"`
	CreatedAt     time.Time    `db:"created_at" json:"created_at"`
}

// AuditDetails contains detailed information
type AuditDetails struct {
	JobID           string   `json:"job_id,omitempty"`
	JobName         string   `json:"job_name,omitempty"`
	Priority        string   `json:"priority,omitempty"`
	Security        string   `json:"security,omitempty"`
	Region          string   `json:"region,omitempty"`
	AssignedNode    string   `json:"assigned_node,omitempty"`
	CarbonIntensity float64  `json:"carbon_intensity,omitempty"`
	CarbonSavings   float64  `json:"carbon_savings,omitempty"`
	DecisionFactors string   `json:"decision_factors,omitempty"`
	Error           string   `json:"error,omitempty"`
	Compliance      []string `json:"compliance,omitempty"`
	Industry        string   `json:"industry,omitempty"`
	Duration        string   `json:"duration,omitempty"`
	CPURequest      float64  `json:"cpu_request,omitempty"`
	MemoryRequest   float64  `json:"memory_request,omitempty"`
	Latency         float64  `json:"latency,omitempty"`
	Cost            float64  `json:"cost,omitempty"`
	Performance     float64  `json:"performance,omitempty"`
	Message         string   `json:"message,omitempty"`
}

// Value and Scan methods for JSONB
func (a AuditDetails) Value() (driver.Value, error) {
	return json.Marshal(a)
}

func (a *AuditDetails) Scan(value interface{}) error {
	b, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(b, a)
}

// CreateAuditRequest for creating new audit logs
type CreateAuditRequest struct {
	LogType       string       `json:"log_type"`
	EventType     string       `json:"event_type"`
	UserName      string       `json:"user_name"`
	ServiceName   string       `json:"service_name"`
	Action        string       `json:"action"`
	ResourceType  string       `json:"resource_type"`
	ResourceID    string       `json:"resource_id"`
	ResourceName  string       `json:"resource_name"`
	IPAddress     string       `json:"ip_address"`
	Status        string       `json:"status"`
	Details       AuditDetails `json:"details"`
	CarbonImpact  float64      `json:"carbon_impact,omitempty"`
	SecurityLevel string       `json:"security_level,omitempty"`
	Region        string       `json:"region,omitempty"`
	NodeID        string       `json:"node_id,omitempty"`
	JobID         string       `json:"job_id,omitempty"`
}

// AuditLogResponse for API responses
type AuditLogResponse struct {
	Success bool       `json:"success"`
	Message string     `json:"message,omitempty"`
	Logs    []AuditLog `json:"logs,omitempty"`
	Total   int        `json:"total,omitempty"`
	Page    int        `json:"page,omitempty"`
	Limit   int        `json:"limit,omitempty"`
}

func NewAuditLogger() *AuditLogger {
	return &AuditLogger{
		logs: make([]AuditEntry, 0),
		max:  1000, // Keep last 1000 logs
	}
}

func (a *AuditLogger) LogSecurityCheck(job models.Job, node models.Node, result SecurityValidationResult) {
	a.mu.Lock()
	defer a.mu.Unlock()

	entry := AuditEntry{
		ID:        fmt.Sprintf("audit-%d", time.Now().UnixNano()),
		Timestamp: time.Now(),
		User:      "scheduler",
		Action:    "security_validation",
		Resource:  "job_scheduling",
		IPAddress: "127.0.0.1",
		Status:    "SUCCESS",
		Details: map[string]interface{}{
			"job_id":          job.ID,
			"job_name":        job.Name,
			"job_security":    job.SecurityReq,
			"node_id":         node.ID,
			"node_security":   node.SecurityLevel,
			"validation_type": "job_security_check",
			"valid":           result.Valid,
			"reasons":         result.Reasons,
			"encryption_ok":   result.EncryptionOK,
			"audit_ok":        result.AuditOK,
			"residency_ok":    result.DataResidencyOK,
		},
		JobID:  job.ID,
		NodeID: node.ID,
		Region: node.Region,
	}

	if !result.Valid {
		entry.Status = "FAILED"
	}

	a.logs = append(a.logs, entry)

	// Keep only last 'max' logs
	if len(a.logs) > a.max {
		a.logs = a.logs[1:]
	}
}

func (a *AuditLogger) LogAccess(user, action, resource, ip string, status bool, details map[string]interface{}) {
	a.mu.Lock()
	defer a.mu.Unlock()

	entry := AuditEntry{
		ID:        fmt.Sprintf("audit-%d", time.Now().UnixNano()),
		Timestamp: time.Now(),
		User:      user,
		Action:    action,
		Resource:  resource,
		IPAddress: ip,
		Status:    "SUCCESS",
		Details:   details,
	}

	if !status {
		entry.Status = "FAILED"
	}

	a.logs = append(a.logs, entry)

	if len(a.logs) > a.max {
		a.logs = a.logs[1:]
	}
}

func (a *AuditLogger) GetAuditLogs(limit int) []AuditEntry {
	a.mu.RLock()
	defer a.mu.RUnlock()

	if limit <= 0 || limit > len(a.logs) {
		limit = len(a.logs)
	}

	// Return most recent logs first
	result := make([]AuditEntry, limit)
	for i := 0; i < limit; i++ {
		result[i] = a.logs[len(a.logs)-1-i]
	}

	return result
}

func (a *AuditLogger) ExportAuditLogs() ([]byte, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return json.Marshal(a.logs)
}

// Add this method to the AuditLogger struct
func (a *AuditLogger) GetAuditStats() map[string]interface{} {
	a.mu.RLock()
	defer a.mu.RUnlock()

	// Count stats
	successCount := 0
	failedCount := 0
	actionTypes := make(map[string]int)
	users := make(map[string]int)

	for _, entry := range a.logs {
		if entry.Status == "SUCCESS" {
			successCount++
		} else {
			failedCount++
		}

		actionTypes[entry.Action]++
		users[entry.User]++
	}

	// Calculate percentages
	total := len(a.logs)
	successRate := 0.0
	if total > 0 {
		successRate = float64(successCount) / float64(total) * 100
	}

	// Most common action
	mostCommonAction := ""
	maxActionCount := 0
	for action, count := range actionTypes {
		if count > maxActionCount {
			maxActionCount = count
			mostCommonAction = action
		}
	}

	// Most active user
	mostActiveUser := ""
	maxUserCount := 0
	for user, count := range users {
		if count > maxUserCount {
			maxUserCount = count
			mostActiveUser = user
		}
	}

	return map[string]interface{}{
		"total_logs":         total,
		"success_count":      successCount,
		"failed_count":       failedCount,
		"success_rate":       math.Round(successRate*100) / 100,
		"most_common_action": mostCommonAction,
		"most_active_user":   mostActiveUser,
		"action_types":       len(actionTypes),
		"unique_users":       len(users),
		"logs_in_last_hour":  a.getLogsInLastHour(),
		"timestamp":          time.Now().Format(time.RFC3339),
	}
}

func (a *AuditLogger) getLogsInLastHour() int {
	a.mu.RLock()
	defer a.mu.RUnlock()

	hourAgo := time.Now().Add(-1 * time.Hour)
	count := 0

	for _, entry := range a.logs {
		if entry.Timestamp.After(hourAgo) {
			count++
		}
	}

	return count
}

// Also add an ExportAuditLogsAsCSV method if needed
func (a *AuditLogger) ExportAuditLogsAsCSV() (string, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	var csvBuilder strings.Builder
	csvBuilder.WriteString("Timestamp,User,Action,Resource,IPAddress,Status,JobID,NodeID,Region\n")

	for _, entry := range a.logs {
		csvBuilder.WriteString(fmt.Sprintf("%s,%s,%s,%s,%s,%s,%s,%s,%s\n",
			entry.Timestamp.Format(time.RFC3339),
			entry.User,
			entry.Action,
			entry.Resource,
			entry.IPAddress,
			entry.Status,
			entry.JobID,
			entry.NodeID,
			entry.Region))
	}

	return csvBuilder.String(), nil
}
