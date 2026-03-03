package handlers

import (
	"html/template"
	"net/http"
)

type SearchResult struct {
	Topic string
}

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	topic := r.FormValue("topic")
	if topic == "" {
		http.Error(w, "Topic is required", http.StatusBadRequest)
		return
	}

	tmpl := template.Must(template.ParseFiles("templates/results.html"))
	tmpl.Execute(w, SearchResult{Topic: topic})
}
