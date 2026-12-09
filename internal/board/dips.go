package board

import "github.com/darkuni/starwars-arcade-recomp/internal/dipui"

// Factory DIP settings (MAME starwars driver): 6 starting shields, hard,
// 1 bonus shield, demo sounds on, freeze off; 1 coin 1 credit, coin
// multipliers x1, no bonus coins. Bits are active low: ON pulls a bit to 0.
const (
	DefaultDSW0 = 0x98
	DefaultDSW1 = 0x02
)

// DIPSpec is Star Wars' two switch banks (10D and 10E/F on the main board).
var DIPSpec = &dipui.Spec{
	Title: "STAR WARS DIP SWITCHES",
	Banks: []dipui.Bank{
		{Name: "10D", Port: "DSW0", Default: DefaultDSW0, Switch: dipui.Straight},
		{Name: "10EF", Port: "DSW1", Default: DefaultDSW1, Switch: dipui.Straight},
	},
	Fields: []dipui.Field{
		{Bank: 0, Mask: 0x03, Name: "STARTING SHIELDS", Settings: []dipui.Setting{{Value: 0x00, Name: "6"}, {Value: 0x01, Name: "7"}, {Value: 0x02, Name: "8"}, {Value: 0x03, Name: "9"}}},
		{Bank: 0, Mask: 0x0c, Name: "DIFFICULTY", Settings: []dipui.Setting{{Value: 0x00, Name: "EASY"}, {Value: 0x04, Name: "MODERATE"}, {Value: 0x08, Name: "HARD"}, {Value: 0x0c, Name: "HARDEST"}}},
		{Bank: 0, Mask: 0x30, Name: "BONUS SHIELDS", Settings: []dipui.Setting{{Value: 0x00, Name: "0"}, {Value: 0x10, Name: "1"}, {Value: 0x20, Name: "2"}, {Value: 0x30, Name: "3"}}},
		{Bank: 0, Mask: 0x40, Name: "DEMO SOUNDS", Settings: []dipui.Setting{{Value: 0x40, Name: "OFF"}, {Value: 0x00, Name: "ON"}}},
		{Bank: 0, Mask: 0x80, Name: "FREEZE", Settings: []dipui.Setting{{Value: 0x80, Name: "OFF"}, {Value: 0x00, Name: "ON - PICTURE STOPS", Warn: true}}},
		{Bank: 1, Mask: 0x03, Name: "COINAGE", Settings: []dipui.Setting{{Value: 0x03, Name: "2 COINS 1 CREDIT"}, {Value: 0x02, Name: "1 COIN 1 CREDIT"}, {Value: 0x01, Name: "1 COIN 2 CREDITS"}, {Value: 0x00, Name: "FREE PLAY"}}},
		{Bank: 1, Mask: 0x0c, Name: "COIN B MULTIPLIER", Settings: []dipui.Setting{{Value: 0x00, Name: "X1"}, {Value: 0x04, Name: "X4"}, {Value: 0x08, Name: "X5"}, {Value: 0x0c, Name: "X6"}}},
		{Bank: 1, Mask: 0x10, Name: "COIN A MULTIPLIER", Settings: []dipui.Setting{{Value: 0x00, Name: "X1"}, {Value: 0x10, Name: "X2"}}},
		{Bank: 1, Mask: 0xe0, Name: "BONUS COIN ADDER", Settings: []dipui.Setting{
			{Value: 0x00, Name: "NONE"}, {Value: 0x20, Name: "2 GIVES 1"}, {Value: 0x60, Name: "4 GIVES 2"}, {Value: 0xa0, Name: "3 GIVES 1"},
			{Value: 0x40, Name: "4 GIVES 1"}, {Value: 0x80, Name: "5 GIVES 1"}}, Other: "NOT LISTED"},
	},
	Notes: []string{
		"SETTINGS FROM MAME'S STARWARS DRIVER. SAVED WITH YOUR SETTINGS.",
	},
}

// DIPScreen makes the DIP screen for this board's switches.
func (b *Board) DIPScreen() *dipui.Screen {
	banks := []*byte{&b.DSW0, &b.DSW1}
	s := dipui.New(DIPSpec, func(i int) byte { return *banks[i] }, func(i int, v byte) { *banks[i] = v })
	s.OnReset = b.Reset
	return s
}
