package filters

import "strings"

// Construit un map ville → état
func buildCityMap() map[string]string {
	citystate := CityAndState()
	citymap := make(map[string]string)
	for _, item := range citystate {
		for _, name := range item.Cities {
			citymap[strings.ToLower(name)] = item.State
		}
	}
	return citymap
}
