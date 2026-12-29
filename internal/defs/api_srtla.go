package defs

// SRTLALinker allows the SRT server to correlate connections with SRTLA groups.
type SRTLALinker interface {
	// SetGroupPath sets the stream path on the SRTLA group identified by the SRT connection's remote address.
	SetGroupPath(srtConnAddr string, path string)
	// CloseGroupByAddr closes the SRTLA group associated with the given SRT connection address.
	CloseGroupByAddr(srtConnAddr string)
}

// APISRTLAServer contains methods used by the Metrics server.
type APISRTLAServer interface {
	APISRTLAGroupsList() []APISRTLAGroup
}

// APISRTLAGroup is an SRTLA group entry for metrics/API.
type APISRTLAGroup struct {
	ID             string `json:"id"`
	Path           string `json:"path"`
	ConnsActive    int    `json:"connsActive"`
	BytesReceived  uint64 `json:"bytesReceived"`
	BytesForwarded uint64 `json:"bytesForwarded"`
	// one entry per link (sender address) of the group
	Conns []APISRTLAConn `json:"conns"`
}

// APISRTLAConn is one link of an SRTLA group: what arrived from one of the sender's addresses.
type APISRTLAConn struct {
	Addr            string `json:"addr"`
	BytesReceived   uint64 `json:"bytesReceived"`
	PacketsReceived uint64 `json:"packetsReceived"`
}
