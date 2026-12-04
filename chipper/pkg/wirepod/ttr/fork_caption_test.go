package wirepod_ttr

import (
	"bytes"
	"context"
	"sync"
	"testing"
	"time"

	"github.com/fforchino/vector-go-sdk/pkg/vectorpb"
	"github.com/kercre123/wire-pod/chipper/pkg/myvector/caption"
	"google.golang.org/grpc"
)

type fakeFace struct {
	mu     sync.Mutex
	frames [][]byte
}

func (f *fakeFace) DisplayFaceImageRGB(_ context.Context, in *vectorpb.DisplayFaceImageRGBRequest, _ ...grpc.CallOption) (*vectorpb.DisplayFaceImageRGBResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.frames = append(f.frames, in.FaceData)
	return &vectorpb.DisplayFaceImageRGBResponse{}, nil
}

func (f *fakeFace) got() [][]byte { f.mu.Lock(); defer f.mu.Unlock(); return f.frames }

func TestForkCaptionHold(t *testing.T) {
	const esn = "00e20142"
	forkCaptionBegin(esn, "Mis ilm täna on?")

	off := &fakeFace{}
	forkCaptionHold(context.Background(), off, esn, "Täna on päikeseline.", false)()
	if len(off.got()) != 0 {
		t.Fatalf("setting off: %d face sends, want 0", len(off.got()))
	}

	on := &fakeFace{}
	forkCaptionHold(context.Background(), on, esn, "Täna on päikeseline.", true)()
	forkCaptionHold(context.Background(), on, esn, "Homme sajab.", true)()
	want := caption.Frame("Mis ilm täna on?", "Täna on päikeseline.")
	if f := on.got(); len(f) != 2 || !bytes.Equal(f[0], want) || !bytes.Equal(f[1], want) {
		t.Fatalf("setting on: %d sends, want 2 of the turn's first-sentence frame", len(f))
	}

	none := &fakeFace{}
	forkCaptionHold(context.Background(), none, "no-turn-esn", "x", true)()
	if len(none.got()) != 0 {
		t.Fatalf("no turn: %d sends, want 0", len(none.got()))
	}
}

func TestForkCaptionTTL(t *testing.T) {
	now := time.Now()
	forkCaptionNow = func() time.Time { return now }
	t.Cleanup(func() { forkCaptionNow = time.Now })
	forkCaptionBegin("ttl", "q")
	now = now.Add(forkCaptionTTL + time.Second)
	if _, _, ok := forkCaptionText("ttl", "a"); ok {
		t.Fatal("caption live past forkCaptionTTL")
	}
}
