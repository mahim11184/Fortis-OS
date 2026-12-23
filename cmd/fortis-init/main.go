// fortis-init is the first userland process prototype for Fortis OS.
//
// This program is currently a build and runtime smoke-test. It is NOT ready
// to replace FreeBSD's /sbin/init: production PID 1 responsibilities such as
// mounting filesystems, starting services, and robustly reaping children
// still need to be implemented and tested.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"
)

func main() {
	fmt.Println("Fortis OS — Init prototype")
	fmt.Printf("Architecture: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("Process ID: %d\n", os.Getpid())
	fmt.Println("Status: native Go userland process started")
	fmt.Println("This is a development smoke-test, not a complete init system.")

	signals := make(chan os.Signal, 4)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)
	defer signal.Stop(signals)

	for {
		select {
		case sig := <-signals:
			fmt.Printf("Fortis Init: received %s; shutting down prototype\n", sig)
			return
		case <-time.After(30 * time.Second):
			fmt.Println("Fortis Init: prototype heartbeat")
		}
	}
}
