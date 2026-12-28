package hanzo

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

// Canonical ZAP v2 realtime endpoints, media type, and opcodes matching
// hanzoai/cloud sdk/zapmux + zap-proto.io/go/rpc bit-for-bit.
const (
	ZooZAPProtocol    = "zap"
	ZooZAPEndpoint    = "/v1/zap"
	ZooZAPWSEndpoint  = "/v1/ws"
	ZooZAPContentType = "application/x-zap"
	ZooZAPDefaultOrg  = "hanzo"

	ZooZAPWireVersion       byte   = 1
	ZooZAPMethodSubscribe   uint32 = 0x0010
	ZooZAPMethodUnsubscribe uint32 = 0x0011
	ZooZAPMethodAck         uint32 = 0x0012
	ZooZAPMethodEventPush   uint32 = 0x0013

	zapVersion2      uint16 = 2
	zapFlagsRouter   uint16 = 200 << 8
	zapHeaderSize    uint32 = 16
	zapReqHeaderSize        = 44
	zapRespHeaderLen        = 36
	wsGUID                  = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
)

// ZAPResponse is a decoded ZAP v2 Router Response envelope.
type ZAPResponse struct {
	Status    uint32
	PromiseID uint32
	Body      []byte
}

// ZAPSubscribeAck is a decoded 0x0010 Subscribe acknowledgement payload.
type ZAPSubscribeAck struct {
	Version   byte
	SubID     uint32
	LatestSeq uint64
}

// ZAPEventPush is a decoded 0x0013 EventPush payload.
type ZAPEventPush struct {
	Opcode  uint32
	Version byte
	Seq     uint64
	SubID   uint32
	Topic   string
	Payload []byte
}

// ResolveZooOrg normalizes an organization slug, defaulting to "hanzo".
func ResolveZooOrg(org string) string {
	if s := strings.TrimSpace(org); s != "" {
		return s
	}
	return ZooZAPDefaultOrg
}

// ZooRealtimeSubjectsFor returns the canonical public and private ZAP subjects for org.
func ZooRealtimeSubjectsFor(org string) ZooRealtimeSubjects {
	resolved := ResolveZooOrg(org)
	return ZooRealtimeSubjects{
		Public:  "t-" + resolved + "-zoo.public",
		Private: "t-" + resolved + "-zoo.private",
	}
}

// ZooSubject returns the target public or private ZAP subject for org.
func ZooSubject(org string, includePrivate bool) string {
	s := ZooRealtimeSubjectsFor(org)
	if includePrivate {
		return s.Private
	}
	return s.Public
}

func toWSBase(base string) string {
	clean := strings.TrimRight(strings.TrimSpace(base), "/")
	switch {
	case strings.HasPrefix(clean, "https://"):
		return "wss://" + clean[8:]
	case strings.HasPrefix(clean, "http://"):
		return "ws://" + clean[7:]
	default:
		return clean
	}
}

func stripBearerPrefix(token string) string {
	trimmed := strings.TrimSpace(token)
	if len(trimmed) >= 7 && strings.EqualFold(trimmed[:7], "Bearer ") {
		return strings.TrimSpace(trimmed[7:])
	}
	return trimmed
}

// BuildZAPRequest encodes a ZAP v2 Router Request envelope (44B header + cap + payload, LE).
func BuildZAPRequest(method, promiseID, target uint32, capBytes, payload []byte) []byte {
	total := zapReqHeaderSize + len(capBytes) + len(payload)
	buf := make([]byte, total)

	copy(buf[0:4], "ZAP\x00")
	binary.LittleEndian.PutUint16(buf[4:6], zapVersion2)
	binary.LittleEndian.PutUint16(buf[6:8], zapFlagsRouter)
	binary.LittleEndian.PutUint32(buf[8:12], zapHeaderSize)
	binary.LittleEndian.PutUint32(buf[12:16], uint32(total))

	binary.LittleEndian.PutUint32(buf[16:20], method)
	binary.LittleEndian.PutUint32(buf[20:24], promiseID)
	binary.LittleEndian.PutUint32(buf[24:28], target)

	dataPos := zapReqHeaderSize
	if len(capBytes) > 0 {
		binary.LittleEndian.PutUint32(buf[28:32], uint32(dataPos-28))
		binary.LittleEndian.PutUint32(buf[32:36], uint32(len(capBytes)))
		copy(buf[dataPos:], capBytes)
		dataPos += len(capBytes)
	}
	if len(payload) > 0 {
		binary.LittleEndian.PutUint32(buf[36:40], uint32(dataPos-36))
		binary.LittleEndian.PutUint32(buf[40:44], uint32(len(payload)))
		copy(buf[dataPos:], payload)
	}
	return buf
}

// ParseZAPResponse decodes a ZAP v2 Router Response envelope (36B header + body, LE).
func ParseZAPResponse(raw []byte) (ZAPResponse, error) {
	if len(raw) < zapRespHeaderLen {
		return ZAPResponse{}, errors.New("zap: truncated response envelope")
	}
	if raw[0] != 'Z' || raw[1] != 'A' || raw[2] != 'P' || raw[3] != 0 {
		return ZAPResponse{}, errors.New("zap: invalid response magic")
	}
	root := int(binary.LittleEndian.Uint32(raw[8:12]))
	if root+20 > len(raw) {
		return ZAPResponse{}, errors.New("zap: invalid response root offset")
	}
	status := binary.LittleEndian.Uint32(raw[root : root+4])
	promiseID := binary.LittleEndian.Uint32(raw[root+4 : root+8])
	bodyFieldAbs := root + 12
	bodyRel := int(binary.LittleEndian.Uint32(raw[bodyFieldAbs : bodyFieldAbs+4]))
	bodyLen := int(binary.LittleEndian.Uint32(raw[bodyFieldAbs+4 : bodyFieldAbs+8]))
	if bodyLen == 0 {
		return ZAPResponse{Status: status, PromiseID: promiseID}, nil
	}
	bodyStart := bodyFieldAbs + bodyRel
	if bodyStart+bodyLen > len(raw) {
		return ZAPResponse{}, errors.New("zap: response body out of bounds")
	}
	body := make([]byte, bodyLen)
	copy(body, raw[bodyStart:bodyStart+bodyLen])
	return ZAPResponse{Status: status, PromiseID: promiseID, Body: body}, nil
}

// EncodeZAPSubscribe encodes opcode 0x0010 Subscribe:
// [u8 1][u32 sub_id][u64 cursor_seq][u16 topic_len][topic].
func EncodeZAPSubscribe(subID uint32, cursorSeq uint64, topic string) []byte {
	tn := len(topic)
	if tn > 0xFFFF {
		tn = 0xFFFF
	}
	buf := make([]byte, 15+tn)
	buf[0] = ZooZAPWireVersion
	binary.LittleEndian.PutUint32(buf[1:5], subID)
	binary.LittleEndian.PutUint64(buf[5:13], cursorSeq)
	binary.LittleEndian.PutUint16(buf[13:15], uint16(tn))
	copy(buf[15:], topic[:tn])
	return buf
}

// DecodeZAPSubscribeAck decodes Subscribe ack body: [u8 1][u32 sub_id][u64 latest_seq].
func DecodeZAPSubscribeAck(raw []byte) (ZAPSubscribeAck, error) {
	if len(raw) < 13 || raw[0] != ZooZAPWireVersion {
		return ZAPSubscribeAck{}, errors.New("zap: invalid subscribe ack payload")
	}
	return ZAPSubscribeAck{
		Version:   raw[0],
		SubID:     binary.LittleEndian.Uint32(raw[1:5]),
		LatestSeq: binary.LittleEndian.Uint64(raw[5:13]),
	}, nil
}

// EncodeZAPAck encodes opcode 0x0012 Ack: [u8 1][u64 seq].
func EncodeZAPAck(seq uint64) []byte {
	buf := make([]byte, 9)
	buf[0] = ZooZAPWireVersion
	binary.LittleEndian.PutUint64(buf[1:9], seq)
	return buf
}

// IsZAPEventPush reports whether a response body starts with opcode 0x0013.
func IsZAPEventPush(body []byte) bool {
	return len(body) >= 23 && binary.LittleEndian.Uint32(body[0:4]) == ZooZAPMethodEventPush
}

// DecodeZAPEventPush decodes opcode 0x0013 EventPush body.
func DecodeZAPEventPush(raw []byte) (ZAPEventPush, error) {
	if len(raw) < 23 {
		return ZAPEventPush{}, errors.New("zap: truncated event push")
	}
	opcode := binary.LittleEndian.Uint32(raw[0:4])
	if opcode != ZooZAPMethodEventPush {
		return ZAPEventPush{}, fmt.Errorf("zap: unexpected push opcode 0x%x", opcode)
	}
	if raw[4] != ZooZAPWireVersion {
		return ZAPEventPush{}, fmt.Errorf("zap: unsupported wire version %d", raw[4])
	}
	seq := binary.LittleEndian.Uint64(raw[5:13])
	subID := binary.LittleEndian.Uint32(raw[13:17])
	tn := int(binary.LittleEndian.Uint16(raw[17:19]))
	topicEnd := 19 + tn
	if topicEnd+4 > len(raw) {
		return ZAPEventPush{}, errors.New("zap: truncated event push topic")
	}
	topic := string(raw[19:topicEnd])
	pn := int(binary.LittleEndian.Uint32(raw[topicEnd : topicEnd+4]))
	payStart := topicEnd + 4
	if payStart+pn > len(raw) {
		return ZAPEventPush{}, errors.New("zap: truncated event push payload")
	}
	payload := make([]byte, pn)
	copy(payload, raw[payStart:payStart+pn])
	return ZAPEventPush{
		Opcode:  opcode,
		Version: raw[4],
		Seq:     seq,
		SubID:   subID,
		Topic:   topic,
		Payload: payload,
	}, nil
}

// ParseZAPFrames parses a POST /v1/zap response body, accepting either a single
// raw ZAP v2 response envelope ("ZAP\0"...) or length-prefixed [u32 LE len][envelope]... frames.
func ParseZAPFrames(raw []byte) ([]ZAPResponse, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	if len(raw) >= 4 && raw[0] == 'Z' && raw[1] == 'A' && raw[2] == 'P' && raw[3] == 0 {
		resp, err := ParseZAPResponse(raw)
		if err != nil {
			return nil, err
		}
		return []ZAPResponse{resp}, nil
	}
	var out []ZAPResponse
	off := 0
	for off < len(raw) {
		if off+4 > len(raw) {
			return nil, errors.New("zap: truncated length prefix")
		}
		n := int(binary.LittleEndian.Uint32(raw[off : off+4]))
		off += 4
		if n <= 0 || off+n > len(raw) {
			return nil, errors.New("zap: truncated framed envelope")
		}
		resp, err := ParseZAPResponse(raw[off : off+n])
		if err != nil {
			return nil, err
		}
		out = append(out, resp)
		off += n
	}
	return out, nil
}

func decodeZooStreamEvent(push ZAPEventPush) ZooStreamEvent {
	ev := ZooStreamEvent{
		Seq:     push.Seq,
		Topic:   push.Topic,
		Event:   "message",
		RawData: string(push.Payload),
	}
	var wire struct {
		Event      string          `json:"event"`
		Org        string          `json:"org"`
		Family     string          `json:"family"`
		Species    string          `json:"species"`
		Generation string          `json:"generation"`
		Visibility string          `json:"visibility"`
		Timestamp  string          `json:"timestamp"`
		Data       json.RawMessage `json:"data"`
	}
	if json.Unmarshal(push.Payload, &wire) == nil {
		if wire.Event != "" {
			ev.Event = wire.Event
		}
		ev.Org = wire.Org
		ev.Family = wire.Family
		ev.Species = wire.Species
		ev.Generation = wire.Generation
		ev.Visibility = wire.Visibility
		ev.Timestamp = wire.Timestamp
		if len(wire.Data) > 0 {
			ev.Data = wire.Data
		} else {
			ev.Data = json.RawMessage(push.Payload)
		}
	} else {
		ev.Data = json.RawMessage(push.Payload)
	}
	return ev
}

func apiErrorFromZAP(status uint32, body []byte, requestID string) *APIError {
	apiErr := &APIError{
		Status:    int(status),
		RequestID: requestID,
	}
	var env struct {
		Code    string `json:"code"`
		Error   string `json:"error"`
		Detail  string `json:"detail"`
		Message string `json:"message"`
	}
	if len(body) > 0 && json.Unmarshal(body, &env) == nil {
		apiErr.Code = env.Code
		if apiErr.Code == "" {
			apiErr.Code = env.Error
		}
		apiErr.Message = env.Detail
		if apiErr.Message == "" {
			apiErr.Message = env.Message
		}
	}
	if apiErr.Message == "" {
		if trimmed := strings.TrimSpace(string(body)); trimmed != "" {
			apiErr.Message = trimmed
		} else {
			apiErr.Message = http.StatusText(int(status))
		}
	}
	return apiErr
}

// ── Zero-dependency RFC 6455 binary WebSocket client ─────────────────────────

type zapWSConn struct {
	conn net.Conn
	br   *bufio.Reader
	wmu  sync.Mutex
}

func dialZapWS(ctx context.Context, wsURL string) (*zapWSConn, error) {
	u, err := url.Parse(wsURL)
	if err != nil {
		return nil, fmt.Errorf("zap ws: parse url: %w", err)
	}
	useTLS := strings.EqualFold(u.Scheme, "wss") || strings.EqualFold(u.Scheme, "https")
	host := u.Hostname()
	port := u.Port()
	if port == "" {
		if useTLS {
			port = "443"
		} else {
			port = "80"
		}
	}
	addr := net.JoinHostPort(host, port)
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	if useTLS {
		tlsConn := tls.Client(conn, &tls.Config{
			ServerName: host,
			MinVersion: tls.VersionTLS12,
		})
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			_ = conn.Close()
			return nil, err
		}
		conn = tlsConn
	}

	var keyBytes [16]byte
	if _, err := rand.Read(keyBytes[:]); err != nil {
		_ = conn.Close()
		return nil, err
	}
	wsKey := base64.StdEncoding.EncodeToString(keyBytes[:])
	sum := sha1.Sum([]byte(wsKey + wsGUID))
	wantAccept := base64.StdEncoding.EncodeToString(sum[:])

	reqPath := u.RequestURI()
	if reqPath == "" {
		reqPath = "/"
	}
	hostHeader := u.Host
	if hostHeader == "" {
		hostHeader = addr
	}
	handshake := fmt.Sprintf(
		"GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n",
		reqPath, hostHeader, wsKey,
	)
	if _, err := io.WriteString(conn, handshake); err != nil {
		_ = conn.Close()
		return nil, err
	}
	br := bufio.NewReader(conn)
	dummyReq, _ := http.NewRequest(http.MethodGet, wsURL, nil)
	resp, err := http.ReadResponse(br, dummyReq)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		defer resp.Body.Close()
		_ = conn.Close()
		return nil, decodeAPIError(resp)
	}
	if strings.TrimSpace(resp.Header.Get("Sec-WebSocket-Accept")) != wantAccept {
		_ = conn.Close()
		return nil, errors.New("zap ws: Sec-WebSocket-Accept mismatch")
	}
	return &zapWSConn{conn: conn, br: br}, nil
}

func (c *zapWSConn) writeFrame(opcode byte, payload []byte) error {
	var mask [4]byte
	if _, err := rand.Read(mask[:]); err != nil {
		return err
	}
	n := len(payload)
	var hdr [14]byte
	hdr[0] = 0x80 | (opcode & 0x0f)
	hdrLen := 2
	switch {
	case n < 126:
		hdr[1] = 0x80 | byte(n)
	case n < 65536:
		hdr[1] = 0x80 | 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(n))
		hdrLen = 4
	default:
		hdr[1] = 0x80 | 127
		binary.BigEndian.PutUint64(hdr[2:10], uint64(n))
		hdrLen = 10
	}
	copy(hdr[hdrLen:hdrLen+4], mask[:])
	hdrLen += 4

	frame := make([]byte, hdrLen+n)
	copy(frame[:hdrLen], hdr[:hdrLen])
	for i := 0; i < n; i++ {
		frame[hdrLen+i] = payload[i] ^ mask[i&3]
	}

	c.wmu.Lock()
	defer c.wmu.Unlock()
	_, err := c.conn.Write(frame)
	return err
}

func (c *zapWSConn) writeBinary(payload []byte) error {
	return c.writeFrame(0x2, payload)
}

func (c *zapWSConn) readBinary() ([]byte, error) {
	var fragments []byte
	for {
		var hdr [2]byte
		if _, err := io.ReadFull(c.br, hdr[:]); err != nil {
			return nil, err
		}
		fin := (hdr[0] & 0x80) != 0
		opcode := hdr[0] & 0x0f
		masked := (hdr[1] & 0x80) != 0
		length := uint64(hdr[1] & 0x7f)
		switch length {
		case 126:
			var ext [2]byte
			if _, err := io.ReadFull(c.br, ext[:]); err != nil {
				return nil, err
			}
			length = uint64(binary.BigEndian.Uint16(ext[:]))
		case 127:
			var ext [8]byte
			if _, err := io.ReadFull(c.br, ext[:]); err != nil {
				return nil, err
			}
			length = binary.BigEndian.Uint64(ext[:])
		}
		var mask [4]byte
		if masked {
			if _, err := io.ReadFull(c.br, mask[:]); err != nil {
				return nil, err
			}
		}
		payload := make([]byte, length)
		if length > 0 {
			if _, err := io.ReadFull(c.br, payload); err != nil {
				return nil, err
			}
		}
		if masked {
			for i := range payload {
				payload[i] ^= mask[i&3]
			}
		}
		switch opcode {
		case 0x8: // Close
			return nil, io.EOF
		case 0x9: // Ping -> Pong
			_ = c.writeFrame(0xA, payload)
		case 0xA: // Pong
		case 0x2, 0x0:
			fragments = append(fragments, payload...)
			if fin {
				return fragments, nil
			}
		}
	}
}

func (c *zapWSConn) close() error {
	_ = c.writeFrame(0x8, nil)
	return c.conn.Close()
}
