package user_api

import (
	"github.com/2329497804/blogX-server/common/res"
	"github.com/2329497804/blogX-server/global"
	"github.com/2329497804/blogX-server/models"
	"github.com/2329497804/blogX-server/utils/emails"
	"github.com/2329497804/blogX-server/utils/jwts"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (UserApi) UserLinkEmailView(c *gin.Context) {
	if !global.Config.Site.Login.EmailLogin {
		res.FailWithMsg("站点未启用邮箱注册", c)
	}

	email := emails.GetEmail(c)
	claims, ok := jwts.GetClaims(c)
	if !ok {
		res.FailNotLogin(c)
		return
	}

	var u models.UserModel
	if err := global.DB.Take(&u, claims.UserID).Error; err != nil {
		res.FailWithMsg("用户不存在", c)
		return
	}
	if err := global.DB.Model(&u).Update("email", email).Error; err != nil {
		logrus.Errorf("绑定邮箱失败: %s", err)
		res.FailWithMsg("绑定邮箱失败", c)
		return
	}

	res.OKWithMsg("绑定邮箱成功", c)
}
