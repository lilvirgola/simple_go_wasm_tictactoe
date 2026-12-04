package state

import (
	"testing"
	"wasm_tictactoe/internal/global"
)

func TestNewDefaults(t *testing.T) {
	g := New()
	if !g.AIEnabled {
		t.Fatal("expected New() to enable AI by default")
	}
	if g.AIDifficulty != global.MediumDifficulty {
		t.Fatalf("AIDifficulty = %q, want %q", g.AIDifficulty, global.MediumDifficulty)
	}
	if g.Turn != "X" {
		t.Fatalf("Turn = %q, want \"X\"", g.Turn)
	}
	if g.Winner != "" {
		t.Fatalf("Winner = %q, want empty", g.Winner)
	}
	if g.HumanPlayer != "X" || g.AIPlayer != "O" {
		t.Fatalf("players = (%q, %q), want (\"X\", \"O\")", g.HumanPlayer, g.AIPlayer)
	}
}

func TestMoveWithAIEnabledAndValidation(t *testing.T) {
	g := New()
	g.ChangeDifficulty(global.HardDifficulty)

	if g.Move(-1) || g.Move(9) {
		t.Fatal("out-of-bounds moves should return false")
	}

	if !g.Move(4) {
		t.Fatal("expected valid center move to succeed")
	}
	if g.Board[4] != "X" {
		t.Fatalf("Board[4] = %q, want \"X\"", g.Board[4])
	}
	if g.Move(4) {
		t.Fatal("occupied cell move should return false")
	}

	oCount := 0
	for _, cell := range g.Board {
		if cell == "O" {
			oCount++
		}
	}
	if oCount != 1 {
		t.Fatalf("expected AI to reply with 1 O move, got %d", oCount)
	}
	if g.Turn != "X" {
		t.Fatalf("expected turn back to X after AI reply, got %q", g.Turn)
	}
}

func TestToggleAIMidTurnPlaysAIReply(t *testing.T) {
	g := New()
	g.ToggleAI() // turn AI off
	if g.AIEnabled {
		t.Fatal("expected AIEnabled to be false")
	}

	if !g.Move(0) {
		t.Fatal("expected X move to succeed with AI off")
	}
	if g.Turn != "O" {
		t.Fatalf("expected Turn == \"O\" with AI off, got %q", g.Turn)
	}

	// Re-enabling AI while it is O's turn should trigger O's move immediately.
	g.ToggleAI()
	if !g.AIEnabled {
		t.Fatal("expected AIEnabled to be true")
	}
	if g.Turn != "X" {
		t.Fatalf("expected AI to play O and return turn to X, got Turn=%q", g.Turn)
	}

	oCount := 0
	for _, cell := range g.Board {
		if cell == "O" {
			oCount++
		}
	}
	if oCount != 1 {
		t.Fatalf("expected 1 O on board after ToggleAI mid-turn, got %d", oCount)
	}
}

func TestTwoPlayerWinRejectsFurtherMovesAndResetPreservesSettings(t *testing.T) {
	g := New()
	g.ToggleAI() // two-player mode
	g.ChangeDifficulty(global.EasyDifficulty)

	moves := []int{0, 3, 1, 4, 2} // X wins top row
	for _, m := range moves {
		if !g.Move(m) {
			t.Fatalf("expected move %d to succeed", m)
		}
	}

	if !g.Over() || g.Winner != "X" {
		t.Fatalf("expected X to win, got Over=%v Winner=%q", g.Over(), g.Winner)
	}
	if !g.HasWinLine {
		t.Fatal("expected HasWinLine to be true on win")
	}
	for _, i := range []int{0, 1, 2} {
		if !g.IsWinningCell(i) {
			t.Fatalf("expected cell %d to be part of winning line", i)
		}
	}
	for _, i := range []int{3, 4, 5, 6, 7, 8} {
		if g.IsWinningCell(i) {
			t.Fatalf("expected cell %d not to be part of winning line", i)
		}
	}
	if g.Move(5) {
		t.Fatal("expected move after game over to be rejected")
	}

	g.Reset()
	if !g.Board.Empty() {
		t.Fatal("expected Reset() to clear board")
	}
	if g.HasWinLine || g.IsWinningCell(0) {
		t.Fatal("expected Reset() to clear HasWinLine")
	}
	if g.Turn != "X" || g.Winner != "" {
		t.Fatalf("unexpected post-reset state: Turn=%q Winner=%q", g.Turn, g.Winner)
	}
	if g.AIEnabled {
		t.Fatal("expected Reset() to preserve AIEnabled=false")
	}
	if g.AIDifficulty != global.EasyDifficulty {
		t.Fatalf("expected Reset() to preserve AIDifficulty=%q, got %q", global.EasyDifficulty, g.AIDifficulty)
	}
}
