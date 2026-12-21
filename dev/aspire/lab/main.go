// The disposable X1 graph is inert. Its outer supervisor owns isolation and teardown.
package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type trial struct{ id, backend, run, dir string }

func parse(args []string, run string) (trial, string, bool) {
	role := "headless"
	switch {
	case len(args) == 4 && args[0] == "probe":
		role = args[1]
		if role != "storage" && role != "peer" && role != "driver" {
			return trial{}, "", false
		}
	case len(args) == 3 && args[0] == "headless":
	default:
		return trial{}, "", false
	}
	c := trial{args[len(args)-2], args[len(args)-1], run, "/tmp"}
	_, err := hex.DecodeString(run)
	if err != nil || len(run) != 16 || run != strings.ToLower(run) || (c.backend != "local" && c.backend != "shared") {
		return trial{}, "", false
	}
	switch c.id {
	case "X1-01", "X1-05", "X1-06", "X1-07", "X1-08":
		return c, role, true
	}
	return trial{}, "", false
}

func cleanEnv() bool {
	for _, v := range os.Environ() {
		if strings.Contains(v, "X1_PARENT_CANARY") || strings.Contains(v, "X1_REQUEST_CANARY") {
			return false
		}
	}
	return true
}

// Publish only complete, fixed status values. Never expose request data in output.
func (c trial) receipt(key, status string) error {
	path := filepath.Join(c.dir, "x1-"+key)
	file, err := os.OpenFile(path+".new", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = file.WriteString(status)
	if closeErr := file.Close(); err != nil || closeErr != nil {
		return fmt.Errorf("receipt write failed")
	}
	return os.Rename(path+".new", path)
}

func (c trial) probe(role string) error {
	if !cleanEnv() {
		return fmt.Errorf("environment rejected")
	}
	if role == "peer" && !c.ready("storage") {
		return fmt.Errorf("storage unavailable")
	}
	if role == "driver" {
		if !c.ready("storage") || !c.ready("peer") {
			return fmt.Errorf("driver blocked")
		}
		return c.drive()
	}
	return c.serve(role)
}

// The headless launcher uses the same probe invocations as AppHost. Every child
// has an explicit environment and a failure is terminal, even after readiness.
func (c trial) headless() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	exited := make(chan struct{}, 3)
	start := func(role string) error {
		cmd := exec.CommandContext(ctx, "/lab", "probe", role, c.id, c.backend)
		cmd.Env = []string{"X1_RUN=" + c.run}
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Start(); err != nil {
			return err
		}
		go func() { _ = cmd.Wait(); exited <- struct{}{} }()
		return nil
	}
	deadline := time.NewTimer(120 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for _, role := range []string{"storage", "peer"} {
		if err := start(role); err != nil {
			return err
		}
		staleSeen := false
		for !c.ready(role) {
			if c.id == "X1-05" && !staleSeen && c.stale() {
				staleSeen = true
				deadline.Reset(3 * time.Second)
			}
			select {
			case <-exited:
				return fmt.Errorf("probe stopped")
			case <-deadline.C:
				if !staleSeen || !c.stale() {
					return fmt.Errorf("startup deadline")
				}
				if err := c.receipt("timeout", "blocked"); err != nil {
					return err
				}
				<-exited
				return fmt.Errorf("storage stopped")
			case <-tick.C:
			}
		}
		if c.id == "X1-05" {
			return fmt.Errorf("stale schema admitted")
		}
	}
	if err := start("driver"); err != nil {
		return err
	}
	<-exited
	return fmt.Errorf("unexpected exit")
}

func loopbackOnly(interfaces []net.Interface) bool {
	return len(interfaces) == 1 && interfaces[0].Flags&(net.FlagLoopback|net.FlagUp) == net.FlagLoopback|net.FlagUp
}

func main() {
	c, role, ok := parse(os.Args[1:], os.Getenv("X1_RUN"))
	interfaces, err := net.Interfaces()
	if ok && runtime.GOOS == "linux" && err == nil && loopbackOnly(interfaces) {
		if role == "headless" {
			_ = c.headless()
		} else {
			_ = c.probe(role)
		}
	}
	log.Print("X1 launch failed")
	os.Exit(1)
}
