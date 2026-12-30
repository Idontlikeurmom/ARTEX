package server

import (
	"strings"
	"testing"
)

func TestLLMAPIInstructionsKeyNormalizesEndpoint(t *testing.T) {
	a := llmAPIInstructionsKey("OPENAI", "HTTPS://API.Example.COM/v1/")
	b := llmAPIInstructionsKey("openai", "https://api.example.com/v1")
	if a != b {
		t.Fatalf("equivalent endpoints should share instructions: %q != %q", a, b)
	}
	if a == llmAPIInstructionsKey("anthropic", "https://api.example.com/v1") {
		t.Fatal("different provider formats must not share instructions")
	}
	if a == llmAPIInstructionsKey("openai", "https://other.example.com/v1") {
		t.Fatal("different API endpoints must not share instructions")
	}
}

func TestLLMInstructionSystemSegmentsKeepPlatformGuardLast(t *testing.T) {
	segments := llmInstructionSystemSegments("shared API rules", "profile-specific rules")
	if len(segments) != 2 {
		t.Fatalf("expected custom section and final platform guard, got %d segments", len(segments))
	}
	if !strings.Contains(segments[0], "shared API rules") || !strings.Contains(segments[0], "profile-specific rules") {
		t.Fatalf("shared and profile instructions should both be included: %q", segments[0])
	}
	if strings.Index(segments[0], "shared API rules") > strings.Index(segments[0], "profile-specific rules") {
		t.Fatal("profile-specific instructions should follow shared instructions")
	}
	for _, required := range []string{"target scope", "authorization", "approvals", "deny rules", "egress controls", "budgets"} {
		if !strings.Contains(segments[1], required) {
			t.Fatalf("final platform guard is missing %q", required)
		}
	}
}

func TestLLMInstructionSystemSegmentsEmptyWhenUnset(t *testing.T) {
	if got := llmInstructionSystemSegments("", ""); got != nil {
		t.Fatalf("expected no added system segments when unset, got %#v", got)
	}
}
