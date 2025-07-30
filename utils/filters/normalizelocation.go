package filters

import "strings"

// Normalise un lieu : tout en minuscules + ajout de l'état si absent
func normalizeLocation(rawLocation string, citymap map[string]string) string {
	current := strings.ToLower(rawLocation)
	for name, state := range citymap {
		if strings.Contains(current, name) {
			if !strings.Contains(current, strings.ToLower(state)) {
				current += ", " + strings.ToLower(state)
				break
			}
		}
	}
	return current
}
