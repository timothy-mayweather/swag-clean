package internal

import (
	"fmt"
	"reflect"
	"strings"
)

type SwaggerCleaner struct {
	NameMap    map[string]string // Maps old full path to new full path
	TakenNames map[string]string // Tracks short names to detect collisions
}

// ProcessSection handles the renaming logic for a specific component sub-section
func (c *SwaggerCleaner) ProcessSection(swagger map[string]interface{}, section string) {
	components, ok := swagger["components"].(map[string]interface{})
	if !ok {
		// Fallback for Swagger 2.0 definitions
		if section == "schemas" {
			if defs, ok := swagger["definitions"].(map[string]interface{}); ok {
				swagger["definitions"] = c.cleanMap(defs, "#/definitions/")
			}
		}
		return
	}

	if items, ok := components[section].(map[string]interface{}); ok {
		prefix := fmt.Sprintf("#/components/%s/", section)
		components[section] = c.cleanMap(items, prefix)
	}
}

// cleanMap iterates through a map of schemas/bodies and returns a new map with short names
func (c *SwaggerCleaner) cleanMap(items map[string]interface{}, refPrefix string) map[string]interface{} {
	newItems := make(map[string]interface{})

	for oldName, content := range items {
		shortName := c.getShortName(oldName)
		oldFullPath := refPrefix + oldName
		newFullPath := refPrefix + shortName

		// Collision detection: check if this short name is already used by a different structure
		if existingOldName, exists := c.TakenNames[newFullPath]; exists {
			if reflect.DeepEqual(items[existingOldName], content) {
				// It's a true duplicate, map the old path to the existing short path
				c.NameMap[oldFullPath] = newFullPath
				continue
			} else {
				// Conflict: Same name but different data. Keep the old long name to avoid data loss.
				c.NameMap[oldFullPath] = oldFullPath
				newItems[oldName] = content
				continue
			}
		}

		c.TakenNames[newFullPath] = oldName
		c.NameMap[oldFullPath] = newFullPath
		newItems[shortName] = content
	}
	return newItems
}

func (c *SwaggerCleaner) getShortName(name string) string {
	parts := strings.Split(name, ".")
	return parts[len(parts)-1]
}

// UpdateAllRefs recursively traverses the entire Swagger object to fix $ref strings
func (c *SwaggerCleaner) UpdateAllRefs(data interface{}) {
	switch v := data.(type) {
	case map[string]interface{}:
		for key, val := range v {
			if key == "$ref" {
				if refStr, ok := val.(string); ok {
					if newRef, exists := c.NameMap[refStr]; exists {
						v[key] = newRef
					}
				}
			} else {
				c.UpdateAllRefs(val)
			}
		}
	case []interface{}:
		for _, item := range v {
			c.UpdateAllRefs(item)
		}
	}
}
