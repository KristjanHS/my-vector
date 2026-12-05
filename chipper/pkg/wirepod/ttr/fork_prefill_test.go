package wirepod_ttr

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/myvector/lang"
	"github.com/kercre123/wire-pod/chipper/pkg/myvector/search"
	"github.com/kercre123/wire-pod/chipper/pkg/vars"
	openai "github.com/sashabaranov/go-openai"
)

type fakeDeltas []string

func (f *fakeDeltas) Recv() (openai.ChatCompletionStreamResponse, error) {
	if len(*f) == 0 {
		return openai.ChatCompletionStreamResponse{}, io.EOF
	}
	c := (*f)[0]
	*f = (*f)[1:]
	return openai.ChatCompletionStreamResponse{Choices: []openai.ChatCompletionStreamChoice{{Delta: openai.ChatCompletionStreamChoiceDelta{Content: c}}}}, nil
}

func usePrefillFakes(t *testing.T, block string, deltas ...string) *[]openai.ChatCompletionRequest {
	t.Helper()
	oldS, oldF := forkSearch, forkOpenStream
	t.Cleanup(func() { forkSearch, forkOpenStream = oldS, oldF; forkPrefill.Delete("esn") })
	forkSearch = func(string, []string, string, string, *time.Location) string { return block }
	var sent []openai.ChatCompletionRequest
	forkOpenStream = func(_ *openai.Client, _ context.Context, req openai.ChatCompletionRequest) (forkRecv, error) {
		sent = append(sent, req)
		d := fakeDeltas(deltas)
		return &d, nil
	}
	return &sent
}

func spokenText(t *testing.T, s forkRecv) string {
	t.Helper()
	var out string
	for {
		r, err := s.Recv()
		if errors.Is(err, io.EOF) {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		out += r.Choices[0].Delta.Content
	}
}

// An OllamaEt news ask with a web block sends the opener and speaks only its continuation, first letter raised; the
// caller's request keeps no prefill.
func TestForkAIReqPrefill(t *testing.T) {
	lang.UseForTest(t, lang.Estonian)
	useKnowledge(t, "custom", ollamaEndpoint, "qwen3.5:4b")
	useBotClock(t, "Europe/Tallinn")
	sent := usePrefillFakes(t, "Värsked veebitulemused:\n- err.ee, 10.11: Nvidia aktsia langes", "", " nvidia aktsia on langenud.", " Lõpp.")
	ask := "otsi uudiseid Nvidia aktsia kohta"
	req := CreateAIReq(ask, "esn", false, false)
	n := len(req.Messages)
	s, err := forkLLMStream(nil, context.Background(), req, "esn")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := spokenText(t, s), " Nvidia aktsia on langenud. Lõpp."; got != want {
		t.Errorf("spoken %q, want %q", got, want)
	}
	if len(*sent) != 1 {
		t.Fatalf("%d LLM calls, want 1", len(*sent))
	}
	m := (*sent)[0].Messages
	if len(m) != n+1 || m[n].Role != openai.ChatMessageRoleAssistant || m[n].Content != forkNewsOpener || m[n-1].Content != req.Messages[n-1].Content {
		t.Errorf("sent messages end %+v, want the ask then the assistant opener", m[len(m)-2:])
	}
	if len(req.Messages) != n || req.Messages[n-1].Role == openai.ChatMessageRoleAssistant {
		t.Error("the caller's request (its chat history) must keep no prefill")
	}
	if _, ok := forkPrefill.Load("esn"); ok {
		t.Error("the stream must consume the opener")
	}
}

// A prefilled web turn is sent without the remembered chat: apertus copied an earlier reply's wording, or refused,
// instead of reading the fresh web block (chainprobe -search replay, 2026-12-05); a turn without the opener keeps the chat.
func TestForkPrefillDropsRememberedChat(t *testing.T) {
	lang.UseForTest(t, lang.Estonian)
	useKnowledge(t, "custom", ollamaEndpoint, "qwen3.5:4b")
	useBotClock(t, "Europe/Tallinn")
	old := vars.RememberedChats
	t.Cleanup(func() { vars.RememberedChats = old })
	vars.RememberedChats = []vars.RememberedChat{{ESN: "esn", Chats: []openai.ChatCompletionMessage{
		{Role: openai.ChatMessageRoleUser, Content: "tiibade tootjate uudised"},
		{Role: openai.ChatMessageRoleAssistant, Content: "Värskete uudiste järgi on tiibade tootjate uudised olulised."},
	}}}
	web := "Värsked veebitulemused:\n- err.ee, 10.11: Nvidia aktsia langes"
	for _, c := range []struct {
		ask, block, opener string
		want               []string // roles sent
	}{
		{"otsi uudiseid Nvidia aktsia kohta", web, forkNewsOpener, []string{"system", "user", "assistant"}},
		{"otsi Nvidia asutaja nime", web, forkWebOpener, []string{"system", "user", "assistant"}},
		{"räägi nali", "", "", []string{"system", "user", "assistant", "user"}},
	} {
		sent := usePrefillFakes(t, c.block, "on langenud.")
		req := CreateAIReq(c.ask, "esn", false, false)
		before := slices.Clone(req.Messages)
		if _, err := forkLLMStream(nil, context.Background(), req, "esn"); err != nil {
			t.Fatal(err)
		}
		if !slices.EqualFunc(before, req.Messages, func(a, b openai.ChatCompletionMessage) bool { return a.Role == b.Role && a.Content == b.Content }) {
			t.Errorf("%q: the caller's request changed (the trim must work on a copy)", c.ask)
		}
		if m := (*sent)[0].Messages; c.opener != "" && (len(m) != 3 || m[1].Content != c.ask || m[2].Content != c.opener) {
			t.Errorf("%q: sent %+v, want the system message, this ask, the opener %q", c.ask, m[1:], c.opener)
		}
		var roles []string
		for _, m := range (*sent)[0].Messages {
			roles = append(roles, m.Role)
		}
		if !slices.Equal(roles, c.want) {
			t.Errorf("%q sent roles %v, want %v", c.ask, roles, c.want)
		}
		if m := (*sent)[0].Messages; c.block != "" && (m[0].Role != openai.ChatMessageRoleSystem || !strings.Contains(m[0].Content, "Nvidia aktsia langes")) {
			t.Errorf("%q: the system message must keep the web block", c.ask)
		}
		if len(req.Messages) != 4 {
			t.Errorf("%q: the caller's request holds %d messages, want its 4 (system, chat, ask)", c.ask, len(req.Messages))
		}
	}
}

// No opener without a web block, for a weather block, in en, or for another ask's stream.
func TestForkPrefillSkips(t *testing.T) {
	lang.UseForTest(t, lang.Estonian)
	useKnowledge(t, "custom", ollamaEndpoint, "qwen3.5:4b")
	useBotClock(t, "Europe/Tallinn")
	news := "otsi uudiseid Nvidia aktsia kohta"
	for name, c := range map[string]struct{ block, ask string }{
		"no block":    {"", news},
		"unavailable": {search.Unavailable(lang.Estonian), news},
		"not found":   {search.NotFound(lang.Estonian), news},
		"weather":     {"Live weather in Tallinn (Open-Meteo):\nNow: 3°C, overcast, wind 9 km/h.", "kui külm õues on?"},
	} {
		usePrefillFakes(t, c.block)
		CreateAIReq(c.ask, "esn", false, false)
		if _, ok := forkPrefill.Load("esn"); ok {
			t.Errorf("%s: want no opener", name)
		}
	}

	sent := usePrefillFakes(t, "Värsked veebitulemused:\n- ERR", "Vastus.")
	CreateAIReq(news, "esn", false, false)
	other := openai.ChatCompletionRequest{Messages: []openai.ChatCompletionMessage{{Role: openai.ChatMessageRoleUser, Content: "räägi nali"}}}
	s, _ := forkLLMStream(nil, context.Background(), other, "esn")
	if got := spokenText(t, s); got != "Vastus." || len((*sent)[0].Messages) != 1 {
		t.Errorf("another ask's stream: spoken %q, %d messages; want no opener", got, len((*sent)[0].Messages))
	}

	lang.UseForTest(t, lang.English)
	usePrefillFakes(t, "Fresh web results:\n- Reuters")
	CreateAIReq("search news about Nvidia stocks", "esn", false, false)
	if _, ok := forkPrefill.Load("esn"); ok {
		t.Error("en brain: want no opener")
	}
}

// The reply's first letter is raised past leading spaces; a digit or a mark before any letter leaves it alone.
func TestForkCapFirst(t *testing.T) {
	for in, want := range map[string]string{"on hea.": "On hea.", " õhtul sajab.": " Õhtul sajab.", "Amazon plaanib": "Amazon plaanib",
		"2026. aasta valimistel": "2026. aasta valimistel", "„postimees” kirjutab": "„postimees” kirjutab", "": "", " ": " "} {
		if got := forkCapFirst(in); got != want {
			t.Errorf("%q -> %q, want %q", in, got, want)
		}
	}
	d := fakeDeltas{"", " ", "esimene.", " teine."}
	if got, want := spokenText(t, &forkCapStream{s: &d}), " Esimene. teine."; got != want {
		t.Errorf("stream %q, want %q: only the first letter of the reply is raised", got, want)
	}
}
