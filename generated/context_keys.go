package umanagedagents

// InstallLegacyContextKeys connects the compatibility facade to request authentication.
// It is called once during root-package initialization, before any requests run.
func InstallLegacyContextKeys(keys map[string]func() any) { legacyKeys = keys }

var legacyKeys map[string]func() any

func legacyContextKey(name string) any {
	if get := legacyKeys[name]; get != nil {
		return get()
	}
	switch name {
	case "JsonCheck":
		return JsonCheck
	case "XmlCheck":
		return XmlCheck
	case "ContextAPIKeys":
		return ContextAPIKeys
	case "ContextServerIndex":
		return ContextServerIndex
	case "ContextOperationServerIndices":
		return ContextOperationServerIndices
	case "ContextServerVariables":
		return ContextServerVariables
	case "ContextOperationServerVariables":
		return ContextOperationServerVariables
	}
	panic("unknown context key")
}
