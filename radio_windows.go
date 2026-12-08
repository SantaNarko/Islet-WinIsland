//go:build windows

package main

import (
	"os/exec"
	"strings"
	"sync"
	"syscall"
)

// radioPlayer plays the 10 FM stream with Windows' own media player
// (System.Windows.Media.MediaPlayer in a hidden PowerShell), so Islet needs
// no extra audio libraries.
type radioPlayer struct {
	mu  sync.Mutex
	cmd *exec.Cmd
}

func (p *radioPlayer) On() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.cmd != nil
}

func (p *radioPlayer) Start(url string, onExit func()) error {
	p.Stop()
	safe := strings.ReplaceAll(url, "'", "''")
	script := "Add-Type -AssemblyName PresentationCore;" +
		"$p=New-Object System.Windows.Media.MediaPlayer;" +
		"$p.Volume=1;$p.Open([Uri]'" + safe + "');$p.Play();" +
		"while($true){Start-Sleep -Seconds 1}"
	cmd := exec.Command("powershell.exe", "-Sta", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	if err := cmd.Start(); err != nil {
		return err
	}
	p.mu.Lock()
	p.cmd = cmd
	p.mu.Unlock()
	go func() {
		cmd.Wait()
		p.mu.Lock()
		if p.cmd == cmd {
			p.cmd = nil
		}
		p.mu.Unlock()
		if onExit != nil {
			onExit()
		}
	}()
	return nil
}

func (p *radioPlayer) Stop() {
	p.mu.Lock()
	cmd := p.cmd
	p.cmd = nil
	p.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		cmd.Process.Kill()
	}
}

func (a *app) clickRadio(arg string) {
	r := a.radio.Current()
	switch arg {
	case "play":
		if a.radioPlay.On() {
			a.radioPlay.Stop()
		} else if err := a.radioPlay.Start(r.StreamURL(), func() { a.dirty.Store(true) }); err != nil {
			messageBox(L("Nepavyko paleisti 10 FM: ")+err.Error(), appName)
		}
	case "open":
		shellOpen(a.hwnd, r.PageURL())
	}
}
