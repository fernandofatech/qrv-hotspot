// Package mqtt is a small MQTT 3.1.1 client (QoS 0 only) for talking to the local broker that
// MMDVM-Host and the gateways publish to. No dependencies, reconnects on its own.
package mqtt

import (
	"bufio"
	"errors"
	"io"
	"log"
	"net"
	"sync"
	"time"
)

type Handler func(topic string, payload []byte)

type Client struct {
	Addr     string
	ClientID string
	Topics   []string
	OnMsg    Handler

	mu   sync.Mutex
	conn net.Conn
}

func encLen(n int) []byte {
	var b []byte
	for {
		d := byte(n % 128)
		n /= 128
		if n > 0 {
			d |= 0x80
		}
		b = append(b, d)
		if n == 0 {
			return b
		}
	}
}

func str(s string) []byte { return append([]byte{byte(len(s) >> 8), byte(len(s))}, s...) }

func packet(typ byte, body []byte) []byte {
	return append(append([]byte{typ}, encLen(len(body))...), body...)
}

func readPacket(r *bufio.Reader) (byte, []byte, error) {
	h, err := r.ReadByte()
	if err != nil {
		return 0, nil, err
	}
	n, mul := 0, 1
	for i := 0; i < 4; i++ {
		b, err := r.ReadByte()
		if err != nil {
			return 0, nil, err
		}
		n += int(b&0x7f) * mul
		mul *= 128
		if b&0x80 == 0 {
			break
		}
	}
	body := make([]byte, n)
	_, err = io.ReadFull(r, body)
	return h, body, err
}

// Run connects and keeps the connection alive until stop is closed.
func (c *Client) Run(stop <-chan struct{}) {
	for {
		if err := c.session(stop); err != nil {
			log.Printf("mqtt: %v (retry in 3 s)", err)
		}
		select {
		case <-stop:
			return
		case <-time.After(3 * time.Second):
		}
	}
}

func (c *Client) session(stop <-chan struct{}) error {
	conn, err := net.DialTimeout("tcp", c.Addr, 5*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	r := bufio.NewReader(conn)
	body := append(str("MQTT"), 4, 0x02, 0, 30) // clean session, keepalive 30 s
	body = append(body, str(c.ClientID)...)
	if _, err := conn.Write(packet(0x10, body)); err != nil {
		return err
	}
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	h, ack, err := readPacket(r)
	if err != nil {
		return err
	}
	if h>>4 != 2 || len(ack) < 2 || ack[1] != 0 {
		return errors.New("connection refused by broker")
	}
	if len(c.Topics) > 0 {
		sub := []byte{0, 1}
		for _, t := range c.Topics {
			sub = append(append(sub, str(t)...), 0)
		}
		if _, err := conn.Write(packet(0x82, sub)); err != nil {
			return err
		}
	}
	c.mu.Lock()
	c.conn = conn
	c.mu.Unlock()
	defer func() { c.mu.Lock(); c.conn = nil; c.mu.Unlock() }()
	log.Printf("mqtt: connected to %s", c.Addr)

	done := make(chan struct{})
	defer close(done)
	go func() {
		t := time.NewTicker(20 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-stop:
				conn.Close()
				return
			case <-t.C:
				c.mu.Lock()
				conn.Write([]byte{0xc0, 0})
				c.mu.Unlock()
			}
		}
	}()
	for {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		h, body, err := readPacket(r)
		if err != nil {
			return err
		}
		if h>>4 != 3 || len(body) < 2 {
			continue
		}
		tl := int(body[0])<<8 | int(body[1])
		if len(body) < 2+tl {
			continue
		}
		topic := string(body[2 : 2+tl])
		payload := body[2+tl:]
		if (h>>1)&3 > 0 { // QoS 1/2 carries a packet id; we subscribed at QoS 0, so skip it
			if len(payload) < 2 {
				continue
			}
			payload = payload[2:]
		}
		if c.OnMsg != nil {
			c.OnMsg(topic, payload)
		}
	}
}

// Publish sends a QoS 0 message. It fails when not connected.
func (c *Client) Publish(topic string, payload []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return errors.New("mqtt not connected")
	}
	_, err := c.conn.Write(packet(0x30, append(str(topic), payload...)))
	return err
}
