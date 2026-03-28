package permissions

import (
	"strings"
)

func check(actual, needed string) bool {
	if actual == "*" {
		return true
	}

	if actual == needed {
		return true
	}

	actualParts := strings.Split(actual, ".")
	neededParts := strings.Split(needed, ".")

	if len(actualParts) == len(neededParts) {
		matches := true

		for i := 0; i < len(actualParts); i++ {
			if actualParts[i] == "*" {
				continue
			}

			if actualParts[i] != neededParts[i] {
				matches = false
				break
			}
		}

		return matches
	}

	if len(actualParts) < len(neededParts) {
		matches := true
		lastWasWildcard := false

		for i := 0; i < len(actualParts); i++ {
			if actualParts[i] == "*" {
				lastWasWildcard = true
				continue
			}

			if actualParts[i] != neededParts[i] {
				matches = false
				break
			}
		}

		return matches && lastWasWildcard
	}

	return false
}

func Check(permissions []string, needed string) bool {
	for _, permission := range permissions {
		if check(permission, needed) {
			return true
		}
	}

	return false
}
