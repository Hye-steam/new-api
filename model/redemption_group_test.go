package model

import (
	"fmt"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestRedemptionGroupFilterAndList(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })

	previousDB := DB
	DB = db
	t.Cleanup(func() { DB = previousDB })
	require.NoError(t, db.AutoMigrate(&Redemption{}))
	// AutoMigrate again to prove the group_name column migration is idempotent.
	require.NoError(t, db.AutoMigrate(&Redemption{}))

	codes := []Redemption{
		{Name: "a", Group: "batch-10", Key: fmt.Sprintf("%032d", 1), Quota: 100, Status: common.RedemptionCodeStatusEnabled},
		{Name: "b", Group: "batch-10", Key: fmt.Sprintf("%032d", 2), Quota: 100, Status: common.RedemptionCodeStatusEnabled},
		{Name: "c", Group: "batch-30", Key: fmt.Sprintf("%032d", 3), Quota: 100, Status: common.RedemptionCodeStatusEnabled},
		{Name: "legacy", Key: fmt.Sprintf("%032d", 4), Quota: 100, Status: common.RedemptionCodeStatusEnabled},
	}
	require.NoError(t, db.Create(&codes).Error)

	groups, err := GetRedemptionGroups()
	require.NoError(t, err)
	assert.Equal(t, []string{"batch-10", "batch-30"}, groups)

	filtered, total, err := SearchRedemptions("", "", "batch-10", 0, 10)
	require.NoError(t, err)
	assert.EqualValues(t, 2, total)
	require.Len(t, filtered, 2)
	for _, code := range filtered {
		assert.Equal(t, "batch-10", code.Group)
	}

	ungrouped, total, err := SearchRedemptions("", "", UngroupedRedemptionFilter, 0, 10)
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	require.Len(t, ungrouped, 1)
	assert.Equal(t, "legacy", ungrouped[0].Name)
	assert.Empty(t, ungrouped[0].Group)

	// Clearing a group through Update must persist the empty value.
	codes[0].Group = ""
	require.NoError(t, codes[0].Update())
	reloaded, err := GetRedemptionById(codes[0].Id)
	require.NoError(t, err)
	assert.Empty(t, reloaded.Group)
}
