package wirepod_ttr

import (
	"regexp"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

// forkRepeatOpeners start a repeat ask after fillers; every later word must be in forkRepeatWords (L9).
var forkRepeatOpeners = map[string]bool{"korda": true, "repeat": true}

// forkRepeatWords may follow a repeat opener; "what did you say about cats?" has words outside it and stays an LLM ask.
var forkRepeatWords = map[string]bool{
	"oma": true, "eelmist": true, "eelmine": true, "viimast": true, "viimane": true, "juttu": true, "vastust": true,
	"seda": true, "see": true, "üle": true, "palun": true, "veel": true, "uuesti": true, "kord": true, "mida": true,
	"mis": true, "sa": true, "ütlesid": true, "just": true, "osa": true,
	"that": true, "it": true, "please": true, "again": true, "the": true, "last": true, "your": true, "answer": true,
	"part": true, "what": true, "you": true, "said": true, "of": true,
}

// forkRepeatPhrases are whole repeat asks once forkRepeatFillers are dropped.
var forkRepeatPhrases = map[string]bool{"mida sa ütlesid": true, "mis sa ütlesid": true, "what did you say": true,
	"say that again": true}

var forkRepeatFillers = map[string]bool{"palun": true, "just": true, "please": true, "sorry": true, "uuesti": true,
	"vabandust": true, "vabandage": true}

// forkRepeatEnd words ask for the reply's last 2 sentences; so do "last part", "viimane/viimast osa" (forkRepeatLast).
var forkRepeatEnd = map[string]bool{"lõpuosa": true, "lõppu": true, "lõpp": true, "lõpust": true, "lõpu": true,
	"end": true, "ending": true}

var forkRepeatLast = map[string]bool{"last": true, "viimane": true, "viimast": true}

// forkRepeatCmd is a {{command}} tag of a remembered reply: a replay must not retake a photo or rerun an action.
var forkRepeatCmd = regexp.MustCompile(`\{\{.*?\}\}`)

var forkRepeatSpaces = regexp.MustCompile(`[ \t]+`)

// forkRepeatReply is the newest remembered reply for a repeat ask (its last 2 sentences for an end ask), no LLM (L9).
func forkRepeatReply(ask string, chats []openai.ChatCompletionMessage) (string, bool) {
	var kept []string
	for _, w := range strings.Fields(strings.ToLower(ask)) {
		if w = strings.Trim(w, ".,?!"); w != "" && !forkRepeatFillers[w] {
			kept = append(kept, w)
		}
	}
	if len(kept) == 0 {
		return "", false
	}
	end, ok := false, forkRepeatPhrases[strings.Join(kept, " ")]
	if !ok && forkRepeatOpeners[kept[0]] {
		ok = true
		for i, w := range kept[1:] {
			switch {
			case forkRepeatEnd[w], (w == "part" || w == "osa") && forkRepeatLast[kept[i]]:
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
			text := strings.TrimSpace(forkRepeatSpaces.ReplaceAllString(forkRepeatCmd.ReplaceAllString(c.Content, " "), " "))
			if end {
				return forkLastSentences(text, 2), true
			}
			return text, true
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
	if rest := forkUnlist(buf); rest != "" {
		s = append(s, rest)
	}
	if len(s) > n {
		s = s[len(s)-n:]
	}
	return strings.Join(s, " ")
}
