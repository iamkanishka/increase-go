package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// FileLinkService groups every operation for the filelink resource. Access it
// through a Client (client.FileLinks), or through the parent Simulations
// service for simulation-only resources (client.Simulations.FileLinks).
type FileLinkService struct {
	tr ports.Transport
}

func newFileLinkService(tr ports.Transport) *FileLinkService {
	return &FileLinkService{tr: tr}
}

// Create a File Link
func (s *FileLinkService) Create(ctx context.Context, params domain.FileLinkCreateParams) (*domain.FileLink, error) {
	return execute[domain.FileLink](ctx, s.tr, ports.Request{Method: "POST", Path: "file_links", Body: params})
}
