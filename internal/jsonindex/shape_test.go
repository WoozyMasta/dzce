// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package jsonindex

// Paths records all bound model paths for schema parity tests.
func (p *Shape) Paths() map[string]bool {
	seen := make(map[string]bool)

	var visit func(*Shape, string)

	visit = func(node *Shape, path string) {
		seen[path] = true

		if node == nil {
			return
		}

		if node.item != nil {
			visit(node.item, path+"[]")
		}

		for _, prop := range node.fields {
			visit(prop.child, path+"."+prop.name)
		}
	}

	visit(p, "$")

	return seen
}
