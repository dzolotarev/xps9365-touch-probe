package main

import "testing"

func TestDecode(t *testing.T) {
	b := []byte{4, 1, 2, 3, 4, 5, 6, 7, 8, 10, 0, 0x34, 0x12, 9, 0, 0}
	for _, p := range []uint16{0x4830, 0x4831, 0x4814} {
		r, ok := decode(0x56a, p, b)
		if !ok || r.StatusMajorHex != "1234" || r.StatusMinorHex != "09" || r.LogicalX != 513 || r.LogicalY != 1027 || r.PhysicalX != 1541 || r.PhysicalY != 2055 || r.ContactCountByte != 10 {
			t.Fatal(r)
		}
	}
	for i := 0; i < len(b); i++ {
		if _, ok := decode(0x56a, 0x4830, b[:i]); ok {
			t.Fatal(i)
		}
	}
	if allowed(0, 0x4830) || allowed(0x56a, 0x94) {
		t.Fatal("unexpected device")
	}
	b[0] = 3
	if _, ok := decode(0x56a, 0x4830, b); ok {
		t.Fatal("wrong report")
	}
	if _, ok := decode(0x56a, 0x4830, []byte{4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}); ok {
		t.Fatal("empty")
	}
}
