package game

import (
	"testing"

	"cell-culture/models"
)

func TestCloneNames_DoesNotShareBackingArray(t *testing.T) {
	orig := []string{"快速增殖", "慢周期"}
	cloned := CloneNames(orig)
	cloned[0] = "x"
	if orig[0] != "快速增殖" {
		t.Fatalf("orig[0]=%q, want 快速增殖", orig[0])
	}
}

func TestEnvGlucose_NilIsZero(t *testing.T) {
	if EnvGlucose(nil) != 0 {
		t.Fatal("nil env glucose should be 0")
	}
}

func TestPassage_DilutionHalvesCount(t *testing.T) {
	ge := NewGameEngine()
	pop := &models.CellPopulation{TotalCells: 1000, G1Phase: 1000}
	ge.Passage(pop, 2)
	if pop.TotalCells != 500 {
		t.Fatalf("TotalCells=%v, want 500", pop.TotalCells)
	}
}

func TestStartDifferentiation_UnknownTypeErrors(t *testing.T) {
	ge := NewGameEngine()
	pop := &models.CellPopulation{TotalCells: 100}
	env := &models.CultureEnvironment{}
	_, err := ge.StartDifferentiation(pop, env, "not-a-type", 10)
	if err == nil {
		t.Fatal("unknown cell type should return error")
	}
}

func TestCheckPatentEligibility_ThreeBeneficialQualify(t *testing.T) {
	ge := NewGameEngine()
	muts := []models.Mutation{
		{IsBeneficial: true, Frequency: 0.2},
		{IsBeneficial: true, Frequency: 0.2},
		{IsBeneficial: true, Frequency: 0.2},
	}
	if !ge.CheckPatentEligibility(muts) {
		t.Fatal("3 beneficial mutations at freq 0.2 should qualify")
	}
}
