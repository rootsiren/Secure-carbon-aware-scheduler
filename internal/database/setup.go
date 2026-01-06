package database

import (
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

// Config holds database configuration
type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// DefaultConfig returns default database configuration
func DefaultConfig() Config {
	return Config{
		Host:     "localhost",
		Port:     "5432",
		User:     "postgres",
		Password: "newAdmin",
		DBName:   "carbon_scheduler",
		SSLMode:  "disable",
	}
}

// Connect connects to PostgreSQL database
func Connect() (*sqlx.DB, error) {
	config := DefaultConfig()
	return ConnectWithConfig(config)
}

// ConnectWithConfig connects to PostgreSQL with custom configuration
func ConnectWithConfig(config Config) (*sqlx.DB, error) {
	log.Println("🔌 Connecting to PostgreSQL...")

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		config.Host, config.Port, config.User, config.Password, config.DBName, config.SSLMode,
	)

	db, err := sqlx.Connect("postgres", connStr)
	if err != nil {
		log.Printf("⚠️  Failed to connect to database: %v", err)
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	log.Println("✅ PostgreSQL connected successfully!")
	return db, nil
}

// CreateTables creates all necessary tables
func CreateTables(db *sqlx.DB) error {
	log.Println("📊 Creating database tables...")

	tables := []string{
		// Jobs table - with auto-incrementing ID
		`CREATE TABLE IF NOT EXISTS jobs (
			id SERIAL PRIMARY KEY,
			job_id TEXT UNIQUE GENERATED ALWAYS AS ('JOB-' || LPAD(id::text, 6, '0')) STORED,
			name TEXT NOT NULL,
			job_type TEXT DEFAULT 'batch-processing',
			industry TEXT,
			priority TEXT NOT NULL CHECK (priority IN ('critical', 'high', 'normal', 'low')),
			security_req TEXT NOT NULL CHECK (security_req IN ('critical', 'high', 'medium', 'low')),
			cpu_request REAL NOT NULL,
			memory_request REAL NOT NULL,
			duration_seconds INTEGER,
			data_residency TEXT,
			status TEXT DEFAULT 'queued' CHECK (status IN ('queued', 'scheduled', 'running', 'completed', 'failed')),
			submitted_at TIMESTAMP DEFAULT NOW(),
			scheduled_at TIMESTAMP,
			assigned_node TEXT
		)`,

		// Nodes table
		`CREATE TABLE IF NOT EXISTS nodes (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			region TEXT NOT NULL,
			security_level TEXT NOT NULL CHECK (security_level IN ('critical', 'high', 'medium', 'low')),
			available_cpu REAL NOT NULL DEFAULT 0,
			total_cpu REAL NOT NULL,
			memory REAL NOT NULL,
			latency REAL,
			current_carbon_intensity INTEGER,
			status TEXT DEFAULT 'active' CHECK (status IN ('active', 'warning', 'error', 'offline')),
			live_data BOOLEAN DEFAULT FALSE,
			last_heartbeat TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW()
		)`,

		// Schedule decisions table
		`CREATE TABLE IF NOT EXISTS schedule_decisions (
			id SERIAL PRIMARY KEY,
			job_id TEXT REFERENCES jobs(job_id),
			node_id TEXT REFERENCES nodes(id),
			region TEXT NOT NULL,
			carbon_score REAL,
			latency_score REAL,
			security_score REAL,
			resource_score REAL,
			total_score REAL,
			carbon_intensity REAL,
			carbon_savings REAL,
			message TEXT,
			decision_time TIMESTAMP DEFAULT NOW()
		)`,

		// Create indexes
		`CREATE INDEX IF NOT EXISTS idx_jobs_status ON jobs(status)`,
		`CREATE INDEX IF NOT EXISTS idx_jobs_priority ON jobs(priority)`,
		`CREATE INDEX IF NOT EXISTS idx_jobs_scheduled ON jobs(scheduled_at)`,
		`CREATE INDEX IF NOT EXISTS idx_nodes_region ON nodes(region)`,
		`CREATE INDEX IF NOT EXISTS idx_nodes_security ON nodes(security_level)`,
		`CREATE INDEX IF NOT EXISTS idx_decisions_time ON schedule_decisions(decision_time DESC)`,
	}

	for i, table := range tables {
		log.Printf("  Creating table/index %d/%d...", i+1, len(tables))
		if _, err := db.Exec(table); err != nil {
			return fmt.Errorf("failed to create table: %v", err)
		}
	}

	log.Println("✅ Database tables created successfully")
	return nil
}

// Job represents a job from the form
type Job struct {
	ID              string     `db:"job_id"`
	Name            string     `db:"name"`
	JobType         string     `db:"job_type"`
	Industry        string     `db:"industry"`
	Priority        string     `db:"priority"`
	SecurityReq     string     `db:"security_req"`
	CPURequest      float64    `db:"cpu_request"`
	MemoryRequest   float64    `db:"memory_request"`
	DurationSeconds int        `db:"duration_seconds"`
	DataResidency   string     `db:"data_residency"`
	Status          string     `db:"status"`
	SubmittedAt     time.Time  `db:"submitted_at"`
	ScheduledAt     *time.Time `db:"scheduled_at"`
	AssignedNode    string     `db:"assigned_node"`
}

// InsertJob inserts a new job with auto-generated job_id
func InsertJob(db *sqlx.DB, job *Job) error {
	query := `
		INSERT INTO jobs (
			name, job_type, industry, priority, security_req,
			cpu_request, memory_request, duration_seconds, data_residency,
			status, submitted_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10, $11
		) RETURNING job_id, id`

	// Set default status to 'queued' if not provided
	if job.Status == "" {
		job.Status = "queued"
	}

	// Set submitted time if not provided
	if job.SubmittedAt.IsZero() {
		job.SubmittedAt = time.Now()
	}

	err := db.QueryRow(query,
		job.Name, job.JobType, job.Industry, job.Priority, job.SecurityReq,
		job.CPURequest, job.MemoryRequest, job.DurationSeconds, job.DataResidency,
		job.Status, job.SubmittedAt,
	).Scan(&job.ID, &job.ID) // Return both job_id and id

	if err != nil {
		return fmt.Errorf("failed to insert job: %v", err)
	}

	log.Printf("✅ Job inserted with ID: %s", job.ID)
	return nil
}

// GetDashboardStats returns counts for the dashboard
func GetDashboardStats(db *sqlx.DB) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Get total jobs scheduled
	var totalScheduled int
	err := db.Get(&totalScheduled, `SELECT COUNT(*) FROM jobs WHERE status = 'scheduled'`)
	if err != nil {
		return nil, fmt.Errorf("failed to get scheduled jobs count: %v", err)
	}
	stats["total_jobs_scheduled"] = totalScheduled

	// Get total jobs
	var totalJobs int
	err = db.Get(&totalJobs, `SELECT COUNT(*) FROM jobs`)
	if err != nil {
		return nil, fmt.Errorf("failed to get total jobs count: %v", err)
	}
	stats["total_jobs"] = totalJobs

	// Get active nodes
	var activeNodes int
	err = db.Get(&activeNodes, `SELECT COUNT(*) FROM nodes WHERE status = 'active'`)
	if err != nil {
		return nil, fmt.Errorf("failed to get active nodes count: %v", err)
	}
	stats["active_nodes"] = activeNodes

	// Get total carbon savings
	var carbonSavings float64
	err = db.Get(&carbonSavings, `SELECT COALESCE(SUM(carbon_savings), 0) FROM schedule_decisions`)
	if err != nil {
		return nil, fmt.Errorf("failed to get carbon savings: %v", err)
	}
	stats["carbon_savings"] = carbonSavings

	// Get recent decisions (last 24 hours)
	var recentDecisions int
	err = db.Get(&recentDecisions, `SELECT COUNT(*) FROM schedule_decisions WHERE decision_time > NOW() - INTERVAL '24 hours'`)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent decisions count: %v", err)
	}
	stats["recent_decisions"] = recentDecisions

	return stats, nil
}

// ScheduleJob marks a job as scheduled and records the decision
func ScheduleJob(db *sqlx.DB, jobID, nodeID, region string, scores map[string]float64, message string) error {
	tx, err := db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// Update job status to 'scheduled'
	now := time.Now()
	_, err = tx.Exec(`
		UPDATE jobs 
		SET status = 'scheduled', assigned_node = $1, scheduled_at = $2 
		WHERE job_id = $3`,
		nodeID, now, jobID)
	if err != nil {
		return fmt.Errorf("failed to update job status: %v", err)
	}

	// Insert scheduling decision
	_, err = tx.Exec(`
		INSERT INTO schedule_decisions (
			job_id, node_id, region, 
			carbon_score, latency_score, security_score, resource_score, total_score,
			carbon_intensity, carbon_savings, message
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		jobID, nodeID, region,
		scores["carbon"], scores["latency"], scores["security"], scores["resource"], scores["total"],
		scores["carbon_intensity"], scores["carbon_savings"], message)
	if err != nil {
		return fmt.Errorf("failed to insert schedule decision: %v", err)
	}

	return tx.Commit()
}

// GetRecentDecisions gets recent scheduling decisions for dashboard
func GetRecentDecisions(db *sqlx.DB, limit int) ([]map[string]interface{}, error) {
	query := `
		SELECT 
			sd.job_id,
			j.name as job_name,
			sd.node_id,
			sd.region,
			sd.carbon_intensity,
			sd.security_score,
			sd.decision_time
		FROM schedule_decisions sd
		JOIN jobs j ON sd.job_id = j.job_id
		ORDER BY sd.decision_time DESC
		LIMIT $1`

	rows, err := db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query recent decisions: %v", err)
	}
	defer rows.Close()

	var decisions []map[string]interface{}
	for rows.Next() {
		var decision = make(map[string]interface{})
		var jobID, jobName, nodeID, region string
		var carbonIntensity, securityScore float64
		var decisionTime time.Time

		err := rows.Scan(&jobID, &jobName, &nodeID, &region, &carbonIntensity, &securityScore, &decisionTime)
		if err != nil {
			return nil, fmt.Errorf("failed to scan decision row: %v", err)
		}

		decision["job_id"] = jobID
		decision["job_name"] = jobName
		decision["node_id"] = nodeID
		decision["region"] = region
		decision["carbon_intensity"] = carbonIntensity
		decision["security_score"] = securityScore
		decision["decision_time"] = decisionTime.Format("15:04")

		decisions = append(decisions, decision)
	}

	return decisions, nil
}

// GetActiveNodes gets active nodes for dashboard
func GetActiveNodes(db *sqlx.DB) ([]map[string]interface{}, error) {
	query := `
		SELECT 
			id, name, region, 
			security_level, current_carbon_intensity,
			available_cpu, total_cpu, status
		FROM nodes 
		WHERE status = 'active'
		ORDER BY region`

	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query active nodes: %v", err)
	}
	defer rows.Close()

	var nodes []map[string]interface{}
	for rows.Next() {
		var node = make(map[string]interface{})
		var id, name, region, securityLevel, status string
		var carbonIntensity int
		var availableCPU, totalCPU float64

		err := rows.Scan(&id, &name, &region, &securityLevel, &carbonIntensity, &availableCPU, &totalCPU, &status)
		if err != nil {
			return nil, fmt.Errorf("failed to scan node row: %v", err)
		}

		node["id"] = id
		node["name"] = name
		node["region"] = region
		node["security_level"] = securityLevel
		node["carbon_intensity"] = carbonIntensity
		node["available_cpu"] = availableCPU
		node["total_cpu"] = totalCPU
		node["status"] = status

		nodes = append(nodes, node)
	}

	return nodes, nil
}

// SeedDemoData creates demo nodes and some scheduled jobs
func SeedDemoData(db *sqlx.DB) error {
	log.Println("🌱 Seeding demo data...")

	// Clear existing data (optional)
	_, _ = db.Exec("DELETE FROM schedule_decisions")
	_, _ = db.Exec("DELETE FROM jobs")
	_, _ = db.Exec("DELETE FROM nodes")

	// Seed nodes
	nodes := []struct {
		ID              string
		Name            string
		Region          string
		SecurityLevel   string
		AvailableCPU    float64
		TotalCPU        float64
		Memory          float64
		CarbonIntensity int
	}{
		{"node-us-ca-1", "California Node", "California", "high", 16.0, 32.0, 64.0, 135},
		{"node-eu-fr-1", "France Node", "France", "high", 12.0, 24.0, 48.0, 38},
		{"node-eu-de-1", "Germany Node", "Germany", "medium", 8.0, 16.0, 32.0, 180},
		{"node-asia-jp-1", "Japan Node", "Japan", "medium", 6.0, 12.0, 24.0, 360},
	}

	for _, node := range nodes {
		_, err := db.Exec(`
			INSERT INTO nodes (id, name, region, security_level, available_cpu, total_cpu, memory, current_carbon_intensity, status, live_data, last_heartbeat)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'active', true, NOW())`,
			node.ID, node.Name, node.Region, node.SecurityLevel, node.AvailableCPU, node.TotalCPU, node.Memory, node.CarbonIntensity)
		if err != nil {
			return fmt.Errorf("failed to insert node %s: %v", node.Name, err)
		}
	}

	// Seed some already scheduled jobs to show in dashboard
	priorities := []string{"critical", "high", "normal", "low"}

	for i := 1; i <= 5; i++ {
		job := &Job{
			Name:            fmt.Sprintf("Demo Job %d", i),
			JobType:         "batch-processing",
			Industry:        "research",
			Priority:        priorities[i%4],
			SecurityReq:     "medium",
			CPURequest:      2.0 + float64(i),
			MemoryRequest:   4.0 + float64(i),
			DurationSeconds: 3600,
			Status:          "scheduled",
			SubmittedAt:     time.Now().Add(-time.Duration(i) * time.Hour),
			AssignedNode:    "node-eu-fr-1",
		}

		// Insert job
		err := InsertJob(db, job)
		if err != nil {
			return fmt.Errorf("failed to insert demo job: %v", err)
		}

		// Mark as scheduled immediately
		now := time.Now().Add(-time.Duration(i) * time.Hour)
		_, err = db.Exec(`UPDATE jobs SET status = 'scheduled', scheduled_at = $1 WHERE job_id = $2`, now, job.ID)
		if err != nil {
			return fmt.Errorf("failed to update demo job status: %v", err)
		}

		// Add schedule decision
		scores := map[string]float64{
			"carbon":           0.8,
			"latency":          0.7,
			"security":         0.9,
			"resource":         0.6,
			"total":            0.75,
			"carbon_intensity": 38.0,
			"carbon_savings":   512.0,
		}

		err = ScheduleJob(db, job.ID, "node-eu-fr-1", "France", scores, "Demo scheduling decision")
		if err != nil {
			return fmt.Errorf("failed to schedule demo job: %v", err)
		}
	}

	log.Println("✅ Demo data seeded successfully")
	return nil
}
