package handlers

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

var tmpl *template.Template

// -----------------------------------------------------------------------|

type Handler struct {
	DB *sql.DB
}

// -----------------------------------------------------------------------|

func init() {
	// Создаём FuncMap для пользовательских функций
	funcMap := template.FuncMap{
		"upper": strings.ToUpper, // Функция для преобразования в верхний регистр
	}

	// Загружаем шаблоны с FuncMap
	path := filepath.Join("web", "templates", "*.html")
	var err error
	tmpl, err = template.New("").Funcs(funcMap).ParseGlob(path)
	if err != nil {
		log.Fatalf("Error parsing templates: %v", err)
	}
}

// -----------------------------------------------------------------------|

func convert(t time.Time) string { // Конвертирует формат времени
	return t.Format("2006-01-02 15:04")
}

// -----------------------------------------------------------------------|

// Рендрить шаблон
func renderTemplate(w http.ResponseWriter, templateName string, data any) {
	err := tmpl.ExecuteTemplate(w, templateName, data)
	if err != nil {
		log.Printf("Error rendering %s template: %v", templateName, err)
		RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}
}

// -----------------------------------------------------------------------|

// Проверяем cессию
func (h *Handler) checkSession(r *http.Request) bool {
	log.Println("Check session")
	cookie, err := r.Cookie("session_token")
	if err != nil || cookie.Value == "" {
		log.Printf("No session token: %v", err)
		return false
	}

	var expiry time.Time
	err = h.DB.QueryRow(`SELECT expires_at FROM sessions WHERE token = ?`, cookie.Value).Scan(&expiry)
	if err != nil || expiry.Before(time.Now()) {
		log.Printf("Invalid session token %s: %v", cookie.Value, err)
		return false
	}
	return true
}

// -----------------------------------------------------------------------|

// Получаем имя пользователя
func (h *Handler) getUsername(r *http.Request) (string, error) {
	log.Println("Attempting to retrieve username from session")

	cookie, err := r.Cookie("session_token")
	if err != nil || cookie.Value == "" {
		log.Printf("Failed to retrieve session token: %v", err)
		return "", nil
	}

	var username string
	err = h.DB.QueryRow(`
		SELECT U.user_login
		FROM users AS U
		LEFT JOIN sessions AS S ON S.user_id = U.user_id
		WHERE S.token = ?`, cookie.Value).Scan(&username)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("No user found for session token: %v", err)
			return "", nil
		}
		log.Printf("Failed to query username from database: %v", err)
		return "", fmt.Errorf("database query failed: %w", err)
	}

	log.Printf("Successfully retrieved username: %s", username)
	return username, nil
}

// -----------------------------------------------------------------------|

// Удаляем сессию и куки
func (h *Handler) deleteUserSession(w http.ResponseWriter, userID int) {
	log.Printf("Delete session for user %d", userID)
	_, err := h.DB.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	if err == sql.ErrNoRows { // Если нету сессии , то нужно просто пропускать все и завершить функцию
		log.Println("There is no sessin")
		return
	} else if err != nil {
		log.Printf("Database error for login for session: %v", err)
		RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	// ---------------------------------------------------------------------------------|

	http.SetCookie(w, &http.Cookie{ // Удаляем куки
		Name:    "session_token",
		Value:   "",
		Expires: time.Unix(0, 0),
		Path:    "/",
	})
}
