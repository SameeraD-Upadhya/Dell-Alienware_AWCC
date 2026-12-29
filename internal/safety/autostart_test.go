package safety

import "testing"

func TestIsAdminProtectedPathWithRoots(t *testing.T) {
	roots := []string{`C:\Program Files`, `C:\Program Files (x86)`}

	if !IsAdminProtectedPathWithRoots(`C:\Program Files\G15Ctrl\g15ctrl.exe`, roots) {
		t.Fatal("expected Program Files path accepted")
	}
	if !IsAdminProtectedPathWithRoots(`c:\program files (x86)\G15Ctrl\g15ctrl.exe`, roots) {
		t.Fatal("expected Program Files (x86) case-insensitive path accepted")
	}
	for _, bad := range []string{
		`C:\Users\demo\Downloads\g15ctrl.exe`,
		`C:\Program FilesEvil\g15ctrl.exe`,
		`C:\Temp\g15ctrl.exe`,
		`D:\Projects\g15ctrl.exe`,
		``,
	} {
		if IsAdminProtectedPathWithRoots(bad, roots) {
			t.Errorf("expected %q rejected", bad)
		}
	}
}
