package common

import (
	"fmt"
	"time"
)

// PollUntil 按间隔轮询直到 done 返回 true 或超时（timeoutSec<=0 表示无限等待）。
func PollUntil(intervalSec, timeoutSec int, fn func() (done bool, err error)) error {
	if intervalSec < 1 {
		intervalSec = 1
	}
	ticker := time.NewTicker(time.Duration(intervalSec) * time.Second)
	defer ticker.Stop()

	var deadline <-chan time.Time
	if timeoutSec > 0 {
		deadline = time.After(time.Duration(timeoutSec) * time.Second)
	}

	for {
		done, err := fn()
		if err != nil {
			return err
		}
		if done {
			return nil
		}
		select {
		case <-deadline:
			return fmt.Errorf("poll timeout after %ds", timeoutSec)
		case <-ticker.C:
		}
	}
}
