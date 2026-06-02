package vicohome

// H264Depacketizer extracts NAL units from RTP H264 payloads.
// It maintains instance state for FU-A fragment reassembly,
// preventing corruption when multiple streams are active.
type H264Depacketizer struct {
	fuaBuf      []byte
	fuaStarted  bool
	expectedSeq uint16
}

// NewH264Depacketizer creates a new depacketizer with its own reassembly buffer.
func NewH264Depacketizer() *H264Depacketizer {
	return &H264Depacketizer{}
}

// Depacketize extracts NAL units from an RTP H264 payload.
// Handles single NAL, STAP-A, and FU-A packet types.
func (d *H264Depacketizer) Depacketize(sequenceNumber uint16, payload []byte) [][]byte {
	if len(payload) < 1 {
		return nil
	}

	naluType := payload[0] & 0x1f

	switch {
	case naluType >= 1 && naluType <= 23:
		return [][]byte{payload}

	case naluType == 24:
		return d.depacketizeSTAPA(payload)

	case naluType == 28:
		return d.depacketizeFUA(sequenceNumber, payload)

	default:
		return nil
	}
}

func (d *H264Depacketizer) depacketizeSTAPA(payload []byte) [][]byte {
	var nalus [][]byte
	offset := 1 // skip STAP-A header byte

	for offset+2 <= len(payload) {
		size := int(payload[offset])<<8 | int(payload[offset+1])
		offset += 2
		if size == 0 {
			break
		}
		if offset+size > len(payload) {
			break
		}
		nalus = append(nalus, payload[offset:offset+size])
		offset += size
	}
	return nalus
}

func (d *H264Depacketizer) depacketizeFUA(sequenceNumber uint16, payload []byte) [][]byte {
	if len(payload) < 2 {
		return nil
	}

	fnri := payload[0] & 0xe0 // F + NRI bits from FU indicator
	fuHeader := payload[1]
	start := fuHeader&0x80 != 0
	end := fuHeader&0x40 != 0
	naluType := fuHeader & 0x1f

	if start {
		// Reconstruct NAL header: F+NRI from FU indicator + type from FU header
		d.fuaBuf = []byte{fnri | naluType}
		d.fuaStarted = true
		d.expectedSeq = sequenceNumber + 1
		d.fuaBuf = append(d.fuaBuf, payload[2:]...)

		if end {
			nalu := d.fuaBuf
			d.fuaBuf = nil
			d.fuaStarted = false
			return [][]byte{nalu}
		}
		return nil
	}

	// Drop orphan middle/end fragments.
	if !d.fuaStarted {
		return nil
	}

	// Sequence discontinuity means a missing/reordered fragment. Drop this NAL.
	if sequenceNumber != d.expectedSeq {
		d.fuaBuf = nil
		d.fuaStarted = false
		return nil
	}

	d.expectedSeq = sequenceNumber + 1
	d.fuaBuf = append(d.fuaBuf, payload[2:]...)

	if end {
		nalu := d.fuaBuf
		d.fuaBuf = nil
		d.fuaStarted = false
		return [][]byte{nalu}
	}

	return nil
}

// H265Depacketizer extracts NAL units from RTP H265 payloads.
// It maintains instance state for FU fragment reassembly.
type H265Depacketizer struct {
	fuBuf       []byte
	fuStarted   bool
	expectedSeq uint16
}

// NewH265Depacketizer creates a new depacketizer with its own reassembly buffer.
func NewH265Depacketizer() *H265Depacketizer {
	return &H265Depacketizer{}
}

// Depacketize extracts NAL units from an RTP H265 payload.
// Handles single NAL, AP, and FU packet types.
func (d *H265Depacketizer) Depacketize(sequenceNumber uint16, payload []byte) [][]byte {
	if len(payload) < 2 {
		return nil
	}

	naluType := (payload[0] >> 1) & 0x3f

	switch {
	case naluType >= 0 && naluType <= 39:
		return [][]byte{payload}

	case naluType == 48: // AP (Aggregation Packet)
		return d.depacketizeAP(payload)

	case naluType == 49: // FU (Fragmentation Unit)
		return d.depacketizeFU(sequenceNumber, payload)

	default:
		return nil
	}
}

func (d *H265Depacketizer) depacketizeAP(payload []byte) [][]byte {
	var nalus [][]byte
	offset := 2 // skip AP payload header (2 bytes)

	for offset+2 <= len(payload) {
		size := int(payload[offset])<<8 | int(payload[offset+1])
		offset += 2
		if size == 0 {
			break
		}
		if offset+size > len(payload) {
			break
		}
		nalus = append(nalus, payload[offset:offset+size])
		offset += size
	}
	return nalus
}

func (d *H265Depacketizer) depacketizeFU(sequenceNumber uint16, payload []byte) [][]byte {
	if len(payload) < 3 {
		return nil
	}

	fuHeader := payload[2]
	start := (fuHeader & 0x80) != 0
	end := (fuHeader & 0x40) != 0
	naluType := fuHeader & 0x3f

	if start {
		// Reconstruct NAL header:
		// byte 0: original F bit (payload[0]&0x80) + type shifted left 1 + LayerID MSB (payload[0]&0x01)
		newHeader0 := (payload[0] & 0x81) | (naluType << 1)
		newHeader1 := payload[1]
		d.fuBuf = []byte{newHeader0, newHeader1}
		d.fuStarted = true
		d.expectedSeq = sequenceNumber + 1
		d.fuBuf = append(d.fuBuf, payload[3:]...)

		if end {
			nalu := d.fuBuf
			d.fuBuf = nil
			d.fuStarted = false
			return [][]byte{nalu}
		}
		return nil
	}

	// Drop orphan middle/end fragments.
	if !d.fuStarted {
		return nil
	}

	// Sequence discontinuity means a missing/reordered fragment. Drop this NAL.
	if sequenceNumber != d.expectedSeq {
		d.fuBuf = nil
		d.fuStarted = false
		return nil
	}

	d.expectedSeq = sequenceNumber + 1
	d.fuBuf = append(d.fuBuf, payload[3:]...)

	if end {
		nalu := d.fuBuf
		d.fuBuf = nil
		d.fuStarted = false
		return [][]byte{nalu}
	}

	return nil
}
