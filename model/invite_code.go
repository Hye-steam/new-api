package model

import (
	"errors"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

const (
	InviteCodeStatusEnabled  = 1
	InviteCodeStatusDisabled = 2
	InviteCodeStatusUsed     = 3
)

var (
	ErrInviteCodeUsed     = errors.New("invite code already used")
	ErrInviteCodeDisabled = errors.New("invite code disabled")
)

// InviteCode is an admin-generated, single-use registration code.
type InviteCode struct {
	Id        int    `json:"id"`
	Code      string `json:"code" gorm:"type:varchar(64);uniqueIndex"`
	Status    int    `json:"status" gorm:"default:1"`
	CreatedBy int    `json:"created_by"`
	UsedBy    int    `json:"used_by"`
	CreatedAt int64  `json:"created_at"`
	UsedAt    int64  `json:"used_at"`
}

func CreateInviteCodes(count int, createdBy int) ([]InviteCode, error) {
	codes := make([]InviteCode, 0, count)
	for range count {
		code := InviteCode{
			Code:      common.GetRandomString(12),
			Status:    InviteCodeStatusEnabled,
			CreatedBy: createdBy,
			CreatedAt: common.GetTimestamp(),
		}
		if err := DB.Create(&code).Error; err != nil {
			return codes, err
		}
		codes = append(codes, code)
	}
	return codes, nil
}

func ListInviteCodes() ([]InviteCode, error) {
	var codes []InviteCode
	err := DB.Order("id desc").Limit(500).Find(&codes).Error
	return codes, err
}

func DisableInviteCode(id int) error {
	result := DB.Model(&InviteCode{}).
		Where("id = ? AND status = ?", id, InviteCodeStatusEnabled).
		Update("status", InviteCodeStatusDisabled)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("invite code not found or not enabled")
	}
	return nil
}

// ClaimInviteCode atomically marks an enabled code as used. A code that
// exists but cannot be claimed reports why (used vs disabled) so the
// registrant knows to ask for a fresh code instead of retrying.
func ClaimInviteCode(code string) (int, error) {
	var invite InviteCode
	if err := DB.Where("code = ?", code).First(&invite).Error; err != nil {
		return 0, err
	}
	switch invite.Status {
	case InviteCodeStatusUsed:
		return 0, ErrInviteCodeUsed
	case InviteCodeStatusDisabled:
		return 0, ErrInviteCodeDisabled
	}
	result := DB.Model(&InviteCode{}).
		Where("id = ? AND status = ?", invite.Id, InviteCodeStatusEnabled).
		Updates(map[string]any{"status": InviteCodeStatusUsed, "used_at": common.GetTimestamp()})
	if result.Error != nil {
		return 0, result.Error
	}
	if result.RowsAffected == 0 {
		return 0, gorm.ErrRecordNotFound
	}
	return invite.Id, nil
}

func ReleaseInviteCode(id int) {
	DB.Model(&InviteCode{}).Where("id = ?", id).
		Updates(map[string]any{"status": InviteCodeStatusEnabled, "used_by": 0, "used_at": 0})
}

func MarkInviteCodeUsedBy(id int, userId int) {
	DB.Model(&InviteCode{}).Where("id = ?", id).Update("used_by", userId)
}
