package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/openshift-online/rosa-seaplane-zoa/pkg/store"
)

type captureCreateBreakglassStore struct {
	mockBreakglassServiceStore
}

func (m *captureCreateBreakglassStore) Create(_ context.Context, req *store.BreakglassRequest) error {
	m.req = req
	return nil
}

func TestHandleCreateBreakglassRequest_WhenProfileInPath_ItShouldPersistCreate(t *testing.T) {
	bgStore := &captureCreateBreakglassStore{}
	h := testHandler(&mockExecStore{})
	h.breakglassStore = bgStore

	body := map[string]string{"reason": "ROSAENG-75955"}
	rr := doRequest(h, http.MethodPost, "/api/v0/breakglass/kube_read/requests", body, defaultHeaders())
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", rr.Code, rr.Body.String())
	}
	if bgStore.req == nil || bgStore.req.Profile != "kube_read" {
		t.Fatalf("expected kube_read profile, got %+v", bgStore.req)
	}
}

func TestHandleCreateBreakglassRequest_WhenCreateWithoutProfileInPath_ItShouldNotSucceed(t *testing.T) {
	h := testHandler(&mockExecStore{})
	body := map[string]string{"profile": "kube_read", "reason": "ROSAENG-75955"}
	rr := doRequest(h, http.MethodPost, "/api/v0/breakglass/requests", body, defaultHeaders())
	if rr.Code == http.StatusCreated {
		t.Fatalf("expected no create on POST …/breakglass/requests, got 201 body=%s", rr.Body.String())
	}
}
