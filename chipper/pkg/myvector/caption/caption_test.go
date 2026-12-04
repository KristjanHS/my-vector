package caption

import (
	"bytes"
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fforchino/vector-go-sdk/pkg/vectorpb"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"google.golang.org/grpc"
)

func TestFrameSize(t *testing.T) {
	if got := len(Frame("Mis ilm täna on?", "Tallinnas on täna kaks kraadi.")); got != W*H*2 {
		t.Fatalf("len = %d, want %d", got, W*H*2)
	}
}

// A missing glyph would draw the notdef box, so pixels alone cannot prove coverage: check the glyph index.
func TestEstonianGlyphs(t *testing.T) {
	for name, ttf := range map[string][]byte{"goregular": goregular.TTF, "gomedium": gomedium.TTF} {
		f, err := opentype.Parse(ttf)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range "õäöüšžÕÄÖÜŠŽ…" {
			if i, err := f.GlyphIndex(nil, r); err != nil || i == 0 {
				t.Errorf("%s: no glyph for %q", name, r)
			}
		}
	}
	blank := Frame("", "")
	for _, r := range "õäöüšž" {
		if bytes.Equal(Frame("", string(r)), blank) {
			t.Errorf("%q drew nothing", r)
		}
	}
}

func TestLinesTruncate(t *testing.T) {
	long := strings.Repeat("Tallinnas on täna pilves ja tuul puhub kuni kaheksa meetrit sekundis. ", 5)
	h, a := Lines(long, long)
	if !strings.HasSuffix(h, ellipsis) {
		t.Errorf("heard %q: want … suffix", h)
	}
	if len(a) != answerLines || !strings.HasSuffix(a[answerLines-1], ellipsis) {
		t.Errorf("answer %q: want %d lines ending in …", a, answerLines)
	}
	if _, a := Lines("Tere!", "Tere."); len(a) != 1 || a[0] != "Tere." {
		t.Errorf("short answer = %q, want [Tere.]", a)
	}
	if _, a := Lines("", strings.Repeat("ü", 200)); len(a) != 1 || !strings.HasSuffix(a[0], ellipsis) {
		t.Errorf("one unbreakable word = %q, want one line cut with …", a)
	}
}

type fakeDisplay struct {
	mu sync.Mutex
	n  int
}

func (f *fakeDisplay) DisplayFaceImageRGB(ctx context.Context, in *vectorpb.DisplayFaceImageRGBRequest, _ ...grpc.CallOption) (*vectorpb.DisplayFaceImageRGBResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.n++
	return &vectorpb.DisplayFaceImageRGBResponse{}, nil
}

func (f *fakeDisplay) count() int { f.mu.Lock(); defer f.mu.Unlock(); return f.n }

func TestHoldStops(t *testing.T) {
	d := &fakeDisplay{}
	stop := Hold(context.Background(), d, Frame("a", "b"))
	stop()
	n := d.count()
	if n != 1 {
		t.Fatalf("sends before stop = %d, want 1 (the immediate one)", n)
	}
	time.Sleep(holdEvery + 200*time.Millisecond)
	if d.count() != n {
		t.Fatalf("sent after stop: %d", d.count())
	}
}

// Run under -race (make check's go tests do not): overlapping Frame calls share the font faces.
func TestFrameConcurrent(t *testing.T) {
	want := Frame("Mis ilm täna on?", "Täna on päikeseline ja soe.")
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 5; i++ {
				if !bytes.Equal(Frame("Mis ilm täna on?", "Täna on päikeseline ja soe."), want) {
					t.Error("concurrent Frame differs")
					return
				}
			}
		}()
	}
	wg.Wait()
}
