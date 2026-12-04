package main

import (
	"fmt"
	"log"
	"sync"
	"time"
)

// LOCAL PATCH: bound the number of concurrent print-mode agy processes.
//
// In print mode every request spawns one `agy -p` process that lives for that
// single turn and exits when it finishes. Without a cap, a burst of requests
// spawns a burst of agy processes and can exhaust a small host's memory.
//
// The default cap is the number of enabled, signed-in agy accounts (one
// process per account). When every slot is busy the plugin refuses the request
// with a retryable 429 (transient_rate_limit) so CLIProxyAPI cools this
// credential/model and fails over to another provider for the same model name.
var printLimiter = struct {
	sync.Mutex
	limit     int // effective cap; 0 = unlimited
	inUse     int
	auto      bool // derive limit from enabled accounts
	refreshed time.Time
}{}

const autoPrintLimitTTL = 5 * time.Second

// configurePrintLimiter applies the configured policy:
//
//	>0  explicit cap
//	 0  auto: number of enabled agy accounts
//	-1  unlimited
func configurePrintLimiter(cfg pluginConfig) {
	printLimiter.Lock()
	switch {
	case cfg.MaxConcurrentProcesses > 0:
		printLimiter.auto = false
		printLimiter.limit = cfg.MaxConcurrentProcesses
	case cfg.MaxConcurrentProcesses < 0:
		printLimiter.auto = false
		printLimiter.limit = 0
	default:
		printLimiter.auto = true
	}
	printLimiter.refreshed = time.Time{}
	printLimiter.Unlock()
}

// autoPrintLimit counts enabled, signed-in agy auth files.
func autoPrintLimit() int {
	homes, ok := enabledAgyHomes(currentAuthDir())
	if !ok || len(homes) == 0 {
		// Auth dir not known yet, or no enabled account: be conservative.
		return 1
	}
	return len(homes)
}

// acquirePrintSlot reserves one print-process slot without blocking.
func acquirePrintSlot() error {
	l := &printLimiter
	l.Lock()
	if l.auto && time.Since(l.refreshed) >= autoPrintLimitTTL {
		l.limit = autoPrintLimit()
		l.refreshed = time.Now()
	}
	if l.limit > 0 && l.inUse >= l.limit {
		inUse, limit := l.inUse, l.limit
		l.Unlock()
		log.Printf("cliproxy-antigravity: refusing request, print-process capacity reached (%d/%d busy)", inUse, limit)
		return &pluginError{
			Code:              errorCodeTransientRateLimit,
			Message:           fmt.Sprintf("agy is at print-process capacity (%d/%d busy); try another provider", inUse, limit),
			HTTPStatus:        429,
			Retryable:         true,
			RetryAfterSeconds: 2,
		}
	}
	l.inUse++
	l.Unlock()
	return nil
}

func releasePrintSlot() {
	printLimiter.Lock()
	if printLimiter.inUse > 0 {
		printLimiter.inUse--
	}
	printLimiter.Unlock()
}

func printLimiterSnapshot() (inUse, limit int) {
	printLimiter.Lock()
	defer printLimiter.Unlock()
	return printLimiter.inUse, printLimiter.limit
}
