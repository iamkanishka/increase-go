package application_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iamkanishka/increase-go/application"
	"github.com/iamkanishka/increase-go/domain"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *application.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return application.New(
		application.WithAPIKey("sk_test_123"),
		application.WithBaseURL(srv.URL),
		application.WithMaxRetries(0),
	)
}

func TestAccountsCreateGetUpdate(t *testing.T) {
	var lastMethod, lastPath string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		lastMethod, lastPath = r.Method, r.URL.Path
		switch {
		case r.Method == "POST" && r.URL.Path == "/accounts":
			var body domain.AccountCreateParams
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.Name != "My Account" {
				t.Errorf("got name %q, want %q", body.Name, "My Account")
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":"account_1","name":"My Account","type":"account"}`))
		case r.Method == "GET" && r.URL.Path == "/accounts/account_1":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":"account_1","name":"My Account","type":"account"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"type":"not_found","title":"not found","status":404}`))
		}
	})

	ctx := context.Background()
	created, err := client.Accounts.Create(ctx, domain.AccountCreateParams{Name: "My Account"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID != "account_1" {
		t.Fatalf("got ID %q, want account_1", created.ID)
	}
	if lastMethod != "POST" || lastPath != "/accounts" {
		t.Fatalf("got %s %s, want POST /accounts", lastMethod, lastPath)
	}

	got, err := client.Accounts.Get(ctx, "account_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Name != "My Account" {
		t.Fatalf("got name %q, want %q", got.Name, "My Account")
	}
}

func TestAccountsGetNotFoundSurfacesAPIError(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"type":"not_found","title":"Not Found","status":404,"detail":"no such account"}`))
	})

	_, err := client.Accounts.Get(context.Background(), "account_missing")
	if err == nil {
		t.Fatal("expected an error")
	}
	if !application.IsNotFound(err) {
		t.Fatalf("expected IsNotFound to be true, got err=%v", err)
	}
	apiErr, ok := application.AsAPIError(err)
	if !ok {
		t.Fatalf("expected AsAPIError to succeed")
	}
	if apiErr.Detail != "no such account" {
		t.Fatalf("got detail %q, want %q", apiErr.Detail, "no such account")
	}
}

func TestAccountsListPaginatesLazily(t *testing.T) {
	pageCount := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		pageCount++
		cursor := r.URL.Query().Get("cursor")
		w.WriteHeader(http.StatusOK)
		switch cursor {
		case "":
			_, _ = w.Write([]byte(`{"data":[{"id":"account_1","name":"A","type":"account"},{"id":"account_2","name":"B","type":"account"}],"next_cursor":"page2"}`))
		case "page2":
			_, _ = w.Write([]byte(`{"data":[{"id":"account_3","name":"C","type":"account"}],"next_cursor":""}`))
		default:
			t.Fatalf("unexpected cursor %q", cursor)
		}
	})

	ctx := context.Background()
	iter := client.Accounts.ListAutoPaging(ctx, domain.AccountListParams{})
	var ids []string
	for iter.Next(ctx) {
		ids = append(ids, iter.Current().ID)
	}
	if err := iter.Err(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ids) != 3 {
		t.Fatalf("got %v, want 3 accounts", ids)
	}
	if pageCount != 2 {
		t.Fatalf("expected exactly 2 HTTP requests for pagination, got %d", pageCount)
	}
}

func TestACHTransfersCreateAndApprove(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		switch {
		case r.Method == "POST" && r.URL.Path == "/ach_transfers":
			_, _ = w.Write([]byte(`{"id":"ach_transfer_1","status":"pending_approval"}`))
		case r.Method == "POST" && r.URL.Path == "/ach_transfers/ach_transfer_1/approve":
			_, _ = w.Write([]byte(`{"id":"ach_transfer_1","status":"pending_submission"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	ctx := context.Background()
	created, err := client.ACHTransfers.Create(ctx, domain.ACHTransferCreateParams{
		AccountID:           "account_1",
		Amount:              1000,
		StatementDescriptor: "Test payment",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID != "ach_transfer_1" {
		t.Fatalf("got ID %q", created.ID)
	}

	approved, err := client.ACHTransfers.Approve(ctx, created.ID)
	if err != nil {
		t.Fatalf("Approve: %v", err)
	}
	if approved.Status != domain.ACHTransferStatusPendingSubmission {
		t.Fatalf("got status %q", approved.Status)
	}
}

func TestSimulationsResourcesAreWired(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"ach_transfer_1","status":"submitted"}`))
	})
	_, err := client.Simulations.ACHTransfers.Acknowledge(context.Background(), "ach_transfer_1")
	if err != nil {
		t.Fatalf("unexpected error calling a simulation endpoint: %v", err)
	}
}
