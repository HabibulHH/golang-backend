package main

import (
	"backend/internal/models"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func (app *application) createPostHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int64)

	type request struct {
		Content  string `json:"content"`
		IsPublic bool   `json:"is_public"`
	}

	var req request
	err := app.readJson(w, r, &req)
	if err != nil {
		app.errorJson(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Content == "" {
		app.errorJson(w, http.StatusBadRequest, "content is required")
		return
	}

	post := models.Post{
		UserID:   userID,
		Content:  req.Content,
		IsPublic: req.IsPublic,
	}

	postID, err := app.models.Post.Create(r.Context(), &post)
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "create post failed")
		return
	}

	post.ID = postID

	app.successJson(w, http.StatusCreated, "post created", post)
}

func (app *application) getPostByIDHandler(w http.ResponseWriter, r *http.Request) {
	postID, ok := app.GetParamID(w, r)
	if !ok {
		app.errorJson(w, http.StatusBadRequest, "invalid parameter")
		return
	}

	post, err := app.models.Post.GetByID(r.Context(), postID)
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	if post == nil {
		app.errorJson(w, http.StatusNotFound, "post not found")
		return
	}

	app.successJson(w, http.StatusOK, "post fetched", post)
}

func (app *application) getUserPostsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := app.GetParamID(w, r)
	if !ok {
		app.errorJson(w, http.StatusBadRequest, "invalid parameter")
		return
	}

	posts, err := app.models.Post.GetUserPosts(r.Context(), userID)
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	app.successJson(w, http.StatusOK, "posts fetched", posts)
}

func (app *application) deletePostHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int64)

	postID, ok := app.GetParamID(w, r)
	if !ok {
		app.errorJson(w, http.StatusBadRequest, "invalid parameter")
		return
	}

	err := app.models.Post.Delete(r.Context(), postID, userID)
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "delete failed")
		return
	}

	app.successJson(w, http.StatusOK, "post deleted", nil)
}

func (app *application) updatePostHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int64)

	postID, ok := app.GetParamID(w, r)
	if !ok {
		app.errorJson(w, http.StatusBadRequest, "invalid parameter")
		return
	}

	type request struct {
		Content  string `json:"content"`
		IsPublic bool   `json:"is_public"`
	}

	var req request
	err := app.readJson(w, r, &req)
	if err != nil {
		app.errorJson(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Content == "" {
		app.errorJson(w, http.StatusBadRequest, "content is required")
		return
	}

	post := models.Post{
		ID:       postID,
		UserID:   userID,
		Content:  req.Content,
		IsPublic: req.IsPublic,
	}

	err = app.models.Post.Update(r.Context(), &post)
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "update failed")
		return
	}

	app.successJson(w, http.StatusOK, "post updated", map[string]any{
		"partial": post,
	})
}

// ------------------------------------------------------
func (app *application) addPostImageHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int64)

	postID, ok := app.GetParamID(w, r)
	if !ok {
		app.errorJson(w, http.StatusBadRequest, "invalid parameter")
		return
	}

	post, err := app.models.Post.GetByID(r.Context(), postID)
	if err != nil || post == nil {
		app.errorJson(w, http.StatusNotFound, "post not found")
		return
	}

	if post.UserID != userID {
		app.errorJson(w, http.StatusForbidden, "unauthorized")
		return
	}

	err = r.ParseMultipartForm(32 << 20)
	if err != nil {
		app.errorJson(w, http.StatusBadRequest, "invalid form")
		return
	}

	files := r.MultipartForm.File["images"]
	if len(files) == 0 {
		app.errorJson(w, http.StatusBadRequest, "no images attached")
		return
	}

	postDir := filepath.Join("public", "posts", strconv.FormatInt(postID, 10))

	// FIX: use MkdirAll (safe if exists)
	err = os.MkdirAll(postDir, 0755)
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "failed to create directory")
		return
	}

	// start position based on existing images
	position := int16(len(post.Images))

	for _, file := range files {
		src, err := file.Open()
		if err != nil {
			continue
		}

		filename := "img_" + filepath.Base(file.Filename)
		dstPath := filepath.Join(postDir, filename)

		dst, err := os.Create(dstPath)
		if err != nil {
			src.Close()
			continue
		}

		_, err = io.Copy(dst, src)

		dst.Close()
		src.Close()

		if err != nil {
			continue
		}

		image := models.PostImage{
			PostID:     postID,
			ImageURL:   "/public/posts/" + strconv.FormatInt(postID, 10) + "/" + filename,
			IsFeatured: position == 0 && len(post.Images) == 0,
			Position:   position,
		}

		err = app.models.Post.AddImage(r.Context(), &image)
		if err != nil {
			continue
		}

		position++
	}

	app.successJson(w, http.StatusOK, "images uploaded", nil)
}

func (app *application) deletePostImageHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int64)

	imageID, ok := app.GetParamID(w, r)
	if !ok {
		app.errorJson(w, http.StatusBadRequest, "invalid parameter")
		return
	}

	// -----------------------------------
	// 1. Get image (to know file path)
	// -----------------------------------
	image, err := app.models.Post.GetImageByID(r.Context(), imageID)
	if err != nil {
		app.errorJson(w, http.StatusNotFound, "image not found")
		return
	}

	// -----------------------------------
	// 2. Verify ownership via post
	// -----------------------------------
	post, err := app.models.Post.GetByID(r.Context(), image.PostID)
	if err != nil || post == nil {
		app.errorJson(w, http.StatusNotFound, "post not found")
		return
	}

	if post.UserID != userID {
		app.errorJson(w, http.StatusForbidden, "unauthorized")
		return
	}

	// -----------------------------------
	// 3. Delete from DB
	// -----------------------------------
	err = app.models.Post.DeleteImage(r.Context(), imageID, userID)
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, err.Error())
		return
	}

	// -----------------------------------
	// 4. Delete file from disk
	// -----------------------------------
	filePath := "." + image.ImageURL // convert URL → local path

	err = os.Remove(filePath)
	if err != nil {
		// IMPORTANT:
		// DB already deleted, so just log error (don’t fail request)
		fmt.Println("failed to delete file:", err)
	}

	app.successJson(w, http.StatusOK, "image removed", nil)
}

// ------------------------------------------------------
func (app *application) getFeedHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int64)
	limitStr := r.URL.Query().Get("limit")
	cursorStr := r.URL.Query().Get("cursor")

	limit := 20
	if limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err != nil && l > 0 && l <= 50 {
			limit = l
		}
	}

	var cursor *time.Time
	if cursorStr != "" {
		t, err := time.Parse(time.RFC3339, cursorStr)
		if err != nil {
			cursor = &t
		}
	}

	posts, err := app.models.Post.GetFeed(r.Context(), userID, limit, cursor)
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "failed to load feed")
		return
	}

	var nextCursor *time.Time
	if len(posts) > 0 {
		last := posts[len(posts)-1].CreatedAt
		nextCursor = &last
	}

	app.successJson(w, http.StatusOK, "feed fetched", map[string]any{
		"posts":       posts,
		"next_cursor": nextCursor,
	})
}
