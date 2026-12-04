package audio

import (
	"context"
	"encoding/binary"
	"fmt"
	"sync"
	"unsafe"

	"github.com/gen2brain/malgo"
)

var (
	ctxOnce sync.Once
	mctx    *malgo.AllocatedContext
	ctxErr  error
)

func malgoCtx() (*malgo.AllocatedContext, error) {
	ctxOnce.Do(func() {
		mctx, ctxErr = malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	})
	return mctx, ctxErr
}

func listDevices(kind malgo.DeviceType) ([]Device, error) {
	c, err := malgoCtx()
	if err != nil {
		return nil, err
	}
	infos, err := c.Devices(kind)
	if err != nil {
		return nil, err
	}
	out := make([]Device, 0, len(infos))
	for _, in := range infos {
		out = append(out, Device{ID: in.ID.String(), Name: in.Name()})
	}
	return out, nil
}

func ListInputs() ([]Device, error)  { return listDevices(malgo.Capture) }
func ListOutputs() ([]Device, error) { return listDevices(malgo.Playback) }

// deviceID resolves an ID from ListInputs/ListOutputs; "" means OS default (nil).
// ponytail: Pointer() C-allocates a small struct per device open that is never
// freed; devices open a handful of times per session.
func deviceID(id string) (unsafe.Pointer, error) {
	if id == "" {
		return nil, nil
	}
	d, err := malgo.ParseDeviceID(id)
	if err != nil {
		return nil, fmt.Errorf("audio: bad device id %q: %w", id, err)
	}
	return d.Pointer(), nil
}

func bytesToPCM(b []byte) []int16 {
	out := make([]int16, len(b)/2)
	for i := range out {
		out[i] = int16(binary.LittleEndian.Uint16(b[2*i:]))
	}
	return out
}

// mic captures a device at SampleRate mono S16; miniaudio converts rate and
// channel count from whatever the hardware runs at.
type mic struct {
	id   string
	kind malgo.DeviceType // Capture, or Loopback for system sound on Windows
	mu   sync.Mutex
	dev  *malgo.Device
	out  chan []int16
}

func NewMic(deviceID string) (Capture, error) { return &mic{id: deviceID, kind: malgo.Capture}, nil }

func (m *mic) Start(ctx context.Context) (<-chan []int16, error) {
	c, err := malgoCtx()
	if err != nil {
		return nil, err
	}
	cfg := malgo.DefaultDeviceConfig(m.kind)
	cfg.Capture.Format = malgo.FormatS16
	cfg.Capture.Channels = 1
	cfg.SampleRate = SampleRate
	if cfg.Capture.DeviceID, err = deviceID(m.id); err != nil {
		return nil, err
	}
	out := make(chan []int16, 64)
	var f framer
	dev, err := malgo.InitDevice(c.Context, cfg, malgo.DeviceCallbacks{
		Data: func(_, in []byte, _ uint32) {
			for _, fr := range f.push(bytesToPCM(in)) {
				select {
				case out <- fr:
				default: // never block the audio thread; drop if the consumer lags
				}
			}
		},
	})
	if err != nil {
		return nil, fmt.Errorf("audio: open mic: %w", err)
	}
	if err := dev.Start(); err != nil {
		dev.Uninit()
		return nil, fmt.Errorf("audio: start mic: %w", err)
	}
	m.mu.Lock()
	m.dev, m.out = dev, out
	m.mu.Unlock()
	go func() { <-ctx.Done(); m.Stop() }()
	return out, nil
}

func (m *mic) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.dev == nil {
		return nil
	}
	m.dev.Uninit() // stops the device; no callbacks after this returns
	m.dev = nil
	close(m.out)
	return nil
}

// player plays mono S16 PCM at a fixed rate. Write queues; the device pulls.
type player struct {
	mu  sync.Mutex
	dev *malgo.Device
	buf []int16
	max int
}

// NewPlayer opens an output device ("" = default) at rate Hz, mono.
func NewPlayer(id string, rate int) (Player, error) {
	c, err := malgoCtx()
	if err != nil {
		return nil, err
	}
	cfg := malgo.DefaultDeviceConfig(malgo.Playback)
	cfg.Playback.Format = malgo.FormatS16
	cfg.Playback.Channels = 1
	cfg.SampleRate = uint32(rate)
	if cfg.Playback.DeviceID, err = deviceID(id); err != nil {
		return nil, err
	}
	p := &player{max: rate * 10} // drop beyond 10 s of backlog
	dev, err := malgo.InitDevice(c.Context, cfg, malgo.DeviceCallbacks{
		Data: func(out, _ []byte, _ uint32) { p.fill(out) },
	})
	if err != nil {
		return nil, fmt.Errorf("audio: open player: %w", err)
	}
	if err := dev.Start(); err != nil {
		dev.Uninit()
		return nil, fmt.Errorf("audio: start player: %w", err)
	}
	p.dev = dev
	return p, nil
}

func (p *player) fill(out []byte) {
	p.mu.Lock()
	n := len(out) / 2
	if n > len(p.buf) {
		n = len(p.buf)
	}
	for i := 0; i < n; i++ {
		binary.LittleEndian.PutUint16(out[2*i:], uint16(p.buf[i]))
	}
	p.buf = p.buf[n:]
	p.mu.Unlock()
	clear(out[2*n:]) // silence when starved
}

func (p *player) Write(pcm []int16) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.dev == nil {
		return fmt.Errorf("audio: player closed")
	}
	p.buf = append(p.buf, pcm...)
	if over := len(p.buf) - p.max; over > 0 {
		p.buf = p.buf[over:]
	}
	return nil
}

func (p *player) Close() error {
	p.mu.Lock()
	dev := p.dev
	p.dev = nil
	p.mu.Unlock()
	if dev != nil {
		dev.Uninit()
	}
	return nil
}
