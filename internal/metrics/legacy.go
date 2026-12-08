package metrics

// LegacyPacketLabel preserves IBSng's exact diagnostic labels, including
// the Unknown fallback. Modern wire-code labels are a separate contract.
func LegacyPacketLabel(code uint8) string {
	switch code {
	case 1:
		return "AccessRequest"
	case 2:
		return "AccessAccept"
	case 3:
		return "AccessReject"
	case 4:
		return "AccountingRequest"
	case 5:
		return "AccountingResponse"
	case 11:
		return "AccessChallenge"
	case 12:
		return "StatusServer"
	case 13:
		return "StatusClient"
	case 40:
		return "DisconnectRequest"
	case 41:
		return "DisconnectAck"
	case 42:
		return "DisconnectNack"
	default:
		return "Unknown"
	}
}
