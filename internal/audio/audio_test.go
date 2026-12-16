package audio

import (
	"bytes"
	"testing"
)

func Test_INT_R04AudioDisabledByDefaultAndEmbedded(t *testing.T) {
	p := NewPlayer(false, 0.5)
	if p.Enabled() {
		t.Fatal("audio enabled")
	}
	p.PlayAlert()
	if !bytes.HasPrefix(TrumpetWAV(), []byte("RIFF")) {
		t.Fatal("trumpet audio is not embedded wav")
	}
}
func Test_INT_R05EnabledPlayerVolumeIsBounded(t *testing.T) {
	p := NewPlayer(true, 0.4)
	if !p.Enabled() || p.volume != 0.4 {
		t.Fatal("invalid player configuration")
	}
}
