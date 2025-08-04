

Tic Tac Toe LLD Interview Guide (Go) - 45 Minutes


Time Breakdown

- 5 mins: Requirements gathering
- 5 mins: Design patterns & architecture
- 10 mins: Class diagram & entities
- 20 mins: Implementation
- 5 mins: Discussion & extensions


Step 1: Requirements Gathering (5 minutes)

1. 3x3 board size
2. must have 2 players 
3. Console based UI
4. Single game session (no persistence)
5. Draw case when board is full and no one wins.
6. Inputs should be valid and legal.
7. Alternate turns of players.
8. basic win detection (row, diagonal and column)

Step 2. Identify the key components and entities

1. TicTacToe Game 
2. Board
3. Player - (Human or AI)


Step 3. Design patterns to consider

1. Strategy pattern - For diff types of players(human , AI)
2. Observer pattern - For UI updates on board changes
3. Factory pattern - Object creation like createGame, createPlayer



