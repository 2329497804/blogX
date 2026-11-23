package jwts

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/2329497804/blogX-server/global"
	"github.com/2329497804/blogX-server/models"
	"github.com/2329497804/blogX-server/models/enum"
	"github.com/gin-gonic/gin"

	"github.com/dgrijalva/jwt-go"
)

type Claims struct {
	UserID   uint          `json:"userID"`
	Username string        `json:"username"`
	Role     enum.RoleType `json:"role"`
}

type MyClaims struct {
	Claims
	jwt.StandardClaims
}

func (c *MyClaims) GetUser() (u models.UserModel, err error) {
	err = global.DB.Take(&u, c.UserID).Error
	return u, err
}

func GetToken(claims Claims) (string, error) {
	cla := MyClaims{
		Claims: claims,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(time.Duration(global.Config.Jwt.Expire) * time.Hour).Unix(), // 过期时间
			Issuer:    global.Config.Jwt.Issuer,                                                   // 签发人
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, cla)
	return token.SignedString([]byte(global.Config.Jwt.Secret)) // 进行签名生成对应的token
}

func ParseToken(tokenString string) (MyClaims, error) {
	if tokenString == "" {
		return MyClaims{}, errors.New("请登录")
	}
	token, err := jwt.ParseWithClaims(tokenString, &MyClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(global.Config.Jwt.Secret), nil
	})
	if err != nil {
		if strings.Contains(err.Error(), "token is expired") {
			return MyClaims{}, errors.New("token过期")
		}
		if strings.Contains(err.Error(), "signature is invalid") {
			return MyClaims{}, errors.New("token无效")
		}
		if strings.Contains(err.Error(), "token contains an invalid") {
			return MyClaims{}, errors.New("token非法")
		}
		return MyClaims{}, err
	}
	if claims, ok := token.Claims.(*MyClaims); ok && token.Valid {
		return *claims, nil
	} else {
		fmt.Println(ok, token.Valid)
	}
	fmt.Printf("claims: %+v\n", token.Claims)
	return MyClaims{}, errors.New("invalid token")
}

func GetTokenByGin(c *gin.Context) string {
	token := c.GetHeader("token")
	if token == "" {
		token = c.Query("token")
	}
	return token
}

func GetClaims(c *gin.Context) (MyClaims, bool) {
	claims, ok := c.Get("claims")
	if !ok {
		return MyClaims{}, false
	}
	return claims.(MyClaims), true
}

func ParseTokenByGin(c *gin.Context) (MyClaims, error) {
	token := GetTokenByGin(c)
	return ParseToken(token)
}
