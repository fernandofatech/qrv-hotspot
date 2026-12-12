// Package homebrew is a minimal client of the MMDVM "Homebrew" repeater protocol, the one
// BrandMeister, TGIF, FreeDMR and DMR+ masters speak: login with a salted SHA-256 of the hotspot
// password, configuration, keepalive, and DMRD voice packets both ways.
//
// Written from the public protocol description (DL5DI/G4KLX/BrandMeister "Homebrew Repeater
// Protocol"); no code taken from other implementations.
package homebrew

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
	"time"
)

// Config is what the master shows for this peer (RPTC).
type Config struct {
	Master      string // host:port
	Password    string
	ID          uint32 // DMR ID with the hotspot suffix, e.g. 724546516
	Callsign    string
	RXHz, TXHz  int
	PowerW      int
	ColorCode   int
	Lat, Lon    float64
	Height      int
	Location    string
	Description string
	URL         string
	Software    string
	Package     string
	Options     string // RPTO, sent after login when not empty (FreeDMR style)
}

type Client struct {
	Cfg   Config
	OnDMR func(pkt []byte) // every DMRD received from the master
	Log   func(format string, v ...any)

	mu       sync.Mutex
	conn     *net.UDPConn
	state    string // "idle" | "login" | "auth" | "config" | "ready"
	lastPong time.Time
	salt     []byte
	err      string
}

func (c *Client) logf(f string, v ...any) {
	if c.Log != nil {
		c.Log(f, v...)
	} else {
		log.Printf("homebrew: "+f, v...)
	}
}

func pad(s string, n int) []byte {
	b := []byte(fmt.Sprintf("%-*s", n, s))
	return b[:n]
}

// RPTC builds the 302-byte configuration packet.
func RPTC(cfg Config) []byte {
	b := make([]byte, 0, 302)
	b = append(b, "RPTC"...)
	b = binary.BigEndian.AppendUint32(b, cfg.ID)
	b = append(b, pad(cfg.Callsign, 8)...)
	b = append(b, pad(fmt.Sprintf("%09d", cfg.RXHz), 9)...)
	b = append(b, pad(fmt.Sprintf("%09d", cfg.TXHz), 9)...)
	pw := cfg.PowerW
	if pw > 99 {
		pw = 99
	}
	b = append(b, pad(fmt.Sprintf("%02d", pw), 2)...)
	b = append(b, pad(fmt.Sprintf("%02d", cfg.ColorCode), 2)...)
	// like the reference peers: "%f" cut to the field width (-23.6730, -46.53020)
	b = append(b, pad(fmt.Sprintf("%f", cfg.Lat), 8)...)
	b = append(b, pad(fmt.Sprintf("%f", cfg.Lon), 9)...)
	b = append(b, pad(fmt.Sprintf("%03d", cfg.Height), 3)...)
	b = append(b, pad(cfg.Location, 20)...)
	b = append(b, pad(cfg.Description, 19)...)
	b = append(b, '4') // slots: 4 = simplex (one timeslot)
	b = append(b, pad(cfg.URL, 124)...)
	b = append(b, pad(cfg.Software, 40)...)
	b = append(b, pad(cfg.Package, 40)...)
	return b
}

// Status is a short state for the web page.
func (c *Client) Status() (state, err string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state, c.err
}

func (c *Client) Ready() bool { s, _ := c.Status(); return s == "ready" }

func (c *Client) send(b []byte) error {
	c.mu.Lock()
	conn := c.conn
	c.mu.Unlock()
	if conn == nil {
		return errors.New("not connected")
	}
	_, err := conn.Write(b)
	return err
}

// SendDMR forwards a DMRD packet to the master, with this peer's ID in the repeater field.
func (c *Client) SendDMR(pkt []byte) error {
	if !c.Ready() {
		return errors.New("master not logged in")
	}
	if len(pkt) >= 15 {
		binary.BigEndian.PutUint32(pkt[11:15], c.Cfg.ID)
	}
	return c.send(pkt)
}

func (c *Client) id() []byte { return binary.BigEndian.AppendUint32(nil, c.Cfg.ID) }

func (c *Client) setState(s, e string) {
	c.mu.Lock()
	if c.state != s {
		c.logf("%s %s", s, e)
	}
	c.state, c.err = s, e
	c.mu.Unlock()
}

// Run keeps the session up until stop closes: reconnects with backoff after any failure.
func (c *Client) Run(stop <-chan struct{}) {
	backoff := 5 * time.Second
	for {
		err := c.session(stop)
		select {
		case <-stop:
			c.send(append([]byte("RPTCL"), c.id()...))
			c.setState("idle", "")
			return
		default:
		}
		c.setState("idle", fmt.Sprint(err))
		select {
		case <-stop:
			return
		case <-time.After(backoff):
		}
		if backoff < time.Minute {
			backoff *= 2
		}
	}
}

func (c *Client) session(stop <-chan struct{}) error {
	raddr, err := net.ResolveUDPAddr("udp4", c.Cfg.Master)
	if err != nil {
		return err
	}
	conn, err := net.DialUDP("udp4", nil, raddr)
	if err != nil {
		return err
	}
	defer conn.Close()
	c.mu.Lock()
	c.conn = conn
	c.lastPong = time.Now()
	c.mu.Unlock()
	defer func() { c.mu.Lock(); c.conn = nil; c.mu.Unlock() }()

	c.setState("login", "")
	c.send(append([]byte("RPTL"), c.id()...))
	buf := make([]byte, 1024)
	ping := time.NewTicker(5 * time.Second)
	defer ping.Stop()
	retry := time.Now()
	for {
		select {
		case <-stop:
			return nil
		case <-ping.C:
			st, _ := c.Status()
			if st == "ready" {
				c.send(append([]byte("RPTPING"), c.id()...))
			} else if time.Since(retry) > 10*time.Second {
				return fmt.Errorf("no answer in state %s", st)
			}
			c.mu.Lock()
			late := time.Since(c.lastPong) > 30*time.Second
			c.mu.Unlock()
			if late {
				return errors.New("master stopped answering")
			}
		default:
		}
		conn.SetReadDeadline(time.Now().Add(time.Second))
		n, err := conn.Read(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			return err
		}
		p := buf[:n]
		st, _ := c.Status()
		switch {
		case n >= 4 && string(p[:4]) == "DMRD":
			c.mu.Lock()
			c.lastPong = time.Now()
			c.mu.Unlock()
			if c.OnDMR != nil {
				c.OnDMR(append([]byte(nil), p...))
			}
		case strings.HasPrefix(string(p), "MSTPONG"):
			c.mu.Lock()
			c.lastPong = time.Now()
			c.mu.Unlock()
		case strings.HasPrefix(string(p), "MSTNAK"):
			return fmt.Errorf("master refused (%s): check ID and password", st)
		case strings.HasPrefix(string(p), "MSTCL"):
			return errors.New("master closed the session")
		case strings.HasPrefix(string(p), "RPTACK"):
			retry = time.Now()
			switch st {
			case "login":
				if n < 10 {
					return errors.New("short salt")
				}
				salt := p[6:10]
				h := sha256.Sum256(append(append([]byte(nil), salt...), c.Cfg.Password...))
				c.setState("auth", "")
				c.send(append(append([]byte("RPTK"), c.id()...), h[:]...))
			case "auth":
				c.setState("config", "")
				c.send(RPTC(c.Cfg))
			case "config":
				if c.Cfg.Options != "" {
					c.send(append(append([]byte("RPTO"), c.id()...), c.Cfg.Options...))
				}
				c.mu.Lock()
				c.lastPong = time.Now()
				c.mu.Unlock()
				c.setState("ready", "")
			}
		}
	}
}
