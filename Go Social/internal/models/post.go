package models

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Post struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Content   string    `json:"content"`
	IsPublic  bool      `json:"is_public"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Images []PostImage `json:"images,omitempty"`
}

type PostImage struct {
	ID         int64  `json:"id"`
	PostID     int64  `json:"post_id"`
	ImageURL   string `json:"image_url"`
	IsFeatured bool   `json:"is_featured"`
	Position   int16  `json:"position"`
}

type PostModel struct {
	DB *pgxpool.Pool
}

func (pm *PostModel) Create(ctx context.Context, post *Post) (int64, error) {
	query := `
		INSERT INTO posts (user_id, content, is_public)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`
	var id int64
	err := pm.DB.QueryRow(ctx, query, post.UserID, post.Content, post.IsPublic).Scan(&id, &post.CreatedAt, &post.UpdatedAt)
	return id, err
}

func (pm *PostModel) loadImages(ctx context.Context, postID int64) ([]PostImage, error) {
	query := `
		SELECT id, post_id, image_url, is_featured, position
		FROM post_images
		WHERE post_id = $1
		ORDER BY position ASC
	`

	rows, err := pm.DB.Query(ctx, query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var images []PostImage

	for rows.Next() {
		var img PostImage
		err := rows.Scan(&img.ID, &img.PostID, &img.ImageURL, &img.IsFeatured, &img.Position)
		if err != nil {
			return nil, err
		}

		images = append(images, img)
	}

	return images, nil
}

func (pm *PostModel) GetByID(ctx context.Context, postID int64) (*Post, error) {
	query := `
		SELECT id, user_id, content, is_public, created_at, updated_at
		FROM posts
		WHERE id = $1
	`
	post := Post{}

	err := pm.DB.QueryRow(ctx, query, postID).Scan(&post.ID, &post.UserID, &post.Content, &post.IsPublic, &post.CreatedAt, &post.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	images, err := pm.loadImages(ctx, postID)
	if err != nil {
		return nil, err
	}

	post.Images = images

	return &post, nil
}

func (pm *PostModel) GetUserPosts(ctx context.Context, userID int64) ([]Post, error) {
	query := `
		SELECT id, user_id, content, is_public, created_at, updated_at
		FROM posts
		WHERE user_id = $1
		ORDER BY created_at DESC
	`
	rows, err := pm.DB.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var post Post
		err := rows.Scan(&post.ID, &post.UserID, &post.Content, &post.IsPublic, &post.CreatedAt, &post.UpdatedAt)
		if err != nil {
			return nil, err
		}

		images, err := pm.loadImages(ctx, post.ID)
		if err != nil {
			return nil, err
		}

		post.Images = images

		posts = append(posts, post)
	}

	return posts, nil
}

func (pm *PostModel) Update(ctx context.Context, post *Post) error {
	query := `
		UPDATE posts
		SET content = $1,
			is_public = $2,
			updated_at = NOW()
		WHERE id = $3 AND user_id = $4	
	`

	res, err := pm.DB.Exec(ctx, query, post.Content, post.IsPublic, post.ID, post.UserID)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return errors.New("post not found or unauthorized")
	}

	return nil
}

func (pm *PostModel) Delete(ctx context.Context, postID, userID int64) error {
	query := `
		DELETE FROM posts
		WHERE id = $1 AND user_id = $2
	`

	res, err := pm.DB.Exec(ctx, query, postID, userID)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return errors.New("post not found or unauthorized")
	}

	return nil
}

// ----------------------------------------------------

func (pm *PostModel) AddImage(ctx context.Context, image *PostImage) error {
	query := `
	INSERT INTO post_images (post_id, image_url, is_featured, position)
	VALUES ($1, $2, $3, $4)
	RETURNING id
	`

	err := pm.DB.QueryRow(ctx, query, image.PostID, image.ImageURL, image.IsFeatured, image.Position).Scan(&image.ID)
	return err
}

func (pm *PostModel) GetImageByID(ctx context.Context, imageID int64) (*PostImage, error) {
	query := `
		SELECT id, post_id, image_url, is_featured, position
		FROM post_images
		WHERE id = $1
	`

	var img PostImage

	err := pm.DB.QueryRow(ctx, query, imageID).Scan(
		&img.ID,
		&img.PostID,
		&img.ImageURL,
		&img.IsFeatured,
		&img.Position,
	)

	if err != nil {
		return nil, err
	}

	return &img, nil
}

func (pm *PostModel) DeleteImage(ctx context.Context, imageID, userID int64) error {
	query := `
		DELETE FROM post_images pi
		USING posts p
		WHERE pi.post_id = p.id
		AND pi.id = $1
		AND p.user_id = $2
		RETURNING pi.image_url
	`
	var imageURL string

	err := pm.DB.QueryRow(ctx, query, imageID, userID).Scan(&imageURL)
	if err != nil {
		if err == pgx.ErrNoRows {
			return errors.New("image not found or unauthorized")
		}
		return err
	}

	return nil
}

// ----------------------------------------------------

func (pm *PostModel) GetFeed(ctx context.Context, userID int64, limit int, cursor *time.Time) ([]Post, error) {
	query := `
		SELECT id, user_id, content, is_public, created_at, updated_at
		FROM posts
		WHERE (
			user_id = $1

			OR user_id IN (
				SELECT following_id
				FROM user_follows
				WHERE follower_id = $1
			)

			OR is_public = true
		)
		AND ($3::timestamp IS NULL OR created_at < $3)
		ORDER BY created_at DESC
		LIMIT $2
	`

	rows, err := pm.DB.Query(ctx, query, userID, limit, cursor)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var post Post
		err := rows.Scan(&post.ID, &post.UserID, &post.Content, &post.IsPublic, &post.CreatedAt, &post.UpdatedAt)
		if err != nil {
			return nil, err
		}

		images, err := pm.loadImages(ctx, post.ID)
		if err != nil {
			return nil, err
		}

		post.Images = images

		posts = append(posts, post)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return posts, nil
}
