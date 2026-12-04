package board

import (
	"slices"
	"testing"
)

func TestEmptyAndFull(t *testing.T) {
	var b Board
	if !b.Empty() {
		t.Fatal("expected zero board to be empty")
	}
	if b.Full() {
		t.Fatal("expected zero board not to be full")
	}

	b = b.Played(0, "X")
	if b.Empty() {
		t.Fatal("expected non-empty board after Played")
	}
	if b.Full() {
		t.Fatal("expected partially filled board not to be full")
	}

	full := Board{"X", "O", "X", "X", "O", "O", "O", "X", "X"}
	if !full.Full() {
		t.Fatal("expected filled board to be full")
	}
}

func TestWinnerAllLines(t *testing.T) {
	winningLines := [][3]int{
		{0, 1, 2}, {3, 4, 5}, {6, 7, 8},
		{0, 3, 6}, {1, 4, 7}, {2, 5, 8},
		{0, 4, 8}, {2, 4, 6},
	}

	for _, line := range winningLines {
		for _, mark := range []string{"X", "O"} {
			var b Board
			for _, idx := range line {
				b[idx] = mark
			}
			if got := b.Winner(); got != mark {
				t.Fatalf("line %v for %s: got winner %q, want %q", line, mark, got, mark)
			}
			gotLine, ok := b.WinningLine()
			if !ok || gotLine != line {
				t.Fatalf("line %v for %s: WinningLine() = (%v, %v), want (%v, true)", line, mark, gotLine, ok, line)
			}
			over, winner := b.Terminal()
			if !over || winner != mark {
				t.Fatalf("line %v for %s: Terminal() = (%v, %q), want (true, %q)", line, mark, over, winner, mark)
			}
		}
	}

	draw := Board{"X", "O", "X", "X", "O", "O", "O", "X", "X"}
	if got := draw.Winner(); got != "" {
		t.Fatalf("draw board: got winner %q, want empty", got)
	}
	if gotLine, ok := draw.WinningLine(); ok || gotLine != ([3]int{}) {
		t.Fatalf("draw board: WinningLine() = (%v, %v), want ([0 0 0], false)", gotLine, ok)
	}
	over, winner := draw.Terminal()
	if !over || winner != "" {
		t.Fatalf("draw board: Terminal() = (%v, %q), want (true, \"\")", over, winner)
	}

	ongoing := Board{"X", "", "O"}
	if gotLine, ok := ongoing.WinningLine(); ok || gotLine != ([3]int{}) {
		t.Fatalf("ongoing board: WinningLine() = (%v, %v), want ([0 0 0], false)", gotLine, ok)
	}
	if over, winner := ongoing.Terminal(); over || winner != "" {
		t.Fatalf("ongoing board: Terminal() = (%v, %q), want (false, \"\")", over, winner)
	}
}

func TestAvailableMovesAndPlayedImmutability(t *testing.T) {
	b := Board{"X", "", "O", "", "X", "", "", "O", ""}
	got := b.AvailableMoves()
	want := []int{1, 3, 5, 6, 8}
	if !slices.Equal(got, want) {
		t.Fatalf("AvailableMoves() = %v, want %v", got, want)
	}

	next := b.Played(1, "O")
	if b[1] != "" {
		t.Fatal("Played mutated the original board value")
	}
	if next[1] != "O" {
		t.Fatalf("Played board[1] = %q, want \"O\"", next[1])
	}
}

func TestOther(t *testing.T) {
	if got := Other("X"); got != "O" {
		t.Fatalf("Other(\"X\") = %q, want \"O\"", got)
	}
	if got := Other("O"); got != "X" {
		t.Fatalf("Other(\"O\") = %q, want \"X\"", got)
	}
}
