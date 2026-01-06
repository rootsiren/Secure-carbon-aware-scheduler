// internal/ui/scheduler_dashboard.go
package ui

import (
	"html/template"
	"net/http"
)

type Scheduler_DashboardHandler struct{}

func (h *Scheduler_DashboardHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// The HTML template as a Go string
	tmplStr := `<!DOCTYPE html>
<html>
<head>
    <title>Enterprise Carbon-Aware Scheduler</title>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    
    <link rel="stylesheet" href="https://unpkg.com/leaflet@1.9.4/dist/leaflet.css" />
    <script src="https://cdn.jsdelivr.net/npm/chart.js"></script>
    
    <style>
        /* Your CSS here (shortened for example) */
        body { font-family: sans-serif; background: #0f172a; color: white; }
    </style>
</head>
<body>
    <div id="app">Loading...</div>
    
    <script>
        // Your JavaScript here
        const API_BASE = "{{.APIBaseURL}}";
        console.log("Connected to:", API_BASE);
    </script>
</body>
</html>`

	// Parse template
	tmpl, err := template.New("dashboard").Parse(tmplStr)
	if err != nil {
		http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Pass data to template
	data := map[string]interface{}{
		"APIBaseURL": "http://" + r.Host,
	}

	w.Header().Set("Content-Type", "text/html")
	tmpl.Execute(w, data)
}
