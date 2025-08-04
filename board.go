package main

import (
	"fmt"
)

type Board struct {
	grid [][]Symbol
	size int
}

func NewBoard(size int) *Board {
	grid := make([][]Symbol, size)
	for i := range grid {
		grid[i] = make([]Symbol, size)
		for j := range grid[i] {
			grid[i][j] = Empty
		}
	}
	return &Board{grid: grid, size: size}
}

func (b *Board) IsValidMove(pos Position) bool {
	return (pos.row >= 0 && pos.row < b.size) && (pos.col >= 0 && pos.col < b.size)
}

func (b *Board) IsFull() bool {
	for row := 0; row < b.size; row++ {
		for col := 0; col < b.size; col++ {
			if b.grid[row][col] == Empty {
				return false
			}
		}
	}
	return true
}

func (b *Board) CheckWin(symbol Symbol) bool {
	// check rows
	for row := 0; row < b.size; row++ {
		if b.CheckRow(row, symbol) {
			return true
		}
	}
	// check columns
	for col := 0; col < b.size; col++ {
		if b.CheckCol(col, symbol) {
			return true
		}
	}
	// check diagonals
	if b.CheckMainDiagonol(symbol) || b.CheckAntiDiagonol(symbol) {
		return true
	}
	return false
}

func (b *Board) CheckRow(row int, symbol Symbol) bool {
	for col := 0; col < b.size; col++ {
		if b.grid[row][col] != symbol {
			return false
		}
	}
	return true
}

func (b *Board) CheckCol(col int, symbol Symbol) bool {
	for row := 0; row < b.size; row++ {
		if b.grid[row][col] != symbol {
			return false
		}
	}
	return true
}
func (b *Board) CheckMainDiagonol(symbol Symbol) bool {
	// top left to bottom right
	for idx := 0; idx < b.size; idx++ {
		if b.grid[idx][idx] != symbol {
			return false
		}
	}
	return true
}
func (b *Board) CheckAntiDiagonol(symbol Symbol) bool {
	// top right to bottom left
	for idx := b.size - 1; idx >= 0; idx-- {
		if b.grid[idx][idx] != symbol {
			return false
		}
	}
	return true
}

func (b *Board) PlaceMove(pos Position, symbol Symbol) error {
	if !b.IsValidMove(pos) {
		return fmt.Errorf("invalid position")
	}
	if b.grid[pos.row][pos.col] != Empty {
		return fmt.Errorf("position already occupied")
	}
	b.grid[pos.row][pos.col] = symbol
	return nil
}

func (b *Board) Display() {
	for row := 0; row < b.size; row++ {
		for col := 0; col < b.size; col++ {
			fmt.Printf(" %s ", b.grid[row][col])
			if col < b.size-1 {
				fmt.Print("|")
			}
		}
		fmt.Println()
		if row < b.size-1 {
			fmt.Println("---+---+---")
		}
	}
}
