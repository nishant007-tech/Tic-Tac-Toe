package main

import "fmt"

type Game struct {
	board       *Board
	players     []Player
	currentTurn int
}

func NewGame(size int, player1, player2 Player) *Game {
	return &Game{
		board:       NewBoard(size),
		players:     []Player{player1, player2},
		currentTurn: 0,
	}
}

func (g *Game) Start() {
	fmt.Println("Starting Tic Tac Toe !")
	g.board.Display()
}

func (g *Game) Play() {
	for !g.IsOver() {
		currentPlayer := g.players[g.currentTurn]
		for {
			move := currentPlayer.GetMove(g.board)
			err := g.board.PlaceMove(move, currentPlayer.GetPlayerSymbol())
			if err == nil {
				break
			}
			fmt.Println("Invalid move:", err)
		}
		g.board.Display()
		g.currentTurn = (g.currentTurn + 1) % len(g.players)
	}
}

func (g *Game) IsOver() bool {
	for _, player := range g.players {
		if g.board.CheckWin(player.GetPlayerSymbol()) {
			fmt.Printf("%s Won !!!\n", player.GetPlayerName())
			return true
		}
	}
	return g.board.IsFull()
}
