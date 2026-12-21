//go:build windows

package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
)

func openLocalBrowser(rawURL string) {
	_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", rawURL).Start()
}

func pauseOnFatalIfDesktop(autoLocal bool) {
	if !autoLocal {
		return
	}
	fmt.Fprint(os.Stderr, "\n按回车键退出...")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}
