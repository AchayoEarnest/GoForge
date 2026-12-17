package mail

import (
	"bufio"
	"net"
	"strings"
	"testing"
)

func TestSend(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	got := make(chan string, 1)
	go func() { // a minimal SMTP server
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		r, data, inData := bufio.NewReader(c), "", false
		c.Write([]byte("220 test\r\n"))
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			switch {
			case inData && line == ".\r\n":
				inData = false
				c.Write([]byte("250 ok\r\n"))
			case inData:
				data += line
			case strings.HasPrefix(line, "DATA"):
				inData = true
				c.Write([]byte("354 go\r\n"))
			case strings.HasPrefix(line, "QUIT"):
				c.Write([]byte("221 bye\r\n"))
				got <- data
				return
			default:
				c.Write([]byte("250 ok\r\n"))
			}
		}
	}()
	s := Sender{Addr: l.Addr().String(), From: "no-reply@example.com"}
	if err := s.Send("a@example.com", "Hello", "link here"); err != nil {
		t.Fatal(err)
	}
	if d := <-got; !strings.Contains(d, "To: a@example.com") || !strings.Contains(d, "link here") {
		t.Fatal(d)
	}
	if s.Send("a@example.com\r\nBcc: x@y.z", "s", "b") == nil {
		t.Fatal("header injection accepted")
	}
}
