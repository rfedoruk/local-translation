package audio

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gordonklaus/portaudio"
)

const (
	sampleRate      = 44100
	channels        = 2
	framesPerBuffer = 2048
)

type Capture struct {
	stream   *portaudio.Stream
	buffer   []float32
	channels int
	encoder  *Encoder
}

func NewCapture() *Capture {
	return &Capture{
		buffer: make([]float32, framesPerBuffer*channels),
	}
}

func (c *Capture) selectInputDevice() (*portaudio.DeviceInfo, error) {
	devices, err := portaudio.Devices()
	if err != nil {
		return nil, err
	}

	var inputDevices []*portaudio.DeviceInfo
	fmt.Println("\nAvailable input audio devices:")
	fmt.Println("==============================")
	
	for _, device := range devices {
		if device.MaxInputChannels > 0 {
			inputDevices = append(inputDevices, device)
			fmt.Printf("%d: %s (Max input channels: %d)\n", 
				len(inputDevices)-1, device.Name, device.MaxInputChannels)
		}
	}

	if len(inputDevices) == 0 {
		return nil, fmt.Errorf("no input devices found")
	}

	fmt.Printf("\nSelect input device (0-%d), or press Enter for default: ", len(inputDevices)-1)
	
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	
	if input == "" {
		defaultDevice, err := portaudio.DefaultInputDevice()
		if err != nil {
			return inputDevices[0], nil
		}
		return defaultDevice, nil
	}
	
	deviceIndex, err := strconv.Atoi(input)
	if err != nil || deviceIndex < 0 || deviceIndex >= len(inputDevices) {
		fmt.Printf("Invalid selection, using first device: %s\n", inputDevices[0].Name)
		return inputDevices[0], nil
	}
	
	return inputDevices[deviceIndex], nil
}

func (c *Capture) Start(broadcast func([]byte)) error {
	err := portaudio.Initialize()
	if err != nil {
		return err
	}

	h, err := c.selectInputDevice()
	if err != nil {
		return err
	}
	
	log.Printf("Using audio device: %s (Max input channels: %d)", h.Name, h.MaxInputChannels)
	
	inputChannels := channels
	if h.MaxInputChannels < channels {
		inputChannels = h.MaxInputChannels
	}
	
	c.channels = inputChannels
	c.buffer = make([]float32, framesPerBuffer*inputChannels)
	
	var err2 error
	c.encoder, err2 = NewEncoder(sampleRate, inputChannels)
	if err2 != nil {
		return err2
	}

	parameters := portaudio.StreamParameters{
		Input: portaudio.StreamDeviceParameters{
			Device:   h,
			Channels: inputChannels,
			Latency:  h.DefaultLowInputLatency,
		},
		SampleRate:      sampleRate,
		FramesPerBuffer: framesPerBuffer,
	}

	c.stream, err = portaudio.OpenStream(parameters, c.buffer)
	if err != nil {
		return err
	}

	if err := c.stream.Start(); err != nil {
		return err
	}

	go c.captureLoop(broadcast)
	return nil
}

func (c *Capture) captureLoop(broadcast func([]byte)) {
	for {
		if err := c.stream.Read(); err != nil {
			log.Printf("Audio capture error: %v", err)
			continue
		}

		encodedData, err := c.encoder.Encode(c.buffer)
		if err != nil {
			log.Printf("Opus encoding error: %v", err)
			continue
		}

		broadcast(encodedData)
		time.Sleep(time.Millisecond * 20)
	}
}

func (c *Capture) Close() error {
	if c.stream != nil {
		c.stream.Stop()
		c.stream.Close()
	}
	portaudio.Terminate()
	return nil
}