package main

import (
	"encoding/binary"
	"math"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/fernandofatech/qrv-hotspot/daemon/internal/ambe"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/config"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/dmr"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/system"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/ysf"
)

// capture returns the packets of the longest stream in the TG 91 capture.
func capture(t *testing.T) []*dmr.Packet {
	b, err := os.ReadFile("../../internal/dmr/testdata/tg91.dmrd")
	if err != nil {
		t.Fatal(err)
	}
	streams := map[uint32][]*dmr.Packet{}
	var best uint32
	for i := 0; i+10 <= len(b); {
		_ = math.Float64frombits(binary.BigEndian.Uint64(b[i:]))
		l := int(binary.BigEndian.Uint16(b[i+8:]))
		p, err := dmr.ParsePacket(b[i+10 : i+10+l])
		i += 10 + l
		if err != nil {
			continue
		}
		streams[p.StreamID] = append(streams[p.StreamID], p)
		if len(streams[p.StreamID]) > len(streams[best]) {
			best = p.StreamID
		}
	}
	return streams[best]
}

// fakeMaster accepts any login and hands every DMRD it gets to got.
func fakeMaster(t *testing.T, got chan *dmr.Packet) (*net.UDPConn, chan *net.UDPAddr) {
	srv, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	peer := make(chan *net.UDPAddr, 1)
	go func() {
		buf := make([]byte, 1024)
		step := 0
		for {
			n, a, err := srv.ReadFromUDP(buf)
			if err != nil {
				return
			}
			switch string(buf[:4]) {
			case "RPTL":
				srv.WriteToUDP([]byte("RPTACK\x01\x02\x03\x04"), a)
			case "RPTK", "RPTC":
				srv.WriteToUDP([]byte("RPTACK\x00\x00\x00\x00"), a)
				if step++; step == 2 {
					peer <- a
				}
			case "RPTP":
				srv.WriteToUDP([]byte("MSTPONG"), a)
			case "DMRD":
				if p, err := dmr.ParsePacket(buf[:n]); err == nil {
					got <- p
				}
			}
		}
	}()
	return srv, peer
}

func TestCrossMode(t *testing.T) {
	pkts := capture(t)
	var dec dmr.StreamDecoder
	for _, p := range pkts {
		dec.Add(p)
	}
	if len(dec.Frames) < 60 {
		t.Fatalf("capture stream too short: %d frames", len(dec.Frames))
	}
	fromBM := make(chan *dmr.Packet, 4096)
	master, peer := fakeMaster(t, fromBM)
	defer master.Close()

	dir := t.TempDir()
	st, _ := config.Load(filepath.Join(dir, "settings.json"))
	s := config.Defaults()
	s.Callsign, s.DMRID = "PU2TQF", 7245465
	s.Networks = []config.Network{{Name: "BM", Kind: "brandmeister", Address: "127.0.0.1",
		Port: master.LocalAddr().(*net.UDPAddr).Port, Password: "x", Enabled: true}}
	s.CrossMode = config.CrossMode{Enabled: true, TG: 91}
	st.Save(s)
	a := &app{cfg: st, ids: &system.IDs{}}
	stop := make(chan struct{})
	defer close(stop)
	x, err := a.startCrossMode(stop)
	if err != nil {
		t.Fatal(err)
	}
	var addr *net.UDPAddr
	select {
	case addr = <-peer:
	case <-time.After(5 * time.Second):
		t.Fatal("bridge did not log in")
	}

	// YSFGateway side
	gw, _ := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	defer gw.Close()
	to := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: xmodePort}
	gw.WriteToUDP(ysf.BuildPoll("PU2TQF"), to)
	buf := make([]byte, 512)
	gw.SetReadDeadline(time.Now().Add(2 * time.Second))
	if n, _, err := gw.ReadFromUDP(buf); err != nil || ysf.TypeOf(buf[:n]) != ysf.PacketPoll {
		t.Fatal("no poll answer")
	}

	// 1) C4FM -> DMR: 60 frames of real speech as V/D mode 2
	want := dec.Frames[:60]
	var cnt uint8
	send := func(fr *ysf.Frame, end bool) {
		gw.WriteToUDP(ysf.BuildData("PU2TQF", "PU2TQF", "ALL", fr, cnt, end), to)
		cnt = (cnt + 1) & 0x7F
		time.Sleep(5 * time.Millisecond)
	}
	send(ysf.BuildHeader("PU2TQF", "ALL", false), false)
	for i := 0; i < len(want); i += 5 {
		var vch [5]ambe.VCH
		for j := 0; j < 5; j++ {
			vch[j], _ = ambe.DMRToVCH(ambe.DMR(want[i+j]))
		}
		send(ysf.BuildVoice(uint8(i/5%7), "PU2TQF", "ALL", "", vch, false), false)
	}
	send(ysf.BuildTerminator("PU2TQF", "ALL", false), true)
	var out dmr.StreamDecoder
	deadline := time.After(8 * time.Second)
	for !out.Ended {
		select {
		case p := <-fromBM:
			out.Add(p)
		case <-deadline:
			t.Fatalf("no terminator; got %d frames", len(out.Frames))
		}
	}
	if out.LC.Dst != 91 || out.LC.Src != 7245465 {
		t.Fatalf("LC %+v", out.LC)
	}
	for i := range want {
		if out.Frames[i] != want[i] {
			t.Fatalf("frame %d differs after C4FM -> DMR", i)
		}
	}
	t.Logf("C4FM -> DMR: %d frames, LC src %d dst %d, all %d speech frames identical", len(out.Frames), out.LC.Src, out.LC.Dst, len(want))

	// 2) DMR -> C4FM: the captured call replayed by the master
	for _, p := range pkts {
		q := *p
		q.Dst = 91
		master.WriteToUDP(q.Build(), addr)
		time.Sleep(2 * time.Millisecond)
	}
	var got []ambe.DMR
	headers, ends := 0, 0
	gw.SetReadDeadline(time.Now().Add(60 * time.Second))
	for ends == 0 {
		n, _, err := gw.ReadFromUDP(buf)
		if err != nil {
			t.Fatalf("C4FM side stopped: %v (%d frames)", err, len(got))
		}
		d, ok := ysf.ParseData(buf[:n])
		if !ok {
			continue
		}
		f, _ := d.Frame.FICH()
		switch f.FI() {
		case ysf.FIHeader:
			headers++
		case ysf.FIComms:
			for _, v := range d.Frame.Voice() {
				d, _ := ambe.VCHToDMR(v)
				got = append(got, d)
			}
		case ysf.FITerminator:
			ends++
		}
	}
	if headers == 0 {
		t.Fatal("no C4FM header")
	}
	n := len(dec.Frames)
	if len(got) < n {
		t.Fatalf("C4FM got %d frames, want %d", len(got), n)
	}
	// Compare the 49 speech bits: frames that came off the air with bit errors are corrected by
	// the round trip, so their 72-bit form may legitimately change.
	same := 0
	for i := 0; i < n; i++ {
		a, _ := ambe.DecodeDMR(got[i])
		b, _ := ambe.DecodeDMR(ambe.DMR(dec.Frames[i]))
		if a == b {
			same++
		}
	}
	if same < n {
		t.Fatalf("DMR -> C4FM: %d of %d speech frames differ", n-same, n)
	}
	t.Logf("DMR -> C4FM: all %d speech frames identical (49 bits); status %v", n, x.status())
}
