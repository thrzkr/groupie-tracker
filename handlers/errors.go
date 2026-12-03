package handlers

import (
	"html/template"
	"net/http"
)

func RenderError(w http.ResponseWriter, statusCode int, message string) {
	tmpl, err := template.ParseFiles("templates/error.html")
	if err != nil {
		http.Error(w, message, statusCode)
		return
	}

	w.WriteHeader(statusCode)

	data := map[string]any{
		"StatusCode": statusCode,
		"Message":    message,
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		return
	}
}
