package util

import (
	"fmt"
	"os"
	"strings"
	"sync/atomic"

	"github.com/liamg/tml"
)

const (
	debugEnv = "DEBUG"
)

// cachedDebug is read from several goroutines
var cachedDebug atomic.Pointer[bool]

func IsDebug() bool {
	if cached := cachedDebug.Load(); cached != nil {
		return *cached
	}

	val, ok := os.LookupEnv(debugEnv)
	debug := ok && strings.EqualFold(val, "true")
	cachedDebug.Store(&debug)
	return debug
}

func DebugLog(format string, args ...any) {
	if IsDebug() {
		fmt.Println(tml.Sprintf("<purple>%s</purple>", fmt.Sprintf(format, args...)))
	}
}
