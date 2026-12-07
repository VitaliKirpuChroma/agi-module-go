package tools

type Registry struct {
	list []Tool
}

func NewRegistry(tools ...Tool) *Registry {
	return &Registry{list: tools}
}

func (r *Registry) List() []Tool {
	return r.list
}

func (r *Registry) Find(name string) (Tool, bool) {
	for _, t := range r.list {
		if t.Name() == name {
			return t, true
		}
	}
	return nil, false
}
