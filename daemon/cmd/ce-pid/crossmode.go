package main

// Cross-mode C4FM <-> DMR (BrandMeister), with no vocoder. YSFGateway lists room 00002 "YSF2DMR"
// and sends its traffic to 127.0.0.1:42013, where this file answers like a YSF reflector. Voice is
// re-wrapped AMBE+2 (internal/ambe) and goes to BrandMeister through a Homebrew session of its own
// (internal/homebrew), as an extra hotspot of the owner (DMR ID + suffix 16 by default).

import (
	"fmt"
	"log"
	"math/rand"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/fernandofatech/qrv-hotspot/daemon/internal/ambe"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/config"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/dmr"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/homebrew"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/ysf"
)

const (
	xmodePort   = 42013
	xmodeName   = "YSF2DMR"
	callTimeout = 1500 * time.Millisecond // no packet for this long ends a call
)

type crossMode struct {
	a    *app
	cfg  config.Settings
	conn *net.UDPConn
	bm   *homebrew.Client

	mu     sync.Mutex
	gw     *net.UDPAddr // YSFGateway, learned from its polls
	linked time.Time    // last poll from YSFGateway

	// C4FM -> DMR
	y2d      ambe.YSFToDMR
	y2dOn    bool
	y2dSrc   string
	y2dTx    *txStream
	y2dLast  time.Time
	y2dCalls int

	// DMR -> C4FM
	d2y      ambe.DMRToYSF
	d2yOn    bool
	d2yID    uint32 // stream id
	d2ySrc   string
	d2yCount uint8
	d2yLast  time.Time
	d2yCalls int

	toBM   chan []byte // paced at 60 ms
	toYSF  chan []byte // paced at 100 ms
	Last   string      // last event, for the status page
	lastMu sync.Mutex
}

func (x *crossMode) note(f string, v ...any) {
	m := fmt.Sprintf(f, v...)
	log.Print("cross-mode: " + m)
	x.lastMu.Lock() // own lock: note is called with x.mu held
	x.Last = time.Now().Format("15:04:05 ") + m
	x.lastMu.Unlock()
}

// bmNetwork returns the enabled BrandMeister network (address, password).
func bmNetwork(s config.Settings) (config.Network, bool) {
	for _, n := range s.Networks {
		if n.Enabled && n.Kind == "brandmeister" {
			return n, true
		}
	}
	return config.Network{}, false
}

func (a *app) startCrossMode(stop chan struct{}) (*crossMode, error) {
	s := a.cfg.Get()
	n, ok := bmNetwork(s)
	if !ok {
		return nil, fmt.Errorf("cross-mode needs a BrandMeister network")
	}
	if s.CrossMode.TG <= 0 {
		return nil, fmt.Errorf("cross-mode needs a talkgroup")
	}
	conn, err := udpLocal(xmodePort)
	if err != nil {
		return nil, err
	}
	x := &crossMode{a: a, cfg: s, conn: conn, toBM: make(chan []byte, 2048), toYSF: make(chan []byte, 1024)}
	x.bm = &homebrew.Client{Cfg: homebrew.Config{
		Master: fmt.Sprintf("%s:%d", n.Address, n.Port), Password: n.Password, ID: uint32(s.BridgeID()),
		Callsign: s.Callsign, RXHz: s.RXFreq, TXHz: s.TXFreq, PowerW: s.Power, ColorCode: s.ColorCode,
		Lat: s.Latitude, Lon: s.Longitude, Height: s.Height, Location: s.Location,
		Description: "QRV C4FM bridge", URL: s.URL, // BrandMeister answers MSTNAK unless the software id is a numeric date and the package id
		// starts with "MMDVM" (tested against the master, 12/2026).
		Software: "20261212", Package: "MMDVM_QRV",
	}, OnDMR: x.fromBM, Log: func(f string, v ...any) { x.note("BrandMeister "+f, v...) }}
	go x.bm.Run(stop)
	go x.readYSF()
	go x.pace(stop, x.toBM, 60*time.Millisecond, func(p []byte) { x.bm.SendDMR(p) })
	go x.pace(stop, x.toYSF, 100*time.Millisecond, func(p []byte) {
		x.mu.Lock()
		gw := x.gw
		x.mu.Unlock()
		if gw != nil {
			x.conn.WriteToUDP(p, gw)
		}
	})
	go x.watch(stop)
	go func() { <-stop; conn.Close() }()
	x.note("listening on :%d, TG %d, device %d", xmodePort, s.CrossMode.TG, s.BridgeID())
	return x, nil
}

// pace sends queued packets at the air rate of the target mode.
func (x *crossMode) pace(stop chan struct{}, q chan []byte, every time.Duration, send func([]byte)) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case p := <-q:
			send(p)
			select {
			case <-stop:
				return
			case <-t.C:
			}
		}
	}
}

// watch closes calls that stopped without a terminator.
func (x *crossMode) watch(stop chan struct{}) {
	t := time.NewTicker(250 * time.Millisecond)
	defer t.Stop()
	static := false
	for {
		if !static && x.bm.Ready() && x.a.cfg.Get().BMAPIKey != "" {
			static = true
			go x.ensureStatic()
		}
		select {
		case <-stop:
			return
		case <-t.C:
		}
		x.mu.Lock()
		if x.y2dOn && time.Since(x.y2dLast) > callTimeout {
			x.endY2D()
		}
		if x.d2yOn && time.Since(x.d2yLast) > callTimeout {
			x.endD2Y()
		}
		x.mu.Unlock()
	}
}

// ensureStatic makes the bridge's talkgroup static on its BrandMeister device, so the TG reaches
// the C4FM side even when nobody keyed it up from the Yaesu.
func (x *crossMode) ensureStatic() {
	time.Sleep(20 * time.Second) // the master needs a moment before the API knows the new device
	s := x.a.cfg.Get()
	id, tg := s.BridgeID(), s.CrossMode.TG
	b, code, err := x.a.bmCall("GET", fmt.Sprintf("/device/%d/profile", id), nil)
	if err == nil && code == 200 && strings.Contains(string(b), fmt.Sprintf(`"talkgroup":%d,`, tg)) ||
		strings.Contains(string(b), fmt.Sprintf(`"talkgroup":"%d"`, tg)) {
		return
	}
	_, code, err = x.a.bmCall("POST", fmt.Sprintf("/device/%d/talkgroup", id), map[string]int{"slot": 0, "group": tg})
	if err != nil || code >= 300 {
		x.note("static TG %d on %d failed: %v HTTP %d", tg, id, err, code)
		return
	}
	x.note("static TG %d on device %d", tg, id)
}

func (x *crossMode) readYSF() {
	buf := make([]byte, 512)
	for {
		n, from, err := x.conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		pkt := buf[:n]
		switch ysf.TypeOf(pkt) {
		case ysf.PacketPoll:
			x.mu.Lock()
			x.gw, x.linked = from, time.Now()
			x.mu.Unlock()
			x.conn.WriteToUDP(ysf.BuildPoll(xmodeName), from)
		case ysf.PacketUnlink:
			x.mu.Lock()
			x.linked = time.Time{}
			x.mu.Unlock()
		case ysf.PacketData:
			x.mu.Lock()
			x.gw, x.linked = from, time.Now()
			x.mu.Unlock()
			if d, ok := ysf.ParseData(pkt); ok {
				x.fromYSF(d)
			}
		}
	}
}

// ---------- C4FM -> DMR ----------

func (x *crossMode) fromYSF(d ysf.DataPacket) {
	f, ok := d.Frame.FICH()
	if !ok {
		return
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	x.y2dLast = time.Now()
	switch f.FI() {
	case ysf.FIHeader:
		if !x.y2dOn {
			src, _, _ := d.Frame.HeaderCallsigns()
			if src == "" {
				src = d.Source
			}
			x.startY2D(ysf.BaseCallsign(src))
		}
	case ysf.FIComms:
		if f.DT() != ysf.DTVD2 {
			return // V/D mode 1, voice FR and data need a vocoder or carry no voice
		}
		if !x.y2dOn {
			x.startY2D(ysf.BaseCallsign(d.Source)) // late entry
		}
		x.y2d.PutFrame(d.Frame.Voice())
		x.drainY2D(false)
	case ysf.FITerminator:
		if x.y2dOn {
			x.endY2D()
		}
	}
	if d.End && x.y2dOn {
		x.endY2D()
	}
}

func (x *crossMode) startY2D(src string) {
	s := x.a.cfg.Get()
	x.y2d.Reset()
	x.y2dOn, x.y2dSrc = true, src
	// The owner's own DMR ID: the bridge is a personal hotspot (self-only), every caller on it is you.
	x.y2dTx = newTxStream(dmr.StreamConfig{Slot: int(2), Src: uint32(s.DMRID), Dst: uint32(s.CrossMode.TG), Group: true,
		ColorCode: uint8(s.ColorCode), StreamID: rand.Uint32(), RepeaterID: uint32(s.BridgeID())})
	for _, p := range x.y2dTx.Header() {
		x.queueBM(p)
	}
	x.y2dCalls++
	x.note("C4FM %s -> TG %d", src, s.CrossMode.TG)
}

func (x *crossMode) drainY2D(flush bool) {
	for {
		v, _, ok := x.y2d.NextBurst(flush)
		if !ok {
			return
		}
		var frames [3][9]byte
		for i := range v {
			frames[i] = [9]byte(v[i])
		}
		x.queueBM(x.y2dTx.Voice(frames))
	}
}

func (x *crossMode) endY2D() {
	x.drainY2D(true)
	for _, p := range x.y2dTx.Terminator() {
		x.queueBM(p)
	}
	x.y2dOn = false
	x.note("C4FM %s end", x.y2dSrc)
}

func (x *crossMode) queueBM(p []byte) {
	select {
	case x.toBM <- p:
	default: // a stuck master must not block the YSF side
	}
}

// ---------- DMR -> C4FM ----------

func (x *crossMode) fromBM(pkt []byte) {
	p, err := dmr.ParsePacket(pkt)
	if err != nil {
		return
	}
	s := x.a.cfg.Get()
	if !(!p.Private && int(p.Dst) == s.CrossMode.TG) && !(p.Private && int(p.Dst) == s.BridgeID()) {
		return
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.y2dOn {
		return // half duplex: our own C4FM talker holds the bridge
	}
	x.d2yLast = time.Now()
	if !x.d2yOn || p.StreamID != x.d2yID {
		if x.d2yOn {
			x.endD2Y()
		}
		x.startD2Y(p)
	}
	switch {
	case p.FrameType == dmr.FrameDataSync && p.DataType == dmr.DataTypeTerminatorLC:
		x.endD2Y()
	case p.FrameType == dmr.FrameVoice || p.FrameType == dmr.FrameVoiceSync:
		x.d2y.PutBurst(ambe.BurstVoice((*[33]byte)(&p.Burst)))
		x.drainD2Y(false)
	}
}

func (x *crossMode) callsignOf(id uint32) string {
	if per, ok := x.a.ids.Person(strconv.Itoa(int(id))); ok && per.Call != "" {
		return per.Call
	}
	return strconv.Itoa(int(id))
}

func (x *crossMode) startD2Y(p *dmr.Packet) {
	x.d2y.Reset()
	x.d2yOn, x.d2yID, x.d2ySrc, x.d2yCount = true, p.StreamID, x.callsignOf(p.Src), 0
	x.queueYSF(ysf.BuildHeader(x.d2ySrc, "ALL", false), false)
	x.d2yCalls++
	x.note("TG %d %s -> C4FM", p.Dst, x.d2ySrc)
}

func (x *crossMode) drainD2Y(flush bool) {
	for {
		vch, fn, ok := x.d2y.NextFrame(flush)
		if !ok {
			return
		}
		x.queueYSF(ysf.BuildVoice(fn, x.d2ySrc, "ALL", "", vch, false), false)
	}
}

func (x *crossMode) endD2Y() {
	x.drainD2Y(true)
	x.queueYSF(ysf.BuildTerminator(x.d2ySrc, "ALL", false), true)
	x.d2yOn = false
}

func (x *crossMode) queueYSF(fr *ysf.Frame, end bool) {
	pkt := ysf.BuildData(xmodeName, x.d2ySrc, "ALL", fr, x.d2yCount, end)
	x.d2yCount = (x.d2yCount + 1) & 0x7F
	select {
	case x.toYSF <- pkt:
	default:
	}
}

// status for /api/crossmode
func (x *crossMode) status() map[string]any {
	st, err := x.bm.Status()
	x.lastMu.Lock()
	last := x.Last
	x.lastMu.Unlock()
	x.mu.Lock()
	defer x.mu.Unlock()
	return map[string]any{"bm": st, "bm_error": err, "ysf_linked": !x.linked.IsZero() && time.Since(x.linked) < 30*time.Second,
		"c4fm_to_dmr": x.y2dCalls, "dmr_to_c4fm": x.d2yCalls, "talking": x.y2dOn || x.d2yOn, "last": last,
		"device": x.cfg.BridgeID(), "tg": x.cfg.CrossMode.TG}
}
