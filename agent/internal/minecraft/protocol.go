package minecraft

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"github.com/ily-gfs/statusmotd-agent/internal/model"
)

const maxPacket = 1 << 20

func Legacy(value string) string {
	runes := []rune(value)
	for i := 0; i+1 < len(runes); i++ {
		if runes[i] == '&' && strings.ContainsRune("0123456789abcdefklmnorABCDEFKLMNOR", runes[i+1]) {
			runes[i] = '§'
		}
	}
	return string(runes)
}

func readVarInt(r io.ByteReader) (int32, error) {
	var result int32
	for position := 0; position < 5; position++ {
		b, err := r.ReadByte()
		if err != nil {
			return 0, err
		}
		result |= int32(b&0x7f) << (7 * position)
		if b&0x80 == 0 {
			return result, nil
		}
	}
	return 0, errors.New("VarInt exceeds five bytes")
}

func writeVarInt(w io.Writer, value int32) error {
	u := uint32(value)
	for {
		b := byte(u & 0x7f)
		u >>= 7
		if u != 0 {
			b |= 0x80
		}
		if _, err := w.Write([]byte{b}); err != nil {
			return err
		}
		if u == 0 {
			return nil
		}
	}
}

func readPacket(r *bufio.Reader) ([]byte, error) {
	size, err := readVarInt(r)
	if err != nil {
		return nil, err
	}
	if size < 0 || size > maxPacket {
		return nil, errors.New("invalid packet length")
	}
	data := make([]byte, size)
	_, err = io.ReadFull(r, data)
	return data, err
}

func packet(id int32, payload []byte) []byte {
	var body strings.Builder
	_ = writeVarInt(&body, id)
	body.Write(payload)
	var result strings.Builder
	_ = writeVarInt(&result, int32(body.Len()))
	result.WriteString(body.String())
	return []byte(result.String())
}

func stringPayload(value string) []byte {
	var b strings.Builder
	_ = writeVarInt(&b, int32(len(value)))
	b.WriteString(value)
	return []byte(b.String())
}

func Serve(conn net.Conn, status model.StatusSettings, favicon string) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	reader := bufio.NewReader(conn)
	handshake, err := readPacket(reader)
	if err != nil {
		return
	}
	hr := bufio.NewReader(strings.NewReader(string(handshake)))
	id, err := readVarInt(hr)
	if err != nil || id != 0 {
		return
	}
	_, err = readVarInt(hr)
	if err != nil {
		return
	}
	hostLen, err := readVarInt(hr)
	if err != nil || hostLen < 0 || hostLen > 255 {
		return
	}
	if _, err = io.CopyN(io.Discard, hr, int64(hostLen)+2); err != nil {
		return
	}
	nextState, err := readVarInt(hr)
	if err != nil {
		return
	}
	if nextState == 1 {
		if _, err := readPacket(reader); err != nil {
			return
		}
		response := map[string]any{"version": map[string]any{"name": status.DisplayedVersion, "protocol": -1}, "players": map[string]any{"max": 0, "online": 0}, "description": map[string]string{"text": Legacy(status.MOTD)}, "favicon": favicon}
		data, _ := json.Marshal(response)
		_, _ = conn.Write(packet(0, stringPayload(string(data))))
		if ping, err := readPacket(reader); err == nil {
			_, _ = conn.Write(packet(1, ping[1:]))
		}
		return
	}
	if nextState == 2 {
		_, _ = readPacket(reader)
		component, _ := json.Marshal(map[string]string{"text": Legacy(status.ConnectionMessage)})
		_, _ = conn.Write(packet(0, stringPayload(string(component))))
	}
}

func Probe(address string, timeout time.Duration) bool {
	return probeProtocol(address, timeout, 769)
}

func probeProtocol(address string, timeout time.Duration, protocol int32) bool {
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return false
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	var handshake strings.Builder
	_ = writeVarInt(&handshake, 0)
	_ = writeVarInt(&handshake, protocol)
	handshake.Write(stringPayload("localhost"))
	_ = binary.Write(&handshake, binary.BigEndian, uint16(25565))
	_ = writeVarInt(&handshake, 1)
	if _, err = conn.Write(append(packetBytes(handshake.String()), packet(0, nil)...)); err != nil {
		return false
	}
	_, err = readPacket(bufio.NewReader(conn))
	return err == nil
}

func packetBytes(body string) []byte {
	var result strings.Builder
	_ = writeVarInt(&result, int32(len(body)))
	result.WriteString(body)
	return []byte(result.String())
}

func Listen(address string, status model.StatusSettings, favicon string) (net.Listener, error) {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return nil, fmt.Errorf("listen %s: %w", address, err)
	}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go Serve(conn, status, favicon)
		}
	}()
	return listener, nil
}
