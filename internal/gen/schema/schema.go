package schema

type Definition interface {
	DefinedAt() string
}

type (
	Schema []Entity

	Entity struct {
		ID         Value[string]
		Name       Value[string]
		Synthetic  Value[bool]
		Type       Type
		Relations  []Relation
		Variants   []Variant
		Nested     []Nested
		Definition Definition
	}

	Type struct {
		Base       Value[string]
		Params     []Type
		Definition Definition
	}

	Relation struct {
		Name       Value[string]
		Entity     Value[string]
		ReversedBy Value[string]
		Definition Definition
	}

	Variant struct {
		Name       Value[string]
		Type       Type
		Relations  []Relation
		Nested     []Nested
		Definition Definition
	}

	Nested struct {
		Name       Value[string]
		Entity     Value[string]
		Definition Definition
	}
)
