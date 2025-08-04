package main

func main() {
	player1 := NewHumanPlayer("Player 1", X)
	player2 := NewHumanPlayer("Player 2", O)

	game := NewGame(3, player1, player2)
	game.Start()
	game.Play()
}
