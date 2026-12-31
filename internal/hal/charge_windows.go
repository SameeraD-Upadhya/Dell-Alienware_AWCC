//go:build windows

package hal

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

const (
	dellBIOSNamespace = `root\dcim\sysman\biosattributes`
	attrChargeCfg     = "PrimaryBattChargeCfg"
	attrCustomStart   = "CustomChargeStart"
	attrCustomStop    = "CustomChargeStop"
)

// Compile-time allowlist of BIOS attribute names G15Ctrl may write.
var allowedBIOSChargeAttrs = map[string]bool{
	attrChargeCfg:   true,
	attrCustomStart: true,
	attrCustomStop:  true,
}

var (
	kernel32Power          = syscall.NewLazyDLL("kernel32.dll")
	procGetSystemPowerStat = kernel32Power.NewProc("GetSystemPowerStatus")
)

type systemPowerStatus struct {
	ACLineStatus        byte
	BatteryFlag         byte
	BatteryLifePercent  byte
	SystemStatusFlag    byte
	BatteryLifeTime     uint32
	BatteryFullLifeTime uint32
}

func readWindowsPowerStatus() (pct int, acOnline, charging bool) {
	var sps systemPowerStatus
	r, _, _ := procGetSystemPowerStat.Call(uintptr(unsafe.Pointer(&sps)))
	if r == 0 {
		return -1, false, false
	}
	pct = -1
	if sps.BatteryLifePercent <= 100 {
		pct = int(sps.BatteryLifePercent)
	}
	acOnline = sps.ACLineStatus == 1
	charging = (sps.BatteryFlag & 0x08) != 0
	return pct, acOnline, charging
}

// WindowsChargeBackend manages Dell battery charging modes via
// root\dcim\sysman\biosattributes (verified on Dell G15 5530 BIOS 1.37.0).
type WindowsChargeBackend struct {
	opMu   sync.Mutex
	worker *comWorker
	caps   ChargeCapabilities
}

// OpenPlatformChargeBackend opens the Windows Dell BIOS charging backend,
// falling back gracefully to NoopChargeBackend when unavailable.
func OpenPlatformChargeBackend() ChargeBackend {
	cb, err := NewWindowsChargeBackend()
	if err != nil {
		return NoopChargeBackend{}
	}
	return cb
}

// NewWindowsChargeBackend connects to root\dcim\sysman\biosattributes and
// discovers PrimaryBattChargeCfg and custom threshold bounds.
func NewWindowsChargeBackend() (ChargeBackend, error) {
	w, err := newCOMWorkerNS(dellBIOSNamespace)
	if err != nil {
		return nil, fmt.Errorf("connect %s: %w", dellBIOSNamespace, err)
	}

	b := &WindowsChargeBackend{worker: w}
	st, err := b.readBIOS()
	if err != nil {
		_ = w.Close()
		return nil, fmt.Errorf("read BIOS charging config: %w", err)
	}
	if !st.Supported {
		_ = w.Close()
		return nil, fmt.Errorf("PrimaryBattChargeCfg not exposed on this firmware")
	}
	b.caps = ChargeCapabilities{
		Supported: true,
		Modes:     st.Modes,
		MinStart:  st.MinStart,
		MaxStart:  st.MaxStart,
		MinStop:   st.MinStop,
		MaxStop:   st.MaxStop,
	}
	return b, nil
}

func (b *WindowsChargeBackend) ReadCharge() (ChargeStatus, error) {
	b.opMu.Lock()
	defer b.opMu.Unlock()
	st, err := b.readBIOS()
	if err != nil {
		return ChargeStatus{}, err
	}
	pct, acOnline, charging := readWindowsPowerStatus()
	st.BatteryPct = pct
	st.ACOnline = acOnline
	st.Charging = charging
	return st, nil
}

func (b *WindowsChargeBackend) readBIOS() (ChargeStatus, error) {
	st := ChargeStatus{
		MinStart:   DefaultMinChargeStart,
		MaxStart:   DefaultMaxChargeStart,
		MinStop:    DefaultMinChargeStop,
		MaxStop:    DefaultMaxChargeStop,
		BatteryPct: -1,
	}
	err := b.worker.do(func(svc *ole.IDispatch) error {
		enumSetRaw, err := oleutil.CallMethod(svc, "ExecQuery", "SELECT AttributeName, CurrentValue, PossibleValue FROM EnumerationAttribute WHERE AttributeName = '"+attrChargeCfg+"'")
		if err != nil {
			return err
		}
		enumSet := enumSetRaw.ToIDispatch()
		defer enumSet.Release()

		if err := forEachWMIObject(enumSet, func(obj *ole.IDispatch) error {
			curV, err := oleutil.GetProperty(obj, "CurrentValue")
			if err != nil {
				return err
			}
			st.Mode = ChargeMode(strings.TrimSpace(curV.ToString()))
			_ = curV.Clear()

			posV, err := oleutil.GetProperty(obj, "PossibleValue")
			if err == nil {
				if arr := posV.ToArray(); arr != nil {
					var modes []ChargeMode
					for _, val := range arr.ToValueArray() {
						if s, ok := val.(string); ok {
							modes = append(modes, ChargeMode(strings.TrimSpace(s)))
						}
					}
					st.Modes = OrderChargeModes(modes)
				}
				_ = posV.Clear()
			}
			st.Supported = len(st.Modes) > 0
			if !st.Supported && b.caps.Supported {
				st.Modes = append([]ChargeMode(nil), b.caps.Modes...)
				st.Supported = true
			}
			return nil
		}); err != nil {
			return err
		}

		if !st.Supported {
			return nil
		}

		intSetRaw, err := oleutil.CallMethod(svc, "ExecQuery", "SELECT AttributeName, CurrentValue, LowerBound, UpperBound FROM IntegerAttribute WHERE AttributeName = '"+attrCustomStart+"' OR AttributeName = '"+attrCustomStop+"'")
		if err != nil {
			return nil
		}
		intSet := intSetRaw.ToIDispatch()
		defer intSet.Release()

		_ = forEachWMIObject(intSet, func(obj *ole.IDispatch) error {
			nameV, err := oleutil.GetProperty(obj, "AttributeName")
			if err != nil {
				return nil
			}
			name := strings.TrimSpace(nameV.ToString())
			_ = nameV.Clear()

			cur := getIntProp(obj, "CurrentValue")
			lo := getIntProp(obj, "LowerBound")
			hi := getIntProp(obj, "UpperBound")

			switch name {
			case attrCustomStart:
				st.CustomStart = cur
				if lo > 0 {
					st.MinStart = lo
				}
				if hi > 0 {
					st.MaxStart = hi
				}
			case attrCustomStop:
				st.CustomStop = cur
				if lo > 0 {
					st.MinStop = lo
				}
				if hi > 0 {
					st.MaxStop = hi
				}
			}
			return nil
		})
		return nil
	})
	if err != nil {
		return ChargeStatus{}, err
	}
	return st, nil
}

func (b *WindowsChargeBackend) SetChargeMode(mode ChargeMode, customStart, customStop int) error {
	b.opMu.Lock()
	defer b.opMu.Unlock()
	if err := ValidateChargeRequest(b.caps, mode, customStart, customStop); err != nil {
		return err
	}
	cur, err := b.readBIOS()
	if err != nil {
		return fmt.Errorf("read current charge config: %w", err)
	}

	// PrimaryBattChargeCfg must be set to Custom before CustomChargeStart/Stop
	// because firmware marks those attributes ReadOnlyIfNot:PrimaryBattChargeCfg=Custom.
	modeSwitched := false
	if cur.Mode != mode {
		if err := b.setAttr(attrChargeCfg, string(mode)); err != nil {
			return fmt.Errorf("set %s=%s: %w", attrChargeCfg, mode, err)
		}
		modeSwitched = true
	}

	if mode == ChargeModeCustom {
		setWithRetry := func(attr, val string) error {
			err := b.setAttr(attr, val)
			if err != nil && modeSwitched {
				time.Sleep(150 * time.Millisecond)
				err = b.setAttr(attr, val)
			}
			return err
		}
		writeStop := func() error {
			if customStop != cur.CustomStop {
				if err := setWithRetry(attrCustomStop, strconv.Itoa(customStop)); err != nil {
					return fmt.Errorf("set %s=%d: %w", attrCustomStop, customStop, err)
				}
			}
			return nil
		}
		writeStart := func() error {
			if customStart != cur.CustomStart {
				if err := setWithRetry(attrCustomStart, strconv.Itoa(customStart)); err != nil {
					return fmt.Errorf("set %s=%d: %w", attrCustomStart, customStart, err)
				}
			}
			return nil
		}
		if ChargeThresholdWriteOrder(cur.CustomStart, cur.CustomStop, customStart, customStop) {
			if err := writeStop(); err != nil {
				return err
			}
			if err := writeStart(); err != nil {
				return err
			}
		} else {
			if err := writeStart(); err != nil {
				return err
			}
			if err := writeStop(); err != nil {
				return err
			}
		}
	}

	// Mandatory read-back verification.
	got, err := b.readBIOS()
	if err != nil {
		return fmt.Errorf("read back charge config: %w", err)
	}
	if got.Mode != mode {
		return fmt.Errorf("charge mode read-back mismatch: wrote %s, read %s", mode, got.Mode)
	}
	if mode == ChargeModeCustom && (got.CustomStart != customStart || got.CustomStop != customStop) {
		return fmt.Errorf("custom charge threshold read-back mismatch: wrote %d-%d%%, read %d-%d%%", customStart, customStop, got.CustomStart, got.CustomStop)
	}
	return nil
}

func (b *WindowsChargeBackend) setAttr(name, value string) error {
	if !allowedBIOSChargeAttrs[name] {
		return fmt.Errorf("refusing write to non-allowlisted BIOS attribute %q", name)
	}
	return b.worker.do(func(svc *ole.IDispatch) error {
		setRaw, err := oleutil.CallMethod(svc, "ExecQuery", "SELECT * FROM BIOSAttributeInterface")
		if err != nil {
			return err
		}
		set := setRaw.ToIDispatch()
		defer set.Release()

		found := false
		var lastErr error
		err = forEachWMIObject(set, func(inst *ole.IDispatch) error {
			if found {
				return nil
			}
			found = true
			status, err := execSetAttribute(inst, name, value, []byte{0})
			if err != nil || status == 2 {
				status2, err2 := execSetAttribute(inst, name, value, nil)
				if err2 == nil {
					status, err = status2, nil
				} else if err != nil {
					lastErr = err
					return err
				}
			}
			if err != nil {
				lastErr = err
				return err
			}
			if status != 0 {
				lastErr = biosStatusError(status)
				return lastErr
			}
			return nil
		})
		if err != nil {
			return err
		}
		if !found {
			return fmt.Errorf("BIOSAttributeInterface instance not found")
		}
		return lastErr
	})
}

func execSetAttribute(inst *ole.IDispatch, name, value string, secHandle []byte) (int32, error) {
	methodsRaw, err := oleutil.GetProperty(inst, "Methods_")
	if err != nil {
		return 0, err
	}
	methods := methodsRaw.ToIDispatch()
	defer methods.Release()

	mRaw, err := oleutil.CallMethod(methods, "Item", "SetAttribute")
	if err != nil {
		return 0, err
	}
	m := mRaw.ToIDispatch()
	defer m.Release()

	inRaw, err := oleutil.GetProperty(m, "InParameters")
	if err != nil {
		return 0, err
	}
	inObj := inRaw.ToIDispatch()
	defer inObj.Release()

	spawnRaw, err := oleutil.CallMethod(inObj, "SpawnInstance_")
	if err != nil {
		return 0, err
	}
	spawn := spawnRaw.ToIDispatch()
	defer spawn.Release()

	if _, err := oleutil.PutProperty(spawn, "AttributeName", name); err != nil {
		return 0, err
	}
	if _, err := oleutil.PutProperty(spawn, "AttributeValue", value); err != nil {
		return 0, err
	}
	if _, err := oleutil.PutProperty(spawn, "SecType", int32(0)); err != nil {
		return 0, err
	}
	if _, err := oleutil.PutProperty(spawn, "SecHndCount", int32(0)); err != nil {
		return 0, err
	}
	if secHandle != nil {
		if _, err := oleutil.PutProperty(spawn, "SecHandle", secHandle); err != nil {
			return 0, err
		}
	}

	outRaw, err := oleutil.CallMethod(inst, "ExecMethod_", "SetAttribute", spawn)
	if err != nil {
		return 0, err
	}
	out := outRaw.ToIDispatch()
	defer out.Release()

	statV, err := oleutil.GetProperty(out, "Status")
	if err != nil {
		return 0, err
	}
	defer statV.Clear()
	return int32(variantToInt(statV)), nil
}

func biosStatusError(code int32) error {
	switch code {
	case 1:
		return fmt.Errorf("BIOS rejected write (status 1: general failure)")
	case 2:
		return fmt.Errorf("BIOS rejected write (status 2: invalid parameter)")
	case 3:
		return fmt.Errorf("BIOS rejected write (Access Denied — a BIOS admin password may be set)")
	case 4:
		return fmt.Errorf("BIOS rejected write (status 4: not supported)")
	case 5:
		return fmt.Errorf("BIOS rejected write (status 5: memory/resource error)")
	default:
		return fmt.Errorf("BIOS rejected write (status %d)", code)
	}
}

func forEachWMIObject(set *ole.IDispatch, fn func(*ole.IDispatch) error) error {
	enumRaw, err := oleutil.GetProperty(set, "_NewEnum")
	if err != nil {
		return err
	}
	defer enumRaw.Clear()

	enum, err := enumRaw.ToIUnknown().IEnumVARIANT(ole.IID_IEnumVariant)
	if err != nil {
		return err
	}
	defer enum.Release()

	for {
		item, fetched, err := enum.Next(1)
		if err != nil || fetched == 0 {
			break
		}
		disp := item.ToIDispatch()
		cbErr := fn(disp)
		disp.Release()
		_ = item.Clear()
		if cbErr != nil {
			return cbErr
		}
	}
	return nil
}

func getIntProp(obj *ole.IDispatch, name string) int {
	v, err := oleutil.GetProperty(obj, name)
	if err != nil {
		return 0
	}
	defer v.Clear()
	return variantToInt(v)
}

func variantToInt(v *ole.VARIANT) int {
	if v == nil {
		return 0
	}
	switch v.VT {
	case ole.VT_I1, ole.VT_I2, ole.VT_I4, ole.VT_I8:
		return int(v.Val)
	case ole.VT_UI1, ole.VT_UI2, ole.VT_UI4, ole.VT_UI8:
		return int(uint64(v.Val))
	case ole.VT_BSTR:
		n, _ := strconv.Atoi(strings.TrimSpace(v.ToString()))
		return n
	default:
		if n, err := strconv.Atoi(strings.TrimSpace(v.ToString())); err == nil {
			return n
		}
		return int(v.Val)
	}
}

func (b *WindowsChargeBackend) Close() error {
	if b.worker != nil {
		return b.worker.Close()
	}
	return nil
}
