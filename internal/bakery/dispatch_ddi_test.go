package bakery_test

import (
	"context"
	"strings"
	"testing"

	"github.com/projectbluefin/knuckle/internal/bakery"
	"github.com/projectbluefin/knuckle/internal/model"
)

// #911: bluefin-ddi has no sysext catalog (the wizard skips StepSysext for
// DDI). FetchCatalogForOS must state that explicitly for the registered DDI
// target instead of falling through to the generic unsupported-OS error —
// so the contract is recorded where a future caller would look, not dependent
// on an unwritten guarantee that the wizard never asks.
func TestDispatchingClient_BluefinDDIHasNoCatalog(t *testing.T) {
	d := &bakery.DispatchingClient{
		Flatcar: &bakery.MockClient{Entries: []model.SysextEntry{{Name: "docker"}}},
		FCOS:    &bakery.MockClient{Entries: []model.SysextEntry{{Name: "podman"}}},
	}
	_, err := d.FetchCatalogForOS(context.Background(), "amd64", model.OSBluefinDDI)
	if err == nil {
		t.Fatal("expected error: bluefin-ddi has no sysext catalog")
	}
	if !strings.Contains(err.Error(), model.OSBluefinDDI) || !strings.Contains(err.Error(), "no sysext catalog") {
		t.Errorf("expected explicit no-catalog error naming %q, got: %v", model.OSBluefinDDI, err)
	}
}
