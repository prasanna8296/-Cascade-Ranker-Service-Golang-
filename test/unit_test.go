package test

import (
	"testing"

	"cascadeService/internal/service"

	"github.com/stretchr/testify/assert"
)

func TestSigmoidClamp(t *testing.T) {
	score := service.ComputeScore(1.0, 0.0, map[string]float64{"f1": 2}, map[string]float64{"f1": 10})
	assert.InDelta(t, 1.0, score, 0.0001)
}
