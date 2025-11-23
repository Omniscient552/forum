package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"forum/internal/models"
)

// Обработчик лайков и дизлайков
func (h *Handler) LikeHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received request for like handler: %s", r.Method)

	if r.Method != http.MethodPost {
		log.Printf("Unsupported method %s for %s", r.Method, r.URL.Path)
		RenderErrorPage(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// --------------------------Получаем user id-------------------------------|

	var like models.Like
	var err error
	var ok bool
	like.UserID, ok = r.Context().Value(models.ContextKey("user_id")).(int)
	if !ok {
		log.Println("User unauthorized")
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	// -----------------------------Парсим путь---------------------------------|

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		log.Printf("Invalid like path: %s", r.URL.Path)
		RenderErrorPage(w, http.StatusBadRequest, "Invalid request")
		return
	}
	like.PostID, err = strconv.Atoi(pathParts[2])
	if err != nil {
		log.Printf("Error parsing post ID from path %s: %v", r.URL.Path, err)
		RenderErrorPage(w, http.StatusBadRequest, "Invalid post ID")
		return
	}

	// ----------------------------------------------------------------------------------------|

	isComment := len(pathParts) == 6 && pathParts[3] == "comment"
	isLike := pathParts[len(pathParts)-1] == "like"
	isDislike := pathParts[len(pathParts)-1] == "dislike"

	if isComment {
		// Для комментария: /posts/<post_id>/comment/<comment_id>/(like|dislike)
		like.CommentID, err = strconv.Atoi(pathParts[4])
		if err != nil {
			log.Printf("Invalid comment ID: %s", pathParts[4])
			RenderErrorPage(w, http.StatusBadRequest, "Invalid comment ID")
			return
		}
	}

	// -------------------Проверяем существование поста или комментария------------------------|

	var exists int
	if isComment {
		err = h.DB.QueryRow(`SELECT COUNT(*) FROM comments WHERE comment_id = ?`, like.CommentID).Scan(&exists)
	} else {
		err = h.DB.QueryRow(`SELECT COUNT(*) FROM posts WHERE post_id = ?`, like.PostID).Scan(&exists)
	}
	if err != nil {
		log.Printf("Database error checking existence: %v", err)
		RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	if exists == 0 {
		log.Printf("Post or comment not found: post_id:%d, comment_id:%d", like.PostID, like.CommentID)
		RenderErrorPage(w, http.StatusNotFound, "Post or comment not found")
		return
	}

	// ------------------------Проверяем текуший статус лайка----------------------------------|

	if isComment {
		err = h.DB.QueryRow(`
			SELECT is_like 
			FROM likes 
			WHERE comment_id = ? AND user_id = ? `, like.CommentID, like.UserID).Scan(&like.IsLike)
	} else {
		err = h.DB.QueryRow(`
			SELECT is_like
			FROM likes
			WHERE post_id = ? AND user_id = ? `, like.PostID, like.UserID).Scan(&like.IsLike)
	}
	if err != nil && err != sql.ErrNoRows {
		log.Printf("Database error checking like status: %v", err)
		RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	// --------------------------Устанавливаем лайк--------------------------------------------|

	newStatus := false // false: дизлайк, true: лайк
	if isLike {
		newStatus = true
	} else if isDislike {
		newStatus = false
	}

	// Логика обновления
	if err == sql.ErrNoRows {
		// Нет лайка/дизлайка, создаём новый
		if isComment {
			_, err = h.DB.Exec(`
				INSERT INTO likes (comment_id, user_id, is_like) 
				VALUES (?, ?, ?)`, like.CommentID, like.UserID, newStatus)
		} else {
			_, err = h.DB.Exec(`
				INSERT INTO likes (post_id, user_id, is_like)
				VALUES (?, ?, ?)`, like.PostID, like.UserID, newStatus)
		}
		if err != nil {
			log.Printf("Database error inserting like: %v", err)
			RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}
	} else {
		// Есть лайк/дизлайк
		current := bool(like.IsLike.Bool)
		if current == newStatus {
			// Отменяем (удаляем запись)
			if isComment {
				_, err = h.DB.Exec(`
					DELETE FROM likes 
					WHERE comment_id = ? AND user_id = ?`, like.CommentID, like.UserID)
			} else {
				_, err = h.DB.Exec(`
					DELETE FROM likes
					WHERE post_id = ? AND user_id = ?`, like.PostID, like.UserID)
			}
		} else {
			// Обновляем
			if isComment {
				_, err = h.DB.Exec(`
					UPDATE likes 
					SET is_like = ? 
					WHERE comment_id = ? AND user_id = ?`, newStatus, like.CommentID, like.UserID)
			} else {
				_, err = h.DB.Exec(`
					UPDATE likes
					SET is_like = ?
					WHERE post_id = ? AND user_id = ?`, newStatus, like.PostID, like.UserID)
			}
		}
		if err != nil {
			log.Printf("Database error updating like: %v", err)
			RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}
	}

	// -----------------------Перенаправляем туда откуда пришел--------------------------------|

	referer := r.Header.Get("Referer")
	if referer == "" {
		log.Printf("No Referer header, redirecting to post page")
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	u, err := url.Parse(referer)
	if err != nil {
		log.Printf("Error parsing Referer: %v", err)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	redirectURL := "/"
	if u.Path == "/" || u.Path == "/profile" || (strings.HasPrefix(u.Path, "/posts/") && len(strings.Split(u.Path, "/")) == 3) {
		redirectURL = u.Path
		if u.RawQuery != "" {
			redirectURL += "?" + u.RawQuery // Сохраняем параметры
		}
	}

	// Перенаправляем на страницу поста
	log.Printf("Like/dislike updated for post_id=%d, comment_id=%d, user_id=%d, status=%t", like.PostID, like.CommentID, like.UserID, newStatus)
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}
