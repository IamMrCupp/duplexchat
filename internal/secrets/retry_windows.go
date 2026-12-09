package secrets

import (
	"errors"
	"syscall"
	"time"
)

// busy is how long a read or rename keeps trying while another process
// holds secrets.json. Go opens files without FILE_SHARE_DELETE, so while one
// copy reads the file the other's rename over it is refused, and an open
// that lands mid-rename is refused too. Both last moments, not seconds.
const busy = 500 * time.Millisecond

const errorSharingViolation syscall.Errno = 32 // ERROR_SHARING_VIOLATION, not in syscall

// retryBusy runs f until it stops failing with a sharing violation or an
// access denial (what Windows reports on either side of a rename), or busy
// runs out.
func retryBusy(f func() error) error {
	end := time.Now().Add(busy)
	for {
		err := f()
		var errno syscall.Errno
		if err == nil || !errors.As(err, &errno) ||
			errno != errorSharingViolation && errno != syscall.ERROR_ACCESS_DENIED ||
			time.Now().After(end) {
			return err
		}
		time.Sleep(10 * time.Millisecond)
	}
}
