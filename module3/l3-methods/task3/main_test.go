package main

import "testing"

func newTestRegistry() Registry {
	return Registry{
		Devices: []Device{
			{ID: 1, Name: "Sensor", Config: DeviceConfig{Address: 10, Enabled: true}},
			{ID: 2, Name: "Motor", Config: DeviceConfig{Address: 20, Enabled: false}},
			{ID: 3, Name: "Drive", Config: DeviceConfig{Address: 30, Enabled: true}},
		},
	}
}

func TestAdd(t *testing.T) {
	r := Registry{}

	for id := 1; id <= 3; id++ {
		if !r.Add(Device{ID: id}) {
			t.Fatalf("Add: failed to add ID %d", id)
		}
	}

	if r.Count() != 3 {
		t.Errorf("Count: expected 3, got %d", r.Count())
	}

	for _, id := range []int{1, 0, -1} {
		if r.Add(Device{ID: id}) {
			t.Errorf("Add: accepted invalid or duplicate ID %d", id)
		}
	}

	if len(r.Devices) != 3 {
		t.Error("Add: registry changed after rejected operation")
	}

	for i, d := range r.Devices {
		if d.ID != i+1 {
			t.Error("Add: incorrect device order")
		}
	}
}

func TestFind(t *testing.T) {
	r := newTestRegistry()

	for i := range r.Devices {
		id := r.Devices[i].ID
		d := r.Find(id)

		if d != &r.Devices[i] {
			t.Errorf("Find: incorrect pointer for ID %d", id)
		}
	}

	for _, id := range []int{0, -1, 999} {
		if r.Find(id) != nil {
			t.Errorf("Find: expected nil for ID %d", id)
		}
	}
}

func TestDeviceSetEnabled(t *testing.T) {
	d := Device{}

	if d.IsEnabled() {
		t.Error("IsEnabled: expected false")
	}

	if !d.SetEnabled(true) {
		t.Error("SetEnabled: expected true")
	}

	if !d.Config.Enabled || !d.IsEnabled() {
		t.Error("SetEnabled: device was not enabled")
	}

	if !d.SetEnabled(false) {
		t.Error("SetEnabled: expected true")
	}

	if d.Config.Enabled || d.IsEnabled() {
		t.Error("SetEnabled: device was not disabled")
	}
}

func TestRegistrySetEnabled(t *testing.T) {
	r := newTestRegistry()

	if !r.SetEnabled(2, true) {
		t.Fatal("Registry.SetEnabled: expected true")
	}

	if !r.Devices[1].IsEnabled() {
		t.Error("Registry.SetEnabled: original device was not enabled")
	}

	if !r.SetEnabled(2, false) {
		t.Error("Registry.SetEnabled: expected true")
	}

	if r.Devices[1].IsEnabled() {
		t.Error("Registry.SetEnabled: device was not disabled")
	}

	before := newTestRegistry()

	for _, id := range []int{0, -1, 999} {
		if r.SetEnabled(id, true) {
			t.Errorf("Registry.SetEnabled: accepted ID %d", id)
		}
	}

	for i := range before.Devices {
		if r.Devices[i] != before.Devices[i] {
			t.Error("Registry.SetEnabled: unexpected device modification")
		}
	}
}

func TestRemove(t *testing.T) {
	cases := []struct {
		name string
		id   int
		want []int
	}{
		{"First", 1, []int{2, 3}},
		{"Middle", 2, []int{1, 3}},
		{"Last", 3, []int{1, 2}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newTestRegistry()

			if !r.Remove(tc.id) {
				t.Fatal("Remove: expected true")
			}

			if len(r.Devices) != 2 || r.Count() != 2 {
				t.Fatal("Remove: expected 2 devices")
			}

			for i, id := range tc.want {
				if r.Devices[i].ID != id {
					t.Errorf(
						"Remove: index %d, expected ID %d, got %d",
						i, id, r.Devices[i].ID,
					)
				}
			}

			if r.Find(tc.id) != nil {
				t.Error("Remove: deleted device still exists")
			}

			if r.Remove(tc.id) {
				t.Error("Remove: repeated removal returned true")
			}

			if len(r.Devices) != 2 {
				t.Error("Remove: repeated removal changed registry")
			}
		})
	}
}

func TestRemoveInvalidID(t *testing.T) {
	r := newTestRegistry()
	before := newTestRegistry()

	for _, id := range []int{0, -1, 999} {
		if r.Remove(id) {
			t.Errorf("Remove: accepted ID %d", id)
		}
	}

	if len(r.Devices) != len(before.Devices) {
		t.Fatal("Remove: registry length changed")
	}

	for i := range before.Devices {
		if r.Devices[i] != before.Devices[i] {
			t.Error("Remove: registry contents changed")
		}
	}
}

func TestRemoveOnlyDevice(t *testing.T) {
	r := Registry{
		Devices: []Device{{ID: 1}},
	}

	if !r.Remove(1) {
		t.Fatal("Remove: failed to remove the only device")
	}

	if r.Count() != 0 || len(r.Devices) != 0 {
		t.Error("Remove: expected empty registry")
	}
}

func TestEmptyRegistry(t *testing.T) {
	r := Registry{}

	if r.Count() != 0 {
		t.Error("Count: expected 0")
	}

	if r.Find(1) != nil {
		t.Error("Find: expected nil")
	}

	if r.Remove(1) {
		t.Error("Remove: expected false")
	}

	if r.SetEnabled(1, true) {
		t.Error("SetEnabled: expected false")
	}
}

func TestNilReceivers(t *testing.T) {
	var r *Registry
	var d *Device

	if r.Add(Device{ID: 1}) {
		t.Error("nil Registry.Add: expected false")
	}

	if r.Find(1) != nil {
		t.Error("nil Registry.Find: expected nil")
	}

	if r.Remove(1) {
		t.Error("nil Registry.Remove: expected false")
	}

	if r.SetEnabled(1, true) {
		t.Error("nil Registry.SetEnabled: expected false")
	}

	if d.SetEnabled(true) {
		t.Error("nil Device.SetEnabled: expected false")
	}
}
