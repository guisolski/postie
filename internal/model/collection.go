package model

type (
	// Collection groups related requests together with collection-scoped
	// variables. Variables are overridden by the active environment at send time.
	Collection struct {
		Name     string            `json:"name"`
		Vars     map[string]string `json:"vars,omitempty"`
		Requests []*Request        `json:"requests"`
	}

	// Environment is a named set of variables (e.g. dev, staging, prod) that
	// overrides collection variables when active.
	Environment struct {
		Name string            `json:"name"`
		Vars map[string]string `json:"vars"`
	}
)

// NewCollection returns an empty named collection.
func NewCollection(name string) *Collection {
	return &Collection{
		Name:     name,
		Vars:     map[string]string{},
		Requests: []*Request{},
	}
}

// NewEnvironment returns an empty named environment.
func NewEnvironment(name string) *Environment {
	return &Environment{Name: name, Vars: map[string]string{}}
}
