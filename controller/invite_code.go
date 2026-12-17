package controller

import (
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
)

func GetInviteCodes(c *gin.Context) {
	codes, err := model.ListInviteCodes()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, codes)
}

func CreateInviteCodes(c *gin.Context) {
	var req struct {
		Count int `json:"count"`
	}
	if err := common.DecodeJson(c.Request.Body, &req); err != nil || req.Count < 1 || req.Count > 100 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	codes, err := model.CreateInviteCodes(req.Count, c.GetInt("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, codes)
}

func DisableInviteCode(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if err := model.DisableInviteCode(id); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}
