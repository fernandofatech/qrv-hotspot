package homebrew

import (
	"bytes"
	"crypto/sha256"
	"net"
	"testing"
	"time"
)

func TestRPTCLength(t *testing.T) {
	b := RPTC(Config{ID: 724546516, Callsign: "PU2TQF", RXHz: 431150000, TXHz: 431150000, PowerW: 1, ColorCode: 1,
		Lat: -23.673, Lon: -46.5302, Location: "Sao Bernardo do Campo", Description: "QRV cross-mode", URL: "x"})
	if len(b) != 302 {
		t.Fatalf("RPTC is %d bytes", len(b))
	}
	if !bytes.Contains(b, []byte("431150000431150000")) || !bytes.Contains(b, []byte("-23.6730-046.5302")) {
		t.Fatalf("fields: %q", b[:60])
	}
}

// A fake master walks the client through login, auth, config, ping and one DMRD each way.
func TestSession(t *testing.T) {
	srv, _ := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	defer srv.Close()
	got := make(chan []byte, 10)
	c := &Client{Cfg: Config{Master: srv.LocalAddr().String(), Password: "segredo", ID: 724546516, Callsign: "PU2TQF"},
		OnDMR: func(p []byte) { got <- p }, Log: func(string, ...any) {}}
	stop := make(chan struct{})
	go c.Run(stop)
	defer close(stop)
	buf := make([]byte, 1024)
	salt := []byte{1, 2, 3, 4}
	srv.SetReadDeadline(time.Now().Add(5 * time.Second))
	var peer *net.UDPAddr
	for step := 0; step < 3; step++ {
		n, a, err := srv.ReadFromUDP(buf)
		if err != nil {
			t.Fatal(err)
		}
		peer = a
		p := buf[:n]
		switch step {
		case 0:
			if string(p[:4]) != "RPTL" {
				t.Fatalf("want RPTL got %q", p[:4])
			}
			srv.WriteToUDP(append([]byte("RPTACK"), salt...), a)
		case 1:
			h := sha256.Sum256(append(append([]byte(nil), salt...), "segredo"...))
			if string(p[:4]) != "RPTK" || !bytes.Equal(p[8:], h[:]) {
				t.Fatal("bad RPTK")
			}
			srv.WriteToUDP([]byte("RPTACK\x00\x00\x00\x00"), a)
		case 2:
			if string(p[:4]) != "RPTC" || n != 302 {
				t.Fatalf("bad RPTC %d", n)
			}
			srv.WriteToUDP([]byte("RPTACK\x00\x00\x00\x00"), a)
		}
	}
	deadline := time.Now().Add(2 * time.Second)
	for !c.Ready() && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if !c.Ready() {
		t.Fatal("not ready")
	}
	pkt := make([]byte, 55)
	copy(pkt, "DMRD")
	srv.WriteToUDP(pkt, peer)
	select {
	case <-got:
	case <-time.After(2 * time.Second):
		t.Fatal("DMRD not delivered")
	}
	if err := c.SendDMR(append([]byte(nil), pkt...)); err != nil {
		t.Fatal(err)
	}
	n, _, _ := srv.ReadFromUDP(buf)
	if string(buf[:4]) != "DMRD" || n != 55 || buf[11] != 0x2b {
		t.Fatalf("sent %q", buf[:15])
	}
}
