package game

type Configuration struct {
	PerformanceID string
	Title         string
	Composer      string
	Score         []byte
}

func ConfigurationFromBytes(bs []byte) (*Configuration, error) {
	return decodePtr[Configuration]("configuration", bs)
}

func (s *Configuration) Bytes() []byte { return encode(s) }
