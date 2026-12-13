package wirepod_ttr

import (
	"strings"
	"testing"

	"github.com/kercre123/wire-pod/chipper/pkg/myvector/lang"
	"github.com/kercre123/wire-pod/chipper/pkg/myvector/prompt"
	"github.com/kercre123/wire-pod/chipper/pkg/vars"
	openai "github.com/sashabaranov/go-openai"
)

// A repeat ask gets the newest remembered reply (the end ask its last 2 sentences) as a canned reply, any brain (L9).
func TestForkRepeat(t *testing.T) {
	old := vars.RememberedChats
	t.Cleanup(func() { vars.RememberedChats = old; forkCanned.Delete("e1") })
	vars.RememberedChats = nil
	user := func(s string) openai.ChatCompletionMessage {
		return openai.ChatCompletionMessage{Role: openai.ChatMessageRoleUser, Content: s}
	}
	ai := func(s string) openai.ChatCompletionMessage {
		return openai.ChatCompletionMessage{Role: openai.ChatMessageRoleAssistant, Content: s}
	}
	PlaceChat(vars.RememberedChat{ESN: "e1", Chats: []openai.ChatCompletionMessage{
		user("räägi pikalt"), ai("Vana pikk vastus. Teine lause. Kolmas lause. Neljas lause."),
		user("ja siis?"), ai("Uus vastus. Kell on 10.10. Lõpp on 2. detsembril. Viimane lause"),
	}})
	full := "Uus vastus. Kell on 10.10. Lõpp on 2. detsembril. Viimane lause"
	tail := "Lõpp on 2. detsembril. Viimane lause"
	for ask, want := range map[string]string{
		"korda oma eelmist juttu lõpuosa.":   tail,
		"korda.":                             full,
		"Korda seda palun uuesti":            full,
		"mida sa ütlesid?":                   full,
		"mis sa just ütlesid?":               full,
		"repeat that":                        full,
		"Repeat the end.":                    tail,
		"what did you say?":                  full,
		"palun korda":                        full,
		"Vabandust, mida sa ütlesid?":        full,
		"vabandage, korda palun":             full,
		"korda oma eelmist juttu lõpu osa":   tail,
		"repeat the last part":               tail,
		"korda viimast osa":                  tail,
		"repeat your last answer":            full,
		"vabandust":                          "",
		"palun ütle teist korda":             "",
		"what did you say about cats?":       "",
		"ütle teist korda tere.":             "",
		"korda mulle viiest korrutustabelit": "",
		"räägi nali":                         "",
	} {
		for _, brain := range []string{prompt.OllamaEt, prompt.Ollama} {
			forkCannedSet("e1", ask, lang.Estonian, brain)
			got := ""
			if v, ok := forkCanned.Load("e1"); ok {
				got = v.(forkCannedReply).text
			}
			if got != want {
				t.Errorf("%s %q: canned %q, want %q", brain, ask, got, want)
			}
		}
	}
	vars.RememberedChats = nil
	forkCannedSet("e1", "korda.", lang.Estonian, prompt.OllamaEt)
	if _, ok := forkCanned.Load("e1"); ok {
		t.Error("no remembered reply: the repeat ask must stay an LLM ask")
	}
}

// A canned repeat speaks its remembered questions (G2 is off for it) and none of its {{commands}}; the turn after it
// filters again; a list reply's last sentences carry no list number (L9, L10).
func TestForkRepeatSpoken(t *testing.T) {
	old := vars.RememberedChats
	t.Cleanup(func() { vars.RememberedChats = old; forkCanned.Delete("e2"); forkRepeatTaken.Delete("e2") })
	q := "Kas tahad veel midagi teada?"
	for reply, want := range map[string]string{
		"Esimene lause. Teine lause. " + q: "Esimene lause. Teine lause. " + q,
		q:                                  q,
		"Vaatan. {{getImage||front}} Näen tassi.\n{{playAnimation||happy}}  Jah": "Vaatan. Näen tassi.\n Jah",
	} {
		vars.RememberedChats = nil
		// q is remembered before every reply: the turn after any of them has a question to filter
		PlaceChat(vars.RememberedChat{ESN: "e2", Chats: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleUser, Content: "tere"}, {Role: openai.ChatMessageRoleAssistant, Content: q},
			{Role: openai.ChatMessageRoleUser, Content: "räägi"}, {Role: openai.ChatMessageRoleAssistant, Content: reply}}})
		forkCannedSet("e2", "korda", lang.Estonian, prompt.OllamaEt)
		cs, ok := forkCannedStreamFor(openai.ChatCompletionRequest{Messages: []openai.ChatCompletionMessage{{Content: "korda"}}}, "e2")
		if !ok {
			t.Fatalf("%q: no canned repeat", reply)
		}
		if got := forkProbeSpoken(cs.text, false, forkRepeatFilter("e2")); got != strings.ReplaceAll(want, "\n ", " ") {
			t.Errorf("%q repeated: spoken %q, want %q", reply, got, want)
		}
		if cs.text != want {
			t.Errorf("%q repeated: canned text %q, want %q", reply, cs.text, want)
		}
		full := q
		if !forkRepeatFilter("e2").drop(q, "", nil, &full) {
			t.Errorf("%q repeated: the turn after it lost its G2 filter", reply)
		}
	}
	if got := forkLastSentences("Siin:\n1. Tee.\n2. Söö.", 2); got != "Siin:\nTee. Söö." {
		t.Errorf("forkLastSentences list = %q, want %q", got, "Siin:\nTee. Söö.")
	}
}
