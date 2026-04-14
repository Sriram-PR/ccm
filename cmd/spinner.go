package cmd

import (
	"fmt"
	"sync"
	"time"
)

// spinner displays an animated spinner with a message while work runs.
type spinner struct {
	msg    string
	done   chan struct{}
	wg     sync.WaitGroup
}

// startSpinner starts a spinner with the given message. Call the returned
// stop function when work is complete.
func startSpinner(msg string) func() {
	s := &spinner{
		msg:  msg,
		done: make(chan struct{}),
	}
	s.wg.Add(1)
	go s.run()
	return s.stop
}

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func (s *spinner) run() {
	defer s.wg.Done()
	i := 0
	ticker := time.NewTicker(80 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-s.done:
			// Clear the spinner line
			fmt.Printf("\r\033[K")
			return
		case <-ticker.C:
			fmt.Printf("\r%s %s", dim(spinnerFrames[i%len(spinnerFrames)]), dim(s.msg))
			i++
		}
	}
}

func (s *spinner) stop() {
	close(s.done)
	s.wg.Wait()
}
