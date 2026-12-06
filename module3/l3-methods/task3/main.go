package main

type DeviceConfig struct {
	Address int
	Enabled bool
}

type Device struct {
	ID     int
	Name   string
	Config DeviceConfig
}

type Registry struct {
	Devices []Device
}

func (r Registry) Count() int {
	return len(r.Devices)
}

func (d *Device) SetEnabled(enabled bool) bool {
	if d == nil {
		return false
	}
	d.Config.Enabled = enabled
	return true
}

func (d Device) IsEnabled() bool {
	return d.Config.Enabled
}

func (r *Registry) Add(d Device) bool {
	if r == nil || d.ID <= 0 {
		return false
	}
	for _, v := range r.Devices {
		if v.ID == d.ID {
			return false
		}
	}
	r.Devices = append(r.Devices, d)
	return true
}

func (r *Registry) Find(id int) *Device {
	if r == nil || id <= 0 {
		return nil
	}
	for index := range r.Devices {
		if r.Devices[index].ID == id {
			return &(r.Devices[index])
		}
	}
	return nil
}

func (r *Registry) SetEnabled(id int, enabled bool) bool {
	d := r.Find(id)
	return d.SetEnabled(enabled)
}

func (r *Registry) Remove(id int) bool {
	if r == nil || id <= 0 {
		return false
	}
	for index := range r.Devices {
		if r.Devices[index].ID == id {
			r.Devices = append(r.Devices[:index], r.Devices[index+1:]...)
			return true
		}
	}
	return false
}

func main() {

}
