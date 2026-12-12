package main

// The DMR proxy sits on the local link between MMDVM-Host and DMRGateway and passes every packet
// through unchanged. It exists so ce-pid can play a DMR voice stream to the radio (the callsign
// announcement) without touching either upstream program: MMDVM-Host sees it as more network audio.
//
//	MMDVM-Host :62034  <->  ce-pid :62033 | ce-pid :62032  <->  :62031 DMRGateway
//
// DMRGateway keeps its usual ports; only MMDVM-Host's [DMR Network] ports move when the proxy is on.

import (
	"log"
	"net"
	"sync"
	"time"
)

const (
	proxyHostSide = 62033 // MMDVM-Host sends here (its GatewayPort)
	proxyHostPort = 62034 // MMDVM-Host listens here (its LocalPort)
	proxyGwSide   = 62032 // DMRGateway sends here (its RptPort)
	proxyGwPort   = 62031 // DMRGateway listens here (its LocalPort)
)

type dmrProxy struct {
	host, gw *net.UDPConn
	hostAddr *net.UDPAddr
	gwAddr   *net.UDPAddr

	mu       sync.Mutex
	lastNet  [3]time.Time // per slot, last DMRD from the network side
	lastRF   [3]time.Time // per slot, last DMRD from the radio side
	injectOn [3]bool      // a stream is playing on this slot
	lastPlay time.Time    // end of the last announcement (to hide it from the history)
	abort    [3]bool
	rssi     int              // dBm of the last radio burst that carried it (55-byte DMRD)
	ber      float64          // BER byte of that burst
	sigAt    time.Time        // when it arrived
	OnNet    func(pkt []byte) // every DMRD from DMRGateway (for the cross-mode tap), may be nil
}

func udpLocal(port int) (*net.UDPConn, error) {
	return net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port})
}

func startDMRProxy(stop <-chan struct{}) (*dmrProxy, error) {
	host, err := udpLocal(proxyHostSide)
	if err != nil {
		return nil, err
	}
	gw, err := udpLocal(proxyGwSide)
	if err != nil {
		host.Close()
		return nil, err
	}
	p := &dmrProxy{host: host, gw: gw,
		hostAddr: &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: proxyHostPort},
		gwAddr:   &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: proxyGwPort}}
	go p.pump(host, gw, p.gwAddr, false)
	go p.pump(gw, host, p.hostAddr, true)
	go func() { <-stop; host.Close(); gw.Close() }()
	log.Printf("dmr proxy: MMDVM-Host :%d/:%d <-> DMRGateway :%d/:%d", proxyHostSide, proxyHostPort, proxyGwSide, proxyGwPort)
	return p, nil
}

func pktSlot(p []byte) int {
	if len(p) < 16 || string(p[:4]) != "DMRD" {
		return 0
	}
	if p[15]&0x80 != 0 {
		return 2
	}
	return 1
}

// pump copies one direction. fromNet marks DMRGateway → MMDVM-Host.
func (p *dmrProxy) pump(in, out *net.UDPConn, to *net.UDPAddr, fromNet bool) {
	buf := make([]byte, 2048)
	for {
		n, _, err := in.ReadFromUDP(buf)
		if err != nil {
			return
		}
		pkt := buf[:n]
		if s := pktSlot(pkt); s > 0 {
			p.mu.Lock()
			if fromNet {
				p.lastNet[s] = time.Now()
				if p.injectOn[s] {
					p.abort[s] = true // real traffic wins over an announcement
				}
			} else {
				p.lastRF[s] = time.Now()
				if len(pkt) >= 55 && pkt[54] != 0 { // MMDVM-Host appends BER (53) and RSSI (54, -dBm)
					p.rssi, p.ber, p.sigAt = -int(pkt[54]), float64(pkt[53]), time.Now()
				}
			}
			p.mu.Unlock()
			if fromNet && p.OnNet != nil {
				p.OnNet(append([]byte(nil), pkt...))
			}
		}
		out.WriteToUDP(pkt, to)
	}
}

// idle reports whether a slot had no traffic either way for d.
func (p *dmrProxy) idle(slot int, d time.Duration) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return time.Since(p.lastNet[slot]) > d && time.Since(p.lastRF[slot]) > d && !p.injectOn[slot]
}

// Play sends a prepared stream of DMRD packets to MMDVM-Host at the air rate (one burst per 60 ms),
// once the slot has been quiet for 'quiet'. It gives up if the slot does not go quiet within 10 s,
// and stops at once (with no terminator: MMDVM-Host times out the stream) when real traffic starts.
func (p *dmrProxy) Play(slot int, pkts [][]byte, quiet time.Duration) bool {
	deadline := time.Now().Add(10 * time.Second)
	for !p.idle(slot, quiet) {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(100 * time.Millisecond)
	}
	p.mu.Lock()
	p.injectOn[slot], p.abort[slot] = true, false
	p.mu.Unlock()
	defer func() { p.mu.Lock(); p.injectOn[slot], p.lastPlay = false, time.Now(); p.mu.Unlock() }()
	t := time.NewTicker(60 * time.Millisecond)
	defer t.Stop()
	for _, pkt := range pkts {
		p.mu.Lock()
		ab := p.abort[slot]
		p.mu.Unlock()
		if ab {
			// close our stream cleanly so MMDVM-Host does not wait for a lost one
			if term := pkts[len(pkts)-1]; len(term) > 15 && term[15]&0x30 == 0x20 {
				p.host.WriteToUDP(term, p.hostAddr)
			}
			return false
		}
		p.host.WriteToUDP(pkt, p.hostAddr) // MMDVM-Host accepts packets only from its GatewayPort (62033)
		<-t.C
	}
	return true
}

// Playing reports whether an announcement is on the air or ended in the last 3 s.
func (p *dmrProxy) Playing() bool {
	if p == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.injectOn[1] || p.injectOn[2] || time.Since(p.lastPlay) < 3*time.Second
}

// signal returns the last RSSI (dBm) and BER the radio side reported, and when.
func (p *dmrProxy) signal() (int, float64, time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.rssi, p.ber, p.sigAt
}
