package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/mardommah/go-personal-blog/config"
	"github.com/mardommah/go-personal-blog/models"
	"github.com/mardommah/go-personal-blog/utils"
)

func ServerHandlerHome(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello World")
}

func CreatePostApi(w http.ResponseWriter, r *http.Request) {

	var post models.Post

	err := json.NewDecoder(r.Body).Decode(&post)
	if err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// load database
	db := config.DbLoad()

	// load struct to add posts

	var query string = `
	INSERT INTO post (title, content, author)
	VALUES (?, ?, ?)
	`

	result, err := db.Exec(query, post.Title, post.Content, post.Author)

	if err != nil {
		http.Error(w, "failed to insert body: "+err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()

	response := map[string]interface{}{
		"message": "post created successfully",
		"post_id": id,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

}

func GetPostsApi(w http.ResponseWriter, r *http.Request) {
	// create user database query to get datas

	// load database
	db := config.DbLoad()

	// load struct to add posts

	var query string = `
	SELECT * FROM post
	`

	var paginationQuery string = ` ORDER BY dateCreate DESC LIMIT ? OFFSET ?`

	var rows *sql.Rows
	var err error

	getTitle := r.URL.Query().Get("title")
	limit, offset, page := utils.PaginationTotalCounter(*r)

	switch {
	case getTitle != "":
		query += "WHERE title LIKE ?"
		rows, err = db.Query(query, "%"+getTitle+"%"+paginationQuery, limit, offset)
	default:
		fmt.Println(query + paginationQuery)
		rows, err = db.Query(query+paginationQuery, limit, offset)
	}

	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get the posts data: %v", err), http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	var postsData models.Posts

	for rows.Next() {
		var post models.Post

		// convert date
		// var dateCreate, dateUpdate string

		var dateCreate sql.NullString
		var dateUpdate sql.NullString

		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.Author, &dateCreate, &dateUpdate)

		if err != nil {
			http.Error(w, "failed to get the posts data: "+err.Error(), http.StatusInternalServerError)
			return

		}
		// layout := "2006-01-02 15:04:05.000" // sesuai format MySQL Anda
		// post.DateCreate, _ = time.Parse(layout, dateCreateStr)
		// post.DateUpdate, _ = time.Parse(layout, dateUpdateStr)

		if dateCreate.Valid && dateCreate.String != "" {
			if t, err := utils.ParseTimeString(dateCreate.String); err == nil {
				post.DateCreate = t
			} else {
				log.Printf("warning: parse dateCreate %q: %v", dateCreate.String, err)
			}
		}

		if dateUpdate.Valid && dateUpdate.String != "" {
			if t, err := utils.ParseTimeString(dateUpdate.String); err == nil {
				post.DateUpdate = t
			} else {
				log.Printf("warning: parse dateUpdate %q: %v", dateUpdate.String, err)
			}
		}

		postsData.Posts = append(postsData.Posts, post)
	}

	response := map[string]any{
		"message": "post",
		"page":    page,
		"limit":   limit,
		"offset":  offset,
		"count":   len(postsData.Posts),
		"data":    postsData,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

}

func GetPostById(w http.ResponseWriter, r *http.Request) {
	// load database
	db := config.DbLoad()

	// check if id exist in url path
	idPath := strings.Split(r.URL.Path, "/")

	// check if id exist
	if len(idPath) < 3 {
		http.Error(w, "missing post id", http.StatusBadRequest)
		return
	}

	idResult := idPath[2]
	id, err := strconv.Atoi(idResult)

	if err != nil {
		http.Error(w, "invalid post id", http.StatusBadRequest)
		return
	}

	// load struct to add posts

	var query string = ` SELECT * FROM post WHERE id = ?`
	var post models.Post
	var dateCreate sql.NullString
	var dateUpdate sql.NullString

	row := db.QueryRow(query, id)

	if err := row.Scan(
		&post.ID, &post.Title, &post.Content, &post.Author, &dateCreate, &dateUpdate,
	); err != nil {
		http.Error(w, "missing post id", http.StatusBadRequest)
		return
	}

	if dateCreate.Valid && dateCreate.String != "" {
		if t, err := utils.ParseTimeString(dateCreate.String); err == nil {
			post.DateCreate = t
		} else {
			log.Printf("warning: parse dateCreate %q: %v", dateCreate.String, err)
		}
	}

	if dateUpdate.Valid && dateUpdate.String != "" {
		if t, err := utils.ParseTimeString(dateUpdate.String); err == nil {
			post.DateUpdate = t
		} else {
			log.Printf("warning: parse dateUpdate %q: %v", dateUpdate.String, err)
		}
	}

	response := map[string]any{
		"message": "post",
		"data":    post,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

}
