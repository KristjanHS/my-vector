package wirepod_ttr

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestForkSplitSentence(t *testing.T) {
	for _, c := range []struct{ buf, sentence, rest string }{
		{"Kell on 10.10. Ilm", "Kell on 10.10.", " Ilm"},
		{"Pii on 3.14! Jah", "Pii on 3.14!", " Jah"},
		{"Tere. Kuidas läheb? Hästi", "Tere.", " Kuidas läheb? Hästi"}, // the rest is kept, not dropped
		{"Oota... nüüd", "Oota...", " nüüd"},
		{`Ta ütles "jah." Siis`, `Ta ütles "jah."`, " Siis"},
		{"Mis kell on?", "Mis kell on?", ""},
		{"Aasta on 2026. Nüüd", "Aasta on 2026.", " Nüüd"},                       // digit then space: a sentence end
		{"Vaata city24.ee/kuulutus. Seal", "Vaata city24.ee/kuulutus.", " Seal"}, // logged shape; delfi.ee guards the a-z clause
		{"Ta sai 1. öösel auhinna. Siis", "Ta sai 1. öösel auhinna.", " Siis"},   // non-ASCII lowercase
		{"Loe delfi.ee lehelt. Siis", "Loe delfi.ee lehelt.", " Siis"},
		{"See oli 2. detsembril. Siis", "See oli 2. detsembril.", " Siis"},
		{"nt. see", "nt.", " see"}, // only a digit's '.' joins a lowercase word
		{"Tere. ", "Tere.", " "},
		{"1. Tee vett. 2", "Tee vett.", " 2"},                                 // L10: a list number is no sentence
		{"Sammud:\n1. Tee vett.\n2. Söö.", "Sammud:\nTee vett.", "\n2. Söö."}, // logged shape: "\n   1."
		{"Aasta 2026. Nüüd", "Aasta 2026.", " Nüüd"},
	} {
		s, r, ok := forkSplitSentence(c.buf)
		if !ok || s != c.sentence || r != c.rest {
			t.Errorf("forkSplitSentence(%q) = %q, %q, %v; want %q, %q", c.buf, s, r, ok, c.sentence, c.rest)
		}
	}
	for _, buf := range []string{"Kell on 10.", "Kell on 10.1", "Pii on 3", "  ", "Vaata city24.", "Loe delfi.", "Oli 2. ", "Tere.", "1. Tee", "\n2. "} {
		if s, r, ok := forkSplitSentence(buf); ok {
			t.Errorf("forkSplitSentence(%q) = %q, %q, true; want held", buf, s, r)
		}
	}
}

// forkStream runs chunks through the stream loop's steps: one split per chunk, then the EOF flush.
func forkStream(chunks ...string) []string {
	out, _ := forkStreamCut(false, chunks...)
	return out
}

// forkStreamCut is forkStream with the EOF forkDropCut; full is the loop's fullfullRespText after it.
func forkStreamCut(cut bool, chunks ...string) (out []string, full string) {
	buf := ""
	for _, c := range chunks {
		buf += c
		full += c
		for s, r, ok := forkSplitSentence(buf); ok; s, r, ok = forkSplitSentence(buf) {
			out, buf = append(out, s), r
		}
	}
	forkDropCut(cut, out, &full, &buf)
	out, buf, _ = forkFlushHeld(out, buf)
	out, _ = forkFlushUnpunctuated(out, buf)
	return out, full
}

func TestForkCutTail(t *testing.T) {
	for _, c := range []struct {
		tail string
		none bool
		want string
	}{
		{" Ta lendas koju. Ja siis", true, "Ta lendas koju."},
		{" Ja siis", false, ""},
		{" Ja siis", true, "Ja siis"}, // nothing said yet: the fragment beats silence
		{" Aasta on 2026.", false, "Aasta on 2026."},
		{" Kell on 10.1", false, ""}, // a number cut mid-way is not a sentence end
		{" Kell on 10.10. Siis", false, "Kell on 10.10."},
		{"Siin:\n1. Tee.\n2. Söö.", false, "Siin:\nTee. Söö."}, // L10: the held last item speaks no number
		{"\n2. Söö", true, "Söö"},
	} {
		if got := forkCutTail(c.tail, c.none); got != c.want {
			t.Errorf("forkCutTail(%q, %v) = %q, want %q", c.tail, c.none, got, c.want)
		}
	}
}

func TestForkDropCut(t *testing.T) {
	for _, c := range []struct {
		cut    bool
		chunks []string
		want   []string
	}{
		{true, []string{"Lohe elas mäel.", " Ta lendas", " koju ja"}, []string{"Lohe elas mäel."}},
		{false, []string{"Lohe elas mäel.", " Ta lendas"}, []string{"Lohe elas mäel.", "Ta lendas"}},
		{true, []string{"Lohe elas", " mäel ja"}, []string{"Lohe elas mäel ja"}},
		{true, []string{"Tere.", " Aasta on 2026", "."}, []string{"Tere.", "Aasta on 2026."}},
	} {
		got, full := forkStreamCut(c.cut, c.chunks...)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("forkStreamCut(%v, %q) = %q, want %q", c.cut, c.chunks, got, c.want)
		}
		if spoken := strings.Join(got, " "); c.cut && full != spoken {
			t.Errorf("cut %q: full = %q, want the spoken %q (else upstream adds the tail back)", c.chunks, full, spoken)
		}
	}
}

func TestForkStreamKeepsNumbers(t *testing.T) {
	for _, c := range []struct {
		chunks []string
		want   []string
	}{
		{[]string{"Kell", " on", " 10", ".", "10", ".", " Ilus", " päev", "."}, []string{"Kell on 10.10.", "Ilus päev."}},
		{[]string{"Pii on 3", ".", "14", " ehk", " nii", ". Jah", "."}, []string{"Pii on 3.14 ehk nii.", "Jah."}},
		{[]string{"Tere", ".", " Aasta on 2026", "."}, []string{"Tere.", "Aasta on 2026."}}, // held to EOF, then flushed
		{[]string{"Kell on 10", ".", "10", "."}, []string{"Kell on 10.10."}},
		{[]string{"Tere. Kuidas läheb? Hästi! Jah.", " Ok", "."}, []string{"Tere.", "Kuidas läheb?", "Hästi!", "Jah.", "Ok."}},
		{[]string{"Vaata city24", ".", "ee/x", ". See oli 2", ".", " ", "detsembril", "."},
			[]string{"Vaata city24.ee/x.", "See oli 2. detsembril."}},
	} {
		if got := forkStream(c.chunks...); !reflect.DeepEqual(got, c.want) {
			t.Errorf("forkStream(%q) = %q, want %q", c.chunks, got, c.want)
		}
	}
}

// A speak loop that caught up waits on speakReady; the held last sentence must wake it.
func TestForkSignalHeldWakesWaitingLoop(t *testing.T) {
	ch := make(chan string)
	chunks, tail, held := forkFlushHeld([]string{"Tere!"}, " Kell on 10.10.")
	if want := []string{"Tere!", "Kell on 10.10."}; !reflect.DeepEqual(chunks, want) || tail != "" || held != "Kell on 10.10." {
		t.Fatalf("forkFlushHeld = %q, %q, %q", chunks, tail, held)
	}
	forkSignalHeld(ch, held)
	select {
	case got := <-ch:
		if got != held {
			t.Errorf("speakReady got %q, want %q", got, held)
		}
	case <-time.After(time.Second):
		t.Fatal("speak loop never woken: the held sentence would hang it")
	}
}

// No receiver (the loop is still speaking): the signal gives up instead of leaking, and nothing to flush sends nothing.
func TestForkSignalHeldGivesUp(t *testing.T) {
	old := forkHeldWait
	forkHeldWait = 10 * time.Millisecond
	t.Cleanup(func() { forkHeldWait = old })
	ch := make(chan string)
	forkSignalHeld(ch, "x")
	time.Sleep(50 * time.Millisecond)
	select {
	case <-ch:
		t.Error("signal still pending after forkHeldWait")
	default:
	}
	if _, _, held := forkFlushHeld([]string{"Tere."}, "  "); held != "" {
		t.Errorf("forkFlushHeld with a blank tail held %q", held)
	}
}

func TestForkStreamListReply(t *testing.T) {
	got := forkStream("Sammud:\n   1", ". Tee vett.\n   2. Söö", " hästi.\n")
	if want := []string{"Sammud:\nTee vett.", "Söö hästi."}; !reflect.DeepEqual(got, want) {
		t.Errorf("list reply = %q; want %q", got, want)
	}
}

// L10: the last list item, held at the buffer end and flushed at EOF, speaks no number; a mid-line "2." stays.
func TestForkStreamListTail(t *testing.T) {
	for _, c := range []struct {
		in   string
		want []string
	}{
		{"Siin:\n1. Tee.\n2. Söö.", []string{"Siin:\nTee.", "Söö."}},
		{"Siin:\n1. Tee.\n2. Söö", []string{"Siin:\nTee.", "Söö"}},
		{"2. Söö", []string{"Söö"}},
		{"Siin:\n1. Tee.\nLõpp on 2. detsembril", []string{"Siin:\nTee.", "Lõpp on 2. detsembril"}},
		{"Kohtume 2. detsembril.", []string{"Kohtume 2. detsembril."}},
	} {
		if got := forkStream(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("forkStream(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	if got := forkExtraBit([]string{"Tee."}, "\n2. Söö"); !reflect.DeepEqual(got, []string{"Tee.", "Söö"}) {
		t.Errorf("extra bit list item = %q", got)
	}
}

func TestForkExtraBit(t *testing.T) {
	if got := forkExtraBit([]string{"Tere."}, "\n  "); len(got) != 1 {
		t.Errorf("blank remainder appended: %q", got)
	}
	if got := forkExtraBit([]string{"Tere."}, "jah"); len(got) != 2 {
		t.Errorf("text remainder dropped: %q", got)
	}
}
