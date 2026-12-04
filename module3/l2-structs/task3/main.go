package main

import "fmt"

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

func addDevice(r *Registry, d Device) bool {
	if d.ID <= 0 || r == nil {
		return false
	}
	for _, device := range r.Devices {
		if d.ID == device.ID {
			return false
		}
	}
	r.Devices = append(r.Devices, d)
	return true
}
func findDevice(r *Registry, id int) *Device {
	if id < 0 || r == nil {
		return nil
	}
	for index, v := range r.Devices {
		if v.ID == id {
			return &(r.Devices[index])
		}
	}
	return nil
}

func setEnabled(r *Registry, id int, enabled bool) bool {
	if id < 0 || r == nil {
		return false
	}
	d := findDevice(r, id)
	if d == nil {
		return false
	}
	d.Config.Enabled = enabled
	return false
}

func removeDevice(r *Registry, id int) bool {
	if id < 0 || r == nil {
		return false
	}
	for index, d := range r.Devices {
		if d.ID == id {
			r.Devices = append(r.Devices[:index], r.Devices[index+1:]...)
			return true
		}
	}
	return false
}

func checkFunc() {
	reg := Registry{}
	var p *Registry
	c := Registry{}
	fmt.Println(addDevice(p, Device{ID: 1, Name: "Sensor", Config: DeviceConfig{Address: 1, Enabled: true}}))

	fmt.Println(addDevice(&reg, Device{ID: 1, Name: "Sensor", Config: DeviceConfig{Address: 1, Enabled: true}}))
	fmt.Println(addDevice(&reg, Device{ID: 2, Name: "Sensor", Config: DeviceConfig{Address: 2, Enabled: false}}))
	fmt.Println(addDevice(&reg, Device{ID: 3, Name: "Sensor", Config: DeviceConfig{Address: 3, Enabled: true}}))
	fmt.Println(addDevice(&reg, Device{ID: 1, Name: "Sensor", Config: DeviceConfig{Address: 1, Enabled: true}}))
	fmt.Println(addDevice(&reg, Device{ID: 0, Name: "Sensor", Config: DeviceConfig{Address: 1, Enabled: true}}))
	fmt.Println(reg.Devices[1].Config.Enabled)
	fmt.Println(setEnabled(&reg, 2, true))
	fmt.Println(reg.Devices[1].Config.Enabled)
	fmt.Println(setEnabled(&reg, 999, true))
	fmt.Println(findDevice(&reg, 999))
	fmt.Println(removeDevice(&reg, 1))
	fmt.Println(reg)
	addDevice(&reg, Device{ID: 1, Name: "Sensor", Config: DeviceConfig{Address: 1, Enabled: true}})
	fmt.Println(removeDevice(&reg, 2))
	fmt.Println(reg)
	addDevice(&reg, Device{ID: 2, Name: "Sensor", Config: DeviceConfig{Address: 2, Enabled: false}})
	fmt.Println(removeDevice(&reg, 3))
	fmt.Println(reg)
	addDevice(&reg, Device{ID: 3, Name: "Sensor", Config: DeviceConfig{Address: 3, Enabled: true}})
	fmt.Println(removeDevice(&reg, 3))
	fmt.Println(removeDevice(&reg, 3))
	fmt.Println(removeDevice(p, 3))
	addDevice(&reg, Device{ID: 3, Name: "Sensor", Config: DeviceConfig{Address: 3, Enabled: true}})
	fmt.Printf("%p, %p\n", findDevice(&reg, 3), &reg.Devices[2])
	fmt.Println(findDevice(p, 2))
	fmt.Println(setEnabled(p, 1, true))
	fmt.Println(findDevice(p, 1))
	fmt.Println(removeDevice(p, 1))
	fmt.Println(findDevice(&c, 1))
	fmt.Println(removeDevice(&c, 1))

}

func main() {
	checkFunc()
}
