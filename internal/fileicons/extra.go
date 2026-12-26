package fileicons

func init() {
	// Material Icon Theme's manifest maps "ets" via languageIds ("ets": "typescript")
	// rather than fileExtensions, while gen/main.go only reads fileExtensions.
	if _, ok := fileExtensions["ets"]; !ok {
		fileExtensions["ets"] = "typescript"
	}
	// uni-app x UTS / UVue use TypeScript and Vue icons respectively.
	if _, ok := fileExtensions["uts"]; !ok {
		fileExtensions["uts"] = "typescript"
	}
	if _, ok := fileExtensions["uvue"]; !ok {
		fileExtensions["uvue"] = "vue"
	}
}
