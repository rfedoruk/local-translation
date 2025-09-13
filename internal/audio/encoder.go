package audio

import (
	"bytes"
	"encoding/binary"
	"time"
)

type Encoder struct {
	channels       int
	sequenceNumber uint32
}

func NewEncoder(sampleRate int, channels int) (*Encoder, error) {
	return &Encoder{channels: channels}, nil
}

func (e *Encoder) Encode(pcm []float32) ([]byte, error) {
	var buf bytes.Buffer
	
	samplesPerChannel := len(pcm) / e.channels
	timestamp := uint64(time.Now().UnixNano() / int64(time.Millisecond))
	
	binary.Write(&buf, binary.LittleEndian, e.sequenceNumber)
	binary.Write(&buf, binary.LittleEndian, timestamp)
	binary.Write(&buf, binary.LittleEndian, uint32(samplesPerChannel))
	binary.Write(&buf, binary.LittleEndian, uint32(44100))
	binary.Write(&buf, binary.LittleEndian, uint32(e.channels))
	
	for _, sample := range pcm {
		if sample > 1.0 {
			sample = 1.0
		} else if sample < -1.0 {
			sample = -1.0
		}
		binary.Write(&buf, binary.LittleEndian, sample)
	}
	
	e.sequenceNumber++
	return buf.Bytes(), nil
}