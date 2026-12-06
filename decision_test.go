package nesko

import "testing"

func TestJudgeAssessmentAllowsAutomaticHandling(t *testing.T) {
	base := JudgeAssessment{
		Complexity: ComplexityLow,
		Risks: RiskAssessment{
			Compatibility: RiskLevelLow, DataImpact: RiskLevelLow,
			SecurityImpact: RiskLevelLow, OperationalImpact: RiskLevelLow,
			BlastRadius: RiskLevelLow, Reversibility: ReversibilityEasy,
		},
		Confidence: AssessmentConfidenceHigh,
		Evidence:   []AssessmentEvidence{{Reference: "test", Finding: "supported"}},
	}
	if !base.AllowsAutomaticHandling() {
		t.Fatal("fully qualifying assessment should allow automatic handling")
	}

	tests := []struct {
		name   string
		change func(*JudgeAssessment)
	}{
		{"complexity", func(a *JudgeAssessment) { a.Complexity = ComplexityMedium }},
		{"compatibility risk", func(a *JudgeAssessment) { a.Risks.Compatibility = RiskLevelMedium }},
		{"data risk", func(a *JudgeAssessment) { a.Risks.DataImpact = RiskLevelMedium }},
		{"security risk", func(a *JudgeAssessment) { a.Risks.SecurityImpact = RiskLevelMedium }},
		{"operational risk", func(a *JudgeAssessment) { a.Risks.OperationalImpact = RiskLevelMedium }},
		{"blast radius", func(a *JudgeAssessment) { a.Risks.BlastRadius = RiskLevelMedium }},
		{"reversibility", func(a *JudgeAssessment) { a.Risks.Reversibility = ReversibilityControlled }},
		{"confidence", func(a *JudgeAssessment) { a.Confidence = AssessmentConfidenceMedium }},
		{"evidence", func(a *JudgeAssessment) { a.Evidence = nil }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assessment := base
			tt.change(&assessment)
			if assessment.AllowsAutomaticHandling() {
				t.Fatal("assessment outside automatic-handling boundary was allowed")
			}
		})
	}
}
