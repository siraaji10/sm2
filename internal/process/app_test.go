package process

import (
	"testing"

	"github.com/abdorizak/sm2/internal/ipc"
)

func TestCommandLine(t *testing.T) {
	tests := []struct {
		name string
		spec ipc.AppSpec
		want string
	}{
		{
			name: "no config file",
			spec: ipc.AppSpec{Command: "./api"},
			want: "./api",
		},
		{
			name: "default flag",
			spec: ipc.AppSpec{Command: "./api", ConfigFile: "/etc/api.json"},
			want: "./api -config '/etc/api.json'",
		},
		{
			name: "custom flag",
			spec: ipc.AppSpec{Command: "./api", ConfigFile: "/etc/api.yaml", ConfigFlag: "--config"},
			want: "./api --config '/etc/api.yaml'",
		},
		{
			name: "path with spaces and quote",
			spec: ipc.AppSpec{Command: "./api", ConfigFile: "/opt/my app/it's.json"},
			want: `./api -config '/opt/my app/it'\''s.json'`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := &app{spec: tt.spec}
			if got := a.commandLine(); got != tt.want {
				t.Errorf("commandLine() = %q, want %q", got, tt.want)
			}
		})
	}
}
