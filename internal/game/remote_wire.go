package game

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const remoteTimeout = 5 * time.Second

type remoteFailure struct {
	operation string
	cause     error
}

func (e remoteFailure) Error() string {
	return fmt.Sprintf("shared LORD realm %s: %v", e.operation, e.cause)
}

type remoteRealm struct {
	conn net.Conn
	read *bufio.Reader
}

func (g *Game) openRemoteRealm() {
	if g.Settings.GameServer == "" {
		return
	}
	server := g.Settings.GameServer
	host, port, err := net.SplitHostPort(server)
	if err != nil {
		i := strings.LastIndexByte(server, '.')
		if i > 0 {
			host, port = server[:i], server[i+1:]
		}
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 || host == "" {
		panic(remoteFailure{"configuration", errors.New("GameServer needs a host and port")})
	}
	user, pass := g.Settings.GameUser, g.Settings.GamePassword
	if user == "" || len(user) > 20 || pass == "" ||
		strings.IndexFunc(user+pass, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) >= 0 {
		panic(remoteFailure{"configuration", errors.New("GameUser and GamePassword must be nonempty tokens")})
	}
	config := &tls.Config{ServerName: strings.Trim(host, "[]"), MinVersion: tls.VersionTLS12}
	if name := g.Settings.GameServerCA; name != "" {
		if !filepath.IsAbs(name) {
			name = filepath.Join(g.Dir, name)
		}
		pem, err := os.ReadFile(name)
		if err != nil {
			panic(remoteFailure{"certificate", err})
		}
		certs, err := x509.SystemCertPool()
		if err != nil {
			panic(remoteFailure{"certificate", err})
		}
		if !certs.AppendCertsFromPEM(pem) {
			panic(remoteFailure{"certificate", errors.New("GameServerCA contains no PEM certificate")})
		}
		config.RootCAs = certs
	}
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: remoteTimeout}, "tcp", net.JoinHostPort(config.ServerName, port), config)
	if err != nil {
		panic(remoteFailure{"connection", err})
	}
	r := &remoteRealm{conn: conn, read: bufio.NewReader(conn)}
	g.remote = r
	r.require("Auth", r.line("Auth "+user+" "+pass), "OK")
	g.Settings.SafeNode = false
	g.Settings.NoIGMsAllowed = true
	g.Settings.WinDeeds = 0
	g.Tournament.Enabled = false
}

func (r *remoteRealm) fail(op string, err error) {
	_ = r.conn.Close()
	panic(remoteFailure{op, err})
}

func (r *remoteRealm) require(op, got, want string) {
	if got != want {
		r.fail(op, errors.New("unexpected response from server"))
	}
}

func (r *remoteRealm) send(op, command string) {
	if err := r.conn.SetDeadline(time.Now().Add(remoteTimeout)); err != nil {
		r.fail(op, err)
	}
	if _, err := io.WriteString(r.conn, command); err != nil {
		r.fail(op, err)
	}
}

func (r *remoteRealm) reply(op string) string {
	header, err := r.read.ReadSlice('\n')
	if err != nil {
		r.fail(op, err)
	}
	return strings.TrimSuffix(strings.TrimSuffix(string(header), "\n"), "\r")
}

func (r *remoteRealm) line(command string) string {
	op, _, _ := strings.Cut(command, " ")
	r.send(op, command+"\r\n")
	return r.reply(op)
}

func (r *remoteRealm) data(command, header string) []byte {
	return r.readData(command, r.line(command), header)
}

func (r *remoteRealm) readData(command, reply, header string) []byte {
	op, _, _ := strings.Cut(command, " ")
	size, ok := strings.CutPrefix(reply, header+" ")
	n, err := strconv.Atoi(size)
	if !ok || err != nil || n < 0 || n > 1024*1024 {
		r.fail(op, errors.New("invalid payload header"))
	}
	data := make([]byte, n+2)
	if _, err := io.ReadFull(r.read, data); err != nil {
		r.fail(op, err)
	}
	if string(data[n:]) != "\r\n" {
		r.fail(op, errors.New("invalid payload terminator"))
	}
	return data[:n]
}

func (r *remoteRealm) putData(command, data string) {
	op, _, _ := strings.Cut(command, " ")
	if len(data) > 10240 {
		panic(remoteFailure{op, errors.New("payload exceeds legacy server limit")})
	}
	r.send(op, fmt.Sprintf("%s %d\r\n%s\r\n", command, len(data), data))
	r.require(op, r.reply(op), "OK")
}

func (r *remoteRealm) ok(command string) {
	op, _, _ := strings.Cut(command, " ")
	r.require(op, r.line(command), "OK")
}

func (r *remoteRealm) yes(command string) bool {
	if got := r.line(command); got == "Yes" {
		return true
	} else if got != "No" {
		op, _, _ := strings.Cut(command, " ")
		r.fail(op, errors.New("expected Yes or No"))
	}
	return false
}
