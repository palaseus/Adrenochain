// Command faultproxy is a loopback TCP relay used to inject latency, chunk
// loss, and a pause into local tests. It is not kernel packet loss, not
// netem, and not a test of the public internet.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// Server forwards TCP bytes between an accepted client and one upstream.
// Pause stops forwarding in both directions until Resume. LossPermille drops
// individual read chunks. That is an application-level fault, not a NIC fault.
type Server struct {
	Delay        time.Duration
	ReverseDelay time.Duration
	Asymmetric   bool
	Bytes        atomic.Uint64
	Connections  atomic.Uint64
	LossPermille int
	Seed         uint64
	paused       atomic.Bool
	seq          atomic.Uint64
}

func (s *Server) Pause()  { s.paused.Store(true) }
func (s *Server) Resume() { s.paused.Store(false) }
func (s *Server) Paused() bool {
	return s.paused.Load()
}

// ShouldDrop is deterministic for a seed and a one-based sequence number.
// Zero never drops. 1000 or more always drops.
func ShouldDrop(seed, seq uint64, lossPermille int) bool {
	if lossPermille <= 0 || seq == 0 {
		return false
	}
	if lossPermille >= 1000 {
		return true
	}
	x := seed ^ (seq * 0x9E3779B97F4A7C15)
	x ^= x >> 30
	x *= 0xBF58476D1CE4E5B9
	x ^= x >> 27
	return int(x%1000) < lossPermille
}

func (s *Server) Serve(ln net.Listener, upstream string) error {
	if err := requireLoopback(upstream); err != nil {
		return err
	}
	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		s.Connections.Add(1)
		go s.handle(conn, upstream)
	}
}

func (s *Server) handle(client net.Conn, upstream string) {
	defer client.Close()
	up, err := net.DialTimeout("tcp", upstream, 2*time.Second)
	if err != nil {
		return
	}
	defer up.Close()
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		s.copyOneWay(up, client)
	}()
	go func() {
		defer wg.Done()
		delay := s.Delay
		if s.Asymmetric {
			delay = s.ReverseDelay
		}
		s.copyDirection(client, up, delay)
	}()
	wg.Wait()
}

func (s *Server) copyOneWay(dst, src net.Conn) { s.copyDirection(dst, src, s.Delay) }

func (s *Server) copyDirection(dst, src net.Conn, delay time.Duration) {
	buf := make([]byte, 32<<10)
	for {
		if s.paused.Load() {
			time.Sleep(5 * time.Millisecond)
			continue
		}
		_ = src.SetReadDeadline(time.Now().Add(150 * time.Millisecond))
		n, err := src.Read(buf)
		if n > 0 {
			for s.paused.Load() {
				time.Sleep(5 * time.Millisecond)
			}
			seq := s.seq.Add(1)
			if !ShouldDrop(s.Seed, seq, s.LossPermille) {
				if delay > 0 {
					time.Sleep(delay)
				}
				written, werr := dst.Write(buf[:n])
				s.Bytes.Add(uint64(written))
				if werr != nil {
					return
				}
			}
		}
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			return
		}
	}
}

func requireLoopback(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		return fmt.Errorf("fault proxy refuses non-loopback address %s", addr)
	}
	return nil
}

func main() {
	listen := flag.String("listen", "127.0.0.1:0", "loopback address to accept")
	upstream := flag.String("upstream", "", "loopback address to dial")
	reverse := flag.Duration("reverse-delay", -1, "upstream to client chunk delay; -1 uses delay")
	delay := flag.Duration("delay", 0, "delay applied to each forwarded chunk")
	loss := flag.Int("loss-permille", 0, "deterministic chunk loss, 0 to 1000")
	seed := flag.Uint64("seed", 1, "loss seed")
	flag.Parse()
	if *upstream == "" {
		fmt.Fprintln(os.Stderr, "faultproxy requires --upstream")
		os.Exit(2)
	}
	if err := requireLoopback(*listen); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("FAULT_PROXY listen=%s upstream=%s\n", ln.Addr().String(), *upstream)
	srv := &Server{Delay: *delay, ReverseDelay: *reverse, Asymmetric: *reverse >= 0, LossPermille: *loss, Seed: *seed}
	signals := make(chan os.Signal, 4)
	signal.Notify(signals, syscall.SIGUSR1, syscall.SIGUSR2, syscall.SIGTERM, syscall.SIGINT)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		for {
			select {
			case sig := <-signals:
				switch sig {
				case syscall.SIGUSR1:
					srv.Pause()
					fmt.Printf("PROXY_PAUSED bytes=%d connections=%d\n", srv.Bytes.Load(), srv.Connections.Load())
				case syscall.SIGUSR2:
					srv.Resume()
					fmt.Printf("PROXY_RESUMED bytes=%d connections=%d\n", srv.Bytes.Load(), srv.Connections.Load())
				default:
					fmt.Printf("PROXY_STOP bytes=%d connections=%d\n", srv.Bytes.Load(), srv.Connections.Load())
					_ = ln.Close()
					return
				}
			case <-ctx.Done():
				_ = ln.Close()
				return
			}
		}
	}()
	if err := srv.Serve(ln, *upstream); err != nil && !errors.Is(err, io.EOF) {
		log.Fatal(err)
	}
}
