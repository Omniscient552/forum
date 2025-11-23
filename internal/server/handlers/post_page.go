package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"forum/internal/models"
)

// ------------------------------------------------------------------------------------|

type PostData struct {
	Post     models.Post
	Comments []models.Comment
	Success  string
	Error    string
	LoggedIn bool
	Username string
}

// ------------------------------------------------------------------------------------|

// Обработчик для страницы конкретного поста
func (h *Handler) PostPage(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received request for post page: %s", r.Method) // Логирование
	templateName := "post.html"

	// ----------------------------Парсим путь----------------------------------------------|

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 {
		log.Printf("Invalid post path: %s", r.URL.Path)
		RenderErrorPage(w, http.StatusBadRequest, "Invalid request")
		return
	}

	var post models.Post
	var err error
	post.ID, err = strconv.Atoi(pathParts[2]) // Получаем ID
	if err != nil {
		log.Printf("Error parsing post ID from path %s: %v", r.URL.Path, err)
		RenderErrorPage(w, http.StatusBadRequest, "Invalid post ID")
		return
	}

	isComment := len(pathParts) == 4 && pathParts[3] == "comment"

	// ----------------------------Загружаем пост-----------------------------------------|

	err = h.DB.QueryRow(`
			SELECT P.user_id, P.title, P.content, P.created_at, U.user_login 
			FROM posts AS P 
			LEFT JOIN users AS U ON P.user_id = U.user_id 
			WHERE P.post_id = ?
			`, post.ID).Scan(&post.UserID, &post.Title, &post.Content, &post.CreatedAt, &post.UserName) // Получаем данные из базы данных
	if err == sql.ErrNoRows {
		log.Printf("There is no post with this id: %d", post.ID)
		RenderErrorPage(w, http.StatusNotFound, "Post not found")
		return
	} else if err != nil {
		log.Printf("Database error for post: %v", err) // Логирование ошибки базы данных
		RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	post.CreatedAtStr = convert(post.CreatedAt)

	// ----------------------------Загружаем лайки/дизлайки для поста----------------------------------------|

	err = h.DB.QueryRow(`
		SELECT COUNT(*) 
		FROM likes 
		WHERE post_id = ? AND is_like = true`, post.ID).Scan(&post.LikesCount)
	if err != nil {
		log.Printf("Database error fetching post likes: %v", err)
	}

	err = h.DB.QueryRow(`
		SELECT COUNT(*) 
		FROM likes 
		WHERE post_id = ? AND is_like = false`, post.ID).Scan(&post.DislikesCount)
	if err == sql.ErrNoRows {
		log.Printf("No dislikes for post: %d", post.ID)
	}
	if err != nil {
		log.Printf("Database error fetching post dislikes: %v", err)
	}

	userID, ok := r.Context().Value(models.ContextKey("user_id")).(int)
	if ok {
		var status sql.NullBool
		err = h.DB.QueryRow(`
			SELECT is_like
			FROM likes
			WHERE post_id = ? AND user_id = ?`, post.ID, userID).Scan(&status)
		if err == nil {
			post.UserLikeStatus = bool(status.Bool)
		} else if err != sql.ErrNoRows {
			log.Printf("Database error fetching post like status: %v", err)
		}
	}

	// ----------------------------Загружаем комментарии----------------------------------------|

	var comments []models.Comment
	rows, err := h.DB.Query(`
			SELECT C.comment_id, C.user_id, C.post_id,  C.content, C.created_at, U.user_login 
			FROM comments AS C 
			LEFT JOIN users AS U ON C.user_id = U.user_id 
			WHERE C.post_id = ?`, post.ID)
	if err != nil {
		log.Printf("Database error for comments: %v", err)
		RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	defer rows.Close()

	for rows.Next() {
		c := models.Comment{}
		err = rows.Scan(&c.ID, &c.UserID, &c.PostID, &c.Content, &c.CreatedAt, &c.UserName)
		if err != nil {
			log.Printf("Error scanning comment: %v", err)
			continue
		}
		c.CreatedAtStr = convert(c.CreatedAt)

		// ---------------------Загружаем лайки/дизлайки для комментария-----------------------|

		err = h.DB.QueryRow(`
			SELECT COUNT(*)
			FROM likes
			WHERE comment_id = ? AND is_like = true`, c.ID).Scan(&c.LikesCount)
		if err != nil {
			log.Printf("Database error fetching comment likes: %v", err)
		}

		err = h.DB.QueryRow(`
			SELECT COUNT(*)
			FROM likes
			WHERE comment_id = ? AND is_like = false`, c.ID).Scan(&c.DislikesCount)
		if err != nil {
			log.Printf("Database error fetching comment dislikes: %v", err)
		}

		userID, ok := r.Context().Value(models.ContextKey("user_id")).(int)
		if ok {
			var status sql.NullBool
			err = h.DB.QueryRow(`
				SELECT is_like
				FROM likes
				WHERE comment_id = ? AND user_id = ?`, c.ID, userID).Scan(&status)
			if err == nil {
				c.UserLikeStatus = bool(status.Bool)
			} else if err != sql.ErrNoRows {
				log.Printf("Database error fetching comment like status: %v", err)
			}
		}

		// ------------------------------------------------------------------------------------|

		comments = append(comments, c)
	}

	sort.Slice(comments, func(i, j int) bool {
		return comments[i].CreatedAt.After(comments[j].CreatedAt)
	})

	// -----------------------------------------------------------------------------------------|

	if r.Method == http.MethodGet && !isComment {
		data := PostData{
			Post:     post,
			Comments: comments,
			Success:  r.URL.Query().Get("success"),
			LoggedIn: h.checkSession(r),
		}

		data.Username, err = h.getUsername(r)
		if err != nil {
			log.Println("Error")
			RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}
		// Не надо забывать про query-запрос. Его надо очистить
		renderTemplate(w, templateName, data)
		return

	} else if r.Method == http.MethodPost && isComment {
		// Проверяем авторизацию
		userID, ok := r.Context().Value(models.ContextKey("user_id")).(int)
		if !ok {
			log.Println("User unauthorized")
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Получаем данные формы
		r.ParseForm()
		content := strings.TrimSpace(r.FormValue("content"))

		// ----------------------------Проверяем длинну-----------------------------------------|

		if len(content) == 0 {
			log.Println("Comment is empty")
			data := PostData{
				Post:     post,
				Comments: comments,
				Error:    "Comment cannot be empty",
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

		if !(utf8.RuneCountInString(content) >= 2 && utf8.RuneCountInString(content) <= 2000) {
			log.Printf("Incorrect comment length: %d", utf8.RuneCountInString(content))
			data := PostData{
				Post:     post,
				Comments: comments,
				Error:    "The comment can contain from 2 to 2000 characters",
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

		// --------------------------Проверяем из базу данных-----------------------------------|

		var count int
		err := h.DB.QueryRow(`SELECT COUNT(*) FROM posts WHERE post_id = ?`, post.ID).Scan(&count)
		if err != nil {
			log.Printf("Database error for post: %v", err)
			RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Errro")
			return
		}
		if count <= 0 {
			log.Printf("Post with id %d doesn't exist", post.ID)
			RenderErrorPage(w, http.StatusBadRequest, "Post doesn't exist")
			return
		}

		// --------------------------Добавление в базу данных-----------------------------------|

		createdTime := time.Now()
		_, err = h.DB.Exec(`
			INSERT INTO comments (user_id, post_id, content, created_at) 
			VALUES (?,?,?,?)`, userID, post.ID, content, createdTime)
		if err != nil {
			log.Printf("Database error for comment: %v", err)
			RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}

		// Перенаправляем на страницу поста с сообщением
		log.Println("Redirect to post page with success message")
		http.Redirect(w, r, "/posts/"+strconv.Itoa(post.ID)+"?success=Comment+added+successfully", http.StatusSeeOther)
		return

	} else if r.Method == http.MethodGet && isComment {
		http.Redirect(w, r, "/posts/"+strconv.Itoa(post.ID), http.StatusSeeOther)
		return
	}

	log.Printf("Unsupported method %s for %s", r.Method, r.URL.Path)
	RenderErrorPage(w, http.StatusMethodNotAllowed, "Method not allowed")
}
