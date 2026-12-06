package wirepod_ttr

import (
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

// forkRepeatOpeners start a repeat ask; every later word must be in forkRepeatWords (L9).
var forkRepeatOpeners = map[string]bool{"korda": true, "repeat": true}

// forkRepeatWords may follow a repeat opener; "what did you say about cats?" has words outside it and stays an LLM ask.
var forkRepeatWords = map[string]bool{
	"oma": true, "eelmist": true, "eelmine": true, "viimast": true, "juttu": true, "vastust": true, "seda": true,
	"see": true, "üle": true, "palun": true, "veel": true, "uuesti": true, "kord": true, "mida": true, "mis": true,
	"sa": true, "ütlesid": true, "just": true, "osa": true,
	"that": true, "it": true, "please": true, "again": true, "the": true, "last": true, "your": true, "answer": true,
	"part": true, "what": true, "you": true, "said": true, "of": true,
}

// forkRepeatPhrases are whole repeat asks once forkRepeatFillers are dropped.
var forkRepeatPhrases = map[string]bool{"mida sa ütlesid": true, "mis sa ütlesid": true, "what did you say": true,
	"say that again": true}

var forkRepeatFillers = map[string]bool{"palun": true, "just": true, "please": true, "sorry": true, "uuesti": true}

// forkRepeatEnd words ask for the reply's last 2 sentences.
var forkRepeatEnd = map[string]bool{"lõpuosa": true, "lõppu": true, "lõpp": true, "lõpust": true, "end": true,
	"ending": true}

// forkRepeatReply is the newest remembered reply for a repeat ask (its last 2 sentences for an end ask), no LLM (L9).
func forkRepeatReply(ask string, chats []openai.ChatCompletionMessage) (string, bool) {
	var words, kept []string
	for _, w := range strings.Fields(strings.ToLower(ask)) {
		if w = strings.Trim(w, ".,?!"); w != "" {
			words = append(words, w)
			if !forkRepeatFillers[w] {
				kept = append(kept, w)
			}
		}
	}
	if len(words) == 0 {
		return "", false
	}
	end, ok := false, forkRepeatPhrases[strings.Join(kept, " ")]
	if !ok && forkRepeatOpeners[words[0]] {
		ok = true
		for _, w := range words[1:] {
			switch {
			case forkRepeatEnd[w]:
				end = true
			case !forkRepeatWords[w]:
				ok = false
			}
		}
	}
	if !ok {
		return "", false
	}
	for i := len(chats) - 1; i >= 0; i-- {
		if c := chats[i]; c.Role == openai.ChatMessageRoleAssistant && strings.TrimSpace(c.Content) != "" {
			if end {
				return forkLastSentences(c.Content, 2), true
			}
			return strings.TrimSpace(c.Content), true
		}
	}
	return "", false
}

// forkLastSentences is text's last n sentences as forkSplitSentence cuts them.
func forkLastSentences(text string, n int) string {
	var s []string
	buf := text
	for x, r, ok := forkSplitSentence(buf); ok; x, r, ok = forkSplitSentence(buf) {
		s, buf = append(s, x), r
	}
	if rest := strings.TrimSpace(buf); rest != "" {
		s = append(s, rest)
	}
	if len(s) > n {
		s = s[len(s)-n:]
	}
	return strings.Join(s, " ")
}
