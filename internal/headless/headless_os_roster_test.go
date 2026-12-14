package headless

import (
	"strings"
	"testing"

	"github.com/projectbluefin/knuckle/internal/model"
)

// #911: the interactive TUI offers bluefin-ddi as a first-class target and
// install.DispatchingInstaller wires it, but headless Config.Validate rejected
// it — the two front ends disagreed about what the product supports. Headless
// must accept every OS in model.OSTargets(), and must reject the fields that
// are meaningless for bluefin-ddi (no channel/stream, no sysext catalog, no
// Flatcar update-engine/NVIDIA steps — the wizard skips all of those for DDI).

func validHeadlessConfig(os string) *Config {
	return &Config{
		OS:             os,
		Arch:           "amd64",
		Hostname:       "node01",
		Network:        NetworkConfig{Mode: "dhcp"},
		Users:          []UserConfig{{Username: "core", SSHKeys: []string{"ssh-ed25519 AAAAC3Nz test@test"}}},
		Disk:           "/dev/vdb",
		UpdateStrategy: "reboot",
	}
}

func TestValidate_AcceptsEveryRosterOS(t *testing.T) {
	for _, target := range model.OSTargets() {
		cfg := validHeadlessConfig(target.ID)
		if target.ID == model.OSFlatcar {
			cfg.Channel = "stable"
		}
		if target.ID == model.OSFCOS {
			cfg.Channel = "stable"
		}
		// bluefin-ddi has no channel; leave Channel empty.
		if err := cfg.Validate(); err != nil {
			t.Errorf("os %q: expected Validate to pass, got: %v", target.ID, err)
		}
	}
}

func TestValidate_BluefinDDIRejectsChannel(t *testing.T) {
	cfg := validHeadlessConfig(model.OSBluefinDDI)
	cfg.Channel = "stable"
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error: bluefin-ddi has no channel")
	}
	if !strings.Contains(err.Error(), "channel") {
		t.Errorf("expected channel error, got: %v", err)
	}
}

func TestValidate_BluefinDDIRejectsSysexts(t *testing.T) {
	cfg := validHeadlessConfig(model.OSBluefinDDI)
	cfg.Sysexts = []string{"docker"}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error: bluefin-ddi has no sysext catalog")
	}
	if !strings.Contains(err.Error(), "sysext") {
		t.Errorf("expected sysext error, got: %v", err)
	}
}

func TestValidate_BluefinDDIRejectsNvidiaDriverVersion(t *testing.T) {
	cfg := validHeadlessConfig(model.OSBluefinDDI)
	cfg.NvidiaDriverVersion = model.DefaultNvidiaDriverSeries
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error: NVIDIA driver series is Flatcar-only")
	}
	if !strings.Contains(err.Error(), "nvidia_driver_version") {
		t.Errorf("expected nvidia_driver_version error, got: %v", err)
	}
}

func TestValidate_BluefinDDIToInstallConfigKeepsOS(t *testing.T) {
	cfg := validHeadlessConfig(model.OSBluefinDDI)
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid bluefin-ddi config, got: %v", err)
	}
	if got := cfg.ToInstallConfig().OS; got != model.OSBluefinDDI {
		t.Errorf("ToInstallConfig().OS = %q, want %q", got, model.OSBluefinDDI)
	}
}
