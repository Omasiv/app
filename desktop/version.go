package main

import "strings"

// version is the app's version without a "v" prefix. A release build sets it:
//
//	go build -ldflags "-X main.version=1.2.3"
var version = "0.0.0-dev"

// updateRepository is the GitHub repository the in-app updater reads releases from.
const updateRepository = "omasiv/app"

// isDevBuild reports whether this is a development build, which never checks for updates.
func isDevBuild() bool {
	return strings.Contains(version, "-dev")
}

// dataFolderName is the folder under the OS config dir that holds the app's data, and the keychain
// service its sign-ins are stored under. A dev build has its own, so it never shares sites or
// sign-ins with a beta or stable install.
func dataFolderName() string {
	if isDevBuild() {
		return "omasiv-dev"
	}
	return "omasiv"
}
