package wirepod_ttr

import (
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/kercre123/wire-pod/chipper/pkg/myvector/prompt"
	"github.com/kercre123/wire-pod/chipper/pkg/myvector/search"
	openai "github.com/sashabaranov/go-openai"
)

// forkNewsOpener is the OllamaEt reply's prefilled opener on a news ask with web results (search-news-quality Q9/Q10).
// The model continues it; it is not spoken or remembered (user, 2026-12-05). The colon makes the continuation a
// sentence of its own: after the bare phrase it began "on …", after "Leidsin veebist värskeid uudiseid." 5/10 began
// "Näiteks" (chainprobe -search, 10 replies per opener, 0 refusals either way).
const forkNewsOpener = "Värskete uudiste järgi:"

// forkWebOpener is the opener on any other OllamaEt ask with a web block (L1, live-convo-fixes 2026-12-05).
const forkWebOpener = "Veebist leitu järgi:"

// forkPrefill holds esn's opener for its ask, set by forkAIReq after the search and taken by forkLLMStream.
var forkPrefill sync.Map // esn -> forkCannedReply{ask, opener}

// forkPrefillSet gives an OllamaEt ask with a web block (search.WebResults) its opener, the news one on a news ask;
// any other ask clears esn's.
func forkPrefillSet(esn, last, l, brain, block string, prev []string) {
	if brain != prompt.OllamaEt || !search.WebResults(block, l) {
		forkPrefill.Delete(esn)
		return
	}
	opener := forkWebOpener
	if search.NewsAsk(last, prev, l) {
		opener = forkNewsOpener
	}
	forkPrefill.Store(esn, forkCannedReply{ask: last, text: opener})
}

// forkPrefillFor takes esn's opener when it was built for req's last message: req gains it as a trailing assistant
// message (a copy; the caller's chat history keeps no prefill); the stream speaks only the continuation (forkCapStream).
// The copy also drops the remembered chat between the system message and the ask: with an earlier reply in it apertus
// repeated that reply's wording, or refused to search, instead of reading the web block (chainprobe -search, 2026-12-05). A follow-up's topic rides in the block (search.followQuery).
func forkPrefillFor(req openai.ChatCompletionRequest, esn string) (openai.ChatCompletionRequest, string, bool) {
	v, ok := forkPrefill.Load(esn)
	if !ok {
		return req, "", false
	}
	r := v.(forkCannedReply)
	if n := len(req.Messages); n == 0 || req.Messages[n-1].Content != r.ask || !forkPrefill.CompareAndDelete(esn, v) {
		return req, "", false
	}
	msgs := slices.Clone(req.Messages)
	if n := len(msgs); n > 2 && msgs[0].Role == openai.ChatMessageRoleSystem {
		msgs = append(msgs[:1], msgs[n-1])
	}
	req.Messages = append(msgs, openai.ChatCompletionMessage{Role: openai.ChatMessageRoleAssistant, Content: r.text})
	return req, r.text, true
}

// forkCapStream upper-cases the first letter of s's first non-blank content delta: the opener is never spoken (Ollama's
// deltas omit the prefill), so the continuation opens the reply and may start lower-case ("viimastel valimistel …").
type forkCapStream struct {
	s    forkRecv
	done bool
}

func (p *forkCapStream) Recv() (openai.ChatCompletionStreamResponse, error) {
	r, err := p.s.Recv()
	if err != nil || p.done || len(r.Choices) == 0 || strings.TrimSpace(r.Choices[0].Delta.Content) == "" {
		return r, err
	}
	p.done = true
	r.Choices[0].Delta.Content = forkCapFirst(r.Choices[0].Delta.Content)
	return r, nil
}

// forkCapFirst is c with its first letter upper-cased; unchanged when a digit or a mark comes before any letter.
func forkCapFirst(c string) string {
	for i, r := range c {
		if unicode.IsSpace(r) {
			continue
		}
		if unicode.IsLetter(r) {
			return c[:i] + string(unicode.ToUpper(r)) + c[i+len(string(r)):]
		}
		break
	}
	return c
}
