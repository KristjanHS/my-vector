package wirepod_ttr

import (
	"strings"
	"time"

	"github.com/fforchino/vector-go-sdk/pkg/vector"
	"github.com/kercre123/wire-pod/chipper/pkg/logger"
	"github.com/kercre123/wire-pod/chipper/pkg/myvector/lang"
	"github.com/kercre123/wire-pod/chipper/pkg/myvector/voice"
)

// forkSayText speaks an LLM answer in the current language's saved T1 voice (DoSayText's hook, plan B3); an interrupt cuts it.
// With the captions setting on, the turn caption shows while it speaks (forkCaptionHold).
func forkSayText(input string, robot *vector.Vector) error {
	from, s, ctx := time.Now(), voice.Current(), forkSpeakCtx(robot)
	stop := forkCaptionHold(ctx, robot.Conn, robot.Cfg.SerialNo, input, s.Captions)
	used, err := voice.Speak(ctx, robot, input, s.For(lang.Current()))
	stop()
	forkListening.Spoken(robot.Cfg.SerialNo, from, time.Now())
	if err != nil {
		logger.Println("myvector voice " + used + ": " + err.Error())
	} else if strings.HasPrefix(used, voice.Fallback) {
		logger.Println("myvector voice " + used)
	}
	return err
}
