package hanzo

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

type recordedZapSub struct {
	Transport string
	SubID     uint32
	Cursor    uint64
	Topic     string
	Cap       string
}

type sampleEvent struct {
	seq  uint64
	body map[string]any
}

type mockZapRecorder struct {
	mu   sync.Mutex
	subs []recordedZapSub
	acks []uint64
}

func (m *mockZapRecorder) addSub(s recordedZapSub) {
	m.mu.Lock()
	m.subs = append(m.subs, s)
	m.mu.Unlock()
}

func (m *mockZapRecorder) addAck(seq uint64) {
	m.mu.Lock()
	m.acks = append(m.acks, seq)
	m.mu.Unlock()
}

func (m *mockZapRecorder) getSubs() []recordedZapSub {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]recordedZapSub, len(m.subs))
	copy(out, m.subs)
	return out
}

func (m *mockZapRecorder) getAcks() []uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]uint64, len(m.acks))
	copy(out, m.acks)
	return out
}

func testBuildZAPResp(status, promiseID uint32, body []byte) []byte {
	total := 36 + len(body)
	buf := make([]byte, total)
	copy(buf[0:4], "ZAP\x00")
	binary.LittleEndian.PutUint16(buf[4:6], 2)
	binary.LittleEndian.PutUint16(buf[6:8], 200<<8)
	binary.LittleEndian.PutUint32(buf[8:12], 16)
	binary.LittleEndian.PutUint32(buf[12:16], uint32(total))
	binary.LittleEndian.PutUint32(buf[16:20], status)
	binary.LittleEndian.PutUint32(buf[20:24], promiseID)
	binary.LittleEndian.PutUint32(buf[24:28], 0)
	if len(body) > 0 {
		binary.LittleEndian.PutUint32(buf[28:32], 8)
		binary.LittleEndian.PutUint32(buf[32:36], uint32(len(body)))
		copy(buf[36:], body)
	}
	return buf
}

func testParseZAPReq(raw []byte) (method, promiseID uint32, capBytes, payload []byte, err error) {
	if len(raw) < 44 || string(raw[:4]) != "ZAP\x00" {
		return 0, 0, nil, nil, errors.New("bad zap req")
	}
	root := int(binary.LittleEndian.Uint32(raw[8:12]))
	method = binary.LittleEndian.Uint32(raw[root : root+4])
	promiseID = binary.LittleEndian.Uint32(raw[root+4 : root+8])
	capRel := int(binary.LittleEndian.Uint32(raw[root+12 : root+16]))
	capLen := int(binary.LittleEndian.Uint32(raw[root+16 : root+20]))
	payRel := int(binary.LittleEndian.Uint32(raw[root+20 : root+24]))
	payLen := int(binary.LittleEndian.Uint32(raw[root+24 : root+28]))
	if capLen > 0 {
		capBytes = raw[root+12+capRel : root+12+capRel+capLen]
	}
	if payLen > 0 {
		payload = raw[root+20+payRel : root+20+payRel+payLen]
	}
	return method, promiseID, capBytes, payload, nil
}

func testEncodeSubAck(subID uint32, latestSeq uint64) []byte {
	buf := make([]byte, 13)
	buf[0] = 1
	binary.LittleEndian.PutUint32(buf[1:5], subID)
	binary.LittleEndian.PutUint64(buf[5:13], latestSeq)
	return buf
}

func testEncodePush(seq uint64, subID uint32, topic string, obj map[string]any) []byte {
	pb, _ := json.Marshal(obj)
	buf := make([]byte, 4+1+8+4+2+len(topic)+4+len(pb))
	binary.LittleEndian.PutUint32(buf[0:4], ZooZAPMethodEventPush)
	buf[4] = 1
	binary.LittleEndian.PutUint64(buf[5:13], seq)
	binary.LittleEndian.PutUint32(buf[13:17], subID)
	binary.LittleEndian.PutUint16(buf[17:19], uint16(len(topic)))
	copy(buf[19:], topic)
	off := 19 + len(topic)
	binary.LittleEndian.PutUint32(buf[off:off+4], uint32(len(pb)))
	copy(buf[off+4:], pb)
	return buf
}

func testWSServerFrame(opcode byte, payload []byte) []byte {
	n := len(payload)
	var hdr [10]byte
	hdr[0] = 0x80 | (opcode & 0x0f)
	hl := 2
	switch {
	case n < 126:
		hdr[1] = byte(n)
	case n < 65536:
		hdr[1] = 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(n))
		hl = 4
	default:
		hdr[1] = 127
		binary.BigEndian.PutUint64(hdr[2:10], uint64(n))
		hl = 10
	}
	out := make([]byte, hl+n)
	copy(out[:hl], hdr[:hl])
	copy(out[hl:], payload)
	return out
}

func testWSReadFrame(br *bufio.Reader) (byte, []byte, error) {
	var hdr [2]byte
	if _, err := io.ReadFull(br, hdr[:]); err != nil {
		return 0, nil, err
	}
	opcode := hdr[0] & 0x0f
	masked := (hdr[1] & 0x80) != 0
	length := uint64(hdr[1] & 0x7f)
	switch length {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(br, ext[:]); err != nil {
			return 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(br, ext[:]); err != nil {
			return 0, nil, err
		}
		length = binary.BigEndian.Uint64(ext[:])
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(br, mask[:]); err != nil {
			return 0, nil, err
		}
	}
	payload := make([]byte, length)
	if length > 0 {
		if _, err := io.ReadFull(br, payload); err != nil {
			return 0, nil, err
		}
	}
	if masked {
		for i := range payload {
			payload[i] ^= mask[i&3]
		}
	}
	return opcode, payload, nil
}

func testSampleEvents(org, visibility string) []sampleEvent {
	return []sampleEvent{
		{11, map[string]any{"event": ZooEventGenerationUpdated, "org": org, "family": "zen", "species": "zen", "generation": "zen7", "visibility": visibility, "timestamp": "2026-12-28T00:00:01Z", "data": map[string]any{"id": "zen7", "stage": "gating", "title": "Hanzo × Zoo"}}},
		{12, map[string]any{"event": ZooEventStatusUpdate, "org": org, "family": "zen", "species": "zen", "generation": "zen7", "visibility": visibility, "timestamp": "2026-12-28T00:00:02Z", "data": map[string]any{"id": "upd_1", "title": "12/12 BF16 gate pass"}}},
		{13, map[string]any{"event": ZooEventLeaseClaimed, "org": org, "family": "zen", "species": "zen", "generation": "zen7", "visibility": visibility, "timestamp": "2026-12-28T00:00:03Z", "data": map[string]any{"family": "zen", "generation": "zen7", "active": true, "holder": "agent-1", "fencing_token": 1}}},
		{14, map[string]any{"event": ZooEventLeaseRenewed, "org": org, "family": "zen", "species": "zen", "generation": "zen7", "visibility": visibility, "timestamp": "2026-12-28T00:00:04Z", "data": map[string]any{"family": "zen", "generation": "zen7", "active": true, "holder": "agent-1", "fencing_token": 1}}},
		{15, map[string]any{"event": ZooEventLeaseReleased, "org": org, "family": "zen", "species": "zen", "generation": "zen7", "visibility": visibility, "timestamp": "2026-12-28T00:00:05Z", "data": map[string]any{"family": "zen", "generation": "zen7", "active": false, "holder": "agent-1", "fencing_token": 1}}},
		{16, map[string]any{"event": ZooEventAuditUpdated, "org": org, "family": "zen", "species": "zen", "generation": "zen7", "visibility": visibility, "timestamp": "2026-12-28T00:00:06Z", "data": map[string]any{"family": "zen", "generation": "zen7", "artifact_key": "ptq1_0:zenlm/zen7-mini-35b-a3b-gguf", "status": "ready", "sha_verified": true}}},
		{17, map[string]any{"event": ZooEventAuditConfirmed, "org": org, "family": "zen", "species": "zen", "generation": "zen7", "visibility": visibility, "timestamp": "2026-12-28T00:00:07Z", "data": map[string]any{"family": "zen", "generation": "zen7", "artifact_key": "ptq1_0:zenlm/zen7-mini-35b-a3b-gguf", "status": "confirmed", "confirmed": true}}},
		{18, map[string]any{"event": ZooEventStatusUpdate, "org": org, "family": "kai", "species": "kai", "generation": "kai1", "visibility": visibility, "timestamp": "2026-12-28T00:00:08Z", "data": map[string]any{"id": "upd_kai", "title": "Kai event"}}},
	}
}

func (m *mockZapRecorder) handleHTTP(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	method, promiseID, capBytes, payload, err := testParseZAPReq(raw)
	if err != nil || method != ZooZAPMethodSubscribe || len(payload) < 15 || payload[0] != 1 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	subID := binary.LittleEndian.Uint32(payload[1:5])
	cursor := binary.LittleEndian.Uint64(payload[5:13])
	tlen := int(binary.LittleEndian.Uint16(payload[13:15]))
	topic := string(payload[15 : 15+tlen])
	capStr := string(capBytes)
	m.addSub(recordedZapSub{Transport: "http", SubID: subID, Cursor: cursor, Topic: topic, Cap: capStr})

	w.Header().Set("Content-Type", ZooZAPContentType)
	w.Header().Set("X-Request-Id", "req-go-zap")
	if strings.Contains(topic, "t-forbidden-") {
		errBody, _ := json.Marshal(map[string]string{"code": "forbidden", "detail": "private scope refused"})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testBuildZAPResp(http.StatusForbidden, promiseID, errBody))
		return
	}
	if strings.HasSuffix(topic, "-zoo.private") && capStr != "tok-1" {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testBuildZAPResp(http.StatusUnauthorized, promiseID, []byte("IAM bearer required")))
		return
	}
	vis := "public"
	if strings.HasSuffix(topic, "-zoo.private") {
		vis = "private"
	}
	var matched []sampleEvent
	for _, ev := range testSampleEvents("hanzo", vis) {
		if ev.seq > cursor {
			matched = append(matched, ev)
		}
	}
	latest := cursor
	if len(matched) > 0 {
		latest = matched[len(matched)-1].seq
	}
	var out []byte
	appendFrame := func(env []byte) {
		out = binary.LittleEndian.AppendUint32(out, uint32(len(env)))
		out = append(out, env...)
	}
	appendFrame(testBuildZAPResp(http.StatusOK, promiseID, testEncodeSubAck(subID, latest)))
	for _, ev := range matched {
		appendFrame(testBuildZAPResp(http.StatusOK, promiseID, testEncodePush(ev.seq, subID, topic, ev.body)))
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out)
}

func (m *mockZapRecorder) handleWS(w http.ResponseWriter, r *http.Request, holdWS bool) {
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "hijack unsupported", http.StatusInternalServerError)
		return
	}
	conn, rw, err := hj.Hijack()
	if err != nil {
		return
	}
	defer conn.Close()
	sum := sha1.Sum([]byte(r.Header.Get("Sec-WebSocket-Key") + wsGUID))
	accept := base64.StdEncoding.EncodeToString(sum[:])
	_, _ = fmt.Fprintf(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", accept)

	expectedAcks := 0
	gotAcks := 0
	for {
		op, frame, rerr := testWSReadFrame(rw.Reader)
		if rerr != nil || op == 0x8 {
			return
		}
		if op != 0x2 {
			continue
		}
		method, promiseID, capBytes, payload, perr := testParseZAPReq(frame)
		if perr != nil {
			return
		}
		switch method {
		case ZooZAPMethodSubscribe:
			subID := binary.LittleEndian.Uint32(payload[1:5])
			cursor := binary.LittleEndian.Uint64(payload[5:13])
			tlen := int(binary.LittleEndian.Uint16(payload[13:15]))
			topic := string(payload[15 : 15+tlen])
			capStr := string(capBytes)
			m.addSub(recordedZapSub{Transport: "ws", SubID: subID, Cursor: cursor, Topic: topic, Cap: capStr})

			if strings.Contains(topic, "t-forbidden-") {
				errBody, _ := json.Marshal(map[string]string{"code": "forbidden", "detail": "private scope refused"})
				_, _ = conn.Write(testWSServerFrame(0x2, testBuildZAPResp(http.StatusForbidden, promiseID, errBody)))
				_, _ = conn.Write(testWSServerFrame(0x8, nil))
				return
			}
			if strings.HasSuffix(topic, "-zoo.private") && capStr != "tok-1" {
				_, _ = conn.Write(testWSServerFrame(0x2, testBuildZAPResp(http.StatusUnauthorized, promiseID, []byte("IAM bearer required"))))
				_, _ = conn.Write(testWSServerFrame(0x8, nil))
				return
			}
			vis := "public"
			if strings.HasSuffix(topic, "-zoo.private") {
				vis = "private"
			}
			var matched []sampleEvent
			for _, ev := range testSampleEvents("hanzo", vis) {
				if ev.seq > cursor {
					matched = append(matched, ev)
				}
			}
			latest := cursor
			if len(matched) > 0 {
				latest = matched[len(matched)-1].seq
			}
			expectedAcks = len(matched)
			_, _ = conn.Write(testWSServerFrame(0x2, testBuildZAPResp(http.StatusOK, promiseID, testEncodeSubAck(subID, latest))))
			for _, ev := range matched {
				_, _ = conn.Write(testWSServerFrame(0x2, testBuildZAPResp(http.StatusOK, promiseID, testEncodePush(ev.seq, subID, topic, ev.body))))
			}
			if !holdWS && expectedAcks == 0 {
				_, _ = conn.Write(testWSServerFrame(0x8, nil))
				return
			}
		case ZooZAPMethodAck:
			seq := binary.LittleEndian.Uint64(payload[1:9])
			m.addAck(seq)
			gotAcks++
			_, _ = conn.Write(testWSServerFrame(0x2, testBuildZAPResp(http.StatusOK, promiseID, []byte{1, 1})))
			if !holdWS && gotAcks >= expectedAcks {
				_, _ = conn.Write(testWSServerFrame(0x8, nil))
				return
			}
		}
	}
}
