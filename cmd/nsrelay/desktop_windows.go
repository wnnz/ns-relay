//go:build windows

package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

const createNoWindow = 0x08000000

func maybeDetachBackground() bool {
	wantBg := false
	forwardArgs := make([]string, 0, len(os.Args))
	for _, arg := range os.Args[1:] {
		a := strings.ToLower(strings.TrimSpace(arg))
		if a == "--background" || a == "-background" || a == "--silent" || a == "-silent" {
			wantBg = true
			continue
		}
		forwardArgs = append(forwardArgs, arg)
	}
	if !wantBg || os.Getenv("NSRELAY_BG_CHILD") == "1" {
		return false
	}
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	cmd := exec.Command(exe, forwardArgs...)
	cmd.Dir = filepath.Dir(exe)
	cmd.Env = append(os.Environ(), "NSRELAY_BG_CHILD=1")
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
	if err := cmd.Start(); err != nil {
		log.Printf("启动后台无窗口进程失败: %v", err)
		return false
	}
	return true
}

func openLocalBrowser(rawURL string) {
	_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", rawURL).Start()
}

func pauseOnFatalIfDesktop(autoLocal bool) {
	if !autoLocal || os.Getenv("NSRELAY_BG_CHILD") == "1" {
		return
	}
	fmt.Fprint(os.Stderr, "\n按回车键退出...")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}

func relaunchUpdatedBinaryIfDesktop(target string) {
	if strings.TrimSpace(target) == "" {
		return
	}
	cmd := exec.Command(target)
	cmd.Dir = filepath.Dir(target)
	cmd.Env = append(os.Environ(), "OPEN_BROWSER=false")
	if os.Getenv("NSRELAY_BG_CHILD") == "1" {
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
	} else {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	}
	if err := cmd.Start(); err != nil {
		log.Printf("自动拉起新版本失败 (%s): %v", target, err)
		return
	}
	log.Printf("已自动拉起更新后的新版本进程: %s", target)
}
