package game

import (
	"monks.co/piano-alone/baseurl"
	"monks.co/piano-alone/data"
)

type State struct {
	Configuration *Configuration
	Phase         Phase
	Players       map[string]*Player
	Rendition     []byte

	DisklavierIsConnected bool
	ConductorIsConnected  bool
}

func (p *Performance) MIDIFilePath(baseURL baseurl.BaseURL) string {
	return baseURL.Rest(data.PathMIDIFile, "id", p.Configuration.PerformanceID, "filename", p.Configuration.Title+".midi")
}

func NewState() *State {
	return &State{
		Phase:   GamePhaseUninitialized,
		Players: map[string]*Player{},
	}
}

func (s *State) countPlayers(pred func(*Player) bool) int {
	n := 0
	for _, p := range s.Players {
		if pred(p) {
			n++
		}
	}
	return n
}

func (s *State) CountConnectedPlayers() int {
	return s.countPlayers(func(p *Player) bool { return p.ConnectionState == ConnectionStateConnected })
}

func (s *State) CountStartedTutorials() int {
	return s.countPlayers(func(p *Player) bool { return p.HasStartedTutorial })
}

func (s *State) CountCompletedTutorials() int {
	return s.countPlayers(func(p *Player) bool { return p.HasCompletedTutorial })
}

func (s *State) CountSubmittedTracks() int {
	return s.countPlayers(func(p *Player) bool { return p.HasSubmitted })
}

func StateFromBytes(bs []byte) (*State, error) { return decodePtr[State]("state", bs) }

func (s *State) Bytes() []byte { return encode(s) }
