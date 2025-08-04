package main

type Symbol string

const (
	X     Symbol = "X"
	O     Symbol = "O"
	Empty Symbol = " "
)

type Position struct {
	row, col int
}

type Player interface {
	GetMove(board *Board) Position
	GetPlayerSymbol() Symbol
	GetPlayerName() string
}
