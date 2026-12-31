//go:build windows

package hal

import (
	"errors"
	"runtime"
	"sync"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

const (
	hrSFalse         uint32 = 0x00000001
	hrRPCChangedMode uint32 = 0x80010106
)

// initCOMApartment initializes COM on the current OS thread, tolerating
// S_FALSE (already initialized in same apartment) and RPC_E_CHANGED_MODE
// (already initialized in the opposite apartment).
func initCOMApartment(coinit uint32) (needUninit bool, err error) {
	err = ole.CoInitializeEx(0, coinit)
	if err == nil {
		return true, nil
	}
	var oleErr *ole.OleError
	if errors.As(err, &oleErr) {
		switch uint32(oleErr.Code()) {
		case hrSFalse:
			return true, nil
		case hrRPCChangedMode:
			return false, nil
		}
	}
	return false, err
}

type comJob struct {
	fn   func(svc *ole.IDispatch) error
	done chan error
}

// comWorker serializes all COM/WMI calls onto a single OS-thread-locked goroutine.
type comWorker struct {
	namespace string
	jobs      chan comJob
	closeOnce sync.Once
	closed    chan struct{}
	ready     chan error
}

func newCOMWorker() (*comWorker, error) {
	return newCOMWorkerNS(`root\wmi`)
}

func newCOMWorkerNS(namespace string) (*comWorker, error) {
	w := &comWorker{
		namespace: namespace,
		jobs:      make(chan comJob),
		closed:    make(chan struct{}),
		ready:     make(chan error, 1),
	}
	go w.loop()
	if err := <-w.ready; err != nil {
		return nil, err
	}
	return w, nil
}

func (w *comWorker) loop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	needUninit, err := initCOMApartment(ole.COINIT_MULTITHREADED)
	if err != nil {
		w.ready <- err
		return
	}
	if needUninit {
		defer ole.CoUninitialize()
	}

	unknown, err := oleutil.CreateObject("WbemScripting.SWbemLocator")
	if err != nil {
		w.ready <- err
		return
	}
	defer unknown.Release()

	locator, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		w.ready <- err
		return
	}
	defer locator.Release()

	svcRaw, err := oleutil.CallMethod(locator, "ConnectServer", nil, w.namespace)
	if err != nil {
		w.ready <- err
		return
	}
	svc := svcRaw.ToIDispatch()
	defer svc.Release()

	w.ready <- nil

	for {
		select {
		case job := <-w.jobs:
			job.done <- job.fn(svc)
		case <-w.closed:
			return
		}
	}
}

func (w *comWorker) do(fn func(svc *ole.IDispatch) error) error {
	done := make(chan error, 1)
	select {
	case <-w.closed:
		return errors.New("com worker closed")
	case w.jobs <- comJob{fn: fn, done: done}:
	}
	select {
	case <-w.closed:
		return errors.New("com worker closed")
	case err := <-done:
		return err
	}
}

func (w *comWorker) Close() error {
	w.closeOnce.Do(func() {
		close(w.closed)
	})
	return nil
}
