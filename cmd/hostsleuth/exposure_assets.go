package main

import "embed"

//go:embed web/exposure.js web/exposure.css
var exposureAssets embed.FS

func appendExposureAssets(appCSS, appJS []byte) ([]byte, []byte) {
	if css, err := exposureAssets.ReadFile("web/exposure.css"); err == nil {
		appCSS = append(appCSS, '\n')
		appCSS = append(appCSS, css...)
	}
	if js, err := exposureAssets.ReadFile("web/exposure.js"); err == nil {
		appJS = append(appJS, '\n')
		appJS = append(appJS, js...)
	}
	return appCSS, appJS
}
