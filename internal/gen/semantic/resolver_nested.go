package semantic

import (
	"fmt"

	"github.com/artem328/depquery-go/internal/gen/schema"
)

type nestedKey struct {
	Entity  EntityID
	Variant Optional[VariantID]
	Name    string
}

func (r *Resolver) initNested() {
	seenNested := make(map[nestedKey]struct{})

	for _, e := range r.schema {
		entityName := e.Name.V
		eid := r.seenEntities[entityName].ID

		for _, n := range e.Nested {
			r.addNested(seenNested, entityName, "the entity", nestedKey{Entity: eid}, n)
		}

		for _, v := range e.Variants {
			if len(v.Nested) == 0 {
				continue
			}

			variantName := r.resolveVariantName(entityName, v)
			variant := r.seenVariants[variantKey{EntityID: eid, Name: variantName}]
			owner := fmt.Sprintf("the entity's variant `%s`", variantName)

			for _, n := range v.Nested {
				key := nestedKey{Entity: eid, Variant: Optional[VariantID]{V: variant.ID, Set: true}}

				r.addNested(seenNested, entityName, owner, key, n)
			}
		}
	}
}

// addNested adds the nested field of the entity or of its variant, which the key names and owner describes.
func (r *Resolver) addNested(seen map[nestedKey]struct{}, entityName, owner string, key nestedKey, n schema.Nested) {
	key.Name = r.resolveNestedName(entityName, n)

	if _, ok := seen[key]; ok {
		r.eerr(entityName, fmt.Sprintf("nested field `%s` for %s was already defined", key.Name, owner), n.Definition)
		return
	}
	seen[key] = struct{}{}

	nestedEntity, ok := r.seenEntities[n.Entity.V]
	if !ok {
		r.eerr(entityName, fmt.Sprintf("nested field `%s` of %s references unexisting entity `%s`", key.Name, owner, n.Entity.V), n.Entity.Definition)
		return
	}

	r.model.Nesteds = append(r.model.Nesteds, Nested{
		Name:    key.Name,
		From:    key.Entity,
		Variant: key.Variant,
		To:      nestedEntity.ID,
	})
}

func (r *Resolver) resolveNestedName(entityName string, n schema.Nested) string {
	name := n.Name.V
	if name != "" {
		return name
	}

	e := r.seenEntities[n.Entity.V].Schema

	vt, ok := r.types.goTypes[e.Type.Base.V]
	if !ok {
		r.eerr(entityName, "entity nested field type base must be existing non-scalar go type", n.Entity.Definition)
		return ""
	}

	return vt.TypeName.Name()
}
