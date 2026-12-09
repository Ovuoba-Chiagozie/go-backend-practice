package countdown

import (
	"fmt"
	"io"
	"time"
)

const countDownStart = 3
const finalWord = "Go!"
const sleep = "sleep"
const write = "write"

type Sleeper interface {
	Sleep()
}

type SpySleeper struct {
	Calls int
}

func (s *SpySleeper) Sleep() {
	s.Calls++
}

type SpyCountdownOperations struct {
	Calls []string
}

func (s *SpyCountdownOperations) Sleep() {
	s.Calls = append(s.Calls, sleep)
}

func (s *SpyCountdownOperations) Write(p []byte) (n int, err error) {
	s.Calls = append(s.Calls, write)
	return
}

type DefaultSleeper struct {

}

func (d *DefaultSleeper) Sleep() {
	time.Sleep(1 *time.Second)
}

func Countdown(out io.Writer, sleeper Sleeper) {
    // still very much correct, the one under is just with fewer code
	// for i := 3; i > 0; i-- {
	// 	fmt.Fprintf(out,"%d\n",i)
	// 	time.Sleep(time.Second)
	// }
	// fmt.Fprint(out,"Go!")


	for i := countDownStart; i > 0; i-- {
		fmt.Fprintln(out, i)
		sleeper.Sleep()
	}
	fmt.Fprint(out,finalWord)
	

}