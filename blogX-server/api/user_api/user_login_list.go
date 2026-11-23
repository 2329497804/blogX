package user_api

import (
	"time"

	"github.com/2329497804/blogX-server/common"
	"github.com/2329497804/blogX-server/common/res"
	"github.com/2329497804/blogX-server/global"
	"github.com/2329497804/blogX-server/models"
	"github.com/2329497804/blogX-server/models/enum"
	"github.com/2329497804/blogX-server/utils/jwts"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type UserLoginListRequest struct {
	common.PageInfo
	UserID    uint   `form:"userID"`
	IP        string `form:"ip"`
	Addr      string `form:"addr"`
	StartTime string `form:"startTime"`
	EndTime   string `form:"endTime"`
}
type UserLoginListResponse struct {
	models.UserLoginModel
	UserNickname string `json:"userNickname"`
	UserAvatar   string `json:"userAvatar"`
}

func (UserApi) UserLoginListView(c *gin.Context) {
	var req UserLoginListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		res.FailWithError(err, c)
		return
	}

	claims, err := jwts.GetClaims(c)
	if err != nil {
		logrus.Errorf("获取claims失败: %s", err)
		res.FailWithMsg("查询登录列表失败", c)
		return
	}
	if claims.Role == enum.UserRole {
		req.UserID = claims.UserID // 普通用户只能查自己的
	}
	query := global.DB.Where("")
	if req.StartTime != "" {
		_, err = time.Parse("2006-01-02 15:04:05", req.StartTime)
		if err != nil {
			res.FailWithMsg("开始时间格式错误", c)
			return
		}
		query = query.Where("created_at >= ?", req.StartTime)
	}
	if req.EndTime != "" {
		_, err = time.Parse("2006-01-02 15:04:05", req.EndTime)
		if err != nil {
			res.FailWithMsg("截止时间格式错误", c)
			return
		}
		query = query.Where("created_at <= ?", req.EndTime)
	}

	var preloads []string
	if claims.Role == enum.AdminRole {
		preloads = []string{"UserModel"}
	}

	_list, count, err := common.ListQuery(models.UserLoginModel{
		UserID: req.UserID,
		IP:     req.IP,
		Addr:   req.Addr,
	}, common.Options{
		PageInfo: req.PageInfo,
		Preload:  preloads,
		Where:    query,
	})
	if err != nil {
		logrus.Errorf("查询登录列表失败 %s", err)
		res.FailWithMsg("查询登录列表失败", c)
		return
	}

	list := make([]UserLoginListResponse, 0, len(_list))
	for _, m := range _list {
		list = append(list, UserLoginListResponse{
			UserLoginModel: m,
			UserNickname:   m.UserModel.Nickname,
			UserAvatar:     m.UserModel.Avatar,
		})
	}

	res.OKWithList(list, count, c)
}
