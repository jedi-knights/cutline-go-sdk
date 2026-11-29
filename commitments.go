package cutline

import (
	"context"
	"net/url"
	"strconv"
)

// CommitmentsListParams filters a commitments listing. All fields are
// optional — an empty struct lists every commitment the caller's plan
// can see, up to Limit (default 50 on the server, capped at 200).
type CommitmentsListParams struct {
	// Sport is a cutline SportID, e.g. "soccer-women".
	Sport string
	// Division is a cutline Division, e.g. "d1".
	Division string
	// ClassYear is the high-school graduation year (YYYY) of the athlete.
	// Zero means "no filter".
	ClassYear int
	// TargetProgramSlug filters to commitments to one school
	// (catalog.programs.slug, e.g. "stanford").
	TargetProgramSlug string
	// Limit caps the number of rows returned. 0 means "use the server
	// default" (50). The server caps at 200.
	Limit int
}

// List returns commitments matching the filter, ordered most-recent first.
// Returns an *APIError on upstream failure; a Free-tier caller sees
// ErrOutOfScope since `commitments` is a Developer+ endpoint group.
//
// Only commitments with confidence >= 0.7 and verification_status !=
// "rejected" are surfaced — the server enforces the floor; the SDK does
// not re-filter.
func (s *CommitmentsService) List(ctx context.Context, p CommitmentsListParams) (*CommitmentsList, error) {
	q := url.Values{}
	if p.Sport != "" {
		q.Set("sport", p.Sport)
	}
	if p.Division != "" {
		q.Set("division", p.Division)
	}
	if p.ClassYear != 0 {
		q.Set("class_year", strconv.Itoa(p.ClassYear))
	}
	if p.TargetProgramSlug != "" {
		q.Set("target_program_slug", p.TargetProgramSlug)
	}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	var out CommitmentsList
	op := operation{resource: "commitments", name: "List", route: "GET /v1/commitments"}
	if err := s.c.get(ctx, op, "/v1/commitments", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns one commitment by id. The id is platform-qualified, e.g.
// "twitter:1234567890" or "seed:alice-stanford-2027". Returns an
// IsNotFound-matching *APIError when no commitment carries that id, or
// when the row exists but is below the public-API floor (confidence <
// 0.7 or verification_status == "rejected").
func (s *CommitmentsService) Get(ctx context.Context, id string) (*Commitment, error) {
	if id == "" {
		return nil, invalid("id is required")
	}
	var out Commitment
	op := operation{resource: "commitments", name: "Get", route: "GET /v1/commitments/{id}"}
	if err := s.c.get(ctx, op, "/v1/commitments/"+url.PathEscape(id), url.Values{}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
