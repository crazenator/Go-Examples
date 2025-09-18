package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"design_patterns/pcaplistener"
)

type CaptureMode int

const (
	LIVE CaptureMode = iota
	OFFLINE
)

func main() {
	os.Exit(pcapApplication())
}

func signalSetup() {
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)
	<-signalChan
	fmt.Println("Shutting down...")
}

func pcapApplication() int {
	const captureMode = LIVE
	const runAsyn = true

	// Get the singleton instance
	listener := pcaplistener.GetInstance()

	// Register observers
	listener.RegisterDefaultHandlers()

	// Start capturing and processing
	switch captureMode {
	case LIVE:
		if err := listener.StartLive(runAsyn, "any"); err != nil {
			return 1
		}
	case OFFLINE:
		if err := listener.StartOffline(runAsyn, "./pcapFile"); err != nil {
			return 1
		}
	default:
		return 1
	}

	signalSetup()
	return 0
}
