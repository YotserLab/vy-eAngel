package audio

import (
	"bytes"
	"encoding/binary"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
	"math"
	"sync"
)

type Player struct {
	enabled bool
	volume  float64
	mu      sync.Mutex
	context *audio.Context
}

func NewPlayer(enabled bool, volume float64) *Player {
	return &Player{enabled: enabled, volume: volume}
}
func TrumpetWAV() []byte {
	// INT-R04
	rate, n := 8000, 2400
	data := make([]byte, n)
	for i := 0; i < n; i++ {
		env := 1 - float64(i)/float64(n)
		v := math.Sin(2*math.Pi*440*float64(i)/float64(rate)) * env * 0.35
		data[i] = byte(128 + int(v*100))
	}
	out := bytes.Buffer{}
	out.WriteString("RIFF")
	binary.Write(&out, binary.LittleEndian, uint32(36+len(data)))
	out.WriteString("WAVEfmt ")
	binary.Write(&out, binary.LittleEndian, uint32(16))
	binary.Write(&out, binary.LittleEndian, uint16(1))
	binary.Write(&out, binary.LittleEndian, uint16(1))
	binary.Write(&out, binary.LittleEndian, uint32(rate))
	binary.Write(&out, binary.LittleEndian, uint32(rate))
	binary.Write(&out, binary.LittleEndian, uint16(1))
	binary.Write(&out, binary.LittleEndian, uint16(8))
	out.WriteString("data")
	binary.Write(&out, binary.LittleEndian, uint32(len(data)))
	out.Write(data)
	return out.Bytes()
}
func (p *Player) PlayAlert() {
	// INT-R04
	if p == nil || !p.enabled {
		return
	}
	// INT-R05
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.context == nil {
		p.context = audio.NewContext(8000)
	}
	stream, err := wav.DecodeWithSampleRate(8000, bytes.NewReader(TrumpetWAV()))
	if err != nil {
		return
	}
	player, err := p.context.NewPlayer(stream)
	if err != nil {
		return
	}
	player.SetVolume(p.volume)
	player.Play()
}
func (p *Player) Enabled() bool { return p != nil && p.enabled }
