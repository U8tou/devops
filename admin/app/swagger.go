package app

import (
	"admin/docs"
	"fmt"
	"pkg/conf"
)

func initSwagger(appConf conf.AppConf) {
	docs.SwaggerInfo.Title = appConf.Name
	docs.SwaggerInfo.Description = "接口文档"
	docs.SwaggerInfo.Version = appConf.Version
	docs.SwaggerInfo.Host = fmt.Sprintf("localhost:%d", appConf.Port)
	docs.SwaggerInfo.BasePath = appConf.BaseUrl
	docs.SwaggerInfo.Schemes = []string{"http", "https"}
}
