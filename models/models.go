package models

import "time"

type Post struct {
	ID         int       `json:"id"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	Author     string    `json:"author"`
	DateCreate time.Time `json:"dateCreate"`
	DateUpdate time.Time `json:"dateUpdate"`
}

type Posts struct {
	Posts []Post
}
