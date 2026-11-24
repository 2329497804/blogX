package global

import (
	"sync"

	"github.com/2329497804/blogX-server/conf"
	"github.com/go-redis/redis"
	"github.com/mojocn/base64Captcha"
	"github.com/olivere/elastic/v7"
	"gorm.io/gorm"
)

const Version = "10.0.1"

var (
	Config       *conf.Config
	DB           *gorm.DB
	Redis        *redis.Client
	CaptchaStore base64Captcha.Store
	EmailStore   sync.Map
	ESClient     *elastic.Client
)
