package security

import (
	"math"
	"sync"
	"time"

	"secure_carbon_aware_scheduler/internal/models"
)

// SimpleSecurityScoreCalculator calculates security scores without repository dependencies
type SimpleSecurityScoreCalculator struct {
	mu     sync.RWMutex
	scores map[string]float64
}

// NewSimpleSecurityScoreCalculator creates a new simple score calculator
func NewSimpleSecurityScoreCalculator() *SimpleSecurityScoreCalculator {
	return &SimpleSecurityScoreCalculator{
		scores: make(map[string]float64),
	}
}

// CalculateSecurityScore calculates security score from jobs and nodes
func (s *SimpleSecurityScoreCalculator) CalculateSecurityScore(jobs []models.Job, nodes []models.Node) models.SecurityScore {
	s.mu.Lock()
	defer s.mu.Unlock()

	components := make(map[string]models.Component)

	// 1. Calculate job compliance score
	jobScore := s.calculateJobScore(jobs)
	components["job_security"] = models.Component{
		Score:       jobScore,
		Weight:      0.35,
		Description: "Job security requirements and compliance",
	}

	// 2. Calculate node security score
	nodeScore := s.calculateNodeScore(nodes)
	components["node_security"] = models.Component{
		Score:       nodeScore,
		Weight:      0.35,
		Description: "Node security features and certifications",
	}

	// 3. Calculate overall compliance score
	complianceScore := s.calculateComplianceScore(jobs, nodes)
	components["compliance"] = models.Component{
		Score:       complianceScore,
		Weight:      0.20,
		Description: "Overall security compliance",
	}

	// 4. Calculate data protection score
	dataScore := s.calculateDataProtectionScore(jobs, nodes)
	components["data_protection"] = models.Component{
		Score:       dataScore,
		Weight:      0.10,
		Description: "Data protection and encryption",
	}

	// Calculate weighted overall score
	overallScore := 0.0
	for _, component := range components {
		overallScore += component.Score * component.Weight
	}

	// Add bonuses for good configurations
	bonus := s.calculateBonuses(jobs, nodes)
	overallScore = math.Min(overallScore+bonus, 100)

	// Generate recommendations
	recommendations := s.generateRecommendations(components, overallScore)

	// Get previous score for trend
	previousScore, hasPrevious := s.scores["overall"]
	trend := "stable"
	if hasPrevious {
		if overallScore > previousScore+1 {
			trend = "improving"
		} else if overallScore < previousScore-1 {
			trend = "declining"
		}
	}

	// Update cache
	s.scores["overall"] = overallScore

	return models.SecurityScore{
		OverallScore:    math.Round(overallScore*10) / 10, // Round to 1 decimal
		Components:      components,
		Recommendations: recommendations,
		LastCalculated:  time.Now(),
		Trend:           trend,
		Grade:           s.getGrade(overallScore),
		AlertLevel:      s.getAlertLevel(overallScore),
		Details: map[string]interface{}{
			"total_jobs":           len(jobs),
			"total_nodes":          len(nodes),
			"high_security_jobs":   s.countHighSecurityJobs(jobs),
			"certified_nodes":      s.countCertifiedNodes(nodes),
			"compliance_standards": s.getActiveComplianceStandards(jobs),
		},
	}
}

func (s *SimpleSecurityScoreCalculator) calculateJobScore(jobs []models.Job) float64 {
	if len(jobs) == 0 {
		return 85.0
	}

	score := 70.0 // Base score

	// Check job security levels
	highSecJobs := 0
	hasCompliance := 0
	for _, job := range jobs {
		if job.SecurityReq == "critical" || job.SecurityReq == "high" {
			highSecJobs++
		}
		if len(job.Compliance) > 0 {
			hasCompliance++
		}
		if job.DataSensitivity != "" && job.DataSensitivity != "none" {
			score += 2 // Bonus for specifying data sensitivity
		}
		if job.DataResidency != "" {
			score += 2 // Bonus for specifying data residency
		}
	}

	// Add points for high security jobs
	score += math.Min(float64(highSecJobs)*3, 15)

	// Add points for compliance requirements
	complianceRate := float64(hasCompliance) / float64(len(jobs))
	score += complianceRate * 10

	return math.Min(score, 100)
}

func (s *SimpleSecurityScoreCalculator) calculateNodeScore(nodes []models.Node) float64 {
	if len(nodes) == 0 {
		return 80.0
	}

	totalScore := 0.0
	for _, node := range nodes {
		nodeScore := 70.0

		// Add points based on security level
		switch node.SecurityLevel {
		case "critical":
			nodeScore += 20
		case "high":
			nodeScore += 15
		case "medium":
			nodeScore += 5
		case "low":
			nodeScore -= 10
		}

		// Add points for certifications
		nodeScore += float64(len(node.Certifications)) * 3

		// Add points for security features
		features := node.GetSecurityFeatures()
		if features.EncryptionAtRest {
			nodeScore += 5
		}
		if features.EncryptionInTransit {
			nodeScore += 5
		}
		if features.NetworkIsolation {
			nodeScore += 5
		}
		if features.AuditLogging {
			nodeScore += 5
		}
		if features.FIPS1402Compliant {
			nodeScore += 10
		}

		nodeScore = math.Min(nodeScore, 100)
		totalScore += nodeScore
	}

	return totalScore / float64(len(nodes))
}

func (s *SimpleSecurityScoreCalculator) calculateComplianceScore(jobs []models.Job, nodes []models.Node) float64 {
	if len(jobs) == 0 || len(nodes) == 0 {
		return 90.0
	}

	// Check if jobs' compliance requirements can be met by nodes
	compatibleJobs := 0
	for _, job := range jobs {
		requiredCompliance := job.GetRequiredCompliance()
		if len(requiredCompliance) == 0 {
			compatibleJobs++
			continue
		}

		// Check if any node can meet compliance
		for _, node := range nodes {
			if node.MeetsCompliance(requiredCompliance) {
				compatibleJobs++
				break
			}
		}
	}

	compatibilityRate := float64(compatibleJobs) / float64(len(jobs))
	return compatibilityRate * 100
}

func (s *SimpleSecurityScoreCalculator) calculateDataProtectionScore(jobs []models.Job, nodes []models.Node) float64 {
	if len(jobs) == 0 {
		return 85.0
	}

	score := 70.0
	sensitiveJobs := 0
	protectedJobs := 0

	for _, job := range jobs {
		if job.DataSensitivity != "" && job.DataSensitivity != "none" {
			sensitiveJobs++

			// Check if any node can protect this data
			for _, node := range nodes {
				features := node.GetSecurityFeatures()
				if job.DataSensitivity == "PHI" || job.DataSensitivity == "financial" {
					if features.EncryptionAtRest && features.EncryptionInTransit {
						protectedJobs++
						break
					}
				} else if job.DataSensitivity == "PII" {
					if features.EncryptionInTransit {
						protectedJobs++
						break
					}
				}
			}
		}
	}

	if sensitiveJobs > 0 {
		protectionRate := float64(protectedJobs) / float64(sensitiveJobs)
		score += protectionRate * 30
	}

	return math.Min(score, 100)
}

func (s *SimpleSecurityScoreCalculator) calculateBonuses(jobs []models.Job, nodes []models.Node) float64 {
	bonus := 0.0

	// Bonus for multiple high-security nodes
	highSecNodes := 0
	for _, node := range nodes {
		if node.SecurityLevel == "high" || node.SecurityLevel == "critical" {
			highSecNodes++
		}
	}
	if highSecNodes >= 3 {
		bonus += 5
	}

	// Bonus for industry diversity
	industries := make(map[string]bool)
	for _, job := range jobs {
		if job.Industry != "" {
			industries[job.Industry] = true
		}
	}
	if len(industries) >= 3 {
		bonus += 3
	}

	// Bonus for nodes with industry support
	nodesWithIndustrySupport := 0
	for _, node := range nodes {
		if len(node.IndustrySupport) > 0 {
			nodesWithIndustrySupport++
		}
	}
	if nodesWithIndustrySupport >= 2 {
		bonus += 2
	}

	return bonus
}

func (s *SimpleSecurityScoreCalculator) generateRecommendations(components map[string]models.Component, overallScore float64) []string {
	recommendations := []string{}

	// Check each component
	for name, component := range components {
		if component.Score < 75 {
			switch name {
			case "job_security":
				recommendations = append(recommendations, "Specify security requirements for more jobs")
			case "node_security":
				recommendations = append(recommendations, "Add security certifications to nodes")
			case "compliance":
				recommendations = append(recommendations, "Ensure nodes meet job compliance requirements")
			case "data_protection":
				recommendations = append(recommendations, "Improve data protection for sensitive jobs")
			}
		}
	}

	if overallScore < 80 {
		recommendations = append(recommendations, "Consider adding more high-security nodes")
	}

	if len(recommendations) == 0 {
		recommendations = append(recommendations, "Security posture is good. Maintain current practices.")
	}

	return recommendations
}

func (s *SimpleSecurityScoreCalculator) getGrade(score float64) string {
	switch {
	case score >= 95:
		return "A+"
	case score >= 90:
		return "A"
	case score >= 85:
		return "B+"
	case score >= 80:
		return "B"
	case score >= 75:
		return "C+"
	case score >= 70:
		return "C"
	case score >= 65:
		return "D"
	default:
		return "F"
	}
}

func (s *SimpleSecurityScoreCalculator) getAlertLevel(score float64) string {
	if score < 70 {
		return "high"
	} else if score < 80 {
		return "medium"
	}
	return "low"
}

func (s *SimpleSecurityScoreCalculator) countHighSecurityJobs(jobs []models.Job) int {
	count := 0
	for _, job := range jobs {
		if job.SecurityReq == "critical" || job.SecurityReq == "high" {
			count++
		}
	}
	return count
}

func (s *SimpleSecurityScoreCalculator) countCertifiedNodes(nodes []models.Node) int {
	count := 0
	for _, node := range nodes {
		if len(node.Certifications) > 0 {
			count++
		}
	}
	return count
}

func (s *SimpleSecurityScoreCalculator) getActiveComplianceStandards(jobs []models.Job) []string {
	standards := make(map[string]bool)
	for _, job := range jobs {
		for _, standard := range job.GetRequiredCompliance() {
			standards[standard] = true
		}
	}

	result := make([]string, 0, len(standards))
	for standard := range standards {
		result = append(result, standard)
	}
	return result
}
