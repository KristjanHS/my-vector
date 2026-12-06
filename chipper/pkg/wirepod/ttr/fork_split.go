package wirepod_ttr

import (
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// forkSplitSentence cuts the first finished sentence off the LLM stream buffer (both stream loops
// in kgsim.go and kgsim_cmds.go). Upstream split at the first '.' of any kind, so "kell 10.10" or
// "3.14" became two spoken sentences ("kell 10." … "10."). Not ends here: a '.' between two digits,
// a '.' before a-z (delfi.ee) or a digit's '.' before a lowercase word (2. detsembril); a '.' at the
// buffer end, or a digit's '.' before only spaces, waits for the next chunk. A sentence ends at
// ... .' ." . ? or !, and everything after it stays in rest (upstream dropped text past a second
// separator in the same buffer); the loops call it until no sentence is left. A list number ("1." of
// 1–2 digits at a line start) ends nothing and is dropped from the sentence (L10).
func forkSplitSentence(buf string) (sentence, rest string, ok bool) {
	s := strings.TrimLeftFunc(buf, unicode.IsSpace)
	for i := 0; i < len(s); i++ {
		end := 0
		switch s[i] {
		case '?', '!':
			end = i + 1
		case '.':
			after := strings.TrimLeftFunc(s[i+1:], unicode.IsSpace)
			digit := i > 0 && forkIsDigit(s[i-1])
			switch {
			case digit && forkListNumber(s, i):
				continue // "1. Tee vett." — list numbering, not a sentence
			case strings.HasPrefix(s[i:], "..."):
				end = i + 3
			case i+1 == len(s), digit && (after == "" || forkIsDigit(s[i+1]) || forkStartsLower(after)),
				s[i+1] >= 'a' && s[i+1] <= 'z':
				continue // 10.10, city24.ee, 2. detsembril — or one still streaming in
			case i+1 < len(s) && (s[i+1] == '\'' || s[i+1] == '"'):
				end = i + 2
			default:
				end = i + 1
			}
		default:
			continue
		}
		return forkUnlist(s[:end]), s[end:], true
	}
	return "", buf, false
}

// forkFlushHeld: at the end of the stream, text still in the buffer (a sentence held by
// forkSplitSentence, e.g. one ending in "2026.") becomes the last chunk before the reply is
// logged and remembered; held is that chunk, for forkSignalHeld. With no chunks yet,
// forkFlushUnpunctuated handles it instead.
func forkFlushHeld(chunks []string, tail string) (_ []string, _ string, held string) {
	if len(chunks) == 0 || strings.TrimSpace(tail) == "" {
		return chunks, tail, ""
	}
	held = forkUnlist(tail)
	return append(chunks, held), "", held
}

// forkCutTail is tail without its unfinished last sentence, for a reply the reply cap cut off
// (finish_reason "length"). A '.' at the very end counts as a sentence end: no more
// text is coming. With none (no sentence spoken yet) a tail with no finished sentence stays whole:
// a fragment beats "no response".
func forkCutTail(tail string, none bool) string {
	var kept []string
	buf := tail
	for s, r, ok := forkSplitSentence(buf); ok; s, r, ok = forkSplitSentence(buf) {
		kept, buf = append(kept, s), r
	}
	if rest := forkUnlist(buf); strings.HasSuffix(rest, ".") {
		kept = append(kept, rest) // held by forkSplitSentence at the buffer end
	}
	if len(kept) == 0 && none {
		return forkUnlist(tail)
	}
	return strings.Join(kept, " ")
}

// forkDropCut runs at the end of a stream (both loops) before forkFlushHeld: when the cap cut the
// reply, the tail keeps only its finished sentences and full becomes the text that will be spoken,
// so upstream's "content after the last punctuation mark" check adds nothing back.
func forkDropCut(cut bool, chunks []string, full, tail *string) {
	forkDropCutIf(cut, len(chunks) == 0, chunks, full, tail)
}

func forkDropCutIf(cut, none bool, chunks []string, full, tail *string) {
	if !cut {
		return
	}
	*tail = forkCutTail(*tail, none)
	*full = strings.TrimSpace(strings.Join(append(chunks[:len(chunks):len(chunks)], *tail), " "))
	logger.Println("myvector llm: reply hit the cap; unfinished last sentence dropped")
}

// forkHeldWait bounds forkSignalHeld's send.
var forkHeldWait = time.Second

// forkSignalHeld wakes a speak loop that already spoke every chunk and waits on speakReady:
// without it the held last sentence is never spoken and the loop blocks forever. Call it after
// fullRespSlice holds the chunk. The send is in a goroutine with a timeout, so it never blocks
// the stream goroutine; a loop still speaking finds the chunk in the slice by itself.
func forkSignalHeld(speakReady chan string, held string) {
	if held == "" {
		return
	}
	timeout := time.After(forkHeldWait)
	go func() {
		select {
		case speakReady <- held:
		case <-timeout:
		}
	}()
}

// forkListNum is a list number at a line start, for forkUnlist to drop.
var forkListNum = regexp.MustCompile(`(^|\n)[ \t]*\d{1,2}\.[ \t]+`)

// forkUnlist is a chunk trimmed and without its line-start list numbers: every split and flush path speaks through it (L10).
func forkUnlist(s string) string { return strings.TrimSpace(forkListNum.ReplaceAllString(s, "$1")) }

// forkListNumber reports whether the '.' at s[i] closes a 1–2 digit number that starts a line.
func forkListNumber(s string, i int) bool {
	j := i
	for j > 0 && forkIsDigit(s[j-1]) {
		j--
	}
	if i-j > 2 {
		return false
	}
	k := j
	for k > 0 && (s[k-1] == ' ' || s[k-1] == '\t') {
		k--
	}
	return k == 0 || s[k-1] == '\n'
}

// forkExtraBit appends upstream's "content after the last punctuation mark" as forkUnlist keeps it, only when it holds
// text: a whitespace-only remainder was spoken as an empty TTS request (tts 400, L13).
func forkExtraBit(chunks []string, bit string) []string {
	if bit = forkUnlist(bit); bit == "" {
		return chunks
	}
	return append(chunks, bit)
}

func forkIsDigit(c byte) bool { return c >= '0' && c <= '9' }

func forkStartsLower(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return unicode.IsLower(r)
}
