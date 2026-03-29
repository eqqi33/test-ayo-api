package entities_test

import (
	"testing"

	"test-ayo/internal/domain/entities"

	"github.com/stretchr/testify/assert"
)

func TestMatchResult_FinalStatus_HomeWin(t *testing.T) {
	r := &entities.MatchResult{HomeScore: 3, AwayScore: 1}
	assert.Equal(t, entities.ResultHomeWin, r.FinalStatus())
}

func TestMatchResult_FinalStatus_AwayWin(t *testing.T) {
	r := &entities.MatchResult{HomeScore: 0, AwayScore: 2}
	assert.Equal(t, entities.ResultAwayWin, r.FinalStatus())
}

func TestMatchResult_FinalStatus_Draw(t *testing.T) {
	r := &entities.MatchResult{HomeScore: 1, AwayScore: 1}
	assert.Equal(t, entities.ResultDraw, r.FinalStatus())
}

func TestMatchResult_FinalStatus_ZeroZero(t *testing.T) {
	r := &entities.MatchResult{HomeScore: 0, AwayScore: 0}
	assert.Equal(t, entities.ResultDraw, r.FinalStatus())
}

func TestValidPositions_ContainsAllFour(t *testing.T) {
	expected := []string{
		entities.PositionStriker,
		entities.PositionMidfielder,
		entities.PositionDefender,
		entities.PositionGoalkeeper,
	}
	for _, pos := range expected {
		assert.True(t, entities.ValidPositions[pos], "position %q should be valid", pos)
	}
}

func TestValidPositions_RejectsInvalid(t *testing.T) {
	assert.False(t, entities.ValidPositions["winger"])
	assert.False(t, entities.ValidPositions[""])
	assert.False(t, entities.ValidPositions["PENYERANG"]) // case-sensitive
}
