// Package registry is the module registry. Each domain module
// registers itself with a name and its routes; the server wires only
// registered modules. A module that is not registered does not serve
// traffic. This is the seam that lets a module be extracted later.
package registry

import "net/http"

// Module is one bounded domain. Routes are mounted under its prefix
// and must already enforce tenant context and authorization.
type Module struct {
	Name   string
	Prefix string
	Routes func(mux *http.ServeMux)
}

// Registry holds the registered modules in mount order.
type Registry struct {
	modules []Module
}

// Register adds a module. Duplicate names are a programmer error.
func (r *Registry) Register(m Module) {
	for _, existing := range r.modules {
		if existing.Name == m.Name {
			panic("duplicate module: " + m.Name)
		}
	}
	r.modules = append(r.modules, m)
}

// Modules returns the registered modules.
func (r *Registry) Modules() []Module { return r.modules }

// Names returns module names, for /api/v1/modules and health output.
func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.modules))
	for _, m := range r.modules {
		names = append(names, m.Name)
	}
	return names
}
