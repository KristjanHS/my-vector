// Package caption draws text on Vector's 184×96 face screen: the heard question on top, the answer below.
package caption

import (
	"context"
	"image"
	"image/color"
	"image/draw"
	"strings"
	"sync"
	"time"

	"github.com/fforchino/vector-go-sdk/pkg/vectorpb"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"google.golang.org/grpc"
)

const (
	W, H        = 184, 96
	pad         = 4
	fontSize    = 16
	lineH       = 21
	answerLines = 3
	ellipsis    = "…"
)

var (
	heardColor  = color.RGBA{0x9a, 0xa4, 0xb0, 0xff}
	answerColor = color.White
	ruleColor   = color.RGBA{0x30, 0x80, 0xc0, 0xff}
)

// faces' opentype.Face values are not safe for concurrent use: every use holds mu.
var faces struct {
	once          sync.Once
	mu            sync.Mutex
	heard, answer font.Face
}

func loadFaces() {
	faces.once.Do(func() {
		faces.heard = mustFace(goregular.TTF)
		faces.answer = mustFace(gomedium.TTF)
	})
}

func mustFace(ttf []byte) font.Face {
	f, err := opentype.Parse(ttf)
	if err != nil {
		panic(err) // embedded font: fails on every run or never
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: fontSize, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		panic(err)
	}
	return face
}

// Lines is heard cut to one line and answer wrapped to answerLines, each cut with "…" when it overflows.
func Lines(heard, answer string) (h string, a []string) {
	loadFaces()
	faces.mu.Lock()
	defer faces.mu.Unlock()
	return lines(heard, answer)
}

func lines(heard, answer string) (h string, a []string) {
	width := fixed.I(W - 2*pad)
	if hl := wrap(faces.heard, heard, width, 1); len(hl) > 0 {
		h = hl[0]
	}
	return h, wrap(faces.answer, answer, width, answerLines)
}

// wrap breaks s into at most max lines of width w; the last line ends in "…" when words remain.
func wrap(f font.Face, s string, w fixed.Int26_6, max int) []string {
	words := strings.Fields(s)
	var out []string
	for len(words) > 0 && len(out) < max {
		line := ""
		for len(words) > 0 {
			next := strings.TrimSpace(line + " " + words[0])
			if line != "" && font.MeasureString(f, next) > w {
				break
			}
			line, words = next, words[1:]
		}
		out = append(out, fit(f, line, w, len(out) == max-1 && len(words) > 0))
	}
	return out
}

// fit cuts line to width w by runes, appending "…" when cut or when more must be signalled.
func fit(f font.Face, line string, w fixed.Int26_6, more bool) string {
	if !more && font.MeasureString(f, line) <= w {
		return line
	}
	r := []rune(line)
	for len(r) > 0 && font.MeasureString(f, string(r)+ellipsis) > w {
		r = r[:len(r)-1]
	}
	return strings.TrimRight(string(r), " ,.;:") + ellipsis
}

// Frame renders heard (dim, one line) over a rule and answer (white, up to three lines) as big-endian RGB565, W·H·2 bytes.
func Frame(heard, answer string) []byte {
	loadFaces()
	faces.mu.Lock()
	defer faces.mu.Unlock()
	h, a := lines(heard, answer)
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	draw.Draw(img, img.Bounds(), image.Black, image.Point{}, draw.Src)
	text(img, faces.heard, heardColor, h, 0)
	draw.Draw(img, image.Rect(pad, lineH+2, W-pad, lineH+3), image.NewUniform(ruleColor), image.Point{}, draw.Src)
	for i, l := range a {
		text(img, faces.answer, answerColor, l, i+1)
	}
	out := make([]byte, 0, W*H*2)
	for i := 0; i < len(img.Pix); i += 4 {
		r, g, b := uint16(img.Pix[i]), uint16(img.Pix[i+1]), uint16(img.Pix[i+2])
		px := (r>>3)<<11 | (g>>2)<<5 | b>>3
		out = append(out, byte(px>>8), byte(px))
	}
	return out
}

// text draws s on row (0 = heard; answer rows sit 6 px lower, below the rule).
func text(img draw.Image, f font.Face, c color.Color, s string, row int) {
	y := (row+1)*lineH - 5
	if row > 0 {
		y += 6
	}
	d := font.Drawer{Dst: img, Src: image.NewUniform(c), Face: f, Dot: fixed.P(pad, y)}
	d.DrawString(s)
}

// Display is the one Conn method captions use.
type Display interface {
	DisplayFaceImageRGB(ctx context.Context, in *vectorpb.DisplayFaceImageRGBRequest, opts ...grpc.CallOption) (*vectorpb.DisplayFaceImageRGBResponse, error)
}

const (
	holdEvery = 2 * time.Second
	holdFor   = 2500 // ms: outlasts holdEvery, so the frame never drops between sends
)

// Hold shows frame now and re-sends it every holdEvery until the returned stop runs; the face returns ≤ holdFor ms after.
func Hold(ctx context.Context, d Display, frame []byte) (stop func()) {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	send := func() {
		sctx, c := context.WithTimeout(ctx, holdEvery)
		defer c()
		d.DisplayFaceImageRGB(sctx, &vectorpb.DisplayFaceImageRGBRequest{FaceData: frame, DurationMs: holdFor, InterruptRunning: true})
	}
	go func() {
		defer close(done)
		t := time.NewTicker(holdEvery)
		defer t.Stop()
		for send(); ; {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				send()
			}
		}
	}()
	return func() { cancel(); <-done }
}
