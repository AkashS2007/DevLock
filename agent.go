package handlers

import (
	"devlock/agents"
	"fmt"
	"net/http"
	"strings"
)

func AgentHandler(w http.ResponseWriter, r *http.Request) {
	agentType := strings.TrimPrefix(r.URL.Path, "/agent/")
	topic := r.URL.Query().Get("topic")

	outChan := make(chan string)

	var title string
	var icon string

	switch agentType {
	case "research":
		go agents.ResearchAgent(topic, outChan)
		title = "Research Agent"
		icon = "🔍"
	case "summarize":
		go agents.SummarizeAgent(topic, outChan)
		title = "Structuring Agent"
		icon = "📝"
	case "debate":
		go agents.DebateAgent(topic, outChan)
		title = "Debate Agent"
		icon = "⚖️"
	case "validate":
		go agents.ValidateAgent(topic, outChan)
		title = "Citation Validator"
		icon = "✅"
	default:
		http.NotFound(w, r)
		return
	}

	result := <-outChan

	html := fmt.Sprintf(`
		<div class="card-header">
            <span class="icon">%s</span>
            <h3>%s</h3>
        </div>
        <p>%s</p>
	`, icon, title, result)

	w.Write([]byte(html))
}
