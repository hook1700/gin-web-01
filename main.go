package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	// 入口代理，实际执行 cmd/server/main.go
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	cmd := exec.Command("go", "run", filepath.Join(dir, "cmd", "server", "main.go"))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Printf("run cmd/server failed: %v\n", err)
		os.Exit(1)
	}
}
