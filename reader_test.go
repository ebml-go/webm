package webm

import (
	"bytes"
	"encoding/hex"
	"testing"
	"time"
)

func element(id string, payload ...[]byte) []byte {
	b, err := hex.DecodeString(id)
	if err != nil {
		panic(err)
	}
	body := bytes.Join(payload, nil)
	n := len(body)
	b = append(b, 0x10|byte(n>>24), byte(n>>16), byte(n>>8), byte(n))
	return append(b, body...)
}

func block(track byte, timestamp int16, flags byte, data ...byte) []byte {
	return append([]byte{0x80 | track, byte(uint16(timestamp) >> 8), byte(timestamp), flags}, data...)
}

func matroska(info []byte, track []byte, cluster ...[]byte) []byte {
	return append(
		element("1a45dfa3", element("4282", []byte("matroska"))),
		element("18538067",
			element("114d9b74"),
			element("1549a966", info),
			element("1654ae6b", element("ae", element("d7", []byte{1}), element("83", []byte{1}), track)),
			element("1f43b675", cluster...))...)
}

func readPackets(t *testing.T, file []byte) (packets []Packet) {
	var w WebM
	r, err := Parse(bytes.NewReader(file), &w)
	if err != nil {
		t.Fatal(err)
	}
	for p := range r.Chan {
		if p.TrackNumber == 0 && p.Timecode == BadTC {
			r.Shutdown()
			break
		}
		packets = append(packets, p)
	}
	for range r.Chan {
	}
	return
}

func TestBlockTimestamps(t *testing.T) {
	cluster := [][]byte{
		element("e7", []byte{100}),
		element("a3", block(1, 0, 0x80, 1)),
		element("a3", block(1, 7, 0, 2)),
		element("a3", block(1, -16, 0, 3)),
		element("a0", element("a1", block(1, -100, 0, 4))),
	}
	for _, c := range []struct {
		name  string
		info  []byte
		scale time.Duration
	}{
		{"default", nil, time.Millisecond},
		{"100us", element("2ad7b1", []byte{0x01, 0x86, 0xa0}), 100 * time.Microsecond},
	} {
		packets := readPackets(t, matroska(c.info, nil, cluster...))
		want := []time.Duration{100, 107, 84, 0}
		if len(packets) != len(want) {
			t.Fatalf("%s: got %d packets, want %d", c.name, len(packets), len(want))
		}
		for i, p := range packets {
			if p.Timecode != want[i]*c.scale {
				t.Errorf("%s: packet %d is at %v, want %v", c.name, i, p.Timecode, want[i]*c.scale)
			}
		}
	}
}

func TestHeaderStripping(t *testing.T) {
	compression := func(algo byte) []byte {
		return element("6d80", element("6240",
			element("5034", element("4254", []byte{algo}), element("4255", []byte{0xff, 0xfb}))))
	}
	cluster := [][]byte{
		element("e7", []byte{0}),
		element("a3", block(1, 0, 0x80, 1, 2)),
		element("a3", block(1, 1, 0x04, 1, 3, 4, 5, 6)),
	}
	for _, c := range []struct {
		name  string
		track []byte
		want  [][]byte
	}{
		{"none", nil, [][]byte{{1, 2}, {3, 4}, {5, 6}}},
		{"header stripping", compression(3), [][]byte{{0xff, 0xfb, 1, 2}, {0xff, 0xfb, 3, 4}, {0xff, 0xfb, 5, 6}}},
		{"other algorithm", compression(0), [][]byte{{1, 2}, {3, 4}, {5, 6}}},
	} {
		packets := readPackets(t, matroska(nil, c.track, cluster...))
		if len(packets) != len(c.want) {
			t.Fatalf("%s: got %d packets, want %d", c.name, len(packets), len(c.want))
		}
		for i, p := range packets {
			if !bytes.Equal(p.Data, c.want[i]) {
				t.Errorf("%s: packet %d is %x, want %x", c.name, i, p.Data, c.want[i])
			}
		}
	}
}
