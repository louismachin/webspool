//go:build darwin

package urlhandler

import "C"
import "sync"

var (
	mu       sync.Mutex
	callback func(string)
)

//export goReceiveURL
func goReceiveURL(curl *C.char) {
	mu.Lock()
	fn := callback
	mu.Unlock()
	if fn != nil {
		fn(C.GoString(curl))
	}
}