package validate_test

import (
	"testing"

	"github.com/projectbluefin/knuckle/internal/model"
	"github.com/projectbluefin/knuckle/internal/validate"
)

// #911: bluefin-ddi has no channel/stream (the TUI skips channel selection
// for DDI and the DDI installer never reads Channel), so the consistency
// gate must not require one for DDI. Other OS targets still require a channel.
func TestCheckConsistency_BluefinDDINeedsNoChannel(t *testing.T) {
	cfg := &model.InstallConfig{
		OS:   model.OSBluefinDDI,
		Disk: model.DiskInfo{DevPath: "/dev/vdb"},
	}
	cfg.SSHKeys = []string{"ssh-ed25519 AAAAC3Nz test@test"}
	if err := validate.CheckConsistency(cfg); err != nil {
		t.Fatalf("bluefin-ddi without channel: expected pass, got: %v", err)
	}
}

func TestCheckConsistency_FlatcarStillNeedsChannel(t *testing.T) {
	cfg := &model.InstallConfig{
		OS:   model.OSFlatcar,
		Disk: model.DiskInfo{DevPath: "/dev/vdb"},
	}
	cfg.SSHKeys = []string{"ssh-ed25519 AAAAC3Nz test@test"}
	if err := validate.CheckConsistency(cfg); err == nil {
		t.Fatal("flatcar without channel: expected error")
	}
}
