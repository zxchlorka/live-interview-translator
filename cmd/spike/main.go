// spike measures the real pipeline before the app exists. Throwaway.
//
//	GEMINI_API_KEY=... go run ./cmd/spike -out "BlackHole 2ch"
//
// Mic → Live (target -to) → audio to -out device, transcripts to stdout.
// System audio → second Live session (target -from) → text only.
// Prints the delay from the end of your phrase to the first translated audio.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
	"github.com/zxchlorka/live-interview-translator/internal/keystore"
	"github.com/zxchlorka/live-interview-translator/internal/translate"
	"github.com/zxchlorka/live-interview-translator/internal/translate/gemini"
)

func main() {
	model := flag.String("model", "gemini-4-live-translate", "Live model")
	to := flag.String("to", "en", "language the other side hears")
	from := flag.String("from", "ru", "language you read")
	out := flag.String("out", "BlackHole 2ch", "output device name (substring) for your translated voice")
	voice := flag.String("voice", "Kore", "preset voice; empty = echo your voice")
	noSystem := flag.Bool("nosystem", false, "skip the system-audio pipeline")
	dur := flag.Duration("dur", 3*time.Minute, "stop after this long")
	flag.Parse()

	key := os.Getenv("GEMINI_API_KEY")
	if key == "" {
		var err error
		if key, err = keystore.Get("gemini"); err != nil {
			log.Fatalf("no key: set GEMINI_API_KEY or save one in the app (%v)", err)
		}
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	ctx, cancelDur := context.WithTimeout(ctx, *dur)
	defer cancelDur()
	tr := gemini.New(key, *model)
	if err := tr.Validate(ctx); err != nil {
		log.Fatalf("key: %v", err)
	}

	outID := findOutput(*out)
	v := translate.Voice{Mode: "echo"}
	if *voice != "" {
		v = translate.Voice{Mode: "preset", Preset: *voice}
	}
	me, err := tr.Open(ctx, translate.Config{TargetLang: *to, Voice: v, ReturnAudio: true})
	if err != nil {
		log.Fatalf("open me: %v", err)
	}
	player, err := audio.NewPlayer(outID, me.OutputRate())
	if err != nil {
		log.Fatalf("player: %v", err)
	}
	defer player.Close()
	mic, _ := audio.NewMic("")
	micCh, err := mic.Start(ctx)
	if err != nil {
		log.Fatalf("mic: %v", err)
	}

	var mu sync.Mutex
	var lastVoice, phraseEnd time.Time
	var delays []time.Duration
	waiting := false

	go func() { // mic → Live, track end of phrase by RMS
		for fr := range micCh {
			now := time.Now()
			mu.Lock()
			if audio.RMS(fr) > 0.02 {
				lastVoice, waiting = now, false
			} else if !lastVoice.IsZero() && !waiting && now.Sub(lastVoice) > 300*time.Millisecond {
				phraseEnd, waiting = lastVoice, true
			}
			mu.Unlock()
			if me.Send(fr) != nil {
				return
			}
		}
	}()
	go func() {
		for ev := range me.Events() {
			switch ev.Kind {
			case translate.EvAudio:
				mu.Lock()
				if waiting {
					d := time.Since(phraseEnd)
					delays = append(delays, d)
					waiting = false
					fmt.Printf("  [delay %v]\n", d.Round(10*time.Millisecond))
				}
				mu.Unlock()
				player.Write(ev.Audio)
			case translate.EvSourceFinal:
				fmt.Printf("%s ME   : %s\n", ts(), ev.Text)
			case translate.EvTargetFinal:
				fmt.Printf("%s ME→%s: %s\n", ts(), *to, ev.Text)
			case translate.EvSourcePartial, translate.EvTargetPartial:
				fmt.Printf("%s   ~ %q\n", ts(), ev.Text)
			case translate.EvError:
				fmt.Printf("%s ME error: %v\n", ts(), ev.Err)
			case translate.EvClosed:
				fmt.Printf("%s ME closed\n", ts())
			}
		}
	}()

	if !*noSystem {
		them, err := tr.Open(ctx, translate.Config{TargetLang: *from})
		if err != nil {
			log.Fatalf("open them: %v", err)
		}
		sys, _ := audio.NewSystem("")
		sysCh, err := sys.Start(ctx)
		if err != nil {
			log.Fatalf("system audio: %v (grant Screen Recording to your terminal)", err)
		}
		go func() {
			for fr := range sysCh {
				if them.Send(fr) != nil {
					return
				}
			}
		}()
		go func() {
			for ev := range them.Events() {
				switch ev.Kind {
				case translate.EvSourceFinal:
					fmt.Printf("%s THEM : %s\n", ts(), ev.Text)
				case translate.EvTargetFinal:
					fmt.Printf("%s THEM→%s: %s\n", ts(), *from, ev.Text)
				case translate.EvError:
					fmt.Printf("%s THEM error: %v\n", ts(), ev.Err)
				case translate.EvClosed:
					fmt.Printf("%s THEM closed\n", ts())
				}
			}
		}()
	}

	fmt.Printf("speaking for %v... Ctrl+C to stop early\n", *dur)
	<-ctx.Done()
	mu.Lock()
	defer mu.Unlock()
	if len(delays) > 0 {
		sort.Slice(delays, func(i, j int) bool { return delays[i] < delays[j] })
		fmt.Printf("phrases %d, delay median %v, p90 %v\n", len(delays),
			delays[len(delays)/2].Round(10*time.Millisecond), delays[len(delays)*9/10].Round(10*time.Millisecond))
	}
}

func ts() string { return time.Now().Format("15:04:05.000") }

func findOutput(name string) string {
	outs, err := audio.ListOutputs()
	if err != nil {
		log.Fatal(err)
	}
	for _, d := range outs {
		if strings.Contains(strings.ToLower(d.Name), strings.ToLower(name)) {
			return d.ID
		}
	}
	log.Fatalf("output %q not found; have %v", name, outs)
	return ""
}
