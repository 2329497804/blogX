package user_api

import (
	"strings"

	"github.com/2329497804/blogX-server/common/res"
	"github.com/2329497804/blogX-server/global"
	"github.com/2329497804/blogX-server/utils/jwts"
	"github.com/2329497804/blogX-server/utils/pwd"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type UpdatePWDRequest struct {
	OldPWD string `json:"oldPWD" binding:"required"`
	NewPWD string `json:"newPWD" binding:"required"`
}

func (UserApi) UpdatePWDView(c *gin.Context) {
	var req UpdatePWDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		res.FailWithError(err, c)
		return
	}
	// 新旧密码不同
	req.OldPWD = strings.TrimSpace(req.OldPWD)
	req.NewPWD = strings.TrimSpace(req.NewPWD)
	if req.OldPWD == req.NewPWD {
		res.FailWithMsg("新旧密码不能相同", c)
		return
	}

	claims, ok := jwts.GetClaims(c)
	if !ok {
		res.FailNotLogin(c)
		return
	}
	// 绑定邮箱才允许修改密码
	user, err := claims.GetUser()
	if err != nil {
		res.FailWithMsg("用户不存在", c)
		return
	}
	if user.Email == "" {
		res.FailWithMsg("请先绑定邮箱", c)
		return
	}

	// 校验旧密码
	if !pwd.CompareHashAndPassword(user.Password, req.OldPWD) {
		res.FailWithMsg("原密码错误", c)
		return
	}
	// 设置新密码
	hashPWD, err := pwd.GenerateFromPWD(req.NewPWD)
	if err != nil {
		logrus.Errorf("生成密码哈希失败: %s", err)
		res.FailWithMsg("更改密码失败", c)
		return
	}
	err = global.DB.Model(&user).Update("password", hashPWD).Error
	if err != nil {
		logrus.Errorf("更改密码失败: %s", err)
		res.FailWithMsg("更改密码失败", c)
		return
	}

	res.OKWithMsg("密码修改成功", c)
}
