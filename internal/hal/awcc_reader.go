package hal

import "fmt"

// AWCCReader implements read-only AWCC WMI discovery and telemetry over ReadOnlyInvoker.
type AWCCReader struct {
	inv *ReadOnlyInvoker
}

func NewAWCCReader(call WMICaller) *AWCCReader {
	return &AWCCReader{inv: NewReadOnlyInvoker(call)}
}

// Discover reads fan, sensor, and profile counts and IDs at run time.
func (r *AWCCReader) Discover() (Capabilities, error) {
	counts, err := r.inv.Call(MethodThermalInfo, 0x02, 0, 0)
	if err != nil {
		return Capabilities{}, fmt.Errorf("discover counts: %w", err)
	}
	fanCount := int(counts & 0xFF)
	sensorCount := int((counts >> 8) & 0xFF)
	unknownCount := int((counts >> 16) & 0xFF)
	profileCount := int((counts >> 24) & 0xFF)

	var caps Capabilities
	idx := byte(0)

	for i := 0; i < fanCount; i++ {
		id, err := r.inv.Call(MethodThermalInfo, 0x03, idx, 0)
		idx++
		if err != nil {
			return Capabilities{}, fmt.Errorf("discover fan %d: %w", i, err)
		}
		fanID := byte(id & 0xFF)
		sensors, _ := r.discoverFanSensors(fanID)
		caps.Fans = append(caps.Fans, Fan{
			ID:      fanID,
			Name:    fmt.Sprintf("Fan 0x%02X", fanID),
			Sensors: sensors,
		})
	}

	for i := 0; i < sensorCount; i++ {
		id, err := r.inv.Call(MethodThermalInfo, 0x03, idx, 0)
		idx++
		if err != nil {
			return Capabilities{}, fmt.Errorf("discover sensor %d: %w", i, err)
		}
		sensorID := byte(id & 0xFF)
		caps.Sensors = append(caps.Sensors, Sensor{
			ID:   sensorID,
			Name: fmt.Sprintf("Sensor 0x%02X", sensorID),
		})
	}

	// Unknown block occupies indices between sensors and profiles in AWCC table.
	idx += byte(unknownCount)

	for i := 0; i < profileCount; i++ {
		id, err := r.inv.Call(MethodThermalInfo, 0x03, idx, 0)
		idx++
		if err != nil {
			return Capabilities{}, fmt.Errorf("discover profile %d: %w", i, err)
		}
		pid := byte(id & 0xFF)
		caps.Profiles = append(caps.Profiles, Profile{
			ID:   pid,
			Name: fmt.Sprintf("Profile 0x%02X", pid),
		})
	}

	if bal, err := r.inv.Call(MethodThermalInfo, 0x0A, 0, 0); err == nil {
		caps.BalancedID = byte(bal & 0xFF)
	}

	if len(caps.Fans) > 0 {
		if _, err := r.inv.Call(MethodThermalInfo, 0x0C, caps.Fans[0].ID, 0); err == nil {
			caps.HasBoost = true
		}
	}

	if _, err := r.inv.Call(MethodGameShiftStatus, 0x02, 0, 0); err == nil {
		caps.HasGameShift = true
	}

	return caps, nil
}

func (r *AWCCReader) discoverFanSensors(fanID byte) ([]byte, error) {
	count, err := r.inv.Call(MethodGetFanSensors, 0x01, fanID, 0)
	if err != nil {
		return nil, err
	}
	var out []byte
	for i := uint32(0); i < count && i < 8; i++ {
		sid, err := r.inv.Call(MethodGetFanSensors, 0x02, fanID, byte(i))
		if err != nil {
			break
		}
		out = append(out, byte(sid&0xFF))
	}
	return out, nil
}

func (r *AWCCReader) ReadTemp(sensorID byte) (int, error) {
	v, err := r.inv.Call(MethodThermalInfo, 0x04, sensorID, 0)
	if err != nil {
		return 0, err
	}
	return int(v), nil
}

func (r *AWCCReader) ReadRPM(fanID byte) (int, error) {
	v, err := r.inv.Call(MethodThermalInfo, 0x05, fanID, 0)
	if err != nil {
		return 0, err
	}
	return int(v), nil
}

func (r *AWCCReader) ReadProfile() (byte, error) {
	v, err := r.inv.Call(MethodThermalInfo, 0x0B, 0, 0)
	if err != nil {
		return 0, err
	}
	return byte(v & 0xFF), nil
}

func (r *AWCCReader) ReadBoost(fanID byte) (byte, error) {
	v, err := r.inv.Call(MethodThermalInfo, 0x0C, fanID, 0)
	if err != nil {
		return 0, err
	}
	return byte(v & 0xFF), nil
}

func (r *AWCCReader) ReadGameShift() (bool, error) {
	v, err := r.inv.Call(MethodGameShiftStatus, 0x02, 0, 0)
	if err != nil {
		return false, err
	}
	return v != 0, nil
}
