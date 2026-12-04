package ai

import (
	"testing"
	"wasm_tictactoe/internal/board"
	"wasm_tictactoe/internal/global"
)

func TestBestMoveImmediateWin(t *testing.T) {
	// O can win immediately at index 2.
	b := board.Board{
		"O", "O", "",
		"X", "X", "",
		"", "", "X",
	}
	if got := BestMove(b, "O", global.HardDifficulty); got != 2 {
		t.Fatalf("BestMove() = %d, want 2 (immediate win)", got)
	}
}

func TestBestMoveImmediateBlock(t *testing.T) {
	// X threatens to win at index 2; O must block.
	b := board.Board{
		"X", "X", "",
		"", "O", "",
		"", "", "",
	}
	if got := BestMove(b, "O", global.HardDifficulty); got != 2 {
		t.Fatalf("BestMove() = %d, want 2 (block X)", got)
	}
}

func TestBestMoveFullBoardReturnsMinusOne(t *testing.T) {
	full := board.Board{"X", "O", "X", "X", "O", "O", "O", "X", "X"}
	for _, diff := range []global.Difficulty{global.EasyDifficulty, global.MediumDifficulty, global.HardDifficulty} {
		if got := BestMove(full, "O", diff); got != -1 {
			t.Fatalf("BestMove(full, %s) = %d, want -1", diff, got)
		}
	}
}

func TestHardAINeverLosesAsO(t *testing.T) {
	// Exhaustively test every possible sequence of human (X) moves against
	// HardDifficulty AI playing O. Optimal play guarantees O never loses.
	var check func(b board.Board)
	check = func(b board.Board) {
		if over, winner := b.Terminal(); over {
			if winner == "X" {
				t.Fatalf("hard AI lost on board %v", b)
			}
			return
		}

		for _, xMove := range b.AvailableMoves() {
			afterX := b.Played(xMove, "X")
			if over, winner := afterX.Terminal(); over {
				if winner == "X" {
					t.Fatalf("X won directly on board %v", afterX)
				}
				continue
			}

			oMove := BestMove(afterX, "O", global.HardDifficulty)
			if oMove < 0 || oMove > 8 || afterX[oMove] != "" {
				t.Fatalf("invalid AI move %d on board %v", oMove, afterX)
			}
			afterO := afterX.Played(oMove, "O")
			check(afterO)
		}
	}

	check(board.Board{})
}
