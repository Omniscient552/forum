package models

import (
	"database/sql"
	"time"
)

type ContextKey string // для контекста в auth.go

type User struct {
	ID             int
	UserName       string
	Email          string
	PasswordHash   string
	Password       string
	RepeatPassword string
}

type Post struct {
	ID             int
	UserID         int
	Title          string
	Content        string
	CreatedAt      time.Time
	CreatedAtStr   string
	UserName       string
	LikesCount     int
	DislikesCount  int
	UserLikeStatus bool
}

type Comment struct {
	ID             int
	UserID         int
	PostID         int
	Content        string
	CreatedAt      time.Time
	CreatedAtStr   string
	UserName       string
	LikesCount     int
	DislikesCount  int
	UserLikeStatus bool
}

type Category struct {
	ID           int
	CategoryName string
}

type Like struct {
	ID        int
	PostID    int
	CommentID int
	UserID    int
	IsLike    sql.NullBool
}

type Session struct {
	ID        int
	UserID    int
	Token     string
	ExpiresAt time.Time
}
