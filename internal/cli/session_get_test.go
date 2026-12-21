package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/openshift-online/rosa-seaplane-zoa/internal/client"
)

func TestGetSession_WhenSessionExists_ItShouldReturnSession(t *testing.T) {
	want := &client.Session{SessionID: "sess-1", Operator: "slopezma", Status: "active"}
	mock := &mockClient{
		getSessionFn: func(_ context.Context, id string) (*client.Session, error) {
			if id != "sess-1" {
				t.Fatalf("unexpected id %q", id)
			}
			return want, nil
		},
	}
	got, err := mock.GetSession(context.Background(), "sess-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.SessionID != want.SessionID {
		t.Fatalf("got session %q", got.SessionID)
	}
}

func TestRenderSessionGetHuman_WhenSessionPresent_ItShouldPrintFields(t *testing.T) {
	s := &client.Session{
		SessionID: "raw-uuid", TargetCluster: "regional", Status: "active",
		Reason: "ROSAENG-1", Operator: "slopezma",
	}
	var buf bytes.Buffer
	renderSessionGetHuman(&buf, "us-east-1/raw-uuid", s)
	out := buf.String()
	for _, want := range []string{"SESSION ID: us-east-1/raw-uuid", "TARGET:     regional", "OPERATOR:   slopezma", "REASON:     ROSAENG-1"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in output:\n%s", want, out)
		}
	}
}

func TestRenderSessionGetHuman_WhenMultipleExecJoins_ItShouldPrintIndexedLines(t *testing.T) {
	s := &client.Session{
		SessionID: "raw-uuid", TargetCluster: "regional", Status: "active",
		ExecSessionIDs: []string{
			"ecs-execute-command-aaaa",
			"ecs-execute-command-bbbb",
		},
	}
	var buf bytes.Buffer
	renderSessionGetHuman(&buf, "us-east-1/raw-uuid", s)
	out := buf.String()
	for _, want := range []string{"EXEC[1]:    aaaa", "EXEC[2]:    bbbb"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in output:\n%s", want, out)
		}
	}
	if strings.Contains(out, "joins") {
		t.Fatalf("get view should list each exec join, not table summary:\n%s", out)
	}
}
