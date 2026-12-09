package cabinet

import (
	"os"
	"testing"

	"github.com/darkuni/starwars-arcade-recomp/internal/achieve"
	"github.com/darkuni/starwars-arcade-recomp/internal/assets"
	"github.com/darkuni/starwars-arcade-recomp/internal/board"
)

// TestAchievementsPlay plays a scripted game and logs the game mode, wave
// and score, and what unlocks. ROM: $ROM_ZIP.
func TestAchievementsPlay(t *testing.T) {
	zip := os.Getenv("ROM_ZIP")
	if zip == "" {
		t.Skip("ROM_ZIP not set")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	r, err := assets.Load(zip)
	if err != nil {
		t.Fatal(err)
	}
	g := &Cabinet{b: board.New(r)}
	g.b.Reset()
	g.ach = achieve.New(achievementGame, achievementList, nil)
	var lastMode byte = 0xee
	for f := 0; f < 40000; f++ {
		in := &g.b.In
		in.Coin1 = f >= 600 && f < 606
		in.Fire1 = f >= 700 && f%20 < 10
		in.YokeX = uint8(128 + 60*((f/120)%3-1))
		in.YokeY = 128
		if g.ram(swShields) < 6 || g.ram(swShields) == 0xff {
			g.b.RAM2[swShields] = 6
		}
		g.b.RunCycles(board.CPUHz / tps)
		if m := g.ram(swMode); m != lastMode {
			t.Logf("f%d mode %02x wave %02x shields %02x score % x towers %02x force %02x", f, m, g.ram(swWave), g.ram(swShields), g.b.RAM2[swScore:swScore+4], g.ram(swTowers), g.ram(swForce))
			lastMode = m
		}
		before := map[int]bool{}
		for _, d := range achievementList {
			before[d.ID] = g.ach.Has(d.ID)
		}
		g.updateAchievements()
		for _, d := range achievementList {
			if g.ach.Has(d.ID) && !before[d.ID] {
				t.Logf("frame %5d wave %d: %s", f, bcd(g.ram(swWave)), d.Title)
			}
		}
	}
	n, total, p, all := g.ach.Count()
	t.Logf("%d / %d achievements, %d / %d points", n, total, p, all)
}
