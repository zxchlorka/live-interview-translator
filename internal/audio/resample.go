package audio

import "math"

// Resample converts mono PCM between rates. Downsampling averages each output
// window (a crude low-pass against aliasing); upsampling interpolates linearly.
// ponytail: box filter + linear interp is enough for speech; swap for a
// polyphase filter if music fidelity ever matters.
func Resample(in []int16, from, to int) []int16 {
	if from == to || len(in) == 0 {
		return append([]int16(nil), in...)
	}
	n := len(in) * to / from
	out := make([]int16, n)
	ratio := float64(from) / float64(to)
	if to < from {
		for i := range out {
			lo := int(float64(i) * ratio)
			hi := int(float64(i+1) * ratio)
			if hi > len(in) {
				hi = len(in)
			}
			if hi <= lo {
				hi = lo + 1
			}
			var sum int64
			for _, v := range in[lo:hi] {
				sum += int64(v)
			}
			out[i] = int16(sum / int64(hi-lo))
		}
		return out
	}
	for i := range out {
		pos := float64(i) * ratio
		j := int(pos)
		frac := pos - float64(j)
		a := float64(in[j])
		b := a
		if j+1 < len(in) {
			b = float64(in[j+1])
		}
		out[i] = int16(a + (b-a)*frac)
	}
	return out
}

// RMS returns the root mean square level normalized to [0, 1].
func RMS(pcm []int16) float64 {
	if len(pcm) == 0 {
		return 0
	}
	var sum float64
	for _, v := range pcm {
		f := float64(v) / 32768
		sum += f * f
	}
	return math.Sqrt(sum / float64(len(pcm)))
}

// framer re-chunks arbitrary-length PCM into FrameSamples frames.
type framer struct{ buf []int16 }

func (f *framer) push(chunk []int16) [][]int16 {
	f.buf = append(f.buf, chunk...)
	var out [][]int16
	for len(f.buf) >= FrameSamples {
		out = append(out, append([]int16(nil), f.buf[:FrameSamples]...))
		f.buf = f.buf[FrameSamples:]
	}
	// Compact so the backing array does not grow without bound.
	f.buf = append(f.buf[:0:0], f.buf...)
	return out
}
