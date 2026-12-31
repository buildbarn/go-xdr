package model

// TopLevel contains all of the information declared in an XDR schema
// file. As an extension, this implementation requires that all schema
// files contain a package name and import directives.
type TopLevel struct {
	pkg         string
	imports     []string
	definitions []Definition
}

// NewTopLevel constructs a TopLevel based on parsed definitions.
func NewTopLevel(pkg string, imports []string, definitions []Definition) TopLevel {
	return TopLevel{
		pkg:         pkg,
		imports:     imports,
		definitions: definitions,
	}
}

// Register all imports and definitions in an XDR schema file into a
// Registry, so that definitions in multiple XDR schema files can be
// tied together.
func (tl TopLevel) Register(r Registry) error {
	for _, path := range tl.imports {
		if err := r.RegisterImport(path); err != nil {
			return err
		}
	}
	for _, definition := range tl.definitions {
		if err := definition.register(r, tl.pkg); err != nil {
			return err
		}
	}
	return nil
}
