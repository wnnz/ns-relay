//go:build !windows

package main

func maybeDetachBackground() bool { return false }

func openLocalBrowser(_ string) {}

func pauseOnFatalIfDesktop(_ bool) {}

func relaunchUpdatedBinaryIfDesktop(_ string) {}
