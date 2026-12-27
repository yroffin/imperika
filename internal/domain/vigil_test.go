package domain

import "testing"

func vigilAfter(v Vigil, ticks int, watched bool) Vigil {
	for range ticks {
		v = v.next(watched)
	}
	return v
}

var (
	guarding = Vigil{Guards: true}
	gone     = vigilAfter(guarding, VigilGoing, true)
)

func TestTheVigilGuardsWhileNobodyWatches(t *testing.T) {
	if got := vigilAfter(guarding, 100_000, false); got != guarding {
		t.Errorf("got %+v", got)
	}
}

func TestTheVigilGoesOneMinuteAfterAPlayerComes(t *testing.T) {
	if !vigilAfter(guarding, VigilGoing-1, true).Guards || gone.Guards {
		t.Error("it must go after exactly one minute")
	}
	if vigilAfter(gone, 100_000, true).Guards {
		t.Error("it must stay away while a player watches")
	}
}

func TestLeavingDoesNotSaveFromADanger(t *testing.T) {
	if vigilAfter(gone, VigilComing-1, false).Guards || vigilAfter(gone, VigilComing, false) != guarding {
		t.Error("it must come back after exactly five minutes")
	}
}

func TestShortAbsencesAndVisitsStartTheCountAgain(t *testing.T) {
	almostBack := vigilAfter(gone, VigilComing-1, false)
	if vigilAfter(almostBack.next(true), VigilComing-1, false).Guards {
		t.Error("absences must not add up")
	}
	almostGone := vigilAfter(guarding, VigilGoing-1, true)
	if !vigilAfter(almostGone.next(false), VigilGoing-1, true).Guards {
		t.Error("visits must not add up")
	}
}

func TestTheVigilLiftedStaysAway(t *testing.T) {
	if vigilAfter(Vigil{Lifted: true}, 100_000, false).Guards {
		t.Error("only an admin brings it back")
	}
}

func TestVigilLeft(t *testing.T) {
	if _, due := guarding.Left(); due {
		t.Error("nothing is due")
	}
	if left, _ := vigilAfter(guarding, 10, true).Left(); left != VigilGoing-10 {
		t.Errorf("going in %d", left)
	}
	if left, _ := vigilAfter(gone, 10, false).Left(); left != VigilComing-10 {
		t.Errorf("coming in %d", left)
	}
}
