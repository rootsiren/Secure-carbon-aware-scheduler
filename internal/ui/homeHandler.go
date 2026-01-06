package ui

import (
	"fmt"
	"net/http"
)

type HomeHandler struct{}

func (h *HomeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Only GET is allowed", http.StatusMethodNotAllowed)
		return
	}

	fmt.Fprint(w, `
<!DOCTYPE html>
<html>
<head>
    <title>Secure Carbon-Aware Scheduler</title>
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { 
            font-family: 'Segoe UI', system-ui, -apple-system, sans-serif;
            background: linear-gradient(135deg, #0f172a 0%, #1e293b 100%);
            color: #f1f5f9;
            min-height: 100vh;
            padding: 20px;
        }
        .container { 
            max-width: 1200px; 
            margin: 0 auto; 
            padding: 30px;
        }
        .header { 
            text-align: center;
            margin-bottom: 50px;
            padding-bottom: 20px;
            border-bottom: 2px solid #334155;
        }
        .header h1 { 
            font-size: 3em; 
            color: #60a5fa;
            margin-bottom: 10px;
        }
        .header p { 
            font-size: 1.2em; 
            color: #94a3b8;
            max-width: 600px;
            margin: 0 auto;
        }
        
        .dashboards-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(350px, 1fr));
            gap: 25px;
            margin-bottom: 40px;
        }
        
        .dashboard-card {
            background: #1e293b;
            border-radius: 16px;
            padding: 30px;
            border: 1px solid #334155;
            transition: all 0.3s ease;
            cursor: pointer;
            text-decoration: none;
            display: block;
            color: inherit;
        }
        .dashboard-card:hover {
            transform: translateY(-5px);
            border-color: #3b82f6;
            box-shadow: 0 10px 25px rgba(0,0,0,0.2);
        }
        .dashboard-card.enterprise {
            border-left: 6px solid #10b981;
        }
        .dashboard-card.simple {
            border-left: 6px solid #8b5cf6;
        }
        .dashboard-card.ml {
            border-left: 6px solid #f59e0b;
        }
        .dashboard-card.carbon {
            border-left: 6px solid #3b82f6;
        }
        
        .dashboard-icon {
            font-size: 2.5em;
            margin-bottom: 15px;
        }
        .dashboard-title {
            font-size: 1.5em;
            font-weight: bold;
            margin-bottom: 10px;
            color: #f8fafc;
        }
        .dashboard-desc {
            color: #94a3b8;
            line-height: 1.5;
            margin-bottom: 20px;
        }
        .dashboard-features {
            font-size: 0.9em;
            color: #cbd5e1;
            list-style: none;
        }
        .dashboard-features li {
            margin-bottom: 5px;
            padding-left: 20px;
            position: relative;
        }
        .dashboard-features li:before {
            content: "✓";
            color: #10b981;
            position: absolute;
            left: 0;
        }
        
        .apis-section {
            background: #1e293b;
            border-radius: 16px;
            padding: 30px;
            margin-top: 40px;
            border: 1px solid #334155;
        }
        .apis-section h2 {
            color: #60a5fa;
            margin-bottom: 20px;
            padding-bottom: 10px;
            border-bottom: 1px solid #334155;
        }
        .api-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
            gap: 15px;
        }
        .api-endpoint {
            background: #0f172a;
            padding: 15px;
            border-radius: 8px;
            font-family: 'Courier New', monospace;
            font-size: 0.9em;
            border-left: 3px solid #3b82f6;
        }
        .api-endpoint .method {
            color: #60a5fa;
            font-weight: bold;
        }
        .api-endpoint .path {
            color: #f1f5f9;
        }
        .api-endpoint a {
            color: #60a5fa;
            text-decoration: none;
        }
        .api-endpoint a:hover {
            text-decoration: underline;
        }
        
        .status-badge {
            display: inline-block;
            padding: 4px 12px;
            border-radius: 20px;
            font-size: 0.8em;
            font-weight: bold;
            margin-top: 10px;
        }
        .status-live { background: #10b981; color: white; }
        .status-beta { background: #f59e0b; color: black; }
        
        @media (max-width: 768px) {
            .container { padding: 15px; }
            .header h1 { font-size: 2em; }
            .dashboards-grid { grid-template-columns: 1fr; }
        }
    </style>
</head>
<body>
    <div class="container">
        <!-- Header -->
        <div class="header">
            <h1>🌍 Carbon-Aware Scheduler</h1>
            <p>Real-time job scheduling with ML-powered carbon optimization</p>
            <div style="margin-top: 20px;">
                <span class="status-badge status-live">🚀 LIVE</span>
                <span class="status-badge status-beta">🤖 ML ENABLED</span>
            </div>
        </div>
        
        <!-- Dashboards Grid -->
        <div class="dashboards-grid">
            <a href="/enterprise-dashboard" class="dashboard-card enterprise">
                <div class="dashboard-icon">🚀</div>
                <div class="dashboard-title">Enterprise Dashboard</div>
                <div class="dashboard-desc">Full-featured dashboard with interactive maps, real-time monitoring, job submission, and priority configuration.</div>
                <ul class="dashboard-features">
                    <li>Interactive carbon intensity maps</li>
                    <li>Real-time job scheduling</li>
                    <li>Priority configuration</li>
                    <li>Advanced analytics</li>
                </ul>
            </a>
            
            <a href="/scheduler-dashboard" class="dashboard-card simple">
                <div class="dashboard-icon">📊</div>
                <div class="dashboard-title">Simple Dashboard</div>
                <div class="dashboard-desc">Basic monitoring interface with essential metrics and real-time updates.</div>
                <ul class="dashboard-features">
                    <li>Real-time stats</li>
                    <li>Job queue monitoring</li>
                    <li>Node status</li>
                    <li>Quick overview</li>
                </ul>
            </a>
            
            <a href="/ml-dashboard" class="dashboard-card ml">
                <div class="dashboard-icon">🤖</div>
                <div class="dashboard-title">ML Training Dashboard</div>
                <div class="dashboard-desc">Monitor ML model training, predictions, and performance metrics.</div>
                <ul class="dashboard-features">
                    <li>Model training status</li>
                    <li>Prediction accuracy</li>
                    <li>Region-wise forecasts</li>
                    <li>Performance metrics</li>
                </ul>
            </a>
            
            <a href="/dashboard" class="dashboard-card carbon">
                <div class="dashboard-icon">📈</div>
                <div class="dashboard-title">Carbon Dashboard</div>
                <div class="dashboard-desc">Monitor carbon intensity across regions with live and predicted data.</div>
                <ul class="dashboard-features">
                    <li>Live carbon intensity</li>
                    <li>ML predictions</li>
                    <li>Region comparisons</li>
                    <li>Historical trends</li>
                </ul>
            </a>
        </div>
        
        <!-- API Endpoints -->
        <div class="apis-section">
            <h2>🛠️ API Endpoints</h2>
            <div class="api-grid">
                <div class="api-endpoint">
                    <span class="method">GET</span> <span class="path"><a href="/api/scheduler/stats">/api/scheduler/stats</a></span><br>
                    <small>Scheduler statistics and metrics</small>
                </div>
                <div class="api-endpoint">
                    <span class="method">GET</span> <span class="path"><a href="/api/scheduler/queues">/api/scheduler/queues</a></span><br>
                    <small>Job queue status by priority</small>
                </div>
                <div class="api-endpoint">
                    <span class="method">GET</span> <span class="path"><a href="/api/scheduler/decisions">/api/scheduler/decisions</a></span><br>
                    <small>Recent scheduling decisions</small>
                </div>
                <div class="api-endpoint">
                    <span class="method">GET</span> <span class="path"><a href="/api/scheduler/nodes">/api/scheduler/nodes</a></span><br>
                    <small>All available compute nodes</small>
                </div>
                <div class="api-endpoint">
                    <span class="method">GET</span> <span class="path"><a href="/api/scheduler/assignments">/api/scheduler/assignments</a></span><br>
                    <small>Current job assignments</small>
                </div>
                <div class="api-endpoint">
                    <span class="method">GET</span> <span class="path"><a href="/api/scheduler/scoring">/api/scheduler/scoring</a></span><br>
                    <small>Node scoring breakdown</small>
                </div>
                <div class="api-endpoint">
                    <span class="method">POST</span> <span class="path"><a href="/api/schedule">/api/schedule</a></span><br>
                    <small>Submit a new job for scheduling</small>
                </div>
                <div class="api-endpoint">
                    <span class="method">GET</span> <span class="path"><a href="/api/nodes">/api/nodes</a></span><br>
                    <small>List all compute nodes</small>
                </div>
                <div class="api-endpoint">
                    <span class="method">GET</span> <span class="path"><a href="/api/carbon/current?region=California">/api/carbon/current</a></span><br>
                    <small>Current carbon intensity by region</small>
                </div>
                <div class="api-endpoint">
                    <span class="method">GET</span> <span class="path"><a href="/api/ml/predict/24h?country=Germany">/api/ml/predict/24h</a></span><br>
                    <small>24-hour ML predictions</small>
                </div>
            </div>
        </div>
        
        <!-- Footer -->
        <div style="text-align: center; margin-top: 50px; color: #94a3b8; font-size: 0.9em;">
            <p>🌱 Secure Carbon-Aware Scheduler | Real-time ML Optimization | API Status: <span style="color: #10b981;">●</span> Active</p>
            <p><small>Server running on port 8080 | Auto-refresh every 30 seconds</small></p>
        </div>
    </div>
    
    <script>
        // Simple page load animation
        document.addEventListener('DOMContentLoaded', function() {
            const cards = document.querySelectorAll('.dashboard-card');
            cards.forEach((card, index) => {
                card.style.opacity = '0';
                card.style.transform = 'translateY(20px)';
                
                setTimeout(() => {
                    card.style.transition = 'opacity 0.5s ease, transform 0.5s ease';
                    card.style.opacity = '1';
                    card.style.transform = 'translateY(0)';
                }, index * 100);
            });
        });
    </script>
</body>
</html>`)
}
