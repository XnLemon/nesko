package nesko

import "testing"

func TestAllowsAutomaticHandling(t *testing.T) {
	valid := JudgeAssessment{
		Complexity: ComplexityLow,
		Risks: RiskAssessment{
			Compatibility: RiskLevelLow, DataImpact: RiskLevelLow, SecurityImpact: RiskLevelLow,
			OperationalImpact: RiskLevelLow, BlastRadius: RiskLevelLow, Reversibility: ReversibilityEasy,
		},
		Confidence: AssessmentConfidenceHigh,
		Rationale:  "supported assessment",
		Evidence:   []AssessmentEvidence{{Reference: "test", Finding: "observed"}},
	}
	tests := []struct {
		name   string
		mutate func(*JudgeAssessment)
		want   bool
	}{
		{name: "all requirements met", want: true},
		{name: "unknown complexity", mutate: func(a *JudgeAssessment) { a.Complexity = ComplexityUnknown }},
		{name: "medium complexity", mutate: func(a *JudgeAssessment) { a.Complexity = ComplexityMedium }},
		{name: "high complexity", mutate: func(a *JudgeAssessment) { a.Complexity = ComplexityHigh }},
		{name: "unknown compatibility", mutate: func(a *JudgeAssessment) { a.Risks.Compatibility = RiskLevelUnknown }},
		{name: "medium data impact", mutate: func(a *JudgeAssessment) { a.Risks.DataImpact = RiskLevelMedium }},
		{name: "high security impact", mutate: func(a *JudgeAssessment) { a.Risks.SecurityImpact = RiskLevelHigh }},
		{name: "unknown operational impact", mutate: func(a *JudgeAssessment) { a.Risks.OperationalImpact = RiskLevelUnknown }},
		{name: "medium blast radius", mutate: func(a *JudgeAssessment) { a.Risks.BlastRadius = RiskLevelMedium }},
		{name: "controlled reversibility", mutate: func(a *JudgeAssessment) { a.Risks.Reversibility = ReversibilityControlled }},
		{name: "unknown reversibility", mutate: func(a *JudgeAssessment) { a.Risks.Reversibility = ReversibilityUnknown }},
		{name: "medium confidence", mutate: func(a *JudgeAssessment) { a.Confidence = AssessmentConfidenceMedium }},
		{name: "low confidence", mutate: func(a *JudgeAssessment) { a.Confidence = AssessmentConfidenceLow }},
		{name: "unknown confidence", mutate: func(a *JudgeAssessment) { a.Confidence = AssessmentConfidenceUnknown }},
		{name: "no evidence", mutate: func(a *JudgeAssessment) { a.Evidence = nil }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assessment := valid
			if tt.mutate != nil {
				tt.mutate(&assessment)
			}
			if got := assessment.AllowsAutomaticHandling(); got != tt.want {
				t.Errorf("AllowsAutomaticHandling() = %v, want %v", got, tt.want)
			}
		})
	}
}
