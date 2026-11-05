// @author Seok Kyun. Choi.
// @since 2026-11-05
package config

import (
	"strings"

	"gopkg.in/yaml.v3"
)

func mapGet(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// mapEnsure returns m[key] as a mapping, creating (or replacing a null value
// with) an empty one.
func mapEnsure(m *yaml.Node, key string) *yaml.Node {
	if v := mapGet(m, key); v != nil {
		if v.Kind == yaml.MappingNode {
			return v
		}
		*v = yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		return v
	}
	v := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, v)
	return v
}

// mapSet sets m[key] to a string, keeping the comments on an existing value.
func mapSet(m *yaml.Node, key, value string) {
	if v := mapGet(m, key); v != nil {
		v.Kind, v.Tag, v.Value, v.Style, v.Content = yaml.ScalarNode, "!!str", value, 0, nil
		return
	}
	m.Content = append(m.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value})
}

func mapDel(m *yaml.Node, key string) {
	if m == nil || m.Kind != yaml.MappingNode {
		return
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content = append(m.Content[:i], m.Content[i+2:]...)
			return
		}
	}
}

func scalarOf(m *yaml.Node, key string) string {
	if v := mapGet(m, key); v != nil && v.Kind == yaml.ScalarNode {
		return strings.TrimSpace(v.Value)
	}
	return ""
}

// migrateLegacy moves the old single account (dooray.host/token/web/fileHost,
// dooray.adminToken/adminHost, dooray.profile) into the profiles layout, the
// same way dooray-cli's own config writer does.
func migrateLegacy(root *yaml.Node) {
	d := mapGet(root, "dooray")
	prof := mapEnsure(mapEnsure(root, "profiles"), defaultProfile)
	for _, k := range []string{"host", "token", "web", "fileHost"} {
		if v := scalarOf(d, k); v != "" {
			mapSet(prof, k, v)
		}
		mapDel(d, k)
	}

	adminToken, adminHost := scalarOf(d, "adminToken"), scalarOf(d, "adminHost")
	if adminToken != "" || adminHost != "" {
		tenant := tenantOf(scalarOf(prof, "token"))
		if tenant == "" {
			tenant = tenantOf(adminToken)
		}
		if tenant != "" && adminToken != "" {
			admin := mapEnsure(mapEnsure(root, "admins"), tenant)
			if scalarOf(admin, "adminToken") == "" {
				mapSet(admin, "adminToken", adminToken)
				if adminHost != "" {
					mapSet(admin, "adminHost", adminHost)
				}
			}
		} else {
			if adminToken != "" {
				mapSet(prof, "adminToken", adminToken)
			}
			if adminHost != "" {
				mapSet(prof, "adminHost", adminHost)
			}
		}
		mapDel(d, "adminToken")
		mapDel(d, "adminHost")
	}

	def := mapEnsure(root, "default")
	if scalarOf(def, "profile") == "" {
		p := scalarOf(d, "profile")
		if p == "" {
			p = defaultProfile
		}
		mapSet(def, "profile", p)
	}
	mapDel(d, "profile")
}
