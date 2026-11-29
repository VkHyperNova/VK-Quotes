package main

import (
	"embed"
	"fmt"
	"log"
	"os"
	"sync"
	"syscall"
	"time"

	"github.com/faiface/beep"
	"github.com/faiface/beep/mp3"
	"github.com/faiface/beep/speaker"
)

//go:embed Flute.mp3 error.mp3
var sounds embed.FS

var (
	speakerOnce sync.Once
	speakerErr  error
	speakerRate beep.SampleRate

	ctrlMu sync.Mutex
	ctrl   *beep.Ctrl
)

// safely runs an audio action and never lets it affect the rest of the
// program. Errors and panics are swallowed; set QUOTES_DEBUG=1 to see them.
func safely(name string, fn func() error) {
	defer func() {
		if r := recover(); r != nil && os.Getenv("QUOTES_DEBUG") != "" {
			log.Printf("%s panic: %v", name, r)
		}
	}()
	if err := fn(); err != nil && os.Getenv("QUOTES_DEBUG") != "" {
		log.Printf("%s error: %v", name, err)
	}
}

// tryAudio runs an audio action and returns its error, turning a panic
// into an error so audio can never crash the program.
func tryAudio(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("audio panic: %v", r)
		}
	}()
	return fn()
}

// InitSpeaker initializes the speaker once. Every call returns the result
// of that first initialization, including a failure or a panic.
func InitSpeaker(rate beep.SampleRate) error {
	speakerOnce.Do(func() {
		defer func() {
			if r := recover(); r != nil {
				speakerErr = fmt.Errorf("speaker init panic: %v", r)
			}
		}()
		speakerRate = rate
		quietStderr(func() {
			speakerErr = speaker.Init(rate, rate.N(time.Second/10))
		})
	})
	return speakerErr
}

func decode(name string) (beep.StreamSeekCloser, beep.Format, error) {
	f, err := sounds.Open(name)
	if err != nil {
		return nil, beep.Format{}, fmt.Errorf("failed to open embedded %s: %w", name, err)
	}
	s, format, err := mp3.Decode(f)
	if err != nil {
		f.Close()
		return nil, beep.Format{}, fmt.Errorf("failed to decode %s: %w", name, err)
	}
	return s, format, nil
}

// matchRate resamples s to the speaker's sample rate when they differ.
func matchRate(s beep.Streamer, from beep.SampleRate) beep.Streamer {
	if from != speakerRate {
		return beep.Resample(4, from, speakerRate, s)
	}
	return s
}

func PlayMP3() error {
	s, format, err := decode("Flute.mp3")
	if err != nil {
		return err
	}
	if err := InitSpeaker(format.SampleRate); err != nil {
		s.Close()
		return err
	}

	c := &beep.Ctrl{Streamer: matchRate(beep.Loop(-1, s), format.SampleRate)}

	ctrlMu.Lock()
	ctrl = c
	ctrlMu.Unlock()

	speaker.Play(c)
	return nil
}

func setPaused(paused bool) bool {
	ctrlMu.Lock()
	c := ctrl
	ctrlMu.Unlock()
	if c == nil {
		return false
	}
	speaker.Lock()
	c.Paused = paused
	speaker.Unlock()
	return true
}

func PauseMP3() {
	if setPaused(true) {
		fmt.Println("Music Paused!")
	}
}

func ResumeMP3() {
	if setPaused(false) {
		fmt.Println()
	}
}

func PlayErrorSound() error {
	s, format, err := decode("error.mp3")
	if err != nil {
		return err
	}
	if err := InitSpeaker(format.SampleRate); err != nil {
		s.Close()
		return fmt.Errorf("failed to initialize speaker: %w", err)
	}

	// Closing the streamer also closes the underlying embedded file.
	speaker.Play(beep.Seq(matchRate(s, format.SampleRate), beep.Callback(func() {
		s.Close()
	})))
	return nil
}

// quietStderr runs fn with stderr silenced, so C libraries (like ALSA)
// can't print over the prompts. Linux only.
func quietStderr(fn func()) {
	devnull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		fn()
		return
	}
	defer devnull.Close()

	saved, err := syscall.Dup(2)
	if err != nil {
		fn()
		return
	}
	defer syscall.Close(saved)

	if err := syscall.Dup3(int(devnull.Fd()), 2, 0); err != nil {
		fn()
		return
	}
	defer syscall.Dup3(saved, 2, 0) // restore stderr

	fn()
}
