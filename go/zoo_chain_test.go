package hanzo

import (
	"encoding/json"
	"math/big"
	"strings"
	"testing"
)

// Cloud apps/science/zoo/chain_test.go, creditedLogs, block 3.
// The decoder tests use the event's block time as a fixed reader clock.
const capturedZooCredit = `{"claim":"0x166f485bc1cade4b2e0f5ce4f5a1d672e0688fc79b99888eaa656120eb11f0ea","chain_id":36963,"block":3,"tx":"0x7d2cf5d9ce833dd6876f14bdc0a4019ea08f6ce9d72a604051aefaa845bedaf7","user":"0xf20a4a55c634f793cb69173768dd948b15a65915","provider":"0xf20a4a55c634f793cb69173768dd948b15a65915","user_wei":"700000000000000000","provider_wei":"300000000000000000","settled_at":"2026-12-28T01:13:30Z"}`

const creditWindow = `{"status":"live","cached":false,"fetched_at":"2026-12-28T01:13:30Z",
"hanzo_mainnet":{"key":"hanzo/mainnet","network_id":1,"chain_id":36963,"height":3,"has_quorum":true},
"zoo_mainnet":{"key":"zoo/mainnet","network_id":1,"chain_id":200200,"height":512,"has_quorum":true},
"poai_anchors":[` + capturedZooCredit + `]}`

func TestZooChainCredit(t *testing.T) {
	var observation ZooChainResponse
	if err := json.Unmarshal([]byte(creditWindow), &observation); err != nil {
		t.Fatal(err)
	}
	if observation.PoAIAnchorsStatus != ZooAnchorsLive || len(observation.PoAIAnchors) != 1 {
		t.Fatal("missing captured credit")
	}
	got := observation.PoAIAnchors[0]
	if got.Block != 3 || got.ChainID != 36963 || got.UserWei != "700000000000000000" || got.ProviderWei != "300000000000000000" {
		t.Fatal("credit precision or provenance lost")
	}
	if b, err := json.Marshal(got); err != nil || string(b) != capturedZooCredit {
		t.Fatal("event fields changed in the JSON round trip")
	}
	withoutTime := strings.Replace(capturedZooCredit, `,"settled_at":"2026-12-28T01:13:30Z"`, "", 1)
	if json.Unmarshal([]byte(withoutTime), &got) != nil || got.SettledAt != "" {
		t.Fatal("an absent block time must remain unknown")
	}
}

func TestZooChainAvailability(t *testing.T) {
	empty := strings.Replace(creditWindow, capturedZooCredit, "", 1)
	degraded := strings.Replace(empty, "live", "degraded", 1)
	cached := strings.Replace(creditWindow, "false", "true", 1)
	for _, c := range []struct {
		doc   string
		want  ZooAnchorWindow
		count int
	}{
		{empty, ZooAnchorsLive, 0},
		{cached, ZooAnchorsCached, 1},
		{strings.Replace(cached, "live", "degraded", 1), ZooAnchorsStale, 1},
		{degraded, ZooAnchorsUnavailable, 0},
		{strings.Replace(empty, "[]", "null", 1), ZooAnchorsUnavailable, 0},
		{strings.Replace(empty, `,"cached":false`, "", 1), ZooAnchorsUnavailable, 0},
		{`{"status":"degraded","cached":false,"poai_anchors":[]}`, ZooAnchorsUnavailable, 0},
		{`{"status":"live","cached":true,"zoo_mainnet":{"chain_id":200200,"height":500,"has_quorum":true}}`, ZooAnchorsUnavailable, 0},
	} {
		var out ZooChainResponse
		if err := json.Unmarshal([]byte(c.doc), &out); err != nil || out.PoAIAnchorsStatus != c.want || len(out.PoAIAnchors) != c.count {
			t.Fatalf("window = %q, want %q with %d rows, got %d, err %v", out.PoAIAnchorsStatus, c.want, c.count, len(out.PoAIAnchors), err)
		}
	}
	var out ZooChainResponse
	for _, height := range []string{"0", "18446744073709551615"} {
		doc := strings.Replace(empty, `"height":3,"has_quorum":true`, `"height":`+height+`,"has_quorum":false`, 1)
		if json.Unmarshal([]byte(doc), &out) != nil || out.PoAIAnchorsStatus != ZooAnchorsLive || out.HanzoMainnet.HasQuorum || out.PoAIAnchors == nil {
			t.Fatal("zero or unsigned height, no quorum, and an observed empty list must be preserved")
		}
	}
}

func TestZooChainRejectsInvalidEvidence(t *testing.T) {
	for _, p := range [][2]string{
		{`"block":3`, `"block":-1`}, {`"block":3`, `"block":4`}, {`"block":3,`, ""},
		{`"block":3`, `"block":null`}, {`"block":3`, `"block":18446744073709551616`},
		{`"height":3`, `"height":259`}, {`"height":3,`, ""}, {`"has_quorum":true`, `"has_quorum":null`},
		{`"network_id":1`, `"network_id":2`}, {"hanzo/mainnet", "hanzo/testnet"},
		{`"chain_id":36963,"block"`, `"chain_id":200200,"block"`}, {"live", "degraded"},
		{`"700000000000000000"`, "700000000000000000"}, {`"300000000000000000"`, `"private-value"`},
		{"0x166f", "0x0"}, {"0x7d2c", "0xzzzz"}, {"0xf20a", "0x0"},
		{`"settled_at":"2026-12-28T01:13:30Z"`, `"settled_at":null`},
		{capturedZooCredit, `{"id":"private-value","kind":"study","chain_id":36963}`},
		{capturedZooCredit, capturedZooCredit + "," + strings.Replace(capturedZooCredit, "166f", "166F", 1)},
	} {
		doc := strings.Replace(creditWindow, p[0], p[1], 1)
		var out ZooChainResponse
		if err := json.Unmarshal([]byte(doc), &out); err == nil || strings.Contains(err.Error(), "private-value") || out.PoAIAnchors != nil {
			t.Errorf("bad Zoo observation accepted or echoed after replacing %q", p[0])
		}
	}
}

func TestZooChainWeiLimits(t *testing.T) {
	limit := new(big.Int).Lsh(big.NewInt(1), 256)
	if !creditWei("0") || !creditWei(new(big.Int).Sub(limit, big.NewInt(1)).String()) {
		t.Fatal("uint256 bounds rejected")
	}
	for _, value := range []string{"", "00", "+1", "-1", "1.0", "1e9", "1_000", "1\n", limit.String()} {
		if creditWei(value) {
			t.Errorf("invalid wei %q accepted", value)
		}
	}
}

func TestZooChainPublicProjection(t *testing.T) {
	doc := strings.Replace(creditWindow, `"claim":`, `"study":"private-value","anchor_status":"private-value","claim":`, 1)
	doc = strings.Replace(doc, `"poai_anchors":`, `"detail":"private-value","quasar":{"kv":{"service":"kv","epoch":177,"owner_id":"private-value"},"sql":{"service":"kv","owner_id":"private-value"}},"poai_anchors":`, 1)
	var out ZooChainResponse
	if err := json.Unmarshal([]byte(doc), &out); err != nil {
		t.Fatal(err)
	}
	if out.Quasar == nil || out.Quasar.KV == nil || out.Quasar.KV.Epoch != 177 || out.Quasar.KV.OwnerID != "" ||
		out.Quasar.SQL != nil || out.Detail != "" || out.PoAIAnchors[0].Study != "" || out.PoAIAnchors[0].AnchorStatus != "" {
		t.Fatal("public view retained private or unrelated labels")
	}
	if encoded, err := json.Marshal(out); err != nil || strings.Contains(string(encoded), "private-value") || strings.Contains(string(encoded), "poai_anchors_status") {
		t.Fatal("public JSON unexpectedly contains private metadata or a client-side status")
	}
}
