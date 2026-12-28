package catalog

type Module struct {
	Controller *Controller
}

func NewModule(packages Packages, categories Categories, versions Versions, secret []byte) *Module {
	service := &Service{packages: packages, categories: categories, versions: versions}
	return &Module{Controller: &Controller{service: service, secret: secret}}
}
