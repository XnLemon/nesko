package service

import (
	"errors"
	"testing"

	"github.com/xnlemon/nesko"
)

func validPolicyAssessment() nesko.JudgeAssessment {
	return nesko.JudgeAssessment{
		Complexity: nesko.ComplexityLow,
		Risks: nesko.RiskAssessment{
			Compatibility: nesko.RiskLevelLow, DataImpact: nesko.RiskLevelLow,
			SecurityImpact: nesko.RiskLevelLow, OperationalImpact: nesko.RiskLevelLow,
			BlastRadius: nesko.RiskLevelLow, Reversibility: nesko.ReversibilityEasy,
		},
		Confidence: nesko.AssessmentConfidenceHigh,
		Rationale:  "assessment rationale",
		Evidence:   []nesko.AssessmentEvidence{{Reference: "test", Finding: "supported"}},
	}
}

func TestDefaultDecisionPolicyBranches(t *testing.T) {
	tests := []struct {
		name      string
		mutate    func(*nesko.JudgeAssessment)
		mode      nesko.HandlingMode
		wantError error
	}{
		{name: "invalid assessment", mutate: func(a *nesko.JudgeAssessment) { a.Rationale = " " }, wantError: nesko.ErrInvalidJudgeAssessment},
		{name: "unknown dimension", mutate: func(a *nesko.JudgeAssessment) { a.Risks.DataImpact = nesko.RiskLevelUnknown }, mode: nesko.HandlingHumanInLoop},
		{name: "low confidence", mutate: func(a *nesko.JudgeAssessment) { a.Confidence = nesko.AssessmentConfidenceLow }, mode: nesko.HandlingHumanInLoop},
		{name: "no evidence", mutate: func(a *nesko.JudgeAssessment) { a.Evidence = nil }, mode: nesko.HandlingHumanInLoop},
		{name: "high complexity", mutate: func(a *nesko.JudgeAssessment) { a.Complexity = nesko.ComplexityHigh }, mode: nesko.HandlingHumanInLoop},
		{name: "high risk", mutate: func(a *nesko.JudgeAssessment) { a.Risks.SecurityImpact = nesko.RiskLevelHigh }, mode: nesko.HandlingHumanInLoop},
		{name: "hard rollback", mutate: func(a *nesko.JudgeAssessment) { a.Risks.Reversibility = nesko.ReversibilityHard }, mode: nesko.HandlingHumanInLoop},
		{name: "automatic", mutate: func(*nesko.JudgeAssessment) {}, mode: nesko.HandlingAutomatic},
		{name: "approval fallback", mutate: func(a *nesko.JudgeAssessment) { a.Complexity = nesko.ComplexityMedium }, mode: nesko.HandlingRequiresApproval},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assessment := validPolicyAssessment()
			tt.mutate(&assessment)
			decision, err := (DefaultDecisionPolicy{}).Decide(nesko.Ticket{}, assessment)
			if !errors.Is(err, tt.wantError) {
				t.Fatalf("Decide() error = %v, want %v", err, tt.wantError)
			}
			if tt.wantError != nil {
				return
			}
			if decision.Mode != tt.mode {
				t.Errorf("Decide() mode = %q, want %q", decision.Mode, tt.mode)
			}
			if decision.Rationale == "" {
				t.Error("Decide() returned empty rationale")
			}
		})
	}
}
