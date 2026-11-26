package main

import (
	"io"
	"net"
	"testing"
	"time"
)

func TestShouldDropIsDeterministic(t *testing.T) {
	if ShouldDrop(1, 1, 0) || !ShouldDrop(1, 1, 1000) {
		t.Fatal("boundary")
	}
	first := ShouldDrop(99, 4, 500)
	if ShouldDrop(99, 4, 500) != first {
		t.Fatal("seed was not stable")
	}
	var drops int
	for seq := uint64(1); seq <= 1000; seq++ {
		if ShouldDrop(7, seq, 500) {
			drops++
		}
	}
	if drops < 400 || drops > 600 {
		t.Fatalf("drops=%d", drops)
	}
}

func TestProxyDelayLossAndPauseStayOnLoopback(t *testing.T) {
	if err := requireLoopback("8.8.8.8:80"); err == nil {
		t.Fatal("public upstream was accepted")
	}
	upstream := listenLocal(t)
	received := make(chan string, 1)
	go func() {
		conn, err := upstream.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		buf := make([]byte, 64)
		n, _ := conn.Read(buf)
		received <- string(buf[:n])
	}()

	proxyLn := listenLocal(t)
	srv := &Server{Delay: 20 * time.Millisecond}
	go srv.Serve(proxyLn, upstream.Addr().String())
	client, err := net.Dial("tcp", proxyLn.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	start := time.Now()
	if _, err := io.WriteString(client, "hello"); err != nil {
		t.Fatal(err)
	}
	got := <-received
	if got != "hello" {
		t.Fatalf("got %q", got)
	}
	if time.Since(start) < 15*time.Millisecond {
		t.Fatalf("delay was not applied: %s", time.Since(start))
	}

	proxyLn.Close()
	upstream.Close()

	droppedUpstream := listenLocal(t)
	dropLn := listenLocal(t)
	drop := &Server{LossPermille: 1000, Seed: 1}
	go drop.Serve(dropLn, droppedUpstream.Addr().String())
	dropClient, err := net.Dial("tcp", dropLn.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer dropClient.Close()
	time.Sleep(30 * time.Millisecond)
	_, _ = io.WriteString(dropClient, "lost")
	acceptDone := make(chan struct{})
	go func() {
		conn, err := droppedUpstream.Accept()
		if err != nil {
			close(acceptDone)
			return
		}
		defer conn.Close()
		_ = conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		buf := make([]byte, 16)
		n, _ := conn.Read(buf)
		if n != 0 {
			t.Errorf("dropped chunk was forwarded: %q", buf[:n])
		}
		close(acceptDone)
	}()
	<-acceptDone
	dropLn.Close()
	droppedUpstream.Close()

	pausedUpstream := listenLocal(t)
	pauseLn := listenLocal(t)
	paused := &Server{}
	paused.Pause()
	go paused.Serve(pauseLn, pausedUpstream.Addr().String())
	pauseClient, err := net.Dial("tcp", pauseLn.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer pauseClient.Close()
	time.Sleep(20 * time.Millisecond)
	_, _ = io.WriteString(pauseClient, "later")
	early := make(chan string, 1)
	go func() {
		conn, err := pausedUpstream.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetReadDeadline(time.Now().Add(120 * time.Millisecond))
		buf := make([]byte, 16)
		n, _ := conn.Read(buf)
		if n > 0 {
			early <- string(buf[:n])
			return
		}
		_ = conn.SetReadDeadline(time.Now().Add(time.Second))
		n, _ = conn.Read(buf)
		early <- string(buf[:n])
	}()
	select {
	case got := <-early:
		t.Fatalf("data arrived while paused: %q", got)
	case <-time.After(150 * time.Millisecond):
	}
	paused.Resume()
	select {
	case got := <-early:
		if got != "later" {
			t.Fatalf("after resume: %q", got)
		}
	case <-time.After(time.Second):
		t.Fatal("data did not arrive after resume")
	}
}

func listenLocal(t *testing.T) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	return ln
}
