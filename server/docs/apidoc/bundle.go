package apidoc

import (
	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/go-openapi/spec"
	mcubeapidoc "github.com/infraboard/mcube/v2/ioc/apps/apidoc"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/application"
	httpconf "github.com/infraboard/mcube/v2/ioc/config/http"
)

var bundleCache mcubeapidoc.DocCache

// GetBundle 与 /apidoc/openapi.json 同源（含 shipdeck PostBuild hooks）。
func GetBundle() (*mcubeapidoc.DocBundle, error) {
	return bundleCache.Get(30, buildBundle)
}

// GetSwagger 返回 Swagger 2.0 对象（全量路径）。
func GetSwagger() (*spec.Swagger, error) {
	b, err := GetBundle()
	if err != nil {
		return nil, err
	}
	return b.Swagger, nil
}

func buildBundle() (*mcubeapidoc.DocBundle, error) {
	swagger := restfulspec.BuildSwagger(swaggerDocConfig())
	if swagger.Host == "" {
		swagger.Host = application.Get().Host()
	}
	openapi := mcubeapidoc.Swagger2ToOpenAPI3(swagger)
	return mcubeapidoc.NewDocBundle(swagger, openapi)
}

func swaggerDocConfig() restfulspec.Config {
	apiPath := "/api/devops-server/v1"
	if v := ioc.Api().Get(mcubeapidoc.AppName); v != nil {
		if p := httpconf.Get().ApiObjectPathPrefix(v); p != "" {
			apiPath = p
		}
	}
	return restfulspec.Config{
		Host:        application.Get().Host(),
		WebServices: restful.RegisteredWebServices(),
		APIPath:     apiPath,
		PostBuildSwaggerObjectHandler: func(swo *spec.Swagger) {
			httpconf.Get().SwagerDocs(swo)
			mcubeapidoc.SanitizeSwaggerDefinitions(swo)
			mcubeapidoc.EnrichSwaggerFromRoutes(swo)
			mcubeapidoc.ApplyTagDescriptions(swo)
			mcubeapidoc.RunPostBuildHooks(swo)
		},
		DefinitionNameHandler: func(name string) string {
			if name == "state" || name == "sizeCache" || name == "unknownFields" {
				return ""
			}
			return mcubeapidoc.SanitizeDefinitionName(name)
		},
		Schemes: []string{"http", "https"},
	}
}
