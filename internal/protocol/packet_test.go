package protocol

import (
	"bytes"
	"strings"
	"testing"
)

func TestLegacy(t *testing.T) {
	reader := NewBufferReadWriter(bytes.NewBuffer(legacyServerPingHead[:]))

	// see https://wiki.vg/Server_List_Ping#1.6
	if value, err := reader.ReadUInt8(); value != 0xFE || err != nil {
		t.Fatalf("Read packet identifier for a server list ping failed %d %v", value, err)
	}
	if value, err := reader.ReadUInt8(); value != 0x01 || err != nil {
		t.Fatalf("Read server list ping's payload (always 1) failed %d %v", value, err)
	}
	if value, err := reader.ReadUInt8(); value != 0xFA || err != nil {
		t.Fatalf("Read packet identifier for a plugin message failed %d %v", value, err)
	}
	if value, err := reader.ReadUTF16BE(); value != "MC|PingHost" || err != nil {
		t.Fatalf("Read 'MC|PingHost' failed %s %v", value, err)
	}
}

func TestModernHandshakeWithLegacyPingPrefix(t *testing.T) {
	packet := &HandshakePacket{
		Protocol: 778,
		// Packet ID (1) + protocol version (2) + hostname length (2) + port (2) + next state (1)
		Hostname:  strings.Repeat("a", 254-8),
		Port:      25565,
		NextState: HandshakeNextStateStatus,
	}
	var buf bytes.Buffer
	if err := WritePacket(NewBufferReadWriter(&buf), packet); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(buf.Bytes(), []byte{0xFE, 0x01, 0x00}) {
		t.Fatal("test handshake must start with FE 01 00")
	}

	// The router forwards subsequent packets directly from the underlying connection.
	statusRequest := []byte{0x01, 0x00}
	buf.Write(statusRequest)
	got, err := ReadHandshakePacket(NewBufferReadWriter(&buf))
	if err != nil {
		t.Fatal(err)
	}
	if got.IsLegacy() {
		t.Fatal("modern handshake misidentified as legacy ping")
	}
	if !bytes.Equal(buf.Bytes(), statusRequest) {
		t.Fatalf("remaining bytes: got % X, want % X", buf.Bytes(), statusRequest)
	}
}
