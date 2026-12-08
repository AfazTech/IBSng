package metrics

import "testing"

func TestLegacyPacketLabel(t *testing.T) {
	want := map[uint8]string{1: "AccessRequest", 2: "AccessAccept", 3: "AccessReject", 4: "AccountingRequest", 5: "AccountingResponse", 11: "AccessChallenge", 12: "StatusServer", 13: "StatusClient", 40: "DisconnectRequest", 41: "DisconnectAck", 42: "DisconnectNack"}
	for i := 0; i < 256; i++ {
		v := want[uint8(i)]
		if v == "" {
			v = "Unknown"
		}
		if got := LegacyPacketLabel(uint8(i)); got != v {
			t.Fatal(i, got, v)
		}
	}
}
