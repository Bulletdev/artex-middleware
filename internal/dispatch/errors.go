package dispatch

import (
	"fmt"
	"time"
)

type ScanTimeoutError struct {
	Tool    string
	Timeout time.Duration
}

func (e *ScanTimeoutError) Error() string {
	return fmt.Sprintf("scan %s timed out after %s", e.Tool, e.Timeout)
}

type TargetUnreachableError struct {
	Target string
	Cause  string
}

func (e *TargetUnreachableError) Error() string {
	return fmt.Sprintf("target %s unreachable: %s", e.Target, e.Cause)
}

type ScanCrashError struct {
	Tool     string
	ExitCode int
	Stderr   string
}

func (e *ScanCrashError) Error() string {
	return fmt.Sprintf("scan %s crashed with exit code %d", e.Tool, e.ExitCode)
}

type RateLimitError struct {
	RetryAfter string
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("scan rate limited, retry after %s", e.RetryAfter)
}
