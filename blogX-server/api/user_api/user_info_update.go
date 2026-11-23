package user_api

import (
	"encoding/json"
	"time"

	"github.com/2329497804/blogX-server/common/res"
	"github.com/2329497804/blogX-server/global"
	"github.com/2329497804/blogX-server/models"
	"github.com/2329497804/blogX-server/models/enum"
	"github.com/2329497804/blogX-server/utils/jwts"
	"github.com/2329497804/blogX-server/utils/mps"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

var (
	updateUsernameDeadline = time.Hour * 30
)

type UserInfoUpdateRequest struct {
	Username    *string  `json:"username" s-u:"username"`
	Nickname    *string  `json:"nickname" s-u:"nickname"`
	Avatar      *string  `json:"avatar" s-u:"avatar"`
	Abstract    *string  `json:"abstract" s-u:"abstract"`
	LikeTags    []string `json:"likeTags"`
	OpenCollect *bool    `json:"openCollect" s-u-c:"open_collect"`  // 公开我的收藏
	OpenFollow  *bool    `json:"openFollow" s-u-c:"open_follow"`    // 公开我的关注
	OpenFans    *bool    `json:"openFans" s-u-c:"open_fans"`        // 公开我的粉丝
	HomeStyleID *uint    `json:"homeStyleID" s-u-c:"home_style_id"` // 主页样式的id
}

func (UserApi) UserInfoUpdateView(c *gin.Context) {
	var req UserInfoUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		res.FailWithError(err, c)
		return
	}
	claims, ok := jwts.GetClaims(c)
	if !ok {
		res.FailNotLogin(c)
		return
	}

	userMap := mps.StructToMap(req, "s-u")
	userConfMap := mps.StructToMap(req, "s-u-c")

	if len(userMap) > 0 {
		var u models.UserModel
		if err := global.DB.Preload("UserConfModel").Take(&u, claims.UserID).Error; err != nil {
			res.FailWithMsg("用户不存在", c)
			return
		}
		// 用户名30天修改一次
		if req.Username != nil {
			var uCount int64
			global.DB.Model(&models.UserModel{}).
				Where("username = ? AND id <> ?", *req.Username, claims.UserID).
				Count(&uCount)
			if uCount > 0 {
				res.FailWithMsg("用户名已被使用", c)
				return
			}
			if u.UserConfModel == nil {
				res.FailWithMsg("用户配置不存在", c)
				return
			}
			uud := u.UserConfModel.UpdateUsernameDate
			if uud != nil {
				if time.Now().Sub(*uud) < updateUsernameDeadline {
					res.FailWithMsg("用户名30天仅能修改一次", c)
					return
				}
			}
			userConfMap["update_username_date"] = time.Now()
		}

		// QQ登录 不允许修改头像、昵称
		if req.Avatar != nil || req.Nickname != nil {
			if u.RegisterSource == enum.QQRegisterType {
				res.FailWithMsg("QQ用户不允许修改头像、昵称", c)
				return
			}
		}

		// 更新
		if err := global.DB.Model(&u).Updates(userMap).Error; err != nil {
			res.FailWithMsg("用户信息修改失败", c)
			return
		}
	}
	if len(userConfMap) > 0 {
		var uc models.UserConfModel
		if err := global.DB.Take(&uc, "user_id = ?", claims.UserID).Error; err != nil {
			res.FailWithMsg("用户配置不存在", c)
			return
		}
		if len(req.LikeTags) > 0 {
			likeTags, err := json.Marshal(req.LikeTags)
			if err != nil {
				logrus.Errorf("likeTags序列化失败")
				res.FailWithMsg("用户配置修改失败", c)
				return
			}
			userConfMap["like_tags"] = string(likeTags)
		}
		// 更新
		if err := global.DB.Debug().Model(&uc).Where("user_id = ?", claims.UserID).Updates(userConfMap).Error; err != nil {
			res.FailWithMsg("用户配置修改失败", c)
			return
		}
	}
	res.OKWithMsg("用户信息修改成功", c)
}

type AdminUserInfoUpdateRequest struct {
	UserID   uint           `json:"user_id" binding:"required"`
	Nickname *string        `json:"nickname" s-u:"nickname"`
	Avatar   *string        `json:"avatar" s-u:"avatar"`
	Abstract *string        `json:"abstract" s-u:"abstract"`
	Role     *enum.RoleType `json:"role" binding:"oneof=1 2 3" s-u:"role"`
}

func (UserApi) AdminUserInfoUpdateView(c *gin.Context) {
	var req AdminUserInfoUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		res.FailWithError(err, c)
		return
	}

	userMap := mps.StructToMap(req, "s-u")
	var u models.UserModel
	if err := global.DB.Take(&u, req.UserID).Error; err != nil {
		res.FailWithMsg("用户不存在", c)
		return
	}

	if err := global.DB.Model(&u).Updates(userMap).Error; err != nil {
		res.FailWithMsg("用户信息修改失败", c)
		return
	}

	res.OKWithMsg("用户信息修改成功", c)
}
