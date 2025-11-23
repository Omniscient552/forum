package handlers

import (
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"forum/internal/models"
)

// ----------------------------------------------------------------------------------------|

type NewPostData struct {
	Categories []models.Category
	Error      string
	Title      string
	Content    string
	Username   string
}

// ----------------------------------------------------------------------------------------|

// Обработчик для страницы создание поста
func (h *Handler) NewPostPage(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received request for new post page: %s", r.Method) // Логирование
	templateName := "new_post.html"

	// ------------------------Загружаем категории-----------------------------------------|

	rows, err := h.DB.Query(`SELECT * FROM categories`)
	if err != nil {
		log.Printf("Database error for new post: %v", err)
		RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		category := models.Category{}
		err := rows.Scan(&category.ID, &category.CategoryName)
		if err != nil {
			log.Printf("Error scanning category: %v", err)
			continue
		}
		categories = append(categories, category)
	}

	sort.Slice(categories, func(i, j int) bool {
		return categories[i].CategoryName < categories[j].CategoryName
	})

	// -------------------------------------------------------------------------------------|

	if r.Method == http.MethodGet {
		data := NewPostData{
			Categories: categories,
		}

		data.Username, err = h.getUsername(r)
		if err != nil {
			log.Println("Error")
			RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}
		renderTemplate(w, templateName, data)
		return
	} else if r.Method == http.MethodPost {
		var newPost models.Post
		var ok bool

		newPost.UserID, ok = r.Context().Value(models.ContextKey("user_id")).(int)
		if !ok { // Проверяем авторизован ли пользователь
			log.Println("User unauthorized")
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			// http.Redirect(w, r, "/login?redirect=/create-post", http.StatusSeeOther) после входа пользователя снова перекидывает на страницу создание поста
			return
		}

		r.ParseForm()
		newPost.Title = strings.TrimSpace(r.FormValue("title"))
		newPost.Content = strings.TrimSpace(r.FormValue("content"))
		categoryIDs := r.Form["category"]

		// ---------------------------Проверяем длинну-------------------------------|

		if len(newPost.Title) == 0 || len(newPost.Content) == 0 {
			log.Println("Title or content is empty")
			data := NewPostData{
				Categories: categories,
				Error:      "Title or content is empty",
				Title:      newPost.Title,
				Content:    newPost.Content,
			}

			data.Username, err = h.getUsername(r)
			if err != nil {
				log.Println("Error")
				RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
				return
			}
			renderTemplate(w, templateName, data)
			return
		}

		if !(utf8.RuneCountInString(newPost.Title) >= 5 && utf8.RuneCountInString(newPost.Title) <= 50) {
			log.Printf("Incorrect title length: %d, title: %s", utf8.RuneCountInString(newPost.Title), newPost.Title)
			data := NewPostData{
				Categories: categories,
				Error:      "The title must contain 5-50 characters",
				Title:      newPost.Title,
				Content:    newPost.Content,
			}

			data.Username, err = h.getUsername(r)
			if err != nil {
				log.Println("Error")
				RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
				return
			}
			renderTemplate(w, templateName, data)
			return
		}

		if !(utf8.RuneCountInString(newPost.Content) >= 5 && utf8.RuneCountInString(newPost.Content) <= 10000) {
			log.Printf("Incorrect content length: %d", utf8.RuneCountInString(newPost.Content))
			data := NewPostData{
				Categories: categories,
				Error:      "The text must contain 5-10000 characters",
				Title:      newPost.Title,
				Content:    newPost.Content,
			}

			data.Username, err = h.getUsername(r)
			if err != nil {
				log.Println("Error")
				RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
				return
			}
			renderTemplate(w, templateName, data)
			return
		}

		// -----------------------------Проверка категории------------------------------------|

		if len(categoryIDs) == 0 {
			log.Println("No categories selected")
			data := NewPostData{
				Categories: categories,
				Error:      "At least one category must be selected",
				Title:      newPost.Title,
				Content:    newPost.Content,
			}

			data.Username, err = h.getUsername(r)
			if err != nil {
				log.Println("Error")
				RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
				return
			}
			renderTemplate(w, templateName, data)
			return
		}

		for _, idStr := range categoryIDs {
			id, err := strconv.Atoi(idStr)
			if err != nil {
				log.Printf("Invalid category ID: %s", idStr)
				data := NewPostData{
					Categories: categories,
					Error:      "Invalid category",
					Title:      newPost.Title,
					Content:    newPost.Content,
				}
				renderTemplate(w, templateName, data)
				return
			}

			var exists int
			err = h.DB.QueryRow(`
				SELECT EXISTS (
					SELECT 1
					FROM categories
					WHERE category_id = ?
				) AS id_exists`, id).Scan(&exists)
			if err != nil {
				log.Printf("Database error for new post: %v", err)
				RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
				return
			}

			if exists == 0 {
				log.Printf("Category %d don't exists", id)
				data := NewPostData{
					Categories: categories,
					Error:      "Selected category doesn't exist",
					Title:      newPost.Title,
					Content:    newPost.Content,
				}

				data.Username, err = h.getUsername(r)
				if err != nil {
					log.Println("Error")
					RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
					return
				}
				renderTemplate(w, templateName, data)
				return
			}
		}

		// --------------------Проверка уникальности заголовка------------------------------------|

		var count int
		err := h.DB.QueryRow("SELECT COUNT(*) FROM posts WHERE title = ?", newPost.Title).Scan(&count)
		if err != nil {
			log.Printf("Database error for new post: %v", err)
			RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}

		if count > 0 {
			log.Printf("A post with this title %s already exists", newPost.Title)
			data := NewPostData{
				Categories: categories,
				Error:      "A post with this title already exists",
				Title:      newPost.Title,
				Content:    newPost.Content,
			}

			data.Username, err = h.getUsername(r)
			if err != nil {
				log.Println("Error")
				RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
				return
			}
			renderTemplate(w, templateName, data)
			return
		}

		newPost.CreatedAt = time.Now()

		// -----------------------Добавление поста в базу данных-----------------------------------|

		res, err := h.DB.Exec(`
			INSERT INTO posts (user_id, title, content, created_at) 
			VALUES (?, ?, ?, ?)`, newPost.UserID, newPost.Title, newPost.Content, newPost.CreatedAt)
		if err != nil {
			log.Printf("Database error for new post: %v", err) // Логирование ошибки базы данных
			RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}

		// ----------------------------------------------------------------------------------|

		postID, err := res.LastInsertId() // Возвращает последний ID
		if err != nil {
			log.Printf("Error getting id: %v", err)
			RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}

		// -------------------Добавление категорий поста в базу данных-------------------------|

		for _, idStr := range categoryIDs {
			id, err := strconv.Atoi(idStr)
			if err != nil {
				log.Printf("Invalid category ID: %s", idStr)
				continue
			}
			_, err = h.DB.Exec(`
				INSERT INTO post_categories (post_id, category_id)
				VALUES (?, ?)`, postID, id)
			if err != nil {
				log.Printf("Database error for new post categories: %v", err)
				RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
				return
			}
		}

		// ----------------------------------------------------------------------------------|

		log.Println("Redirect to the created post page")
		http.Redirect(w, r, "/posts/"+strconv.Itoa(int(postID))+"?success=Post+created+successfully", http.StatusSeeOther) // Перенаправление на страницу созданного поста
		return
	}
	log.Printf("Unsupported method %s for %s", r.Method, r.URL.Path)
	RenderErrorPage(w, http.StatusMethodNotAllowed, "Method not allowed")
}
