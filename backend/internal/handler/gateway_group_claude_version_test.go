package handler

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func TestIsClaudeCodeVersionBelowGroupMinimum(t *testing.T) {
	tests := []struct {
		name          string
		clientVersion string
		group         *service.Group
		wantBelow     bool
	}{
		{
			name:          "target group rejects older client",
			clientVersion: "2.1.198",
			group:         &service.Group{MinClaudeCodeVersion: "2.1.199"},
			wantBelow:     true,
		},
		{
			name:          "target group accepts boundary version",
			clientVersion: "2.1.199",
			group:         &service.Group{MinClaudeCodeVersion: "2.1.199"},
			wantBelow:     false,
		},
		{
			name:          "target group accepts newer client",
			clientVersion: "2.1.321",
			group:         &service.Group{MinClaudeCodeVersion: "2.1.199"},
			wantBelow:     false,
		},
		{
			name:          "unrestricted group allows older client",
			clientVersion: "2.1.198",
			group:         &service.Group{},
			wantBelow:     false,
		},
		{
			name:          "missing group is not restricted",
			clientVersion: "2.1.198",
			group:         nil,
			wantBelow:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isClaudeCodeVersionBelowGroupMinimum(tt.clientVersion, tt.group); got != tt.wantBelow {
				t.Fatalf("isClaudeCodeVersionBelowGroupMinimum(%q, %#v) = %v, want %v",
					tt.clientVersion, tt.group, got, tt.wantBelow)
			}
		})
	}
}
