package ui

import (
	"net/http"
)

type SchedulerDashboardHandler struct{}

func (h *SchedulerDashboardHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	html := `<!DOCTYPE html>
<html>
<head>
    <title>Carbon-Aware Scheduler Dashboard</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background: #f5f7fa; color: #333; line-height: 1.6; }
        
        .container { max-width: 1400px; margin: 0 auto; padding: 20px; }
        
        .header { 
            background: linear(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 30px;
            border-radius: 12px;
            margin-bottom: 30px;
            box-shadow: 0 4px 15px rgba(0,0,0,0.1);
        }
        
        .header h1 { font-size: 2.5em; margin-bottom: 10px; }
        .header p { font-size: 1.2em; opacity: 0.9; }
        
        .refresh-btn {
            background: rgba(255,255,255,0.2);
            border: 2px solid rgba(255,255,255,0.3);
            color: white;
            padding: 12px 24px;
            border-radius: 8px;
            cursor: pointer;
            font-size: 1em;
            margin: 10px 10px 0 0;
            transition: all 0.3s ease;
        }
        
        .refresh-btn:hover {
            background: rgba(255,255,255,0.3);
            transform: translateY(-2px);
        }
        
        .stats-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
            gap: 20px;
            margin-bottom: 30px;
        }
        
        .stat-card {
            background: white;
            padding: 25px;
            border-radius: 12px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.08);
            text-align: center;
            border-left: 5px solid #667eea;
        }
        
        .stat-card.success { border-left-color: #28a745; }
        .stat-card.warning { border-left-color: #ffc107; }
        
        .stat-value {
            font-size: 2.5em;
            font-weight: bold;
            margin: 10px 0;
            color: #667eea;
        }
        
        .carbon-savings { color: #28a745; }
        
        .grid-3col {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(350px, 1fr));
            gap: 20px;
            margin-bottom: 30px;
        }
        
        .card {
            background: white;
            border-radius: 12px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.08);
            overflow: hidden;
        }
        
        .card-header {
            background: #f8f9fa;
            padding: 20px;
            border-bottom: 1px solid #e9ecef;
        }
        
        .card-header h3 {
            color: #495057;
            font-size: 1.3em;
        }
        
        .log-entry {
            padding: 15px 20px;
            border-bottom: 1px solid #f1f3f4;
            transition: background 0.2s ease;
        }
        
        .log-entry:hover { background: #f8f9fa; }
        
        .log-entry:last-child { border-bottom: none; }
        
        table {
            width: 100%;
            border-collapse: collapse;
        }
        
        th, td {
            padding: 12px 15px;
            text-align: left;
            border-bottom: 1px solid #e9ecef;
        }
        
        th {
            background: #f8f9fa;
            font-weight: 600;
            color: #495057;
        }
        
        .badge {
            padding: 4px 8px;
            border-radius: 4px;
            font-size: 0.8em;
            font-weight: bold;
            margin-left: 8px;
        }
        
        .badge.critical { background: #dc3545; color: white; }
        .badge.normal { background: #007bff; color: white; }
        .badge.low { background: #6c757d; color: white; }
        .badge.high { background: #28a745; color: white; }
        .badge.medium { background: #ffc107; color: #212529; }
        
        .carbon-good { color: #28a745; font-weight: bold; }
        .carbon-moderate { color: #ffc107; font-weight: bold; }
        .carbon-high { color: #dc3545; font-weight: bold; }
        
        .node-status {
            display: inline-block;
            width: 8px;
            height: 8px;
            border-radius: 50%;
            margin-right: 8px;
        }
        
        .status-online { background: #28a745; }
        .status-offline { background: #dc3545; }
        
        .score-bar {
            width: 60px;
            height: 8px;
            background: #e9ecef;
            border-radius: 4px;
            display: inline-block;
            margin-right: 8px;
            vertical-align: middle;
        }
        
        .score-fill {
            height: 100%;
            background: #28a745;
            border-radius: 4px;
            transition: width 0.3s ease;
        }
        
        .loading {
            padding: 20px;
            text-align: center;
            color: #6c757d;
            font-style: italic;
        }
        
        .error { 
            color: #dc3545; 
            padding: 10px; 
            background: #f8d7da; 
            border-radius: 4px; 
            margin: 5px 0;
            font-family: monospace;
            font-size: 0.9em;
        }
        
        .api-status {
            position: fixed;
            top: 10px;
            right: 10px;
            background: white;
            padding: 10px;
            border-radius: 5px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
            font-size: 0.8em;
            z-index: 1000;
        }
        
        .status-good { color: #28a745; }
        .status-bad { color: #dc3545; }
    </style>
</head>
<body>
    <div id="apiStatus" class="api-status">Checking API...</div>

    <div class="container">
        <!-- Header -->
        <div class="header">
            <h1>🌱 Carbon-Aware Scheduler Dashboard</h1>
            <p>Real-time job scheduling with carbon optimization</p>
            <button class="refresh-btn" onclick="loadData()">🔄 Refresh Data</button>
            <button class="refresh-btn" onclick="testAllAPIs()" style="background: #6c757d;">🧪 Test APIs</button>
        </div>

        <!-- Statistics -->
        <div class="stats-grid">
            <div class="stat-card">
                <div>Total Jobs Scheduled</div>
                <div class="stat-value" id="totalJobs">0</div>
            </div>
            <div class="stat-card success">
                <div>Carbon Savings</div>
                <div class="stat-value carbon-savings" id="totalSavings">0g</div>
                <div>CO₂ Saved</div>
            </div>
            <div class="stat-card">
                <div>Active Nodes</div>
                <div class="stat-value" id="activeNodes">0</div>
            </div>
            <div class="stat-card warning">
                <div>Queue Status</div>
                <div class="stat-value" id="queueStats">0</div>
            </div>
        </div>

        <div class="grid-3col">
            <!-- Job Queue -->
            <div class="card">
                <div class="card-header">
                    <h3>📋 Job Queues</h3>
                </div>
                <div id="jobQueues">
                    <div class="loading">Loading queue status...</div>
                </div>
            </div>

            <!-- Recent Decisions -->
            <div class="card">
                <div class="card-header">
                    <h3>⚡ Recent Scheduling Decisions</h3>
                </div>
                <div id="recentDecisions">
                    <div class="loading">Loading decisions...</div>
                </div>
            </div>

            <!-- Node Status -->
            <div class="card">
                <div class="card-header">
                    <h3>🖥️ Node Status</h3>
                </div>
                <div id="nodeStatus">
                    <div class="loading">Loading node status...</div>
                </div>
            </div>
        </div>

        <!-- Job Assignments -->
        <div class="card">
            <div class="card-header">
                <h3>📊 Job Assignments</h3>
            </div>
            <div style="overflow-x: auto;">
                <table id="assignmentsTable">
                    <thead>
                        <tr>
                            <th>Job Name</th>
                            <th>Node</th>
                            <th>Region</th>
                            <th>Carbon Intensity</th>
                            <th>Savings</th>
                            <th>Priority</th>
                            <th>Security</th>
                            <th>Time</th>
                        </tr>
                    </thead>
                    <tbody id="assignmentsBody">
                        <tr><td colspan="8" class="loading">Loading assignments...</td></tr>
                    </tbody>
                </table>
            </div>
        </div>

        <!-- Node Scoring -->
        <div class="card">
            <div class="card-header">
                <h3>🎯 Node Scoring Breakdown</h3>
            </div>
            <div style="overflow-x: auto;">
                <table id="scoringTable">
                    <thead>
                        <tr>
                            <th>Node</th>
                            <th>Region</th>
                            <th>Carbon Score</th>
                            <th>Latency Score</th>
                            <th>Security Score</th>
                            <th>Total Score</th>
                            <th>Carbon (gCO₂/kWh)</th>
                        </tr>
                    </thead>
                    <tbody id="scoringBody">
                        <tr><td colspan="7" class="loading">Loading scoring data...</td></tr>
                    </tbody>
                </table>
            </div>
        </div>
    </div>

   
    <script>
        let apiStatus = {
            stats: false,
            queues: false,
            decisions: false,
            nodes: false,
            assignments: false,
            scoring: false
        };

        // Load all data on page load
        document.addEventListener('DOMContentLoaded', function() {
            testAllAPIs();
            loadData();
        });

        async function testAllAPIs() {
            console.log('Testing all APIs...');
            
            apiStatus.stats = await testAPI('/api/scheduler/stats');
            apiStatus.queues = await testAPI('/api/scheduler/queues');
            apiStatus.decisions = await testAPI('/api/scheduler/decisions');
            apiStatus.nodes = await testAPI('/api/scheduler/nodes');
            apiStatus.assignments = await testAPI('/api/scheduler/assignments');
            apiStatus.scoring = await testAPI('/api/scheduler/scoring');
            
            updateAPIStatus();
        }

        async function testAPI(endpoint) {
            try {
                const response = await fetch(endpoint);
                if (!response.ok) {
                    throw new Error('HTTP ' + response.status);
                }
                const data = await response.json();
                console.log('✅', endpoint, 'OK', data);
                return true;
            } catch (error) {
                console.error('❌', endpoint, 'FAILED:', error.message);
                return false;
            }
        }

        function updateAPIStatus() {
            const statusEl = document.getElementById('apiStatus');
            const workingAPIs = Object.values(apiStatus).filter(status => status).length;
            const totalAPIs = Object.keys(apiStatus).length;
            
            if (workingAPIs === totalAPIs) {
                statusEl.innerHTML = '✅ All APIs working';
                statusEl.className = 'api-status status-good';
            } else {
                statusEl.innerHTML = '❌ ' + workingAPIs + '/' + totalAPIs + ' APIs working';
                statusEl.className = 'api-status status-bad';
            }
        }

        async function loadData() {
            console.log('Loading data...');
            await loadStats();
            await loadQueues();
            await loadDecisions();
            await loadNodes();
            await loadAssignments();
            await loadScoring();
        }

        async function loadStats() {
            try {
                const response = await fetch('/api/scheduler/stats');
                if (!response.ok) throw new Error('HTTP ' + response.status);
                const data = await response.json();
                
                document.getElementById('totalJobs').textContent = data.totalJobs || 0;
                document.getElementById('totalSavings').textContent = 
                    Math.round(data.totalSavings || 0) + 'g';
                document.getElementById('activeNodes').textContent = data.activeNodes || 0;
                document.getElementById('queueStats').textContent = 
                    (data.queuedJobs || 0) + ' jobs waiting';
                    
                console.log('✅ Stats loaded:', data);
            } catch (error) {
                console.error('❌ Error loading stats:', error);
                document.getElementById('totalJobs').textContent = 'Error';
            }
        }

        async function loadQueues() {
            try {
                const response = await fetch('/api/scheduler/queues');
                if (!response.ok) throw new Error('HTTP ' + response.status);
                const data = await response.json();
                
                const queuesHtml = 
                    '<div class="log-entry">' +
                        '<strong>Critical:</strong> ' + (data.critical || 0) + ' jobs' +
                        '<span class="badge critical">HIGH PRIORITY</span>' +
                    '</div>' +
                    '<div class="log-entry">' +
                        '<strong>Normal:</strong> ' + (data.normal || 0) + ' jobs' +
                        '<span class="badge normal">MEDIUM PRIORITY</span>' +
                    '</div>' +
                    '<div class="log-entry">' +
                        '<strong>Low:</strong> ' + (data.low || 0) + ' jobs' +
                        '<span class="badge low">LOW PRIORITY</span>' +
                    '</div>';
                
                document.getElementById('jobQueues').innerHTML = queuesHtml;
                console.log('✅ Queues loaded:', data);
            } catch (error) {
                console.error('❌ Error loading queues:', error);
                document.getElementById('jobQueues').innerHTML = 
                    '<div class="error">Failed to load queues: ' + error.message + '</div>';
            }
        }

        async function loadDecisions() {
            try {
                const response = await fetch('/api/scheduler/decisions');
                if (!response.ok) throw new Error('HTTP ' + response.status);
                const data = await response.json();
                
                let decisionsHtml = '';
                if (data && data.length > 0) {
                    data.slice(0, 5).forEach(decision => {
                        const time = new Date(decision.ScheduledAt || decision.timestamp).toLocaleTimeString();
                        const carbonIntensity = decision.CarbonIntensity || decision.carbon_intensity || 0;
                        const carbonClass = carbonIntensity < 200 ? 'carbon-good' : 
                                          carbonIntensity < 400 ? 'carbon-moderate' : 'carbon-high';
                        
                        decisionsHtml += 
                            '<div class="log-entry">' +
                                '<strong>' + (decision.JobName || decision.job_name || 'Unknown') + '</strong> → ' + (decision.NodeName || decision.node_name || 'Unknown') +
                                '<br>' +
                                '<small>Score: ' + (decision.TotalScore ? decision.TotalScore.toFixed(2) : '0.00') + ' | ' +
                                'Carbon: <span class="' + carbonClass + '">' + Math.round(carbonIntensity) + 'g</span> | ' +
                                time + '</small>' +
                            '</div>';
                    });
                } else {
                    decisionsHtml = '<div class="log-entry">No recent decisions</div>';
                }
                
                document.getElementById('recentDecisions').innerHTML = decisionsHtml;
                console.log('✅ Decisions loaded:', data);
            } catch (error) {
                console.error('❌ Error loading decisions:', error);
                document.getElementById('recentDecisions').innerHTML = 
                    '<div class="error">Failed to load decisions: ' + error.message + '</div>';
            }
        }

        async function loadNodes() {
            try {
                const response = await fetch('/api/scheduler/nodes');
                if (!response.ok) throw new Error('HTTP ' + response.status);
                const data = await response.json();
                
                let nodesHtml = '';
                if (data && data.length > 0) {
                    data.forEach(node => {
                        // Use snake_case field names from your API
                        const nodeName = node.Name || node.name || 'Unknown';
                        const nodeRegion = node.Region || node.region || 'Unknown';
                        const securityLevel = node.SecurityLevel || node.security_level || 'medium';
                        const availableCPU = node.AvailableCPU || node.available_cpu || 0;
                        
                        nodesHtml += 
                            '<div class="log-entry">' +
                                '<span class="node-status status-online"></span>' +
                                '<strong>' + nodeName + '</strong> (' + nodeRegion + ')' +
                                '<br>' +
                                '<small>Security: <span class="badge ' + securityLevel + '">' + securityLevel + '</span> | ' +
                                'CPU: ' + availableCPU + ' cores</small>' +
                            '</div>';
                    });
                } else {
                    nodesHtml = '<div class="log-entry">No nodes available</div>';
                }
                
                document.getElementById('nodeStatus').innerHTML = nodesHtml;
                console.log('✅ Nodes loaded:', data);
            } catch (error) {
                console.error('❌ Error loading nodes:', error);
                document.getElementById('nodeStatus').innerHTML = 
                    '<div class="error">Failed to load nodes: ' + error.message + '</div>';
            }
        }

        async function loadAssignments() {
            try {
                const response = await fetch('/api/scheduler/assignments');
                if (!response.ok) throw new Error('HTTP ' + response.status);
                const data = await response.json();
                
                let assignmentsHtml = '';
                if (data && data.length > 0) {
                    data.forEach(assignment => {
                        // Use snake_case field names from your API
                        const time = new Date(assignment.AssignedAt || assignment.assigned_at || new Date()).toLocaleTimeString();
                        const carbonIntensity = assignment.CarbonIntensity || assignment.carbon_intensity || 0;
                        const carbonClass = carbonIntensity < 200 ? 'carbon-good' : 
                                          carbonIntensity < 400 ? 'carbon-moderate' : 'carbon-high';
                        const carbonSavings = assignment.CarbonSavings || assignment.carbon_savings || 0;
                        const priority = assignment.Priority || assignment.priority || 'normal';
                        const securityLevel = assignment.SecurityLevel || assignment.security_level || 'medium';
                        
                        assignmentsHtml += 
                            '<tr>' +
                                '<td><strong>' + (assignment.JobName || assignment.job_name || 'Unknown') + '</strong></td>' +
                                '<td>' + (assignment.NodeName || assignment.node_name || 'Unknown') + '</td>' +
                                '<td>' + (assignment.Region || assignment.region || 'Unknown') + '</td>' +
                                '<td class="' + carbonClass + '">' + Math.round(carbonIntensity) + 'g</td>' +
                                '<td class="carbon-savings">+' + Math.round(carbonSavings) + 'g</td>' +
                                '<td><span class="badge ' + priority + '">' + priority + '</span></td>' +
                                '<td><span class="badge ' + securityLevel + '">' + securityLevel + '</span></td>' +
                                '<td>' + time + '</td>' +
                            '</tr>';
                    });
                } else {
                    assignmentsHtml = '<tr><td colspan="8" class="loading">No assignments yet</td></tr>';
                }
                
                document.getElementById('assignmentsBody').innerHTML = assignmentsHtml;
                console.log('✅ Assignments loaded:', data);
            } catch (error) {
                console.error('❌ Error loading assignments:', error);
                document.getElementById('assignmentsBody').innerHTML = 
                    '<tr><td colspan="8" class="error">Failed to load assignments: ' + error.message + '</td></tr>';
            }
        }

        async function loadScoring() {
            try {
                const response = await fetch('/api/scheduler/scoring?priority=normal&security=medium&cpu=2');
                if (!response.ok) throw new Error('HTTP ' + response.status);
                const data = await response.json();
                
                let scoringHtml = '';
                if (data && data.length > 0) {
                    data.forEach(score => {
                        const carbonIntensity = score.CarbonIntensity || score.carbon_intensity || 0;
                        const carbonClass = carbonIntensity < 200 ? 'carbon-good' : 
                                          carbonIntensity < 400 ? 'carbon-moderate' : 'carbon-high';
                        
                        scoringHtml += 
                            '<tr>' +
                                '<td><strong>' + (score.NodeName || score.node_name || 'Unknown') + '</strong></td>' +
                                '<td>' + (score.Region || score.region || 'Unknown') + '</td>' +
                                '<td>' +
                                    '<div class="score-bar">' +
                                        '<div class="score-fill" style="width: ' + ((score.CarbonScore || 0) * 100) + '%"></div>' +
                                    '</div>' +
                                    (score.CarbonScore || 0).toFixed(2) +
                                '</td>' +
                                '<td>' +
                                    '<div class="score-bar">' +
                                        '<div class="score-fill" style="width: ' + ((score.LatencyScore || 0) * 100) + '%"></div>' +
                                    '</div>' +
                                    (score.LatencyScore || 0).toFixed(2) +
                                '</td>' +
                                '<td>' +
                                    '<div class="score-bar">' +
                                        '<div class="score-fill" style="width: ' + ((score.SecurityScore || 0) * 100) + '%"></div>' +
                                    '</div>' +
                                    (score.SecurityScore || 0).toFixed(2) +
                                '</td>' +
                                '<td><strong>' + (score.TotalScore || 0).toFixed(2) + '</strong></td>' +
                                '<td class="' + carbonClass + '">' +
                                    Math.round(carbonIntensity) + 'g' +
                                '</td>' +
                            '</tr>';
                    });
                } else {
                    scoringHtml = '<tr><td colspan="7" class="loading">No scoring data available</td></tr>';
                }
                
                document.getElementById('scoringBody').innerHTML = scoringHtml;
                console.log('✅ Scoring loaded:', data);
            } catch (error) {
                console.error('❌ Error loading scoring:', error);
                document.getElementById('scoringBody').innerHTML = 
                    '<tr><td colspan="7" class="error">Failed to load scoring: ' + error.message + '</td></tr>';
            }
        }

        // Auto-refresh every 10 seconds
        setInterval(loadData, 10000);
    </script>

</body>
</html>`

	w.Write([]byte(html))
}
