package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"sort"
	"strconv"

	"forum/internal/models"
)

type HomeData struct {
	Post             []models.Post
	Categories       []models.Category
	SelectedCategory int
	LoggedIn         bool
	Username         string
}

// Обработчик для главной страницы с фильтрацией
func (h *Handler) HomePage(w http.ResponseWriter, r *http.Request) { // Можно добавить пагинацию в будущем
	log.Printf("Received request for home page: %s", r.Method)

	if r.Method != http.MethodGet {
		log.Printf("Unsupported method %s for %s", r.Method, r.URL.Path)
		RenderErrorPage(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// ----------------------------Загружаем категории-----------------------------------|

	rows, err := h.DB.Query(`SELECT * FROM categories`)
	if err != nil {
		log.Printf("Database error for home page: %v", err)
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

	// ----------------------Получаем параметр ?category---------------------------------|

	var categoryID int
	var query string
	categoryStr := r.URL.Query().Get("category")

	if categoryStr != "" {
		var err error
		categoryID, err = strconv.Atoi(categoryStr)
		if err != nil {
			log.Printf("Invalid category parameter: %s", categoryStr)
			RenderErrorPage(w, http.StatusBadRequest, "Invalid category")
			return
		}

		var exists int
		err = h.DB.QueryRow(`
			SELECT COUNT(*)
			FROM categories
			WHERE category_id = ?`, categoryID).Scan(&exists)
		if err != nil {
			log.Printf("Database error checking category: %v", err)
			RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}

		if exists == 0 {
			log.Printf("Category %d not found", categoryID)
			RenderErrorPage(w, http.StatusNotFound, "Category not found")
			return
		}

		query = `
			SELECT P.post_id, P.user_id, P.title, P.content, P.created_at, U.user_login 
			FROM posts AS P 
			LEFT JOIN users AS U ON P.user_id = U.user_id
			LEFT JOIN post_categories AS PC ON P.post_id = PC.post_id
			WHERE PC.category_id = ?
			`
	} else {
		query = `
			SELECT P.post_id, P.user_id, P.title, P.content, P.created_at, U.user_login
			FROM posts AS P
			LEFT JOIN users AS U ON P.user_id = U.user_id
			`
	}

	// --------------------Загружаем посты c филтрацией------------------------------------|

	rows, err = h.DB.Query(query, categoryID)
	if err != nil {
		log.Printf("Database error for home page: %v", err)
		RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		p := models.Post{}
		err := rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Content, &p.CreatedAt, &p.UserName)
		if err != nil {
			log.Printf("Error scanning post: %v", err)
			continue
		}
		p.CreatedAtStr = convert(p.CreatedAt)

		// --------------------------Загружаем лайки/дизлайки для поста--------------------------------|

		err = h.DB.QueryRow(`
			SELECT COUNT(*)
			FROM likes
			WHERE post_id = ? AND is_like = true`, p.ID).Scan(&p.LikesCount)
		if err != nil {
			log.Printf("Database error fetching post likes: %v", err)
		}

		err = h.DB.QueryRow(`
			SELECT COUNT(*)
			FROM likes
			WHERE post_id = ? AND is_like = false`, p.ID).Scan(&p.DislikesCount)
		if err != nil {
			log.Printf("Databse error fetching post dislikes: %v", err)
		}

		userID, ok := r.Context().Value(models.ContextKey("user_id")).(int)
		if ok {
			var status sql.NullBool
			err = h.DB.QueryRow(`
				SELECT is_like
				FROM likes
				WHERE post_id = ? AND user_id = ?`, p.ID, userID).Scan(&status)
			if err == nil {
				p.UserLikeStatus = bool(status.Bool)
			} else if err != sql.ErrNoRows {
				log.Printf("Database error fetching post like status: %v", err)
			}
		}

		// -----------------------------------------------------------------------------------|

		posts = append(posts, p)
	}

	sort.Slice(posts, func(i, j int) bool {
		return posts[i].CreatedAt.After(posts[j].CreatedAt)
	})

	data := HomeData{
		Post:             posts,
		Categories:       categories,
		SelectedCategory: categoryID,
		LoggedIn:         h.checkSession(r),
	}

	data.Username, err = h.getUsername(r)
	if err != nil {
		log.Printf("Error retrieving username for request: %v", err)
		RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	renderTemplate(w, "home.html", data)
}
