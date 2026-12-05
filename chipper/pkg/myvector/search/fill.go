package search

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
	"github.com/kercre123/wire-pod/chipper/pkg/myvector/lang"
)

// Timeout bounds the whole Fill on the voice path (plan W10).
var Timeout = 2500 * time.Millisecond

// NewsTimeout replaces Timeout on a news ask: Tavily's news mode answers in 3.4–4.8 s (search-news-quality N9).
var NewsTimeout = 5000 * time.Millisecond

var logf = logger.Println

// keptf logs one line per kept hit with its matched topic words.
var keptf = logger.Println

// weatherPlace is c.WeatherPlace up to any comma (Open-Meteo geocodes a bare name: "Tartu, Estonia" →
// "Tartu"), else zone's city.
func weatherPlace(c Config, zone *time.Location) string {
	p, _, _ := strings.Cut(c.WeatherPlace, ",")
	if p = strings.TrimSpace(p); p != "" {
		return p
	}
	return ZoneCity(zone)
}

// ZoneCity is an IANA zone's city ("Europe/Tallinn" → "Tallinn", "America/New_York" → "New York"); "" for
// zones without one (UTC, Local).
func ZoneCity(zone *time.Location) string {
	if zone == nil {
		return ""
	}
	name := zone.String()
	i := strings.LastIndexByte(name, '/')
	if i < 0 {
		return ""
	}
	return strings.ReplaceAll(name[i+1:], "_", " ")
}

var errCapped = errors.New("capped")

func geocode(ctx context.Context, st *State, place string) (Place, error) {
	if p, ok := st.place(place); ok {
		return p, nil
	}
	if !st.Take("open-meteo", time.Now()) {
		return Place{}, errCapped
	}
	p, err := Geocode(ctx, place)
	if err == nil {
		st.setPlace(place, p)
	}
	return p, err
}

// CachedGeocode is Geocode through the saved places and the open-meteo quota (W5, W17).
func CachedGeocode(ctx context.Context, place string) (Place, error) {
	return geocode(ctx, current(), place)
}

// QuotaForecast is FetchForecast after an open-meteo Take (W5, W17).
func QuotaForecast(ctx context.Context, lat, lon float64) (Forecast, error) {
	return forecast(ctx, current(), lat, lon)
}

func forecast(ctx context.Context, st *State, lat, lon float64) (Forecast, error) {
	if !st.Take("open-meteo", time.Now()) {
		return Forecast{}, errCapped
	}
	return FetchForecast(ctx, lat, lon)
}

// Unavailable is the W8 {search} block when no provider answered.
func Unavailable(l string) string {
	reply := "English"
	if l == lang.Estonian {
		reply = "Estonian"
	}
	return "Live lookup failed: no web or weather data right now. If the question needs live data, say briefly in " +
		reply + " that you can't look it up right now; never guess current facts."
}

// NotFound is the {search} block when a provider answered and no hit was on the ask's topic (N6): a mis-heard
// topic word, not an outage.
func NotFound(l string) string {
	reply := "English"
	if l == lang.Estonian {
		reply = "Estonian"
	}
	return "The web search worked but found nothing on this topic. Say briefly in " + reply + " that you found " +
		"nothing about it, naming the topic as you heard it, and ask them to say it again; don't say the search is " +
		"broken and never guess current facts."
}

// HasResults: block is a web or weather block, not "", Unavailable or NotFound.
func HasResults(block, l string) bool {
	return block != "" && block != Unavailable(l) && block != NotFound(l)
}

// WebResults: block is a web block (HasResults, not a WeatherBlock).
func WebResults(block, l string) bool {
	return HasResults(block, l) && !strings.HasPrefix(block, weatherHead)
}

// chain is c.Provider (when one is named) then DefaultOrder, deduplicated, keeping providers with a key / URL.
func chain(c Config) []Provider {
	var ps []Provider
	seen := map[string]bool{}
	for _, name := range append([]string{c.Provider}, DefaultOrder...) {
		if p, ok := c.ProviderFor(name); ok && !seen[name] {
			seen[name] = true
			ps = append(ps, p)
		}
	}
	return ps
}

// Fill is the {search} block for sentence after the user's prev asks (newest first): a fresh cached block, else
// Weather from Open-Meteo or Live / Recent over chain under one Timeout (a news ask races the chain under NewsTimeout
// and merges, search-news-quality Q4/N9); "" for class None or Live / Recent with provider off, NotFound when
// a provider answered with no on-topic hit, Unavailable when none answered.
func Fill(sentence string, prev []string, l, brain string, zone *time.Location) string {
	class := RouteAfter(sentence, prev, l)
	c := LoadConfig()
	if class == None || (class != Weather && c.Provider == "off") {
		return ""
	}
	st := current()
	start := time.Now()
	q, topic := followQuery(sentence, prev, l)
	// Web blocks are sized per brain (W9). Weather skips the persisted block cache: its RAM forecast memo is the cache,
	// and the lookup keeps it warm for WeatherReply's memo-only read (N12).
	key := brain + " " + topic + " " + sentence
	if topic != "" && class != Weather {
		logf("myvector: search topic", topic)
	}
	if class != Weather {
		if b, ok := st.Get(class, key, start); ok {
			logf("myvector: search", class.String(), "cache", "ok", time.Since(start).Milliseconds())
			return b
		}
	}
	d := Timeout
	if q.News && class != Weather {
		d = NewsTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), d)
	defer cancel()
	var block string
	var empty atomic.Bool // a provider answered with no on-topic hit
	note := func(err error) error {
		if errors.Is(err, errNoResults) {
			empty.Store(true)
		}
		return err
	}
	switch {
	case class == Weather:
		block = attempt(ctx, class, "open-meteo", func() (string, error) { return weather(ctx, st, weatherPlace(c, zone), zone) })
	case q.News:
		block = Block(brain, race(ctx, class, st, chain(c), q, l, note), matchText(q, l))
	default:
		block = firstBlock(ctx, class, st, chain(c), q, l, brain, start, note)
	}
	if block == "" && empty.Load() {
		return NotFound(l)
	}
	if block == "" {
		return Unavailable(l)
	}
	if class != Weather {
		st.Put(class, key, block, time.Now())
	}
	return block
}

// firstBlock is the first non-empty block down ps, "" when none answered on topic or ctx ran out.
func firstBlock(ctx context.Context, class Class, st *State, ps []Provider, q Query, l, brain string, start time.Time, note func(error) error) string {
	for _, p := range ps {
		if ctx.Err() != nil {
			logf("myvector: search", class.String(), p.Name(), "timeout", time.Since(start).Milliseconds())
			return ""
		}
		block := attempt(ctx, class, p.Name(), func() (string, error) {
			rs, err := look(ctx, st, p, q, l)
			if err != nil {
				return "", note(err)
			}
			if b := Block(brain, rs, matchText(q, l)); b != "" {
				return b, nil
			}
			return "", note(errNoResults)
		})
		if block != "" {
			return block
		}
	}
	return ""
}

var errNoResults = errors.New("no results")

// look is lookOnce, plus one retry of an empty SearXNG news set as the same keywords without news mode
// (search-news-quality N9).
func look(ctx context.Context, st *State, p Provider, q Query, l string) ([]Result, error) {
	rs, err := lookOnce(ctx, st, p, q, l)
	if errors.Is(err, errNoResults) && q.News && p.Name() == "searxng" {
		logf("myvector: search fallback", p.Name(), "keywords")
		q.News = false
		if rs, err2 := lookOnce(ctx, st, p, q, l); err2 == nil || errors.Is(err2, errNoResults) {
			return rs, err2
		}
		return nil, err // the news lookup answered; a failed retry is not an outage
	}
	return rs, err
}

// matchText is the text q's hits are matched against: either provider may answer an et ask in English.
func matchText(q Query, l string) string {
	if l == lang.Estonian {
		return q.Text + " " + English(q.Text)
	}
	return q.Text
}

// lookOnce is one provider's search after its quota Take; SearXNG gets English(q) on an et-EE news ask (Q3). Results
// sharing no stem with the query are dropped, and a set left empty is "no results" (search-news-quality N6).
func lookOnce(ctx context.Context, st *State, p Provider, q Query, l string) ([]Result, error) {
	if !st.Take(p.Name(), time.Now()) {
		return nil, errCapped
	}
	words := matchText(q, l)
	if p.Name() == "searxng" && l == lang.Estonian && q.News {
		q.Text = English(q.Text)
	}
	rs, err := p.Search(ctx, q, l, SnippetsClaude)
	if err != nil {
		return nil, err
	}
	if kept := Relevant(rs, words); len(kept) < len(rs) {
		logf("myvector: search relevance", p.Name(), "dropped", len(rs)-len(kept), "of", len(rs))
		rs = kept
	}
	for _, r := range rs {
		hit, _ := Matched(r, words)
		keptf("myvector: search kept", p.Name(), r.URL, strings.Join(hit, ","))
	}
	if len(rs) == 0 {
		return nil, errNoResults
	}
	return rs, nil
}

// race runs every provider at once until ctx ends and merges their results (Q4); note sees each lookup's error.
func race(ctx context.Context, class Class, st *State, ps []Provider, q Query, l string, note func(error) error) []Result {
	sets := make([][]Result, len(ps))
	var wg sync.WaitGroup
	for i, p := range ps {
		wg.Add(1)
		go func(i int, p Provider) {
			defer wg.Done()
			attempt(ctx, class, p.Name(), func() (string, error) {
				rs, err := look(ctx, st, p, q, l)
				sets[i] = rs
				return "ok", note(err)
			})
		}(i, p)
	}
	wg.Wait()
	return merge(sets...)
}

// merge interleaves sets in order (first of each, then second, …), dropping repeated URLs (a result without a URL
// is always kept).
func merge(sets ...[]Result) []Result {
	var out []Result
	seen := map[string]bool{}
	for i := 0; ; i++ {
		more := false
		for _, s := range sets {
			if i >= len(s) {
				continue
			}
			more = true
			if u := strings.TrimRight(s[i].URL, "/"); u == "" || !seen[u] {
				seen[u] = true
				out = append(out, s[i])
			}
		}
		if !more {
			return out
		}
	}
}

// attempt runs one provider's lookup and logs its W14 line.
func attempt(ctx context.Context, class Class, name string, look func() (string, error)) string {
	start := time.Now()
	block, err := look()
	line := []any{"myvector: search", class.String(), name, "ok", time.Since(start).Milliseconds()}
	switch {
	case errors.Is(err, errCapped):
		line[3] = "capped"
	case errors.Is(err, context.DeadlineExceeded) || (err != nil && ctx.Err() != nil):
		line[3] = "timeout"
	case err != nil:
		line[3] = "err"
		line = append(line, err.Error())
	}
	logf(line...)
	if err != nil {
		return ""
	}
	return block
}

// weather is place's WeatherBlock from today on (a memo fetched before midnight starts at yesterday, N12), else
// from the forecast's first day when today isn't among its days.
func weather(ctx context.Context, st *State, place string, zone *time.Location) (string, error) {
	p, f, err := weatherData(ctx, st, place)
	if err != nil {
		return "", err
	}
	if g, ok := fromToday(f, placeToday(p, zone, weatherClock())); ok {
		f = g
	}
	return WeatherBlock(p.Name, f), nil
}

// weatherData is place's geocode + forecast, from st's memo when fresh.
func weatherData(ctx context.Context, st *State, place string) (Place, Forecast, error) {
	if place == "" {
		return Place{}, Forecast{}, errors.New("no weather place: set search.weather_place")
	}
	if p, f, ok := st.memoGet(place, time.Now()); ok {
		return p, f, nil
	}
	p, err := geocode(ctx, st, place)
	if err != nil {
		return Place{}, Forecast{}, err
	}
	f, err := forecast(ctx, st, p.Lat, p.Lon)
	if err != nil {
		return Place{}, Forecast{}, err
	}
	st.memoPut(place, p, f, time.Now())
	return p, f, nil
}
