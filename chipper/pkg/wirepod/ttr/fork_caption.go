package wirepod_ttr

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/myvector/caption"
)

// forkCaptionTTL bounds how long a turn's heard text captions later speech (a timer or action line long after is not its answer).
const forkCaptionTTL = 2 * time.Minute

type forkCaptionTurn struct {
	heard, answer string
	at            time.Time
}

// forkCaptions is each robot's current turn: heard from forkBegin, answer = the turn's first spoken sentence.
var forkCaptions = struct {
	sync.Mutex
	m map[string]*forkCaptionTurn
}{m: map[string]*forkCaptionTurn{}}

var forkCaptionNow = time.Now

func forkCaptionBegin(esn, heard string) {
	forkCaptions.Lock()
	defer forkCaptions.Unlock()
	forkCaptions.m[strings.ToLower(esn)] = &forkCaptionTurn{heard: heard, at: forkCaptionNow()}
}

// forkCaptionText is esn's live turn's heard text and answer start, said when it is the turn's first sentence.
func forkCaptionText(esn, said string) (heard, answer string, ok bool) {
	forkCaptions.Lock()
	defer forkCaptions.Unlock()
	t := forkCaptions.m[strings.ToLower(esn)]
	if t == nil || forkCaptionNow().Sub(t.at) > forkCaptionTTL {
		return "", "", false
	}
	if t.answer == "" {
		t.answer = said
	}
	return t.heard, t.answer, true
}

// forkCaptionHold shows esn's turn caption on d while said speaks, when on; the returned stop ends it.
func forkCaptionHold(ctx context.Context, d caption.Display, esn, said string, on bool) (stop func()) {
	if !on {
		return func() {}
	}
	heard, answer, ok := forkCaptionText(esn, said)
	if !ok {
		return func() {}
	}
	return caption.Hold(ctx, d, caption.Frame(heard, answer))
}
