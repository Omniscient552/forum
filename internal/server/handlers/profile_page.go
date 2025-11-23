package handlers

import (
	"database/sql"
	"forum/internal/models"
	"log"
	"net/http"
	"sort"
)

// --------------------------------------------------------------------------------------------|

type ProfileData struct {
	Posts    []models.Post
	Comments []models.Comment
	Filter   string
	Username string
}

// --------------------------------------------------------------------------------------------|

func (h *Handler) ProfilePage(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received request for profile page: %s", r.Method)

	if r.Method != http.MethodGet {
		log.Printf("Unsupported method %s for %s", r.Method, r.URL.Path)
		RenderErrorPage(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	userID, ok := r.Context().Value(models.ContextKey("user_id")).(int)
	if !ok {
		log.Println("User unauthorized")
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	filter := r.URL.Query().Get("filter")
	if filter == "" {
		filter = "my posts" // Дефолтный фильтр
	}
	log.Printf("Selected filter: %s", filter)

	var posts []models.Post
	var comments []models.Comment

	if filter == "my posts" {

		rows, err := h.DB.Query(`
			SELECT P.post_id, P.user_id, P.title, P.content, P.created_at, U.user_login
			FROM posts AS P
			LEFT JOIN users AS U ON P.user_id = U.user_id
			WHERE P.user_id = ?`, userID)

		if err != nil {
			log.Printf("Database error fetching posts: %v", err)
			RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}
		defer rows.Close()

		for rows.Next() {
			var p models.Post
			err = rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Content, &p.CreatedAt, &p.UserName)
			if err != nil {
				log.Printf("Error scanning post: %v", err)
				continue
			}
			p.CreatedAtStr = convert(p.CreatedAt)

			// -----------------------Загружаем лайки/дизлайки для поста----------------------------|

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

			// -----------------------------------------------------------------------------------|

			posts = append(posts, p)
		}

		sort.Slice(posts, func(i, j int) bool {
			return posts[i].CreatedAt.After(posts[j].CreatedAt)
		})

	} else if filter == "like post" {
		rows, err := h.DB.Query(`
			SELECT P.post_id, P.user_id, P.title, P.content, P.created_at, U.user_login
			FROM posts AS P
			LEFT JOIN users AS U ON P.user_id = U.user_id
			LEFT JOIN likes AS L ON L.post_id = P.post_id
			WHERE L.user_id = ? AND L.is_like = true `, userID)
		if err != nil {
			log.Printf("Database error fetching liked posts: %v", err)
			RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}
		defer rows.Close()

		for rows.Next() {
			var p models.Post
			err = rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Content, &p.CreatedAt, &p.UserName)
			if err != nil {
				log.Printf("Error scanning post: %v", err)
				continue
			}
			p.CreatedAtStr = convert(p.CreatedAt)

			// -----------------------Загружаем лайки/дизлайки для поста----------------------------|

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

			// -----------------------------------------------------------------------------------|

			posts = append(posts, p)
		}

		sort.Slice(posts, func(i, j int) bool {
			return posts[i].CreatedAt.After(posts[j].CreatedAt)
		})

	} else if filter == "like comment" {
		rows, err := h.DB.Query(`
			SELECT C.comment_id, C.user_id, C.post_id, C.content, C.created_at, U.user_login
			FROM comments AS C
			LEFT JOIN users AS U ON C.user_id = U.user_id
			LEFT JOIN likes AS L ON C.comment_id = L.comment_id
			WHERE L.user_id = ? AND L.is_like = true`, userID)
		if err != nil {
			log.Printf("Database error fetching liked comments: %v", err)
			RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}
		defer rows.Close()

		for rows.Next() {
			var c models.Comment
			err = rows.Scan(&c.ID, &c.UserID, &c.PostID, &c.Content, &c.CreatedAt, &c.UserName)
			if err != nil {
				log.Printf("Error scanning comment: %v", err)
				continue
			}
			c.CreatedAtStr = convert(c.CreatedAt)

			// -----------------------Загружаем лайки/дизлайки для поста----------------------------|

			err = h.DB.QueryRow(`
				SELECT COUNT(*)
				FROM likes
				WHERE comment_id = ? AND is_like = true`, c.ID).Scan(&c.LikesCount)
			if err != nil {
				log.Printf("Database error fetching post likes: %v", err)
			}

			err = h.DB.QueryRow(`
				SELECT COUNT(*)
				FROM likes
				WHERE commnet_id = ? AND is_like = false`, c.ID).Scan(&c.DislikesCount)
			if err != nil {
				log.Printf("Databse error fetching post dislikes: %v", err)
			}

			var status sql.NullBool
			err = h.DB.QueryRow(`
				SELECT is_like
				FROM likes
				WHERE commnet_id = ? AND user_id = ?`, c.ID, userID).Scan(&status)
			if err == nil {
				c.UserLikeStatus = bool(status.Bool)
			} else if err != sql.ErrNoRows {
				log.Printf("Database error fetching post like status: %v", err)
			}

			// -----------------------------------------------------------------------------------|

			comments = append(comments, c)
		}

		sort.Slice(comments, func(i, j int) bool {
			return comments[i].CreatedAt.After(comments[j].CreatedAt)
		})
	} else {
		log.Printf("Invalid filter: %s", filter)
		RenderErrorPage(w, http.StatusBadRequest, "Invalid filter")
		return
	}

	var err error
	data := ProfileData{
		Posts:    posts,
		Comments: comments,
		Filter:   filter,
	}

	data.Username, err = h.getUsername(r)
	if err != nil {
		log.Println("Error")
		RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	renderTemplate(w, "profile.html", data)
}
