package handler

import (
	"html/template"
	"net/http"
	"parser/shared/logger"
)

func (h *Handler) ServeIndex(w http.ResponseWriter, r *http.Request) {
	h.renderTemplate(w, "index.html", "Главная", nil, "scriptIndex.js")
}

func (h *Handler) ServeSettings(w http.ResponseWriter, r *http.Request) {
	h.renderTemplate(w, "settings.html", "Настройки", nil, "scriptSettings.js")
}

func (h *Handler) ServeDatabase(w http.ResponseWriter, r *http.Request) {
	h.renderTemplate(w, "database.html", "База данных", nil, "scriptDatabase.js")
}

func (h *Handler) renderTemplate(w http.ResponseWriter, page string, title string, data interface{}, jsFile string) {
	tmplPath := []string{
		"/app/web/templates/base.html",
		"/app/web/templates/" + page,
	}

	tmpl, err := template.ParseFiles(tmplPath...)
	if err != nil {
		logger.ErrorMsg("Failed to load template", err)
		http.Error(w, "Failed to load page", http.StatusInternalServerError)
		return
	}

	templateData := map[string]interface{}{
		"Title":  title,
		"Data":   data,
		"JsFile": jsFile,
	}

	err = tmpl.Execute(w, templateData)
	if err != nil {
		logger.ErrorMsg("Error rendering tamplate: ", err)
		http.Error(w, "Error rendering page", http.StatusInternalServerError)
	}
}
