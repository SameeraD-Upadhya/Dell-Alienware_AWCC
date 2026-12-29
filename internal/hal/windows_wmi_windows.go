//go:build windows

package hal

import (
	"fmt"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

// NewWindowsWMICaller returns a WMICaller bound to root\wmi:AWCCWmiMethodFunction
// running on a single locked COM thread. Call the returned close func when done.
func NewWindowsWMICaller() (WMICaller, func() error, error) {
	w, err := newCOMWorker()
	if err != nil {
		return nil, nil, err
	}

	call := func(method string, arg2 uint32) (uint32, error) {
		var result uint32
		err := w.do(func(svc *ole.IDispatch) error {
			instRaw, err := oleutil.CallMethod(svc, "Get", `AWCCWmiMethodFunction.InstanceName="ACPI\\PNP0C14\\AWCC_0"`)
			if err != nil {
				return fmt.Errorf("get AWCC instance: %w", err)
			}
			inst := instRaw.ToIDispatch()
			defer inst.Release()

			methodsRaw, err := oleutil.GetProperty(inst, "Methods_")
			if err != nil {
				return err
			}
			methods := methodsRaw.ToIDispatch()
			defer methods.Release()

			mRaw, err := oleutil.CallMethod(methods, "Item", method)
			if err != nil {
				return err
			}
			m := mRaw.ToIDispatch()
			defer m.Release()

			inRaw, err := oleutil.GetProperty(m, "InParameters")
			if err != nil {
				return err
			}
			inObj := inRaw.ToIDispatch()
			defer inObj.Release()

			spawnRaw, err := oleutil.CallMethod(inObj, "SpawnInstance_")
			if err != nil {
				return err
			}
			spawn := spawnRaw.ToIDispatch()
			defer spawn.Release()

			if _, err := oleutil.PutProperty(spawn, "arg2", int32(arg2)); err != nil {
				return err
			}

			outRaw, err := oleutil.CallMethod(inst, "ExecMethod_", method, spawn)
			if err != nil {
				return err
			}
			out := outRaw.ToIDispatch()
			defer out.Release()

			argr, err := oleutil.GetProperty(out, "argr")
			if err != nil {
				return err
			}
			result = uint32(argr.Val)
			return nil
		})
		return result, err
	}

	return call, w.Close, nil
}
