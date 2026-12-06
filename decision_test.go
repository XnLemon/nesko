package nesko

import "testing"

func validAutomaticAssessment() JudgeAssessment {
	return JudgeAssessment{
		Complexity: ComplexityLow,
		Risks: RiskAssessment{
			Compatibility: RiskLevelLow, DataImpact: RiskLevelLow, SecurityImpact: RiskLevelLow,
			OperationalImpact: RiskLevelLow, BlastRadius: RiskLevelLow, Reversibility: ReversibilityEasy,
		},
		Confidence: AssessmentConfidenceHigh,
		Evidence:   []AssessmentEvidence{{Reference: "test", Finding: "supported"}},
	}
}

func TestAllowsAutomaticHandling(t *testing.T) {
	base := validAutomaticAssessment()
	tests := []struct {
		name   string
		mutate func(*JudgeAssessment)
		want   bool
	}{
		{"eligible", func(*JudgeAssessment) {}, true},
		{"no evidence", func(a *JudgeAssessment) { a.Evidence = nil }, false},
		{"medium complexity", func(a *JudgeAssessment) { a.Complexity = ComplexityMedium }, false},
		{"each risk must be low", func(a *JudgeAssessment) { a.Risks.OperationalImpact = RiskLevelMedium }, false},
		{"each risk must be low even high", func(a *JudgeAssessment) { a.Risks.BlastRadius = RiskLevelHigh }, false},
		{"rollback must be easy", func(a *JudgeAssessment) { a.Risks.Reversibility = ReversibilityControlled }, false},
		{"confidence must be high", func(a *JudgeAssessment) { a.Confidence = AssessmentConfidenceMedium }, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assessment := base
			assessment.Evidence = append([]AssessmentEvidence(nil), base.Evidence...)
			tt.mutate(&assessment)
			if got := assessment.AllowsAutomaticHandling(); got != tt.want {
				t.Fatalf("AllowsAutomaticHandling() = %v, want %v", got, tt.want)
			}
		})
	}
}
