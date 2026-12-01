package minecraft

import (
	"bufio"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/ily-gfs/statusmotd-agent/internal/model"
)

func TestLegacyColors(t *testing.T) {
	if got := Legacy("&cOffline §lNow &z"); got != "§cOffline §lNow &z" {
		t.Fatalf("unexpected conversion: %q", got)
	}
}

func TestVarIntRoundTrip(t *testing.T) {
	for _, value := range []int32{0, 1, 127, 128, 25565, 2147483647, -1} {
		var b strings.Builder
		if err := writeVarInt(&b, value); err != nil {
			t.Fatal(err)
		}
		got, err := readVarInt(bufio.NewReader(strings.NewReader(b.String())))
		if err != nil || got != value {
			t.Fatalf("%d => %d (%v)", value, got, err)
		}
	}
}

func TestStatusAndLoginResponses(t *testing.T) {
	listener, err := Listen("127.0.0.1:0", model.StatusSettings{MOTD: "&cOffline", DisplayedVersion: "Offline", ConnectionMessage: "&cNope"}, "data:image/png;base64,AA==")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	for _, protocol := range []int32{47, 754, 766, 769} {
		if !probeProtocol(listener.Addr().String(), time.Second, protocol) {
			t.Fatalf("status probe failed for protocol %d", protocol)
		}
	}
	client, server := net.Pipe()
	defer client.Close()
	go Serve(server, model.StatusSettings{ConnectionMessage: "&cNope"}, "")
	var body strings.Builder
	_ = writeVarInt(&body, 0)
	_ = writeVarInt(&body, 769)
	body.Write(stringPayload("localhost"))
	body.Write([]byte{0x63, 0xdd})
	_ = writeVarInt(&body, 2)
	_, _ = client.Write(append(packetBytes(body.String()), packet(0, stringPayload("Player"))...))
	_ = client.SetReadDeadline(time.Now().Add(time.Second))
	response, err := readPacket(bufio.NewReader(client))
	if err != nil || !strings.Contains(string(response), "Nope") {
		t.Fatalf("missing disconnect response: %q %v", response, err)
	}
}
