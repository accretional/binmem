//go:build linux

package binmem

import (
	"testing"

	"golang.org/x/sys/unix"
)

// TestFlagValuesMatchKernel is the drift guard: our exported MemfdFlags
// constants must equal the kernel's MFD_* bits, since they are passed straight
// through to memfd_create(2). If x/sys or the kernel ever renumbers these, this
// fails loudly instead of silently sending the wrong flags to the syscall.
func TestFlagValuesMatchKernel(t *testing.T) {
	cases := []struct {
		name string
		got  MemfdFlags
		want int
	}{
		{"CloseOnExec", CloseOnExec, unix.MFD_CLOEXEC},
		{"AllowSealing", AllowSealing, unix.MFD_ALLOW_SEALING},
		{"HugeTLB", HugeTLB, unix.MFD_HUGETLB},
		{"NoExecSeal", NoExecSeal, unix.MFD_NOEXEC_SEAL},
		{"Exec", Exec, unix.MFD_EXEC},
	}
	for _, c := range cases {
		if int(c.got) != c.want {
			t.Errorf("%s = %#x, want kernel value %#x", c.name, int(c.got), c.want)
		}
	}
}

func TestMemfdFlagsHas(t *testing.T) {
	f := CloseOnExec | AllowSealing

	if !f.Has(CloseOnExec) {
		t.Error("Has(CloseOnExec) = false, want true")
	}
	if !f.Has(AllowSealing) {
		t.Error("Has(AllowSealing) = false, want true")
	}
	if !f.Has(CloseOnExec | AllowSealing) {
		t.Error("Has(CloseOnExec|AllowSealing) = false, want true")
	}
	if f.Has(HugeTLB) {
		t.Error("Has(HugeTLB) = true, want false")
	}
	// Has requires ALL bits of x to be present, not just any.
	if CloseOnExec.Has(CloseOnExec | AllowSealing) {
		t.Error("CloseOnExec.Has(CloseOnExec|AllowSealing) = true, want false")
	}
}

// TestImmutableMemFd verifies that contents round-trip, the immutability seals
// are applied, and writes are rejected after sealing.
func TestImmutableMemFd(t *testing.T) {
	want := []byte(newUUIDv4(t))

	fd, err := ImmutableMemFd(want, "immutable-test")
	if err != nil {
		t.Fatalf("ImmutableMemFd: %v", err)
	}
	defer unix.Close(fd)

	got, err := readFD(fd)
	if err != nil {
		t.Fatalf("read memfd: %v", err)
	}
	if string(got) != string(want) {
		t.Fatalf("content mismatch:\n  want %q\n  got  %q", want, got)
	}

	seals, err := unix.FcntlInt(uintptr(fd), unix.F_GET_SEALS, 0)
	if err != nil {
		t.Fatalf("F_GET_SEALS: %v", err)
	}
	wantSeals := unix.F_SEAL_SEAL | unix.F_SEAL_SHRINK | unix.F_SEAL_GROW | unix.F_SEAL_WRITE
	if seals&wantSeals != wantSeals {
		t.Errorf("seals = %#x, missing some of want %#x", seals, wantSeals)
	}

	if _, err := unix.Write(fd, []byte("nope")); err == nil {
		t.Error("write to sealed memfd succeeded; want failure")
	}
}

// TestSetMemFdNotWriteSealed contrasts with ImmutableMemFd: the default path
// must leave the fd writable (no F_SEAL_WRITE).
func TestSetMemFdNotWriteSealed(t *testing.T) {
	fd, err := SetMemFd([]byte("mutable"), "mutable-test")
	if err != nil {
		t.Fatalf("SetMemFd: %v", err)
	}
	defer unix.Close(fd)

	seals, err := unix.FcntlInt(uintptr(fd), unix.F_GET_SEALS, 0)
	if err != nil {
		t.Fatalf("F_GET_SEALS: %v", err)
	}
	if seals&unix.F_SEAL_WRITE != 0 {
		t.Errorf("SetMemFd fd is write-sealed (seals=%#x); want writable", seals)
	}
}
