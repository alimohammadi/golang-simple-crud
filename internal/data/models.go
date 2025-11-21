package data

import "database/sql"

type Models struct {
	User          UserModel
	AssignedGames AssignedGamesModel
}

func NewModels(db *sql.DB) Models {
	return Models{
		User: UserModel{
			DB: db,
		},
		AssignedGames: AssignedGamesModel{
			DB: db,
		},
	}
}
