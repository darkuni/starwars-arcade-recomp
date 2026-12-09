package cabinet

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/darkuni/starwars-arcade-recomp/internal/achieve"
	"github.com/darkuni/starwars-arcade-recomp/internal/board"
)

// Star Wars' achievements are the RetroAchievements arcade set (14
// achievements, 89 points, by Sutarion, as revised): the same titles,
// descriptions, points and order.
const achievementGame = "starwars"

var achievementList = []achieve.Def{
	{ID: 1, Title: "That was One in a Million!", Desc: "Destroy the Death Star", Points: 3, Kind: "progression"},
	{ID: 2, Title: "This is Where the Fun Begins", Desc: "Destroy the Death Star on wave 3", Points: 5, Kind: "progression"},
	{ID: 3, Title: "Hero of the Rebellion", Desc: "Destroy the Death Star on wave 5", Points: 10, Kind: "win"},
	{ID: 4, Title: "The Chosen One", Desc: "Starting on wave 1, destroy the Death Star on wave 4", Points: 10},
	{ID: 5, Title: "TIE Interceptor", Desc: "Destroy 12 TIE fighters in a single wave", Points: 5},
	{ID: 6, Title: "Vader Hater", Desc: "Hit Vader's TIE 5 times in a single wave", Points: 5},
	{ID: 7, Title: "Tower Toppler", Desc: "Earn a tower bonus during the surface attack", Points: 5},
	{ID: 8, Title: "Buzz the Tower", Desc: "Earn a tower bonus without taking damage", Points: 10},
	{ID: 9, Title: "Use the Force, Luke", Desc: "Complete a trench run without firing until you reach the exhaust port", Points: 3},
	{ID: 10, Title: "Jedi Knight", Desc: "Earn a Force bonus on wave 3 or higher", Points: 5},
	{ID: 11, Title: "Skywalker's Legacy", Desc: "Complete a trench run on wave 3 or higher without taking damage", Points: 10},
	{ID: 12, Title: "X-Wing X-pert", Desc: "Earn a tower bonus and Force bonus in the same wave", Points: 3},
	{ID: 13, Title: "Bounty Hunter", Desc: "Score 500,000 points", Points: 5},
	{ID: 14, Title: "Ace Pilot", Desc: "Score 1 million points", Points: 10},
}

// CPU RAM at 0x4800, at the set's code-note addresses.
const (
	swMode    = 0x041 // what the game is doing (below)
	swScore   = 0x05c // 4 bytes BCD, high first
	swShields = 0x060 // 0xff: out
	swWave    = 0x2d6 // BCD
	swTowers  = 0x335 // 1: the all-towers bonus earned
	swForce   = 0x336 // 1: the Force bonus earned, 0xff: lost
)

const (
	modeSelect    = 0x0e
	modeTIEs      = 0x20
	modeTowers    = 0x2a
	modeTrench    = 0x30
	modeExploding = 0x16
)

// swPlaying: from the wave select on, through every stage of a wave and its
// transitions, until the game goes back to its attract screens.
func swPlaying(m byte) bool { return m >= modeSelect && m < 0x40 && m != 0x19 }

type achRun struct {
	started   bool
	firstWave int // the wave the game began on
	mode      byte
	shields   byte
	score     int
	ties      int // TIE fighters this wave
	vader     int // hits on Vader this wave
	towerHurt bool
	trenchHit bool
	tower     bool // tower bonus this wave
	force     bool
	towerB    byte
	forceB    byte
}

func bcd(v byte) int { return int(v>>4)*10 + int(v&15) }

func (g *Cabinet) ram(a int) byte { return g.b.RAM2[a] }

// stockDIPs: shields, difficulty, bonus shields and freeze at the factory
// setting (demo sounds and coinage don't change the game).
func (g *Cabinet) stockDIPs() (bool, string) {
	if g.b.DSW0&0xbf != board.DefaultDSW0&0xbf {
		return false, "ACHIEVEMENTS NEED FACTORY DIP SWITCHES"
	}
	return true, ""
}

// updateAchievements runs once per host frame.
func (g *Cabinet) updateAchievements() {
	ok, why := g.stockDIPs()
	g.ach.SetEligible(ok, why)
	if swPlaying(g.ram(swMode)) {
		g.checkAchievements()
	} else {
		g.run = achRun{}
	}
	g.ach.Frame()
}

func (g *Cabinet) checkAchievements() {
	run := &g.run
	mode := g.ram(swMode)
	wave := bcd(g.ram(swWave))
	sh := g.ram(swShields)
	score := bcd(g.ram(swScore))*1000000 + bcd(g.ram(swScore+1))*10000 + bcd(g.ram(swScore+2))*100 + bcd(g.ram(swScore+3))
	if !run.started {
		*run = achRun{started: true, mode: mode, shields: sh, score: score, towerB: g.ram(swTowers), forceB: g.ram(swForce)}
	}
	if run.firstWave == 0 && mode == modeTIEs {
		run.firstWave = wave
	}
	hurt := sh < run.shields || sh == 0xff && run.shields != 0xff

	// a new wave begins with the TIE battle
	if mode == modeTIEs && run.mode != modeTIEs && run.mode != modeSelect {
		run.ties, run.vader, run.tower, run.force = 0, 0, false, false
	}
	if mode == modeTowers && run.mode != modeTowers {
		run.towerHurt = false
	}
	if mode == modeTrench && run.mode != modeTrench {
		run.trenchHit = false
	}
	if hurt {
		run.towerHurt = run.towerHurt || mode == modeTowers
		run.trenchHit = run.trenchHit || mode == modeTrench
	}

	// points in the TIE battle: 1,000 a TIE fighter, 2,000 a hit on Vader
	if d := score - run.score; mode == modeTIEs && d > 0 {
		switch d {
		case 1000:
			if run.ties++; run.ties >= 12 {
				g.ach.Unlock(5)
			}
		case 2000:
			if run.vader++; run.vader >= 5 {
				g.ach.Unlock(6)
			}
		}
	}

	// bonuses
	if t := g.ram(swTowers); t != run.towerB {
		if t == 1 {
			run.tower = true
			g.ach.Unlock(7)
			if !run.towerHurt {
				g.ach.Unlock(8)
			}
		}
		run.towerB = t
	}
	if f := g.ram(swForce); f != run.forceB {
		if f == 1 {
			run.force = true
			g.ach.Unlock(9)
			if wave >= 3 {
				g.ach.Unlock(10)
			}
		}
		run.forceB = f
	}
	if run.tower && run.force {
		g.ach.Unlock(12)
	}

	// the Death Star goes up
	if mode == modeExploding && run.mode != modeExploding {
		g.ach.Unlock(1)
		switch wave {
		case 3:
			g.ach.Unlock(2)
		case 4:
			if run.firstWave == 1 {
				g.ach.Unlock(4)
			}
		case 5:
			g.ach.Unlock(3)
		}
		if wave >= 3 && !run.trenchHit {
			g.ach.Unlock(11)
		}
	}

	if score >= 500000 {
		g.ach.Unlock(13)
	}
	if score >= 1000000 {
		g.ach.Unlock(14)
	}
	run.mode, run.shields, run.score = mode, sh, score
}

// Achievement is one of the game's achievements.
type Achievement = achieve.Def

// AchievementGame is the game's key in the shared progress file.
const AchievementGame = achievementGame

// Achievements is the game's achievement list, for front ends.
func Achievements() []Achievement { return append([]Achievement(nil), achievementList...) }

// The pop-up is drawn on a small raster picture laid over the vector one.
const achW, achH = 320, 240

func (g *Cabinet) drawAchievements(screen *ebiten.Image, x, y, gw, gh int) {
	if !g.ach.Showing() {
		return
	}
	if g.achImg == nil {
		g.achImg = image.NewRGBA(image.Rect(0, 0, achW, achH))
		g.achEb = ebiten.NewImage(achW, achH)
	}
	clear(g.achImg.Pix)
	g.ach.DrawToast(g.achImg, 0, achW)
	g.achEb.WritePixels(g.achImg.Pix)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(gw)/achW, float64(gh)/achH)
	op.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(g.achEb, op)
}
