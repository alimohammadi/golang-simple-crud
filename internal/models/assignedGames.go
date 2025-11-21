package models

type GameStatus string
type GameType string

const (
	StatusConfirmed GameStatus = "confirmed"
	StatusPending   GameStatus = "pending"
	StatusRejected  GameStatus = "rejected"

	TypeWingo GameType = "WINGO"
	TypeBingo GameType = "BINGO"
)

type AssignedGame struct {
	GameID   string     `json:"gameId"`
	GameType GameType   `json:"gameType"`
	Status   GameStatus `json:"status"`
}
