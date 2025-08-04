package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type HumanPlayer struct {
	name   string
	symbol Symbol
}

func NewHumanPlayer(name string, symbol Symbol) *HumanPlayer {
	return &HumanPlayer{
		name:   name,
		symbol: symbol,
	}
}

// Todo: Implement
func (h *HumanPlayer) GetMove(board *Board) Position {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Printf("%s's turn (%s). Enter row,col (0-2): ", h.name, h.symbol)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		parts := strings.Split(input, ",")
		if len(parts) != 2 {
			fmt.Println("Invalid input. Use format: row,col")
			continue
		}
		row, err1 := strconv.Atoi(parts[0])
		col, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil {
			fmt.Println("Invalid numbers")
			continue
		}
		return Position{row: row, col: col}
	}
}

func (hp *HumanPlayer) GetPlayerSymbol() Symbol {
	return hp.symbol
}

func (hp *HumanPlayer) GetPlayerName() string {
	return hp.name
}
