package service

import (
	"errors"
	"testing"

	"github.com/xnlemon/nesko"
)

func policyAssessment() nesko.JudgeAssessment {
	return nesko.JudgeAssessment{
		Complexity: nesko.ComplexityLow,
		Risks: nesko.RiskAssessment{
			Compatibility: nesko.RiskLevelLow, DataImpact: nesko.RiskLevelLow, SecurityImpact: nesko.RiskLevelLow,
			OperationalImpact: nesko.RiskLevelLow, BlastRadius: nesko.RiskLevelLow, Reversibility: nesko.ReversibilityEasy,
		},
		Confidence: nesko.AssessmentConfidenceHigh,
		Rationale:  "assessment rationale",
		Evidence:   []nesko.AssessmentEvidence{{Reference: "test", Finding: "supported"}},
	}
}

func TestDefaultDecisionPolicyBranches(t *testing.T) {
	invalid := policyAssessment()
	invalid.Rationale = " "
	unknown := policyAssessment()
	unknown.Risks.DataImpact = nesko.RiskLevelUnknown
	noEvidence := policyAssessment()
	noEvidence.Evidence = nil
	lowConfidence := policyAssessment()
	lowConfidence.Confidence = nesko.AssessmentConfidenceLow
	highRisk := policyAssessment()
	highRisk.Risks.SecurityImpact = nesko.RiskLevelHigh
	highComplexity := policyAssessment()
	highComplexity.Complexity = nesko.ComplexityHigh
	hardRollback := policyAssessment()
	hardRollback.Risks.Reversibility = nesko.ReversibilityHard
	automatic := policyAssessment()
	approval := policyAssessment()
	approval.Confidence = nesko.AssessmentConfidenceMedium

	tests := []struct {
		name       string
		assessment nesko.JudgeAssessment
		mode       nesko.HandlingMode
		wantErr    error
	}{
		{"invalid assessment", invalid, "", nesko.ErrInvalidJudgeAssessment},
		{"unknown dimension", unknown, nesko.HandlingHumanInLoop, nil},
		{"missing evidence", noEvidence, nesko.HandlingHumanInLoop, nil},
		{"low confidence", lowConfidence, nesko.HandlingHumanInLoop, nil},
		{"high risk", highRisk, nesko.HandlingHumanInLoop, nil},
		{"high complexity", highComplexity, nesko.HandlingHumanInLoop, nil},
		{"hard rollback", hardRollback, nesko.HandlingHumanInLoop, nil},
		{"automatic", automatic, nesko.HandlingAutomatic, nil},
		{"requires approval", approval, nesko.HandlingRequiresApproval, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := (DefaultDecisionPolicy{}).Decide(nesko.Ticket{}, tt.assessment)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Decide() error = %v, want %v", err, tt.wantErr)
			}
			if got.Mode != tt.mode {
				t.Fatalf("Decide() mode = %q, want %q", got.Mode, tt.mode)
			}
			if tt.wantErr == nil && got.Rationale == "" {
				t.Fatal("Decide() returned empty rationale")
			}
		})
	}
}
