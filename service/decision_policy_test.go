package service

import (
	"errors"
	"testing"

	"github.com/xnlemon/nesko"
)

func TestDefaultDecisionPolicyDecide(t *testing.T) {
	base := nesko.JudgeAssessment{
		Complexity: nesko.ComplexityLow,
		Risks: nesko.RiskAssessment{
			Compatibility: nesko.RiskLevelLow, DataImpact: nesko.RiskLevelLow, SecurityImpact: nesko.RiskLevelLow,
			OperationalImpact: nesko.RiskLevelLow, BlastRadius: nesko.RiskLevelLow, Reversibility: nesko.ReversibilityEasy,
		},
		Confidence: nesko.AssessmentConfidenceHigh,
		Rationale:  "supported assessment",
		Evidence:   []nesko.AssessmentEvidence{{Reference: "test", Finding: "observed"}},
	}
	tests := []struct {
		name       string
		assessment nesko.JudgeAssessment
		wantMode   nesko.HandlingMode
		wantErr    error
	}{
		{name: "invalid assessment", assessment: nesko.JudgeAssessment{}, wantErr: nesko.ErrInvalidJudgeAssessment},
		{name: "unknown dimension", assessment: func() nesko.JudgeAssessment { a := base; a.Complexity = nesko.ComplexityUnknown; return a }(), wantMode: nesko.HandlingHumanInLoop},
		{name: "low confidence", assessment: func() nesko.JudgeAssessment { a := base; a.Confidence = nesko.AssessmentConfidenceLow; return a }(), wantMode: nesko.HandlingHumanInLoop},
		{name: "missing evidence", assessment: func() nesko.JudgeAssessment { a := base; a.Evidence = nil; return a }(), wantMode: nesko.HandlingHumanInLoop},
		{name: "high complexity", assessment: func() nesko.JudgeAssessment { a := base; a.Complexity = nesko.ComplexityHigh; return a }(), wantMode: nesko.HandlingHumanInLoop},
		{name: "high risk", assessment: func() nesko.JudgeAssessment { a := base; a.Risks.DataImpact = nesko.RiskLevelHigh; return a }(), wantMode: nesko.HandlingHumanInLoop},
		{name: "hard to reverse", assessment: func() nesko.JudgeAssessment { a := base; a.Risks.Reversibility = nesko.ReversibilityHard; return a }(), wantMode: nesko.HandlingHumanInLoop},
		{name: "automatic", assessment: base, wantMode: nesko.HandlingAutomatic},
		{name: "requires approval", assessment: func() nesko.JudgeAssessment { a := base; a.Risks.DataImpact = nesko.RiskLevelMedium; return a }(), wantMode: nesko.HandlingRequiresApproval},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := (DefaultDecisionPolicy{}).Decide(nesko.Ticket{}, tt.assessment)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Decide() error = %v, want %v", err, tt.wantErr)
			}
			if err == nil && got.Mode != tt.wantMode {
				t.Errorf("Decide() mode = %q, want %q", got.Mode, tt.wantMode)
			}
			if err == nil && got.Rationale == "" {
				t.Error("Decide() returned an empty rationale")
			}
		})
	}
}
