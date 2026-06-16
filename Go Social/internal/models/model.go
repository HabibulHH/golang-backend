package models

import "github.com/jackc/pgx/v5/pgxpool"

type Models struct {
	User   UserModel
	Follow FollowModel
	Post   PostModel
}

func NewModel(db *pgxpool.Pool) Models {
	return Models{
		User:   UserModel{DB: db},
		Follow: FollowModel{DB: db},
		Post:   PostModel{DB: db},
	}
}
