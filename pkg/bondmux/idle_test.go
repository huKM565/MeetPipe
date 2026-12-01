package bondmux

import (
	"bytes"
	"context"
	"io"
	"net"
	"testing"
	"time"
)

func TestNextPingIntervalAdaptsToIdleState(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var sid [16]byte
	sess := newSession(ctx, sid, false, 0, 0, 0, 0, nil)
	defer sess.Close()

	now := time.Now()
	p := NewPipe(1)
	sess.sched.RegisterPipe(p)
	if got := sess.nextPingInterval(now); got != pingInterval {
		t.Fatalf("unsampled pipe interval = %v, want %v", got, pingInterval)
	}

	sess.sched.UpdatePipeRTT(1, 30*time.Millisecond)
	if got := sess.nextPingInterval(now); got != idlePingInterval {
		t.Fatalf("idle sampled interval = %v, want %v", got, idlePingInterval)
	}

	sess.lastUDPActivity.Store(now.UnixNano())
	if got := sess.nextPingInterval(now.Add(udpIdleGrace / 2)); got != pingInterval {
		t.Fatalf("recent UDP interval = %v, want %v", got, pingInterval)
	}
	if got := sess.nextPingInterval(now.Add(udpIdleGrace + time.Second)); got != idlePingInterval {
		t.Fatalf("expired UDP interval = %v, want %v", got, idlePingInterval)
	}

	st := newMuxStream(sess, 1, DefaultStreamWindowMobile)
	sess.streamsMu.Lock()
	sess.streams[1] = st
	sess.streamsMu.Unlock()
	if got := sess.nextPingInterval(now.Add(udpIdleGrace + time.Second)); got != pingInterval {
		t.Fatalf("active stream interval = %v, want %v", got, pingInterval)
	}
	sess.removeStream(1)
	if got := sess.nextPingInterval(now.Add(udpIdleGrace + time.Second)); got != idlePingInterval {
		t.Fatalf("post-stream idle interval = %v, want %v", got, idlePingInterval)
	}
}

func TestClientSetActiveRoomPortsStandbyAndRestore(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	targetLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen target: %v", err)
	}
	defer targetLn.Close()
	go func() {
		for {
			c, err := targetLn.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				_, _ = io.Copy(conn, conn)
			}(c)
		}
	}()

	srv, err := StartServer(ctx, ServerConfig{
		ListenAddr:           "127.0.0.1:0",
		UUIDs:                []string{testUUID},
		AllowLoopbackForTest: true,
	})
	if err != nil {
		t.Fatalf("StartServer: %v", err)
	}
	defer srv.Close()

	rooms := make([]*mockSocksRoom, 4)
	ports := make([]int, 4)
	for i := range rooms {
		rooms[i] = startMockSocksRoom(t, 0)
		ports[i] = rooms[i].port
	}

	cli, err := StartClient(ctx, ClientConfig{
		ListenAddr:   "127.0.0.1:0",
		TargetAddr:   srv.Addr(),
		UUID:         testUUID,
		RoomPorts:    ports,
		ReadyTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("StartClient: %v", err)
	}
	defer cli.Close()

	waitPipes := func(want int) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for cli.ActivePipes() != want && time.Now().Before(deadline) {
			time.Sleep(20 * time.Millisecond)
		}
		if got := cli.ActivePipes(); got != want {
			t.Fatalf("ActivePipes() = %d, want %d", got, want)
		}
	}

	waitPipes(4)

	cli.SetActiveRoomPorts(ports[:2])
	waitPipes(2)

	targetPort := uint16(targetLn.Addr().(*net.TCPAddr).Port)
	conn := socks5Connect(t, cli.ListenAddr(), "", "", "127.0.0.1", targetPort, AtypIPv4)
	payload := bytes.Repeat([]byte("standby-ok!"), 1024)
	if _, err := conn.Write(payload); err != nil {
		t.Fatalf("write standby payload: %v", err)
	}
	if err := conn.(*net.TCPConn).CloseWrite(); err != nil {
		t.Fatalf("CloseWrite: %v", err)
	}
	got, err := io.ReadAll(conn)
	conn.Close()
	if err != nil {
		t.Fatalf("ReadAll standby: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("standby echo mismatch: got %d bytes want %d", len(got), len(payload))
	}

	cli.SetActiveRoomPorts(nil)
	waitPipes(4)
}
