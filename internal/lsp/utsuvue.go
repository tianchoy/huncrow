package lsp

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// bundledUTSUvueServer resolves the UTS / UVue language server bundled inside
// Huncrow's app resources. It returns nil when the bundled assets or Node.js
// are unavailable, so the editor keeps working without those features.
func bundledUTSUvueServer() []string {
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	dir := filepath.Dir(exe)
	candidates := []string{
		filepath.Join(dir, "..", "Resources", "utsuvue", "src", "server.js"), // macOS .app bundle
		filepath.Join(dir, "resources", "utsuvue", "src", "server.js"),       // Linux / Windows install
		filepath.Join(dir, "utsuvue", "src", "server.js"),                    // dev build
	}
	server := ""
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			server = c
			break
		}
	}
	if server == "" {
		return nil
	}
	node := findNodeExecutable()
	if node == "" {
		return nil
	}
	return []string{node, server, "--stdio"}
}

func findNodeExecutable() string {
	if explicit := os.Getenv("HUNCROW_UTS_NODE"); explicit != "" {
		if _, err := exec.LookPath(explicit); err == nil {
			return explicit
		}
	}
	if found, err := exec.LookPath("node"); err == nil {
		return found
	}
	// GUI-launched apps on macOS and Windows often have a minimal PATH.
	var extras []string
	switch runtime.GOOS {
	case "darwin":
		extras = []string{"/usr/local/bin/node", "/opt/homebrew/bin/node", "/usr/bin/node"}
	case "windows":
		extras = []string{`C:\Program Files\nodejs\node.exe`}
	}
	for _, p := range extras {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}
