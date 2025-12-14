// Package audio plays sound effects and looping music.
package audio

import (
	"bytes"
	"io"
	"sync"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"

	"battlecity/internal/audio/synth"
)

// Player owns the audio device. A nil *Player is silent, so the game keeps
// working on machines without sound.
type Player struct {
	ctx      *audio.Context
	sfx      map[string][]byte
	SFXVol   float64
	MusicVol float64

	current string
	music   *audio.Player
	paused  bool
	motor   string
	motors  map[string]*audio.Player

	mu     sync.Mutex
	tracks map[string][]byte
}

// New decodes the effects and starts rendering music in the background.
func New(files map[string][]byte) (*Player, error) {
	p := &Player{
		ctx:    audio.NewContext(synth.Rate),
		sfx:    make(map[string][]byte, len(files)),
		SFXVol: 0.7, MusicVol: 0.5,
		tracks: map[string][]byte{}, motors: map[string]*audio.Player{},
	}
	for name, b := range files {
		s, err := wav.DecodeWithSampleRate(synth.Rate, bytes.NewReader(b))
		if err != nil {
			return nil, err
		}
		if p.sfx[name], err = io.ReadAll(s); err != nil {
			return nil, err
		}
	}
	for name := range synth.Songs {
		p.track(name)
	}
	return p, nil
}

// track returns a rendered song. A missing one is ordered in the background
// and comes back as nil until it is done.
func (p *Player) track(name string) []byte {
	p.mu.Lock()
	defer p.mu.Unlock()
	b, known := p.tracks[name]
	if !known {
		p.tracks[name] = nil
		go p.render(name)
	}
	return b
}

func (p *Player) render(name string) {
	song, ok := synth.Songs[name]
	if !ok {
		return
	}
	b := synth.PCM(song.Render())
	p.mu.Lock()
	p.tracks[name] = b
	p.mu.Unlock()
}

// Play fires a sound effect.
func (p *Player) Play(name string) {
	if p == nil || p.SFXVol <= 0 {
		return
	}
	b, ok := p.sfx[name]
	if !ok {
		return
	}
	pl := p.ctx.NewPlayerFromBytes(b)
	pl.SetVolume(p.SFXVol)
	pl.Play()
}

// Music switches the background track, an empty name stops the music. It is
// called every step: a song that is still being rendered starts when ready.
func (p *Player) Music(name string) {
	if p == nil || p.current == name && p.music != nil {
		return
	}
	if p.current != name && p.music != nil {
		_ = p.music.Close()
		p.music = nil
	}
	p.current = name
	if name == "" {
		return
	}
	b := p.track(name)
	if len(b) == 0 {
		return
	}
	if p.music = p.loop(b, p.MusicVol); p.music == nil {
		return
	}
	if !p.paused {
		p.music.Play()
	}
}

func (p *Player) loop(b []byte, vol float64) *audio.Player {
	pl, err := p.ctx.NewPlayer(audio.NewInfiniteLoop(bytes.NewReader(b), int64(len(b))))
	if err != nil {
		return nil
	}
	pl.SetVolume(vol)
	return pl
}

// Engine keeps one of the looped effects going, an empty name turns it off.
func (p *Player) Engine(name string) {
	if p == nil || p.motor == name {
		return
	}
	p.motor = name
	for n, pl := range p.motors {
		if n != name {
			pl.Pause()
		}
	}
	if name == "" || p.sfx[name] == nil {
		return
	}
	pl := p.motors[name]
	if pl == nil {
		if pl = p.loop(p.sfx[name], 0); pl == nil {
			return
		}
		p.motors[name] = pl
	}
	pl.SetVolume(p.SFXVol * 0.35)
	pl.Play()
}

// Pause holds or resumes the music.
func (p *Player) Pause(on bool) {
	if p == nil || p.paused == on {
		return
	}
	p.paused = on
	if p.music == nil {
		return
	}
	if on {
		p.music.Pause()
	} else {
		p.music.Play()
	}
}

// SetVolume changes both volumes, from 0 to 1.
func (p *Player) SetVolume(sfx, music float64) {
	if p == nil {
		return
	}
	p.SFXVol, p.MusicVol = sfx, music
	if p.music != nil {
		p.music.SetVolume(music)
	}
	for _, pl := range p.motors {
		pl.SetVolume(sfx * 0.35)
	}
}
