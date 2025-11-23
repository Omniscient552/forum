package routes

import (
	"database/sql"
	"net/http"
	"strings"

	"forum/internal/server/handlers"
	"forum/internal/server/middleware"
)

func SetupRoutes(db *sql.DB) *http.ServeMux {
	mux := http.NewServeMux()
	h := &handlers.Handler{
		DB: db,
	}

	mux.HandleFunc("/login", h.LoginPage)
	mux.HandleFunc("/registration", h.RegistrationPage)
	mux.HandleFunc("/logout", middleware.AuthMiddleware(db, h.LogoutPage))
	mux.HandleFunc("/posts/new", middleware.AuthMiddleware(db, h.NewPostPage)) // Он нужен для защиты
	mux.HandleFunc("/profile", middleware.AuthMiddleware(db, h.ProfilePage))

	// Обработка маршрутов для /posts/
	mux.HandleFunc("/posts/", func(w http.ResponseWriter, r *http.Request) {
		pathParts := strings.Split(r.URL.Path, "/")

		if len(pathParts) == 4 && pathParts[3] == "comment" {
			// Защищаем /posts/<post_id>/comment через middleware
			middleware.AuthMiddleware(db, h.PostPage)(w, r)
			return
		}
		if len(pathParts) == 4 && (pathParts[3] == "like" || pathParts[3] == "dislike") {
			// Защищаем /posts/<post_id>/(like|dislike) через middleware
			middleware.AuthMiddleware(db, h.LikeHandler)(w, r)
			return
		}
		if len(pathParts) == 6 && pathParts[3] == "comment" && (pathParts[5] == "like" || pathParts[5] == "dislike") {
			// Защищаем /posts/<post_id>/comment/<comment_id>/(like|dislike) через middleware
			middleware.AuthMiddleware(db, h.LikeHandler)(w, r)
			return
		}
		if len(pathParts) == 3 {
			h.PostPage(w, r) // /posts/<post_id> доступен без авторизации
			return
		}
		handlers.RenderErrorPage(w, http.StatusNotFound, "Page not found")
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			handlers.RenderErrorPage(w, http.StatusNotFound, "Page not found")
			return
		}
		h.HomePage(w, r)
	})

	mux.Handle("/web/static/", http.StripPrefix("/web/static/", http.FileServer(http.Dir("web/static"))))
	return mux
}
