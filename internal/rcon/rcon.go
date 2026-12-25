// Package rcon is a client for the Source RCON protocol as ARK speaks it.
package rcon

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

const (
	typeResponse = 0
	typeCommand  = 2
	typeAuthOK   = 2
	typeAuth     = 3
)

var ErrAuth = errors.New("RCON rejected the admin password")

type Client struct {
	conn    net.Conn
	id      int32
	timeout time.Duration
}

func Dial(addr, password string, timeout time.Duration) (*Client, error) {
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return nil, err
	}
	c := &Client{conn: conn, timeout: timeout}
	if err := c.auth(password); err != nil {
		conn.Close()
		return nil, err
	}
	return c, nil
}

func (c *Client) Close() error { return c.conn.Close() }

func (c *Client) send(kind int32, body string) (int32, error) {
	c.id++
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, int32(len(body)+10))
	binary.Write(&b, binary.LittleEndian, c.id)
	binary.Write(&b, binary.LittleEndian, kind)
	b.WriteString(body)
	b.Write([]byte{0, 0})
	c.conn.SetWriteDeadline(time.Now().Add(c.timeout))
	_, err := c.conn.Write(b.Bytes())
	return c.id, err
}

func (c *Client) read(timeout time.Duration) (id, kind int32, body string, err error) {
	c.conn.SetReadDeadline(time.Now().Add(timeout))
	var head [4]byte
	if _, err = io.ReadFull(c.conn, head[:]); err != nil {
		return
	}
	n := int32(binary.LittleEndian.Uint32(head[:]))
	if n < 8 || n > 1<<20 {
		err = fmt.Errorf("bad RCON packet size %d", n)
		return
	}
	buf := make([]byte, n)
	if _, err = io.ReadFull(c.conn, buf); err != nil {
		return
	}
	id = int32(binary.LittleEndian.Uint32(buf))
	kind = int32(binary.LittleEndian.Uint32(buf[4:]))
	body = strings.TrimRight(string(buf[8:]), "\x00")
	return
}

func (c *Client) auth(password string) error {
	id, err := c.send(typeAuth, password)
	if err != nil {
		return err
	}
	for {
		got, kind, _, err := c.read(c.timeout)
		if err != nil {
			return err
		}
		if kind != typeAuthOK {
			continue // some servers send an empty response first
		}
		if got != id {
			return ErrAuth
		}
		return nil
	}
}

// Exec runs one command. Long replies arrive in several packets with no end marker,
// so after the first one it keeps reading until the server pauses.
func (c *Client) Exec(cmd string) (string, error) {
	id, err := c.send(typeCommand, cmd)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	wait := c.timeout
	for {
		got, kind, body, err := c.read(wait)
		if err != nil {
			var ne net.Error
			if out.Len() > 0 && (errors.Is(err, io.EOF) || errors.As(err, &ne) && ne.Timeout()) {
				break
			}
			return "", err
		}
		// ARK sends keep-alives with other ids between replies.
		if kind != typeResponse || got != id {
			continue
		}
		out.WriteString(body)
		if len(body) < 3500 {
			break
		}
		wait = 300 * time.Millisecond
	}
	s := strings.TrimSpace(out.String())
	if strings.EqualFold(s, "Server received, But no response!!") {
		s = ""
	}
	return s, nil
}

// Run dials, runs one command and hangs up.
func Run(addr, password, cmd string, timeout time.Duration) (string, error) {
	c, err := Dial(addr, password, timeout)
	if err != nil {
		return "", err
	}
	defer c.Close()
	return c.Exec(cmd)
}

type Player struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}

// ParsePlayers reads ListPlayers output: "0. Name, 0002abc...". Names may hold commas.
func ParsePlayers(s string) []Player {
	out := []Player{}
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(l)
		num, rest, ok := strings.Cut(l, ". ")
		if !ok || strings.Trim(num, "0123456789") != "" {
			continue
		}
		i := strings.LastIndex(rest, ",")
		if i < 0 {
			continue
		}
		out = append(out, Player{strings.TrimSpace(rest[:i]), strings.TrimSpace(rest[i+1:])})
	}
	return out
}
