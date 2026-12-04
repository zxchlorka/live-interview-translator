// audiocheck records 5 seconds of system audio and microphone into
// system.wav and mic.wav in the current directory, to verify capture by ear.
package main

import (
	"context"
	"encoding/binary"
	"flag"
	"log"
	"os"
	"sync"
	"time"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
)

func main() {
	dur := flag.Duration("d", 5*time.Second, "duration")
	source := flag.String("source", "", "bundle ID of the app to capture; empty = all system audio")
	list := flag.Bool("list", false, "list devices and sources, then exit")
	flag.Parse()

	if *list {
		ins, _ := audio.ListInputs()
		outs, _ := audio.ListOutputs()
		srcs, err := audio.ListSources()
		log.Printf("inputs: %v\noutputs: %v\nsources: %v (err %v)", ins, outs, srcs, err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), *dur)
	defer cancel()
	sys, _ := audio.NewSystem(*source)
	mic, _ := audio.NewMic("")
	var wg sync.WaitGroup
	for name, c := range map[string]audio.Capture{"system.wav": sys, "mic.wav": mic} {
		ch, err := c.Start(ctx)
		if err != nil {
			log.Printf("%s: %v", name, err)
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			var pcm []int16
			for fr := range ch {
				pcm = append(pcm, fr...)
			}
			if err := writeWAV(name, pcm); err != nil {
				log.Printf("%s: %v", name, err)
				return
			}
			log.Printf("%s: %.1f s, RMS %.3f", name, float64(len(pcm))/audio.SampleRate, audio.RMS(pcm))
		}()
	}
	wg.Wait()
}

func writeWAV(path string, pcm []int16) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	n := uint32(len(pcm) * 2)
	hdr := []any{[4]byte{'R', 'I', 'F', 'F'}, 36 + n, [4]byte{'W', 'A', 'V', 'E'},
		[4]byte{'f', 'm', 't', ' '}, uint32(16), uint16(1), uint16(1), uint32(audio.SampleRate),
		uint32(audio.SampleRate * 2), uint16(2), uint16(16), [4]byte{'d', 'a', 't', 'a'}, n}
	for _, v := range hdr {
		if err := binary.Write(f, binary.LittleEndian, v); err != nil {
			return err
		}
	}
	return binary.Write(f, binary.LittleEndian, pcm)
}
