package wirepod_ttr

import (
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
