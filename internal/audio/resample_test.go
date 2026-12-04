package audio

import (
	"math"
	"testing"
)

func sine(freq float64, rate, n int) []int16 {
	out := make([]int16, n)
	for i := range out {
		out[i] = int16(10000 * math.Sin(2*math.Pi*freq*float64(i)/float64(rate)))
	}
	return out
}

func zeroCrossFreq(pcm []int16, rate int) float64 {
	var crossings int
	for i := 1; i < len(pcm); i++ {
		if (pcm[i-1] < 0) != (pcm[i] < 0) {
			crossings++
		}
	}
	return float64(crossings) / 2 / (float64(len(pcm)) / float64(rate))
}

func TestResampleLength(t *testing.T) {
	if got := len(Resample(make([]int16, 960), 48000, 16000)); got != 320 {
		t.Fatalf("len = %d, want 320", got)
	}
	if got := len(Resample(make([]int16, 320), 16000, 24000)); got != 480 {
		t.Fatalf("len = %d, want 480", got)
	}
}

func TestResampleIdentity(t *testing.T) {
	in := []int16{1, 2, 3, -4}
	out := Resample(in, 16000, 16000)
	for i := range in {
		if out[i] != in[i] {
			t.Fatalf("out = %v", out)
		}
	}
}

func TestResampleSine(t *testing.T) {
	out := Resample(sine(440, 48000, 48000), 48000, 16000)
	if f := zeroCrossFreq(out, 16000); math.Abs(f-440) > 2 {
		t.Fatalf("freq = %.1f, want 440±2", f)
	}
	up := Resample(sine(440, 24000, 24000), 24000, 48000)
	if f := zeroCrossFreq(up, 48000); math.Abs(f-440) > 2 {
		t.Fatalf("upsampled freq = %.1f", f)
	}
}

func TestRMSSilence(t *testing.T) {
	if RMS(make([]int16, 320)) != 0 {
		t.Fatal("silence RMS != 0")
	}
	if RMS(nil) != 0 {
		t.Fatal("empty RMS != 0")
	}
	if r := RMS(sine(440, 16000, 1600)); r < 0.1 || r > 0.5 {
		t.Fatalf("sine RMS = %f, want ~0.216 (normalized)", r)
	}
}

func TestFramerSplits(t *testing.T) {
	var f framer
	var frames [][]int16
	next := int16(0)
	for _, n := range []int{100, 1, 700, 319, 5, 1000} {
		chunk := make([]int16, n)
		for i := range chunk {
			chunk[i] = next
			next++
		}
		frames = append(frames, f.push(chunk)...)
	}
	total := 100 + 1 + 700 + 319 + 5 + 1000
	if len(frames) != total/FrameSamples {
		t.Fatalf("frames = %d, want %d", len(frames), total/FrameSamples)
	}
	want := int16(0)
	for _, fr := range frames {
		if len(fr) != FrameSamples {
			t.Fatalf("frame len = %d", len(fr))
		}
		for _, v := range fr {
			if v != want {
				t.Fatalf("sample %d, want %d", v, want)
			}
			want++
		}
	}
}
