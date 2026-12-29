package hanzo

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"strings"
	"time"
)

// ZooAnchorWindow describes the provenance of the recent Hanzo credit list.
// Only live and cached results can establish a current empty window.
type ZooAnchorWindow string

const (
	ZooAnchorsLive        ZooAnchorWindow = "live"
	ZooAnchorsCached      ZooAnchorWindow = "cached"
	ZooAnchorsStale       ZooAnchorWindow = "stale"
	ZooAnchorsUnavailable ZooAnchorWindow = "unavailable"

	zooCreditChain  = 36963
	zooCreditWindow = 256
)

var errZooCredit = errors.New("hanzo: invalid Zoo chain observation or credit event")

func creditHex(s string, digits int) bool {
	if len(s) != digits+2 || !strings.HasPrefix(s, "0x") {
		return false
	}
	_, err := hex.DecodeString(s[2:])
	return err == nil
}

func creditWei(s string) bool {
	if s == "0" {
		return true
	}
	if len(s) == 0 || len(s) > 78 || s[0] < '1' || s[0] > '9' {
		return false
	}
	v, ok := new(big.Int).SetString(s, 10)
	return ok && v.BitLen() <= 256
}

func creditTime(s string) bool {
	t, err := time.Parse(time.RFC3339, s)
	return err == nil && t.Unix() >= 0 && t.UTC().Format(time.RFC3339) == s
}

// UnmarshalJSON keeps the exact decimal payload and distinguishes a missing
// block from height zero. Never copy private metadata into the public event.
func (a *PoAIAnchor) UnmarshalJSON(data []byte) error {
	type credit PoAIAnchor
	var event struct {
		credit
		Block     *uint64         `json:"block"`
		SettledAt json.RawMessage `json:"settled_at"`
	}
	if json.Unmarshal(data, &event) != nil || event.ChainID != zooCreditChain || event.Block == nil ||
		!creditHex(event.Claim, 64) || !creditHex(event.Tx, 64) ||
		!creditHex(event.User, 40) || !creditHex(event.Provider, 40) ||
		!creditWei(event.UserWei) || !creditWei(event.ProviderWei) {
		return errZooCredit
	}
	if event.SettledAt != nil && (json.Unmarshal(event.SettledAt, &event.credit.SettledAt) != nil || !creditTime(event.credit.SettledAt)) {
		return errZooCredit
	}
	event.credit.Block = *event.Block
	*a = PoAIAnchor(event.credit)
	return nil
}

// A reader can report zero height and a lost quorum. Missing observations
// must remain distinguishable from those explicit values.
type mainnetObservation struct {
	ChainNetworkState
	Height    *uint64 `json:"height"`
	HasQuorum *bool   `json:"has_quorum"`
}

func (o *mainnetObservation) state(brand string, id int64) (*ChainNetworkState, bool) {
	if o == nil {
		return nil, false
	}
	s := &o.ChainNetworkState
	if o.Height != nil {
		s.Height = *o.Height
	}
	if o.HasQuorum != nil {
		s.HasQuorum = *o.HasQuorum
	}
	return s, o.Height != nil && o.HasQuorum != nil && s.ChainID == id &&
		(s.NetworkID == 1 || int64(s.NetworkID) == id) && strings.EqualFold(s.Key, brand+"/mainnet") &&
		(s.Brand == "" || strings.EqualFold(s.Brand, brand)) && (s.Network == "" || strings.EqualFold(s.Network, "mainnet"))
}

func publicZooLease(service string, lease *QuasarServiceLease) *QuasarServiceLease {
	if lease == nil || lease.Service != service {
		return nil
	}
	return &QuasarServiceLease{Service: service, Epoch: lease.Epoch}
}

// UnmarshalJSON retains partial chain heights during outages. Cloud can return
// a previous snapshot when a refresh fails, or [] when the logs are unavailable.
func (r *ZooChainResponse) UnmarshalJSON(data []byte) error {
	type response ZooChainResponse
	var record struct {
		response
		Cached *bool               `json:"cached"`
		Hanzo  *mainnetObservation `json:"hanzo_mainnet"`
		Zoo    *mainnetObservation `json:"zoo_mainnet"`
	}
	if json.Unmarshal(data, &record) != nil || len(record.PoAIAnchors) > zooCreditWindow ||
		(record.FetchedAt != "" && !creditTime(record.FetchedAt)) {
		return errZooCredit
	}
	out := ZooChainResponse(record.response)
	switch out.Status {
	case "live", "degraded", "unavailable", "":
	default:
		return errZooCredit
	}
	if out.Detail != "chain state upstream temporarily unavailable" {
		out.Detail = ""
	}
	if q := out.Quasar; q != nil {
		q.KV, q.SQL = publicZooLease("kv", q.KV), publicZooLease("sql", q.SQL)
	}
	var hasZoo, hasHanzo bool
	out.ZooMainnet, hasZoo = record.Zoo.state("zoo", 200200)
	out.HanzoMainnet, hasHanzo = record.Hanzo.state("hanzo", zooCreditChain)
	out.Cached = record.Cached != nil && *record.Cached
	out.PoAIAnchorsStatus = ZooAnchorsUnavailable
	if hasHanzo && hasZoo && record.Cached != nil && out.FetchedAt != "" && out.PoAIAnchors != nil {
		switch {
		case out.Status == "live" && out.Cached:
			out.PoAIAnchorsStatus = ZooAnchorsCached
		case out.Status == "live":
			out.PoAIAnchorsStatus = ZooAnchorsLive
		case out.Status == "degraded" && out.Cached:
			out.PoAIAnchorsStatus = ZooAnchorsStale
		}
	}
	seen := make(map[string]bool, len(out.PoAIAnchors))
	for _, event := range out.PoAIAnchors {
		id := strings.ToLower(event.Claim)
		if out.PoAIAnchorsStatus == ZooAnchorsUnavailable || seen[id] ||
			event.Block > out.HanzoMainnet.Height || out.HanzoMainnet.Height-event.Block >= zooCreditWindow {
			return errZooCredit
		}
		seen[id] = true
	}
	*r = out
	return nil
}
