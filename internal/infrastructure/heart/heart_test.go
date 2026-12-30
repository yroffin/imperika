package heart

import (
	"context"
	"testing"
	"time"

	"github.com/yroffin/imperika/internal/application"
	"github.com/yroffin/imperika/internal/domain"
	"github.com/yroffin/imperika/internal/infrastructure/systems"
	"github.com/yroffin/imperika/internal/infrastructure/technologies/sample"
)

var atlas = func() *application.Atlas {
	file, err := systems.Read(sample.Systems)
	if err != nil {
		panic(err)
	}
	return file.Atlas
}()

type store struct{ saves []domain.Saved }

func (s *store) Load(context.Context) (domain.Saved, bool, error) { return domain.Saved{}, false, nil }
func (s *store) Save(_ context.Context, saved domain.Saved, _ []domain.Event) error {
	s.saves = append(s.saves, saved)
	return nil
}
func (s *store) Events(context.Context, int64, int, bool) ([]domain.Event, error) { return nil, nil }

func TestALongStopIsSavedOnTheWay(t *testing.T) {
	kept, start := &store{}, time.Now()
	world, err := application.Wake(context.Background(), kept, sample.Lore, atlas, 1, start)
	if err != nil {
		t.Fatal(err)
	}
	lived, err := CatchUp(context.Background(), world, func() time.Time { return start.Add(3 * time.Hour) })
	if err != nil || lived != 3*3600 || len(kept.saves) < 3 {
		t.Errorf("%d ticks, %d saves, %v", lived, len(kept.saves), err)
	}
}

func TestTheWorldLivesUntilStoppedThenIsSaved(t *testing.T) {
	kept := &store{}
	world, err := application.Wake(context.Background(), kept, sample.Lore, atlas, 1, time.Now().Add(-5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	_, news, _ := world.Follow()
	stop := Start(world, time.Now, func(err error) { t.Error(err) })
	<-news
	if err := stop(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(kept.saves) != 1 || kept.saves[0].World.Tick < 5 {
		t.Errorf("saved: %+v", kept.saves)
	}
}
