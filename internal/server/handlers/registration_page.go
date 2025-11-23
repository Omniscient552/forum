package handlers

import (
	"log"
	"net/http"
	"regexp"
	"strings"

	"forum/internal/models"

	"golang.org/x/crypto/bcrypt"
)

// Обработчик для страницы регистрации
func (h *Handler) RegistrationPage(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received request for registration page: %s", r.Method) // Логирование
	templateName := "registration.html"

	if r.Method == http.MethodGet {
		if h.checkSession(r) {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		renderTemplate(w, templateName, nil) // Рендрит шаблон
		return
	} else if r.Method == http.MethodPost {
		var user models.User
		var err error

		r.ParseForm()
		user.UserName = strings.TrimSpace(r.FormValue("username"))
		user.Email = strings.TrimSpace(r.FormValue("email"))
		user.Password = strings.TrimSpace(r.FormValue("password"))
		user.RepeatPassword = strings.TrimSpace(r.FormValue("repeatpassword"))

		// ------------------------Проверяем данные-------------------------|

		if user.Password != user.RepeatPassword {
			data := map[string]string{"Error": "Passwords don't match"}
			renderTemplate(w, templateName, data)
			return
		}

		data, isError := validateForm(user.UserName, user.Email, user.Password)
		if data != nil && isError {
			renderTemplate(w, templateName, data)
			return
		} else if data == nil && isError {
			RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}

		// -----------------Проверяем уникальность данные-------------------|

		data, isError = h.checkUnique(user.UserName, user.Email)
		if data != nil && isError {
			renderTemplate(w, templateName, data)
			return
		} else if data == nil && isError {
			RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}

		// ------------------------------------------------------------------|

		user.PasswordHash, err = hashPassword(user.Password) // Хешируем пароль
		if err != nil {
			log.Printf("Error while hashing password: %v", err)
			RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}

		// ----------------------Добавляем в базу----------------------------|

		_, err = h.DB.Exec(`
			INSERT INTO users (user_name, user_login, email, password_hash) 
			VALUES(?, ?, ?, ?)
			`, strings.ToLower(user.UserName), user.UserName, user.Email, user.PasswordHash)
		if err != nil {
			log.Printf("Database error for registration: %v", err)
			RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}

		log.Println("Redirect to login page")
		http.Redirect(w, r, "/login", http.StatusSeeOther) // Перенаправление в страницу логина
		return
	}
	log.Printf("Unsupported method %s for %s", r.Method, r.URL.Path)
	RenderErrorPage(w, http.StatusMethodNotAllowed, "Method not allowed")
}

// ------------------------------------------------------------------------------------|

// hashPassword хэширует пароль с использованием bcrypt
func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// ------------------------------------------------------------------------------------|

// Проверяет валидность данных
func validateForm(username, email, password string) (map[string]string, bool) {
	// -------------------Проверка длины----------------------|

	if len(username) == 0 || len(password) == 0 || len(email) == 0 {
		log.Println("Username, password or email is empty")
		data := map[string]string{"Error": "Username, password or email is empty"}
		return data, true
	}

	if !(len(username) >= 4 && len(username) <= 20) {
		log.Printf("Invalid username: %s", username)
		data := map[string]string{"Error": "The username can contain from 4 to 20 characters"}
		return data, true
	}

	if !(len(password) >= 8 && len(password) <= 72) {
		log.Println("Invalid password format")
		data := map[string]string{"Error": "The password can contain from 8 to 72 characters"}
		return data, true
	}

	if !(len(email) >= 5 && len(email) <= 254) {
		log.Println("Invalid email format")
		data := map[string]string{"Error": "The email can contain 5 to 254 characters"}
		return data, true
	}

	// ------------------Проверка правильности------------------|

	if !regexp.MustCompile(`^[a-zA-Z0-9]+$`).MatchString(username) {
		data := map[string]string{"Error": "Username can only contain letters and numbers"}
		return data, true
	}

	if !regexp.MustCompile(`^[a-zA-Z0-9!@#$%^&*()_+\-=\[\]{};:\\|,.<>?]+$`).MatchString(password) {
		data := map[string]string{"Error": "The password can only contain letters, numbers and underscores."}
		return data, true
	}

	if !regexp.MustCompile(`^[a-z0-9._]+@[a-z0-9]+\.[a-z]{2,}$`).MatchString(email) {
		data := map[string]string{"Error": "Email can only contain letters, numbers, dots, and one @ character"}
		return data, true
	}
	return nil, false
}

// ------------------------------------------------------------------------------------|

// Проверяет уникальность имени и почты
func (h *Handler) checkUnique(username, email string) (map[string]string, bool) {
	var count int
	err := h.DB.QueryRow("SELECT COUNT(*) FROM users WHERE user_name = ?", strings.ToLower(username)).Scan(&count)
	if err != nil {
		log.Printf("Database error for registration: %v", err)
		return nil, true
	}

	if count > 0 {
		log.Printf("Username-%s already exists", username)
		data := map[string]string{"Error": "Username already exists"}
		return data, true
	}

	err = h.DB.QueryRow("SELECT COUNT(*) FROM users WHERE email = ?", email).Scan(&count)
	if err != nil {
		log.Printf("Database error for registration: %v", err)
		return nil, true
	}

	if count > 0 {
		log.Printf("Email-%s already exists", email)
		data := map[string]string{"Error": "Email already exists"}
		return data, true
	}
	return nil, false
}
