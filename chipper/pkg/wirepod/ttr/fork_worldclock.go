package wirepod_ttr

import (
	"fmt"
	"strings"
	"time"
)

// forkClockCities: et-EE inessive (the last word of a two-word name) → its spoken form and IANA zone.
var forkClockCities = map[string][2]string{
	"tokyos": {"Tokyos", "Asia/Tokyo"}, "tokios": {"Tokyos", "Asia/Tokyo"}, "pekingis": {"Pekingis", "Asia/Shanghai"},
	"shanghais": {"Shanghais", "Asia/Shanghai"}, "hongkongis": {"Hongkongis", "Asia/Hong_Kong"},
	"singapuris": {"Singapuris", "Asia/Singapore"}, "soulis": {"Soulis", "Asia/Seoul"}, "delhis": {"Delhis", "Asia/Kolkata"},
	"dubais": {"Dubais", "Asia/Dubai"}, "bangkokis": {"Bangkokis", "Asia/Bangkok"}, "istanbulis": {"Istanbulis", "Europe/Istanbul"},
	"sydneys": {"Sydneys", "Australia/Sydney"}, "kairos": {"Kairos", "Africa/Cairo"}, "moskvas": {"Moskvas", "Europe/Moscow"},
	"londonis": {"Londonis", "Europe/London"}, "dublinis": {"Dublinis", "Europe/Dublin"}, "lissabonis": {"Lissabonis", "Europe/Lisbon"},
	"pariisis": {"Pariisis", "Europe/Paris"}, "berliinis": {"Berliinis", "Europe/Berlin"}, "roomas": {"Roomas", "Europe/Rome"},
	"madridis": {"Madridis", "Europe/Madrid"}, "amsterdamis": {"Amsterdamis", "Europe/Amsterdam"},
	"brüsselis": {"Brüsselis", "Europe/Brussels"}, "viinis": {"Viinis", "Europe/Vienna"}, "prahas": {"Prahas", "Europe/Prague"},
	"varssavis": {"Varssavis", "Europe/Warsaw"}, "stockholmis": {"Stockholmis", "Europe/Stockholm"}, "oslos": {"Oslos", "Europe/Oslo"},
	"kopenhaagenis": {"Kopenhaagenis", "Europe/Copenhagen"}, "ateenas": {"Ateenas", "Europe/Athens"},
	"helsingis": {"Helsingis", "Europe/Helsinki"}, "riias": {"Riias", "Europe/Riga"}, "vilniuses": {"Vilniuses", "Europe/Vilnius"},
	"kiievis": {"Kiievis", "Europe/Kiev"}, "yorgis": {"New Yorgis", "America/New_York"},
	"washingtonis": {"Washingtonis", "America/New_York"}, "torontos": {"Torontos", "America/Toronto"},
	"chicagos": {"Chicagos", "America/Chicago"}, "angeleses": {"Los Angeleses", "America/Los_Angeles"},
	"franciscos": {"San Franciscos", "America/Los_Angeles"},
}

// forkClockAskWords are the only words a world-clock ask may hold beside "kell" / "kella" / "kellaaeg" and one forkClockCities name.
var forkClockAskWords = map[string]bool{"mis": true, "on": true, "palju": true, "praegu": true, "nüüd": true, "hetkel": true,
	"ütle": true, "palun": true, "seal": true, "new": true, "los": true, "san": true}

var forkClockHours = []string{"", "üks", "kaks", "kolm", "neli", "viis", "kuus", "seitse", "kaheksa", "üheksa", "kümme",
	"üksteist", "kaksteist", "kolmteist", "neliteist", "viisteist", "kuusteist"}

// forkClockNow is the world-clock reply's clock; a var so tests pin it.
var forkClockNow = time.Now

// forkClockReply is the spoken et-EE answer to "mis kell on <city>s?" for a forkClockCities name, with its lead over
// home's clock; false for any other ask (the local et model computed wrong hours, R6).
func forkClockReply(sentence string, home *time.Location) (string, bool) {
	var city [2]string
	kell := false
	for _, w := range strings.Fields(strings.ToLower(sentence)) {
		w = strings.Trim(w, ".,?!")
		c, isCity := forkClockCities[w]
		switch {
		case w == "":
		case w == "kell" || w == "kella" || w == "kellaaeg":
			kell = true
		case isCity && city[0] == "":
			city = c
		case !forkClockAskWords[w]:
			return "", false
		}
	}
	if !kell || city[0] == "" {
		return "", false
	}
	loc, err := time.LoadLocation(city[1])
	if err != nil {
		return "", false
	}
	now := forkClockNow()
	there := now.In(loc)
	_, a := there.Zone()
	_, b := now.In(home).Zone()
	mins := (a - b) / 60
	side := "ees"
	if mins < 0 {
		side, mins = "taga", -mins
	}
	h, half := mins/60, mins%60 == 30
	if mins%30 != 0 || h >= len(forkClockHours) {
		return "", false
	}
	gap := "sama mis meil"
	switch {
	case h == 0 && half:
		gap = "pool tundi meist " + side
	case half:
		gap = forkClockHours[h] + " ja pool tundi meist " + side
	case h == 1:
		gap = "üks tund meist " + side
	case h > 1:
		gap = forkClockHours[h] + " tundi meist " + side
	}
	return fmt.Sprintf("%s on kell %d:%02d, %s.", city[0], there.Hour(), there.Minute(), gap), true
}
