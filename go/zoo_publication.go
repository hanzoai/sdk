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
	return out.Visibility == "private_included" && strings.EqualFold(out.Model.ID, id)
}

func zooModelID(id string) bool {
	return strings.TrimSpace(id) != "" && id != "." && id != ".."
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
		for _, c := range *in.PublishedClaims {
			if !zooDigest.MatchString(zooSubject(c.ReceiptRef)) || c.Label == "" || c.Value == "" || c.Methodology == "" || c.Track == "" {
				return nil, errors.New("hanzo: incomplete Zoo claim evidence")
			}
		}
	}
	out, err := zooPost[ZooModelDetailResponse](ctx, z, "/models/"+url.PathEscape(id)+"/publish", in)
	if err != nil {
		return nil, err
	}
	if !zooPublicationResult(out, id) || out.Model.Publication == nil || out.Model.Publication.SubjectDigest != digest {
		return nil, errors.New("hanzo: invalid Zoo publication acknowledgement")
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
	return &out, nil
}
