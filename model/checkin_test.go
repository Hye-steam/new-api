package model

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCheckinStreakAndBonuses(t *testing.T) {
	end := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	dates := map[string]bool{"2026-12-17": true, "2026-12-16": true, "2026-12-15": true, "2026-12-13": true}
	assert.Equal(t, 3, streakEndingOn(dates, end))
	assert.Equal(t, 500000, checkinStreakBonuses[3])
	assert.Equal(t, 1000000, checkinStreakBonuses[7])
	assert.Equal(t, 2500000, checkinStreakBonuses[15])
	assert.Equal(t, 5000000, checkinStreakBonuses[30])
	assert.Equal(t, 0, checkinStreakBonuses[4])
}
