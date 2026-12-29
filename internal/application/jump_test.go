package application

import (
	"reflect"
	"testing"

	"github.com/yroffin/imperika/internal/domain"
)

func TestThePagesKnowTheJump(t *testing.T) {
	l := wake(t, &memory{}, start)
	welcome, news, stop := l.Follow()
	defer stop()
	if j := welcome.Seen.Jump; j.Can != domain.JumpReady || j.To != nil || !reflect.DeepEqual(j.Open, []domain.System{domain.HD136352}) {
		t.Fatalf("%+v", j)
	}
	if err := l.Decide(domain.Order{Kind: domain.PrepareJump, By: "p@example.com", System: domain.HD136352, Stop: welcome.Seen.Course.Stop}); err != nil {
		t.Fatal(err)
	}
	for tick := 1; tick <= 61; tick++ {
		l.Advance(after(tick))
		got := <-news
		seen, sky := got.Seen, got.Sky
		between := tick >= 31 && tick < 61
		if (sky == nil) != between || (seen.System == nil) != between || (seen.Voyage == nil) != between {
			t.Fatalf("at %d, a system is shown only when the ark is in it: %+v", tick, seen)
		}
		if held := tick < 61; seen.Course.Held != held || (seen.Course.Departs == nil) != held || (seen.Jump.To != nil) != held || held && len(seen.Course.Open)+len(seen.Jump.Open) != 0 {
			t.Fatalf("at %d: %+v, %+v", tick, seen.Course, seen.Jump)
		}
		want := SeenJump{Can: domain.JumpPreparing, Wait: 31 - tick}
		if between {
			want = SeenJump{Can: domain.JumpGoing, Wait: 61 - tick}
		} else if tick == 61 {
			want = SeenJump{Can: domain.JumpEnginesRest, Wait: 12 * domain.TicksPerHour}
		}
		if seen.Jump.Can != want.Can || seen.Jump.Wait != want.Wait {
			t.Fatalf("at %d: %+v", tick, seen.Jump)
		}
		if tick == 61 && (*seen.System != domain.HD136352 || sky.System != domain.HD136352 || len(sky.Planets) != 3 || seen.Voyage.Planet != domain.PlanetD || sky.Bow != sky.Bound) {
			t.Errorf("%+v, %+v", seen, sky)
		}
		for _, e := range got.Events {
			switch e.Kind {
			case domain.JumpPrepared:
				if e.Planet != nil || *e.System != domain.HD136352 || e.By != "p@example.com" {
					t.Errorf("%+v", e)
				}
			case domain.JumpBegan, domain.JumpEnded:
				if e.Planet == nil || e.System == nil || e.By != "" {
					t.Errorf("%+v", e)
				}
			}
		}
	}
	// The planet is where it always is beside the ark: 12 radii away.
	if far := apart(arkAt(l.world), of(l.world).planetAt(domain.PlanetD, float64(l.world.Tick))) / earthRadius / 2.507; far < 11.99 || far > 12.01 {
		t.Errorf("%v radii away", far)
	}
}

func TestAServerStoppedDuringAJumpEndsIt(t *testing.T) {
	store := &memory{}
	l := wake(t, store, start)
	if err := l.Decide(domain.Order{Kind: domain.PrepareJump, System: domain.HD136352, Stop: l.world.Stop()}); err != nil {
		t.Fatal(err)
	}
	pass(l, 0, 45, false)
	if !l.world.Between() {
		t.Fatal("it must stop in the middle")
	}
	if err := l.Save(ctx); err != nil {
		t.Fatal(err)
	}
	again := wake(t, store, after(300))
	if welcome, _, stop := again.Follow(); welcome.Sky != nil || welcome.Seen.Voyage != nil || len(welcome.Systems) != 2 {
		t.Errorf("opened in the middle: %+v", welcome.Seen)
	} else {
		stop()
	}
	again.Advance(after(300))
	if w := again.world; w.System != domain.HD136352 || w.Voyage.Arrives != 61 || w.Tick != 300 {
		t.Errorf("%q, %+v", w.System, w.Voyage)
	}
}
