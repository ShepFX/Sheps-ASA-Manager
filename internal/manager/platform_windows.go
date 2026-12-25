package manager

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/ShepFX/sheps-asa-manager/internal/download"
	"github.com/ShepFX/sheps-asa-manager/internal/proc"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

func (i *instance) patch(context.Context, *store.Server) error { return nil }

// prerequisites installs the Microsoft runtimes a clean Windows Server lacks.
func (i *instance) prerequisites(ctx context.Context) error {
	sys := filepath.Join(os.Getenv("SystemRoot"), "System32")
	for _, p := range []struct{ name, probe, url, file, args string }{
		{"Visual C++ runtime", "vcruntime140_1.dll", "https://aka.ms/vs/17/release/vc_redist.x64.exe", "vc_redist.x64.exe", "/install /quiet /norestart"},
		{"DirectX runtime", "XAudio2_7.dll", "https://download.microsoft.com/download/1/7/1/1718CCC4-6315-4D8E-9543-8E28A4E18C4C/dxwebsetup.exe", "dxwebsetup.exe", "/Q"},
	} {
		if _, err := os.Stat(filepath.Join(sys, p.probe)); err == nil {
			continue
		}
		i.detail("Installing the "+p.name, -1)
		i.say("manager", "Installing the "+p.name+". Windows may ask for permission.")
		exe := filepath.Join(i.m.Store.Dir, "redist", p.file)
		err := download.File(ctx, p.url, exe, nil)
		if err == nil {
			// The path goes through the environment so it needs no quoting.
			cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command",
				"Start-Process -FilePath $env:REDIST_EXE -ArgumentList '"+p.args+"' -Verb RunAs -Wait")
			cmd.Env = append(os.Environ(), "REDIST_EXE="+exe)
			proc.Hide(cmd)
			err = cmd.Run()
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			i.say("manager", "Could not install the "+p.name+": "+err.Error())
		}
	}
	return nil
}
