package flags

import (
	"github.com/2329497804/blogX-server/models"
	"github.com/2329497804/blogX-server/service/es_service"
)

func FlagES() {
	a := models.ArticleModel{}
	i := a.Index()
	m := a.Mapping()
	es_service.CreateIndexDropFirstIfExists(i, m)
}
