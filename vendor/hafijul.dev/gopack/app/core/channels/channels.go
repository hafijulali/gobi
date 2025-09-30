package channels

import "os"

var (
	Done          = make(chan bool, 100)
	SigtermSignal = make(chan os.Signal, 1)
)
