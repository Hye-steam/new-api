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
	// Streak bonuses are random within each milestone range (500000 = $1).
	ranges := map[int][2]int{
		3:  {2500000, 5000000},
		7:  {5000000, 10000000},
		15: {10000000, 15000000},
		30: {15000000, 25000000},
	}
	assert.Equal(t, ranges, checkinStreakBonusRanges)
	for streak, r := range ranges {
		for range 200 {
			bonus := checkinStreakBonus(streak)
			assert.GreaterOrEqual(t, bonus, r[0], "streak %d", streak)
			assert.LessOrEqual(t, bonus, r[1], "streak %d", streak)
		}
	}
	assert.Equal(t, 0, checkinStreakBonus(4))
	assert.Equal(t, 0, checkinStreakBonus(0))
}
