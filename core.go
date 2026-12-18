package main

import (
	"fmt"
	"sort"
	"strings"
)

// Experiment is a safe kitchen-table physics activity.
type Experiment struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Topic      string   `json:"topic"`
	Minutes    int      `json:"minutes"`
	Difficulty int      `json:"difficulty_1_3"`
	Materials  []string `json:"materials"`
	Measure    string   `json:"what_you_measure"`
	Safety     string   `json:"safety"`
	Steps      []string `json:"steps"`
}

var catalog = []Experiment{
	{"pendulum", "Pendulum period vs. length", "oscillation", 25, 1, []string{"string", "coins", "ruler", "phone timer"}, "period for 10 swings at 3 lengths", "Tape the string; keep swings small and away from faces.", []string{"Tie coins to the string as a bob.", "Measure length L, release from a small angle.", "Time 10 full swings, divide by 10.", "Repeat for 2 other lengths and compare with 2*pi*sqrt(L/g)."}},
	{"friction-ramp", "Friction ramp race", "forces", 20, 1, []string{"book", "coins", "ruler", "cloth"}, "slip angle on 3 surfaces", "Use a low ramp; nothing breakable as the slider.", []string{"Prop a book as a ramp.", "Place a coin stack on top and raise slowly.", "Note the angle where it slips.", "Repeat bare, on cloth and on paper; compare tan(angle) with friction."}},
	{"density-tower", "Density tower layers", "fluids", 30, 2, []string{"glass jar", "honey", "water", "cooking oil", "food coloring"}, "layer order and thickness", "Food only, no tasting after coloring; wipe spills (slippery).", []string{"Pour honey slowly into the jar.", "Add colored water over a spoon back.", "Add oil the same way.", "Drop a grape, a cork and a coin; note where each stops."}},
	{"sound-ruler", "Ruler twang pitch", "waves", 15, 1, []string{"ruler", "table", "phone timer"}, "pitch vs. overhang length", "Hold the ruler firmly; keep fingers clear of the vibrating end.", []string{"Clamp the ruler on the table edge.", "Flick the free end and listen.", "Shorten the overhang in steps.", "Note how pitch rises as length falls."}},
	{"shadow-sun", "Shadow clock", "optics", 40, 1, []string{"stick", "ruler", "chalk", "phone timer"}, "shadow length every 10 minutes", "Never look directly at the Sun.", []string{"Stand the stick upright on flat ground.", "Mark the shadow tip with chalk.", "Repeat every 10 minutes.", "Plot length vs. time; find the shortest shadow (solar noon)."}},
	{"paper-bridge", "Paper bridge load test", "structures", 35, 2, []string{"paper", "coins", "books", "ruler"}, "coins held before collapse, flat vs. folded", "Coins only as load; no glass weights.", []string{"Bridge two books with one flat sheet.", "Add coins one by one until it sags.", "Fold a second sheet accordion-style.", "Compare loads: geometry beats material."}},
	{"ice-melt", "Insulation ice race", "heat", 45, 1, []string{"ice cubes", "cloth", "foil", "glass jar", "phone timer"}, "melt time wrapped vs. bare", "Dry hands for foil; mop melt water.", []string{"Put one ice cube bare, one in cloth, one in foil.", "Start the timer together.", "Check every 5 minutes.", "Rank insulators and explain conduction vs. radiation."}},
	{"balloon-static", "Balloon static pickup", "electricity", 15, 1, []string{"balloon", "cloth", "paper"}, "paper bits lifted vs. rubbing time", "Latex allergy check; keep balloons from small children.", []string{"Cut tiny paper bits.", "Rub the balloon on cloth/hair for 10 s.", "Hover over the bits and count lifted.", "Repeat with 20 s and 30 s of rubbing."}},
}

type Input struct {
	Materials []string `json:"materials"`
	Minutes   int      `json:"minutes"`
	Topic     string   `json:"topic,omitempty"`
}

type Plan struct {
	Experiment Experiment `json:"experiment"`
	Score      int        `json:"score"`
	Have       []string   `json:"materials_you_have"`
	Missing    []string   `json:"materials_missing"`
	FitsTime   bool       `json:"fits_your_time"`
}

type Result struct {
	ReferenceDate string `json:"reference_date"`
	Plans         []Plan `json:"plans"`
	Note          string `json:"note"`
}

func analyze(in Input) (Result, error) {
	if in.Minutes < 0 { return Result{}, fmt.Errorf("minutes must be >= 0") }
	have := map[string]bool{}
	for _, m := range in.Materials { have[strings.ToLower(strings.TrimSpace(m))] = true }
	var plans []Plan
	for _, e := range catalog {
		if in.Topic != "" && !strings.EqualFold(e.Topic, in.Topic) { continue }
		p := Plan{Experiment: e, FitsTime: in.Minutes == 0 || e.Minutes <= in.Minutes}
		for _, m := range e.Materials {
			if have[m] { p.Have = append(p.Have, m) } else { p.Missing = append(p.Missing, m) }
		}
		if p.Have == nil { p.Have = []string{} }
		if p.Missing == nil { p.Missing = []string{} }
		p.Score = len(p.Have)*10 - len(p.Missing)*6 - e.Difficulty
		if p.FitsTime { p.Score += 5 } else { p.Score -= 8 }
		plans = append(plans, p)
	}
	if len(plans) == 0 { return Result{}, fmt.Errorf("no experiment for topic %q", in.Topic) }
	sort.SliceStable(plans, func(i, j int) bool { return plans[i].Score > plans[j].Score })
	return Result{"2026-12-18", plans, "Kitchen-safe by design: no mains electricity, no open flame, no chemicals beyond food. An adult should supervise children."}, nil
}

func demoResult() Result {
	r, _ := analyze(Input{Materials: []string{"string", "coins", "ruler", "phone timer", "book", "cloth", "paper"}, Minutes: 45})
	return r
}
