package hanzo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

type ZooPublishClaimIn struct {
	ID          string `json:"id,omitempty"`
	Label       string `json:"label"`
	Value       string `json:"value"`
	Track       string `json:"track"`
	Methodology string `json:"methodology"`
	ReceiptRef  string `json:"receipt_ref"`
}

type PublishedClaim struct {
	ZooPublishClaimIn
	PublishedAt string `json:"published_at"`
	PublishedBy string `json:"published_by,omitempty"`
}

type PublicationState struct {
	SubjectDigest       string           `json:"subject_digest,omitempty"`
	PublishedSummary    string           `json:"published_summary,omitempty"`
	PublishedClaims     []PublishedClaim `json:"published_claims,omitempty"`
	PublishGateReceipts bool             `json:"publish_gate_receipts"`
	UpdatedAt           string           `json:"updated_at,omitempty"`
}

// Omit an editorial field to leave it unchanged. A pointer to an empty slice
// explicitly clears the claims, and a pointer to false withdraws gate receipts.
type ZooPublishUpdateIn struct {
	SubjectDigest       string               `json:"subject_digest"`
	PublishedSummary    *string              `json:"published_summary,omitempty"`
	PublishedClaims     *[]ZooPublishClaimIn `json:"published_claims,omitempty"`
	PublishGateReceipts *bool                `json:"publish_gate_receipts,omitempty"`
}

var zooDigest = regexp.MustCompile("^[0-9a-f]{64}$")

func zooSubject(s string) string {
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(s)), "sha256:")
}

func zooPublicationResult(out *ZooModelDetailResponse, id string) bool {
	return out != nil && out.Visibility == "private_included" && out.Model.ID == strings.ToLower(id)
}

func zooModelID(id string) bool {
	return strings.TrimSpace(id) != "" && id != "." && id != ".."
}

func zooReviewedSubject(out *ZooModelDetailResponse, id string) string {
	if !zooPublicationResult(out, id) || !out.Model.Certified {
		return ""
	}
	gates := out.Model.GatesSummary
	if gates == nil || !gates.PairedCertified || !gates.PublicationAllowed || !zooDigest.MatchString(gates.SubjectDigest) {
		return ""
	}
	return gates.SubjectDigest
}

// PublicationEligibility reads the paired release digest currently eligible for editorial review.
func (z *ZooService) PublicationEligibility(ctx context.Context, id string) (string, error) {
	if !zooModelID(id) {
		return "", errors.New("hanzo: invalid model identifier")
	}
	private := true
	out, err := z.Model(ctx, id, &ZooScopeOpts{IncludePrivate: &private})
	if err != nil {
		return "", err
	}
	subject := zooReviewedSubject(out, id)
	if subject == "" {
		return "", errors.New("hanzo: no current private approval for this paired release")
	}
	return subject, nil
}

func zooPublicationMatches(out *ZooModelDetailResponse, id string, in ZooPublishUpdateIn) bool {
	if zooReviewedSubject(out, id) != in.SubjectDigest {
		return false
	}
	p := out.Model.Publication
	if p == nil || p.SubjectDigest != in.SubjectDigest ||
		in.PublishedSummary != nil && p.PublishedSummary != *in.PublishedSummary ||
		in.PublishGateReceipts != nil && p.PublishGateReceipts != *in.PublishGateReceipts ||
		in.PublishedClaims != nil && len(p.PublishedClaims) != len(*in.PublishedClaims) {
		return false
	}
	seen := make(map[string]bool)
	for i, claim := range p.PublishedClaims {
		if !zooDigest.MatchString(claim.ID) || seen[claim.ID] {
			return false
		}
		seen[claim.ID] = true
		if in.PublishedClaims != nil {
			decision := (*in.PublishedClaims)[i]
			if decision.ID == "" {
				decision.ID = claim.ID
			}
			if decision != claim.ZooPublishClaimIn {
				return false
			}
		}
	}
	return true
}

// Publish requests an explicit IAM review decision for one exact release.
func (z *ZooService) Publish(ctx context.Context, id string, in ZooPublishUpdateIn) (*ZooModelDetailResponse, error) {
	digest := zooSubject(in.SubjectDigest)
	if !zooModelID(id) || !zooDigest.MatchString(digest) || in.PublishedSummary == nil && in.PublishedClaims == nil && in.PublishGateReceipts == nil {
		return nil, errors.New("hanzo: supply a model, reviewed release digest and publication decision")
	}
	if in.PublishedClaims != nil {
		if *in.PublishedClaims == nil || len(*in.PublishedClaims) > 32 {
			return nil, errors.New("hanzo: expected a list of at most 32 reviewed claims")
		}
		claims := make([]ZooPublishClaimIn, len(*in.PublishedClaims))
		for i, c := range *in.PublishedClaims {
			c.ReceiptRef = zooSubject(c.ReceiptRef)
			if !zooDigest.MatchString(c.ReceiptRef) || c.ID != "" && !zooDigest.MatchString(c.ID) ||
				c.Label == "" || c.Value == "" || c.Methodology == "" || c.Track == "" {
				return nil, errors.New("hanzo: incomplete Zoo claim evidence")
			}
			claims[i] = c
		}
		in.PublishedClaims = &claims
	}
	if in.PublishedSummary != nil {
		summary := *in.PublishedSummary
		in.PublishedSummary = &summary
	}
	if in.PublishGateReceipts != nil {
		receipts := *in.PublishGateReceipts
		in.PublishGateReceipts = &receipts
	}
	in.SubjectDigest = digest
	approved, err := z.PublicationEligibility(ctx, id)
	if err != nil {
		return nil, err
	}
	if approved != digest {
		return nil, errors.New("hanzo: release changed since review")
	}
	out, err := zooPost[ZooModelDetailResponse](ctx, z, "/models/"+url.PathEscape(id)+"/publish", in)
	if err != nil {
		return nil, err
	}
	if !zooPublicationMatches(out, id, in) {
		return nil, errors.New("hanzo: Zoo publication mismatch. Read the model before retrying")
	}
	return out, nil
}

// Retract withdraws one claim by its exact ID. Pass "all" only to withdraw the entire publication.
func (z *ZooService) Retract(ctx context.Context, id, claimID string) (*ZooModelDetailResponse, error) {
	if !zooModelID(id) || claimID != "all" && !zooDigest.MatchString(claimID) {
		return nil, errors.New("hanzo: invalid Zoo model or claim identifier")
	}
	var out ZooModelDetailResponse
	path := "/v1/zoo/models/" + url.PathEscape(id) + "/publish/" + url.PathEscape(claimID)
	if err := z.client.doJSON(ctx, http.MethodDelete, path, nil, nil, &out); err != nil {
		return nil, err
	}
	if !zooPublicationResult(&out, id) || out.Model.Publication != nil && out.Model.Publication.SubjectDigest != "" {
		return nil, errors.New("hanzo: invalid Zoo withdrawal acknowledgement")
	}
	if p := out.Model.Publication; p != nil {
		for _, claim := range p.PublishedClaims {
			if claimID == "all" || claimID == claim.ID {
				return nil, errors.New("hanzo: withdrawn Zoo claim still present")
			}
		}
	}
	return &out, nil
}
