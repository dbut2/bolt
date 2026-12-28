package main

import (
	"slices"
	"testing"
)

const page = `<th colspan="2" class="nick">Robots / programmatic solvers</th></tr>` +
	`<tr><td align="right" width="1%">1.</td><td class="nick "><span class="nick-text"><b>HeskaBot</b></span></td><td align="right"><b>00:00.003</b></td></tr>` +
	`<tr><td align="right" width="1%">1.</td><td class="nick has-cert"><span class="nick-text">dbut2</span><div class="hall-cert"><span>62</span></div></td><td align="right">00:00.003</td></tr>` +
	`<tr><td align="right" width="1%">3.</td><td class="nick has-cert"><span class="nick-text">susii</span></td><td align="right">00:00.344</td></tr></table>`

func TestParseRobots(t *testing.T) {
	got, err := parseRobots(page)
	want := []entry{{1, "HeskaBot", "00:00.003"}, {1, "dbut2", "00:00.003"}, {3, "susii", "00:00.344"}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("got %v, %v, want %v", got, err, want)
	}
}

func TestParseRobotsEmptyBoard(t *testing.T) {
	got, err := parseRobots(`Robots / programmatic solvers</th></tr></table>`)
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v, want an empty board", got, err)
	}
}

func TestParseRobotsReportsUnreadableRows(t *testing.T) {
	if got, err := parseRobots(`Robots / programmatic solvers</th></tr><tr><td>1.</td><td class="player">dbut2</td></tr></table>`); err == nil {
		t.Fatalf("got %v from a layout it can't read", got)
	}
}
