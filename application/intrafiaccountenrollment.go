package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// IntrafiAccountEnrollmentService groups every operation for the intrafiaccountenrollment resource. Access it
// through a Client (client.IntrafiAccountEnrollments), or through the parent Simulations
// service for simulation-only resources (client.Simulations.IntrafiAccountEnrollments).
type IntrafiAccountEnrollmentService struct {
	tr ports.Transport
}

func newIntrafiAccountEnrollmentService(tr ports.Transport) *IntrafiAccountEnrollmentService {
	return &IntrafiAccountEnrollmentService{tr: tr}
}

// Create enroll an account in the IntraFi deposit sweep network
func (s *IntrafiAccountEnrollmentService) Create(ctx context.Context, params domain.IntrafiAccountEnrollmentCreateParams) (*domain.IntrafiAccountEnrollment, error) {
	return execute[domain.IntrafiAccountEnrollment](ctx, s.tr, ports.Request{Method: "POST", Path: "intrafi_account_enrollments", Body: params})
}

// Get an IntraFi Account Enrollment
func (s *IntrafiAccountEnrollmentService) Get(ctx context.Context, intrafiAccountEnrollmentID string) (*domain.IntrafiAccountEnrollment, error) {
	return execute[domain.IntrafiAccountEnrollment](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("intrafi_account_enrollments/%s", intrafiAccountEnrollmentID)})
}

// List IntraFi Account Enrollments
func (s *IntrafiAccountEnrollmentService) List(ctx context.Context, params domain.IntrafiAccountEnrollmentListParams) (*pagination.Page[domain.IntrafiAccountEnrollment], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *IntrafiAccountEnrollmentService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.IntrafiAccountEnrollment], error) {
	resp, err := execute[listEnvelope[domain.IntrafiAccountEnrollment]](ctx, s.tr, ports.Request{Method: "GET", Path: "intrafi_account_enrollments", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.IntrafiAccountEnrollment], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.IntrafiAccountEnrollment across all pages, fetching each subsequent
// page only when the current one is exhausted.
func (s *IntrafiAccountEnrollmentService) ListAutoPaging(ctx context.Context, params domain.IntrafiAccountEnrollmentListParams) *pagination.Iterator[domain.IntrafiAccountEnrollment] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Unenroll an account from IntraFi
func (s *IntrafiAccountEnrollmentService) Unenroll(ctx context.Context, intrafiAccountEnrollmentID string) (*domain.IntrafiAccountEnrollment, error) {
	return execute[domain.IntrafiAccountEnrollment](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("intrafi_account_enrollments/%s/unenroll", intrafiAccountEnrollmentID)})
}
