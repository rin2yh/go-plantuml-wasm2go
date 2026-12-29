package p160

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p159"
	"math"
	"unsafe"
)

func Fn18(m *base.Module) {
	a := m.M
	var c, d, b, e, f int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 1
	Fn17(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = Fn20(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn38(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		return
	}
	Fn36(m, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn222(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 90846
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90847
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn247(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 90887
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90888
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn254(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 729757893263361
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	d = Fn255(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169912
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	i = Fn3483(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	m.G0 = b + 32
	return i
b:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn255(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, c, i, d, j, k, l, n, o, e, f int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == g {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 173906
	d = Fn256(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173907
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = Fn3469(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = k
	f = n
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 32
	return e
b:
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	e = o
	f = c
	goto c
a:
	return 0
}
func Fn384(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 173915
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82502424)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(c-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = c
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return
}
func Fn531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, d, n int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 476543801360384
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if h&1 != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110955
	c = Fn526(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110956
	k = Fn529(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 115177
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = 12
	*(*int32)(unsafe.Add(a, _consts[1])) = b + g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	h = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if h&c != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115178
	if l1 != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115179
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	k = Fn25037(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return k
}
func Fn903(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 513862772195328
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if f&1 != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119644
	Fn24879(m, l0, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119645
	Fn24877(m, l0, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119646
	Fn24928(m, l0, 0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, d, k, l, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146684
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = 12
	*(*int32)(unsafe.Add(a, _consts[1])) = b + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if i&c != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146685
	d = Fn921(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146686
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = Fn922(m, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return l
	}
a:
	return 0
}
func Fn935(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, c, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 599465765371904
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if g&1 != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139575
	i = Fn24908(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 1 {
		c = 2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139576
	k = Fn24938(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = base.B2i32(k < 2)
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn1122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, c, n int32
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 595123553435648
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if g&1 != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 138564
	i = Fn24908(m, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 138565
	k = Fn650(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn1124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 595196567879680
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if f&1 != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 138581
	h = Fn1122(m, l0, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 138582
	j = Fn1123(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 16
		return j | h
	}
a:
	return 0
}
func Fn1231(m *base.Module) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = n
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*uint8)(unsafe.Add(a, _consts[7])) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 115763
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82546368)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115764
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	n = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = c
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return
}
func Fn1338(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 518166329425921
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[2]))
		j = *(*int32)(unsafe.Add(a, _consts[3]))
		k = base.I32_div_s(l0-j, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
		m.G0 = b + 32
		return
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1484(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 493315648651265
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
		h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1500
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1501
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+100))
	m.T0[k].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, g, h)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn1648(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 29090
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[2]))
		j = *(*int32)(unsafe.Add(a, _consts[3]))
		k = base.I32_div_s(l0-j, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1802
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1803
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+104))
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, g, h)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return l
	}
b:
	return 0
}
func Fn1703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = d
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 687194767360
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = Fn1706(m, l0, l1, h)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 48
		return i
	}
b:
	return 0
}
func Fn1716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = d
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 665719930880
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = Fn1717(m, l0, l1, h)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 48
		return i
	}
b:
	return 0
}
func Fn1724(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 10733
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82576512)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10734
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn1718(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10735
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1710(m, c, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn1729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = d
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 575525617664
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = Fn1731(m, l0, l1, h+-1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 48
		return i
	}
b:
	return 0
}
func Fn1733(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, d, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 10806
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn1712(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10808
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = Fn22916(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		d = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10809
	k = Fn22917(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = base.B2i32(k != 0)
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return d
a:
	return 0
}
func Fn1749(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, d, g, c, h, i, j, k int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 51014
	c = Fn22911(m, 82571424)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51015
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn1605(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51016
	Fn22925(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	m.G0 = b + 32
	return
a:
	return
}
func Fn1805(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, d, g, c, h, i, j, k int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 173945
	c = Fn22911(m, 82571424)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173946
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn1605(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173947
	Fn22925(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	m.G0 = b + 32
	return
a:
	return
}
func Fn1809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 27551
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if l1 == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27553
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = Fn1766(m, l0, l1, 0, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	m.G0 = b + 32
	return g
a:
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn1851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3141
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3142
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+184))
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, g, h)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return l
	}
b:
	return 0
}
func Fn1866(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 2753074036737
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 7168300417024
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	c = Fn1867(m, l1, 10)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 642
	Fn1605(m, l0, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = j
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn2079(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k int32
	var l int64
	_, _ = d, h
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 89528593285120
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	l = Fn2078(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 89253715378176
	c = Fn22911(m, 82588000)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn2107(m *base.Module, l0 int64) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if !(4294967295 < uint64(l0+2147483648)) {
		*(*int32)(unsafe.Add(a, _consts[1])) = d
		m.G0 = b + 32
		return base.I32_wrap_i64(l0)
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1409
	c = Fn22911(m, 82581424)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1410
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1411
	Fn22925(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn2206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_, _ = c, j
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 18343805321216
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13464722472960
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(g+f<<3)+180))
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, h, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return l0
}
func Fn2208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_, _ = c, j
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 18352395255808
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13408887898112
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(g+f<<3)+116))
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, h, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return l0
}
func Fn2223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_, _ = c, j
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12442520256512
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13464722472960
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(g+f<<3)+180))
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, h, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return l0
}
func Fn2234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_, _ = c, j
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12579959209984
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13464722472960
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(g+f<<3)+180))
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, h, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return l0
}
func Fn2236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_, _ = c, j
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12588549144576
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13408887898112
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(g+f<<3)+116))
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, h, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return l0
}
func Fn2301(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 92260192485376
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[12]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = c | 1
	Fn2302(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 21482
	h = Fn2303(m, l1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = j
		m.G0 = b + 16
		return
	}
b:
	return
}
func Fn2389(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i, j, k int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 145492017152001
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33876
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(h <= 0) {
		i = *(*int32)(unsafe.Add(a, uint32((c+15)&-4)))
		*(*int32)(unsafe.Add(a, _consts[1])) = d
		m.G0 = b + 32
		return i * g
	}
	Fn22930(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn2746(m *base.Module, l0 int32, l1 int64) int32 {
	var j, d, e, k, f, l, g, h int32
	var n, a, o, b, c, i int64
	_ = j
	if l1 == int64(-9223372036854775807-1) {
		h = 18
	} else {
		j = base.B2i32(9999999999999999 < l1)
		if 9999999999999999 < l1 {
			d = 16
		} else {
			d = 0
		}
		n = base.I64_div_u_s(l1, int64(10000000000000000))
		if 9999999999999999 < l1 {
			a = n
		} else {
			a = l1
		}
		if a < 100000000 {
			b = a
			e = d
		} else {
			o = base.I64_div_u_s(a, int64(100000000))
			b = o
			e = d | 8
		}
		if b < 10000 {
			c = b
			f = e
		} else {
			k = base.I32_div_u_s(base.I32_wrap_i64(b), int32(10000))
			c = base.I64_extend_i32_u(k)
			f = e + 4
		}
		if c < 100 {
			i = c
			g = f
		} else {
			l = base.I32_div_u_s(base.I32_wrap_i64(c)&65535, int32(100))
			i = base.I64_extend_i32_u(l)
			g = f + 2
		}
		h = g + base.B2i32(9 < i)
	}
	return h
}
func Fn2891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, d, o int32
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if l1 == c {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 != 426 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54661
	j = Fn2892(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 16
	return d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54662
	l = Fn2893(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto c
	}
b:
	return 0
}
func Fn2898(m *base.Module, l0 int32, l1 int32) int32 {
	n := m.M
	var l, a, b, c, d, e, f, g, h, i, j, k int32
	l = *(*int32)(unsafe.Add(n, uint32(l0)+12))
	switch l {
	case 0:
		goto a
	case 1:
		k = 32
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	default:
	}
	if l1 != 0 {
		goto l
	}
	j = 335
m:
	k = j
b:
	return k
a:
	return 1
k:
	if l1 != 0 {
		goto n
	}
	i = 305
o:
	return i
j:
	if l1 != 0 {
		goto p
	}
	h = 274
q:
	return h
i:
	if l1 != 0 {
		goto r
	}
	g = 244
s:
	return g
h:
	if l1 != 0 {
		goto t
	}
	f = 213
u:
	return f
g:
	if l1 != 0 {
		goto v
	}
	e = 182
w:
	return e
f:
	if l1 != 0 {
		goto x
	}
	d = 152
y:
	return d
e:
	if l1 != 0 {
		goto z
	}
	c = 121
A:
	return c
d:
	if l1 != 0 {
		goto B
	}
	b = 91
C:
	return b
c:
	if l1 != 0 {
		goto D
	}
	a = 60
E:
	return a
D:
	a = 61
	goto E
B:
	b = 92
	goto C
z:
	c = 122
	goto A
x:
	d = 153
	goto y
v:
	e = 183
	goto w
t:
	f = 214
	goto u
r:
	g = 245
	goto s
p:
	h = 275
	goto q
n:
	i = 306
	goto o
l:
	j = 336
	goto m
}
func Fn2909(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52410
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52411
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+100))
	j = m.T0[i].(func(*base.Module, int32, int32, int64) int32)(m, l1, l0, l2)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn2918(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	var l int64
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 55158
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55159
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+104))
	l = m.T0[i].(func(*base.Module, int32, int32, int32) int64)(m, l1, l2, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 32
		return l
	}
b:
	return 0
}
func Fn2924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 225627516960769
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52534
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52535
	c = *(*int32)(unsafe.Add(a, _consts[13]))
	g = Fn2167(m, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	m.G0 = b + 32
	return g
a:
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn2941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, d, i, j, c, k, l, n, e, f int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != l1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == l2 {
		e = l0
		f = d
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52956
	c = Fn22911(m, 82623760)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52957
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn2922(m, c, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = c
	f = n
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 32
	return e
a:
	return 0
}
func Fn2948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, d, o int32
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if l1 == c {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 != 426 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54997
	j = Fn2949(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 16
	return d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54998
	l = Fn2893(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto c
	}
b:
	return 0
}
func Fn3053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, h, e, i, j, f, k, l, n, o, c, p int32
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if l1 == d {
		goto b
	}
	e = 1
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = i + j<<3
	k = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if k&-2 == 426 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50809
	l = *(*int32)(unsafe.Add(a, uint32(f)+128))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n != 0 {
		c = e
		goto a
	}
b:
	c = 0
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 16
	return c
c:
	return 0
}
func Fn3274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52404
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52405
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+136))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn3275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52406
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52407
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+128))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn3276(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	var l int64
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52408
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52409
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+132))
	l = m.T0[i].(func(*base.Module, int32, int32) int64)(m, l1, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 32
		return l
	}
b:
	return 0
}
func Fn3398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, e, c, f, g, h, d, n, o, p, q, i int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 90969
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = l1 - l2
	c = 7
	f = base.I32_rem_s(e, c)
	if f != 0 {
		g = c
	} else {
		g = j
	}
	h = (c^e)>>31&g + f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90970
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		o = 0
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		q = *(*int32)(unsafe.Add(a, uint32(d)+12))
		m.G0 = b + 32
		if q < h+1 {
			i = 7
		} else {
			i = o
		}
		return i - h
	}
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3517(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 173160196472833
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+128))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		m.G0 = b + 32
		return base.B2i32(k < o)
	}
b:
	return 0
}
func Fn3519(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 173198851178497
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+128))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.G0 = b + 32
		return k - o
	}
b:
	return 0
}
func Fn3542(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, e, c, j, k, l, n, o, p, f, g int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		f = d
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2816
	c = Fn22911(m, 82650912)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	f = p
	g = c
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 16
	return g
b:
	return 0
}
func Fn3592(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, e, c, h, d, i, j int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 255155417120769
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59409
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		*(*int32)(unsafe.Add(a, _consts[1])) = e
		i = *(*int32)(unsafe.Add(a, uint32(d)+8))
		m.G0 = b + 32
		return base.B2i32(h < i<<5)
	}
a:
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn3600(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, f, c, d, e, j, g, k int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d <= c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19530
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = c - d + j
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 32
	return g
b:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = c - d
	goto c
d:
	return 0
}
func Fn3619(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, d, g, c, h, i, j int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l1 < e {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if !(g <= l1) {
		*(*int32)(unsafe.Add(a, _consts[1])) = d
		m.G0 = b + 32
		return
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3312
	c = Fn22911(m, 82571680)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3313
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3314
	Fn22925(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn3623(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, d, g, c, h, i, j int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l1 < e {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if !(g < l1) {
		*(*int32)(unsafe.Add(a, _consts[1])) = d
		m.G0 = b + 32
		return
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3315
	c = Fn22911(m, 82571680)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3316
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3317
	Fn22925(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn3625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, b, g, d, h, i, j, e, k, l int32
	_ = i
	c = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14108967567361
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == c {
		goto b
	}
	d = Fn3491(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d < 0 {
		e = c
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3286
	i = Fn3624(m, l0, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 1
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	m.G0 = b + 32
	return e
b:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn3680(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87096
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	Fn3681(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(h)
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87098
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	Fn3682(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(k)
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return
a:
	return
}
func Fn3734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i, j, k int32
	_ = j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l1 == e {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7973
	c = Fn22911(m, 82571680)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7974
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7975
	Fn22925(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	k = *(*int32)(unsafe.Add(a, _consts[14]))
	m.G0 = b + 32
	return k
a:
	return 0
}
func Fn3813(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, e, c, j, k, l, n, o, p, f, g int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		f = d
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49817
	c = Fn22911(m, 82661488)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	f = p
	g = c
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 16
	return g
b:
	return 0
}
func Fn3829(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, e, c, j, k, l, n, o, p, f, g int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		f = d
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49818
	c = Fn22911(m, 82661744)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	f = p
	g = c
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 16
	return g
b:
	return 0
}
func Fn3846(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 666699183423489
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	d = Fn3816(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155230
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	i = Fn3818(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	m.G0 = b + 32
	return i
b:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn3920(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, e, c, j, k, l, n, o, p, f, g int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		f = d
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2723
	c = Fn22911(m, 82665368)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	f = p
	g = c
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 16
	return g
b:
	return 0
}
func Fn3927(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, e, c, j, k, l, n, o, p, f, g int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		f = d
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2774
	c = Fn22911(m, 82665624)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	f = p
	g = c
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 16
	return g
b:
	return 0
}
func Fn3933(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = base.I32_div_s(l0-g, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 56701
	if l1 != 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
		m.G0 = b + 16
		return
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, c, h, i, j, k, l, n, d, e int32
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if l0 != l1 {
		goto b
	}
	d = 1
	e = c
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = e
	m.G0 = b + 16
	return d
b:
	if l0 == 0 {
		d = base.B2i32(l1 == 0)
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3717
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+80))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		d = k
		e = n
		goto a
	}
	return 0
}
func Fn4012(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, e, c, j, k, l, n, o, p, f, g int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		f = d
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12995
	c = Fn22911(m, 82668984)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	f = p
	g = c
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 16
	return g
b:
	return 0
}
func Fn4018(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = base.I32_div_s(l0-g, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 58045
	if l1 != 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
		m.G0 = b + 16
		return
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4126(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, d, e, c, h, i, j, k int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13330
	c = Fn22911(m, 82670264)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13331
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13332
	Fn22925(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.G0 = b + 32
	return k
a:
	return 0
}
func Fn4181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l1|l0 < e {
		goto b
	}
	if !(l2-l0 < l1) {
		*(*int32)(unsafe.Add(a, _consts[1])) = d
		m.G0 = b + 32
		return l0
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3723
	c = Fn22911(m, 82571680)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3724
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3725
	Fn22925(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn4225(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 437077346877440
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn25510(m, 82571160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn22907(m, g, 10)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = 0
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = *(*int32)(unsafe.Add(a, _consts[3]))
		n = base.I32_div_s(l0-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn4261(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i, j int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l1 == e {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 40134
	c = Fn22911(m, 82571680)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40135
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40136
	Fn22925(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.G0 = b + 32
	return j
a:
	return 0
}
func Fn4618(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9515
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = Fn4619(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9517
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d == 1 {
	} else {
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(d == e))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
		*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(base.B2i32(j == e))
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return c
}
func Fn4622(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9511
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = Fn4623(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9513
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d == 1 {
	} else {
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(d == e))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
		*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(base.B2i32(j == e))
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return c
}
func Fn4651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, d, e, c, j, k, l, n, f, g, o int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = l1 + -55296
	if 2047 < uint32(e) {
		f = d
		g = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9364
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+9)))
	k = Fn3669(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = n
	g = j ^ k
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 32
	return g
c:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn4669(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, c, f, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = c + 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 17394617548800
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn1868(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 16
	return
}
func Fn4846(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 40273908334592
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18266495909888
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn4668(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = base.I32_div_s(l0-i, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	m.G0 = b + 32
	return
}
func Fn5361(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 822520596922370
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn1980(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191510
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	j = Fn3413(m, c, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return j
}
func Fn5372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, d, c, h, i, j, k, l, n int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 249421635780610
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+100))
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, c, d, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return 1
	}
b:
	return 0
}
func Fn5442(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137943
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82493576)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137944
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return
}
func Fn5512(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l int32
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 52703543689216
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = *(*int32)(unsafe.Add(a, _consts[16]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = c | 1
	Fn5513(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	if l0 == 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12272
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	j = Fn5514(m, l0, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = j
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn5589(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, d, n, o int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 72443213381633
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[18]))
	i = Fn17685(m, c, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		d = 1
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 16868
	k = Fn5590(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn5633(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81484
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82645600)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81485
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3393(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn5743(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, e, i, d, j int32
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 52712133623808
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = 1
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	if e&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = e | 1
	Fn5513(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
b:
	if uint32(l0+-8220) < 2 {
		d = c
		goto a
	}
	if l0 == 34 {
		d = c
		goto a
	}
	d = base.B2i32(l0&-17 == 171)
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 16
	return d
c:
	return 0
}
func Fn5793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41465
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82759688)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	d = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(c-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return c
}
func Fn5794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41467
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82759688)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(c-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return c
}
func Fn5877(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64) int32 {
	a := m.M
	var o, p, b, q, g, r, s, e, t, u, f, v, w int32
	var l, n int64
	var x, h, i, y, z, A, B, c, C, j, k, D, E, F, G, d float64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108323
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	g = Fn22911(m, 83102656)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108324
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	s = m.G0
	e = s - 16
	m.G0 = e
	l = int64(uint64(base.I64_reinterpret_f64(l3))>>32) & 2147483647
	if 1072243195 < uint64(l) {
		if 2146435071 < uint64(l) {
			c = base.F64_sub(l3, l3)
		} else {
			t = Fn25643(m, l3, e)
			a = m.M
			h = *(*float64)(unsafe.Add(a, uint32(e)+8))
			i = *(*float64)(unsafe.Add(a, uint32(e)))
			switch t & 3 {
			default:
				y = Fn25647(m, i, h, 1)
				a = m.M
				c = y
			case 1:
				z = Fn25648(m, i, h)
				a = m.M
				c = z
			case 2:
				A = Fn25647(m, i, h, 1)
				a = m.M
				c = base.F64_neg(A)
			case 3:
				B = Fn25648(m, i, h)
				a = m.M
				c = base.F64_neg(B)
			}
		}
	} else {
		if uint64(l) < 1045430272 {
			c = l3
		} else {
			x = Fn25647(m, l3, float64(0), 0)
			a = m.M
			c = x
		}
	}
	m.G0 = e + 16
	u = m.G0
	f = u - 16
	m.G0 = f
	n = int64(uint64(base.I64_reinterpret_f64(l3))>>32) & 2147483647
	if 1072243195 < uint64(n) {
		if 2146435071 < uint64(n) {
			d = base.F64_sub(l3, l3)
		} else {
			v = Fn25643(m, l3, f)
			a = m.M
			j = *(*float64)(unsafe.Add(a, uint32(f)+8))
			k = *(*float64)(unsafe.Add(a, uint32(f)))
			switch v & 3 {
			default:
				D = Fn25648(m, k, j)
				a = m.M
				d = D
			case 1:
				E = Fn25647(m, k, j, 1)
				a = m.M
				d = base.F64_neg(E)
			case 2:
				F = Fn25648(m, k, j)
				a = m.M
				d = base.F64_neg(F)
			case 3:
				G = Fn25647(m, k, j, 1)
				a = m.M
				d = G
			}
		}
	} else {
		if uint64(n) < 1044816030 {
			d = float64(1)
		} else {
			C = Fn25648(m, l3, float64(0))
			a = m.M
			d = C
		}
	}
	m.G0 = f + 16
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_add(l2, base.F64_mul(l4, c))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_add(l1, base.F64_mul(l4, d))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = w
	m.G0 = b + 32
	return g
}
func Fn5969(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68104
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68105
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[20])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn5977(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68823
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68824
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[22])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6048(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106041
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106042
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6131(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 71818
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71819
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[24])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6132(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 71878
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71879
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[26])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6135(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 72052
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72053
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[28])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6137(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 72166
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72167
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[30])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6145(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 72760
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72761
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[32])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6150(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 73109
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 73110
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[33])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6151(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 73149
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 73150
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[34])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6154(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 73358
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 73359
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[36])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6155(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 73404
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 73405
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[38])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6162(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 74214
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74215
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[40])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6166(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 74360
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74361
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[42])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6169(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 74490
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74491
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[44])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6170(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 74536
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74537
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[46])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6172(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 74613
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74614
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[48])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6173(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 74659
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74660
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[50])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6175(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 74717
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74718
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[52])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6177(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 74749
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[53]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = d | 1
	Fn6176(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74750
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn6179(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 74827
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[55]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = d | 1
	Fn6178(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74828
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn6182(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75112
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75113
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[57])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6183(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75152
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75153
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[59])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6287(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, e, j, c, k, l, n, o, f, g, p int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157796
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	k = Fn6193(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = k
	g = n
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	m.G0 = b + 32
	return f
c:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(o)
	f = d
	g = e
	goto d
a:
	return 0
}
func Fn6336(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, e, j, c, k, l, n, o, f, g, p int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157758
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	k = Fn6193(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = k
	g = n
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	m.G0 = b + 32
	return f
c:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(o)
	f = d
	g = e
	goto d
a:
	return 0
}
func Fn6741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 805207583752193
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+136))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, c, l1, l2, l3, l4, l5, l6)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return k
	}
b:
	return 0
}
func Fn6742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 805216173686785
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+104))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, l1, l2, l3, l4)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return k
	}
b:
	return 0
}
func Fn6751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 805310662967297
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+148))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, c, l1, l2, l3, l4, l5, l6)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return k
	}
b:
	return 0
}
func Fn6858(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var g, h, b, d, c, i, j, k, e, f int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if base.F64_ne(l1, float64(0)) != 0 {
		goto a
	}
	e = d
	f = l0
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = e
	m.G0 = b + 32
	return f
a:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 192104
	c = Fn22911(m, 82799872)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 192105
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn6811(m, c, l0, l1, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = k
		f = c
		goto b
	}
c:
	return 0
}
func Fn6915(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 203703
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203704
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn7080(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, d, h, i, j int32
	var k float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 542037757657089
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	d = Fn13758(m, c, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126204
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = i
		k = *(*float64)(unsafe.Add(a, uint32(d)+16))
		m.G0 = b + 32
		return k
	}
b:
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn7111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 899275957469185
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	d = Fn6611(m, c, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209381
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	i = Fn6761(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	m.G0 = b + 32
	return i
b:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn7471(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, i, j, k, d, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 201737
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201738
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	h = Fn6203(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201739
	j = Fn6212(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = base.B2i32(j != 0)
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn7642(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var e, f, b, g, c, d, h, i, j int32
	var k float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 731828067500033
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	d = Fn6611(m, c, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170393
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = i
		k = *(*float64)(unsafe.Add(a, uint32(d)+8))
		m.G0 = b + 32
		return k
	}
b:
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn7650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j int32
	var d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 203364
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82797704)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203365
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = float64(20)
	Fn6763(m, c, d, d, float64(10), float64(0))
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = j
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn7674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j int32
	var d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 203276
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82797704)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203277
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = float64(22)
	Fn6763(m, c, d, d, float64(11), float64(0))
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = j
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn7997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	_, _ = h, j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 777788512534529
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = Fn3413(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181095
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	j = Fn3413(m, d, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn8052(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79258
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79259
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[61])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8054(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79365
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79366
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[63])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8056(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79451
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79452
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[65])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8058(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79556
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79557
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[67])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8062(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79689
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79690
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[69])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8064(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79727
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79728
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[71])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8065(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79816
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79817
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[73])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8067(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79840
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79841
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[75])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8072(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79877
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79878
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[77])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8073(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79914
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79915
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[79])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8074(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79982
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79983
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[81])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 165889
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if h&1 != 0 {
		goto a
	}
	Fn18312(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 165890
	d = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = Fn7936(m, c, d, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn8255(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137153
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137154
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8293(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 80431
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[84]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = d | 1
	Fn8292(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 80432
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn8295(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 80615
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 80616
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[85])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8349(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64702
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64703
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[87])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8356(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 67733
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 67734
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[89])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8370(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64243
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[90]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = d | 1
	Fn8345(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64244
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn8379(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 63221
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[91]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = d | 1
	Fn8343(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63222
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn8443(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 66003
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[92]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = d | 1
	Fn8439(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66004
	e = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn8458(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, n int32
	var e int64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18107
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82878672)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	d = 0
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(d)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = e
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return c
}
func Fn8532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 143272
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143273
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = Fn1709(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g <= l2 {
		c = 48
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143274
	i = Fn1702(m, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = i
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	m.G0 = b + 32
	return c
b:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn8540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i, j int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 632073157083137
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147167
	if l1 < 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(g <= l1) {
		h = int32(*(*int8)(unsafe.Add(a, uint32(c+l1)+12)))
		*(*int32)(unsafe.Add(a, _consts[1])) = d
		m.G0 = b + 32
		return h
	}
c:
	Fn22930(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn8648(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64894
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64895
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n int32
	var d int64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18109
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82878672)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = d
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return c
}
func Fn8785(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 65654
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 65655
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[96])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8792(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 65738
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 65739
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[97])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8799(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 65821
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 65822
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[98])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8814(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64783
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[99]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = d | 1
	Fn8812(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64784
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn8823(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64983
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64984
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[101])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn9018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 10493
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10494
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+188))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn9153(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 67121
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[102]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = d | 1
	Fn9151(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 67122
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn9179(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 289897407578112
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[103]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = c | 1
	Fn9180(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn9181(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 67498
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = d | 1
	Fn9180(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 67499
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn9225(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 61227
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = d | 1
	Fn9224(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61228
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn9248(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 60932
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[105]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = d | 1
	Fn9246(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 60933
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn9292(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 61136
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[106]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = d | 1
	Fn9290(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61137
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn9406(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 16122
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16123
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn9422(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110152
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110153
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn9438(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 490631294091264
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if f&1 != 0 {
		goto a
	}
	Fn5900(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[108]))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 16
	return
b:
	return
}
func Fn9525(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 156639
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156640
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn9693(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 580378930708480
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[2]))
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		o = base.I32_div_s(c-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 16
		return c
	}
a:
	return 0
}
func Fn9753(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	var j, k float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135309
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83102656)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135310
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135311
	j = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(l1, j)
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	m.G0 = b + 32
	return c
}
func Fn9755(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	var j, k float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135312
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83102656)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135313
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135314
	j = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(l1, k)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = j
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	m.G0 = b + 32
	return c
}
func Fn9852(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 582036788084736
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[2]))
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		o = base.I32_div_s(c-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 16
		return c
	}
a:
	return 0
}
func Fn9877(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 582268716318720
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[2]))
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		o = base.I32_div_s(c-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 16
		return c
	}
a:
	return 0
}
func Fn9954(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 582762637557760
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[2]))
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		o = base.I32_div_s(c-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 16
		return c
	}
a:
	return 0
}
func Fn9988(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 580520664629248
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[2]))
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		o = base.I32_div_s(c-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 16
		return c
	}
a:
	return 0
}
func Fn10119(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 70203
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 70204
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[110])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10120(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 70134
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[111]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = d | 1
	Fn10119(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 70135
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn10129(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 70228
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[112]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = d | 1
	Fn10128(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 70229
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn10141(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 70465
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 70466
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[113])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10142(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 70395
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[114]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = d | 1
	Fn10141(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 70396
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn10180(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64584
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[115]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = d | 1
	Fn10179(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64585
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn10209(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62935
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62936
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[117])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10218(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 65089
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[118]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = d | 1
	Fn10216(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 65090
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn10225(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 65197
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 65198
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[120])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10318(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	var j float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162800
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn10319(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162801
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	j = *(*float64)(unsafe.Add(a, uint32(c)+16))
	m.G0 = b + 32
	return base.F64_mul(base.F64_add(j, float64(10)), float64(0.5))
}
func Fn10452(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 80247
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 80248
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[122])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10502(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, c, e, d, l, n, o, f, p, g, h, i int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e|d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191704
	l = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if l&1 != 0 {
		f = c
		goto b
	}
	Fn12398(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	f = o
b:
	p = *(*int32)(unsafe.Add(a, _consts[124]))
	h = p
	i = f
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	m.G0 = b + 16
	return h
a:
	if d != 0 {
		goto e
	}
	g = e
f:
	h = g
	i = c
	goto d
c:
	return 0
e:
	g = d
	goto f
}
func Fn10686(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 812753841291265
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = Fn2906(m, c, 1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = *(*int32)(unsafe.Add(a, _consts[3]))
		n = base.I32_div_s(l0-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return c
	}
b:
	return 0
}
func Fn10801(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 368233316089856
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[125]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = c | 1
	Fn10824(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn10802(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75243
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75244
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[127])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10804(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75273
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75274
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[128])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10805(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75309
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75310
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[129])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10809(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75413
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75414
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[131])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10825(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75457
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75458
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[133])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10832(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75787
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75788
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[135])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10833(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75809
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75810
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[136])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10836(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75900
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75901
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[137])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10837(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75935
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75936
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[139])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn11110(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, c, f int32
	var g, h float64
	var i int64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 758736037609472
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 16
	g = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 758731742642176
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, _consts[1])) = c
		h = *(*float64)(unsafe.Add(a, uint32(l0)+16))
		i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		m.G0 = b + 32
		return base.F64_mul(g, base.F64_div(base.F64_mul(h, base.F64_convert_i64_s(i)), float64(86400)))
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11118(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160860
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn11116(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160862
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	j = Fn17976(m, c, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return j
}
func Fn11223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 664629009186817
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn11103(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154747
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	j = Fn11218(m, b, d, l2, l3)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
a:
	return 0
}
func Fn11243(m *base.Module, l0 int32) float64 {
	a := m.M
	var d, e, b, f, g, c, h, i, j int32
	var k, l float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157029
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	k = Fn11242(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157031
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
b:
	l = Fn11099(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 32
	return base.F64_add(base.F64_add(k, l), float64(2))
}
func Fn11244(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, g, c, h, i, j int32
	var k, l float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157032
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	k = Fn11243(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157034
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
b:
	l = Fn11099(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 32
	return base.F64_add(base.F64_add(k, l), float64(3))
}
func Fn11262(m *base.Module, l0 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	var k, l float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 675684255006721
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = Fn11101(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157321
	l = Fn11261(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = j
		m.G0 = b + 32
		return base.F64_add(l, base.F64_add(k, float64(2)))
	}
a:
	return float64(0)
}
func Fn11296(m *base.Module, l0 int32) float64 {
	a := m.M
	var d, e, b, f, g, c, h, i, j int32
	var k, l float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 156818
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	k = Fn11297(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156820
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
b:
	l = Fn11099(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 32
	return base.F64_add(base.F64_add(k, l), float64(3))
}
func Fn11297(m *base.Module, l0 int32) float64 {
	a := m.M
	var d, e, b, f, g, c, h, i, j int32
	var k, l float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 156815
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	k = Fn11298(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156817
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
b:
	l = Fn11099(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 32
	return base.F64_add(base.F64_add(k, l), float64(2))
}
func Fn11309(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	var k, l float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 675082959585281
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = Fn11099(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157181
	l = Fn11308(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = j
		m.G0 = b + 32
		return base.F64_add(l, base.F64_add(k, float64(1)))
	}
a:
	return float64(0)
}
func Fn11354(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 89583
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = Fn22911(m, 83001032)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[140]))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return c
}
func Fn11355(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 89585
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = Fn22911(m, 83001032)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[141]))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return c
}
func Fn11744(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 801080120180736
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[142]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[142])) = c | 1
	Fn11745(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn11759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, g, c, e, h, i, j, k int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 455966613045250
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106165
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto a
	}
	h = Fn2974(m, c, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 32
	return h
a:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn11933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 57531086929921
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		goto b
	}
	g = Fn1741(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13396
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = i
		j = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.G0 = b + 32
		return (j + -1) & g
	}
b:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn12025(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	var j, k float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52626
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83039216)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52627
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	j = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = j
	m.G0 = b + 32
	return c
}
func Fn12114(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	var i, j, k, l float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95776
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83043512)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	i = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	k = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	l = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = k
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(l2, j)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(l1, i)
	m.G0 = b + 32
	return c
}
func Fn12130(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, d, h, c, i, j, k, l int32
	_ = j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 88164
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = Fn12131(m, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88166
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	j = Fn3830(m, c, l1, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return
}
func Fn12188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, e, c, i, j, f, g int32
	var k, l, n, o float64
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 == d {
		f = e
		g = d
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52630
	c = Fn22911(m, 83102656)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52631
	k = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(n, o)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(k, l)
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = j
	g = c
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 32
	return g
b:
	return 0
}
func Fn12193(m *base.Module, l0 float64) int32 {
	a := m.M
	var o, p, d, q, e, r, s, f, t, u, g, v, w int32
	var l, n int64
	var x, h, i, y, z, A, B, b, C, j, k, D, E, F, G, c float64
	_ = o
	o = 0
	p = m.G0
	d = p - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 186514
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	e = Fn22911(m, 83047248)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	s = m.G0
	f = s - 16
	m.G0 = f
	l = int64(uint64(base.I64_reinterpret_f64(l0))>>32) & 2147483647
	if 1072243195 < uint64(l) {
		if 2146435071 < uint64(l) {
			b = base.F64_sub(l0, l0)
		} else {
			t = Fn25643(m, l0, f)
			a = m.M
			h = *(*float64)(unsafe.Add(a, uint32(f)+8))
			i = *(*float64)(unsafe.Add(a, uint32(f)))
			switch t & 3 {
			default:
				y = Fn25648(m, i, h)
				a = m.M
				b = y
			case 1:
				z = Fn25647(m, i, h, 1)
				a = m.M
				b = base.F64_neg(z)
			case 2:
				A = Fn25648(m, i, h)
				a = m.M
				b = base.F64_neg(A)
			case 3:
				B = Fn25647(m, i, h, 1)
				a = m.M
				b = B
			}
		}
	} else {
		if uint64(l) < 1044816030 {
			b = float64(1)
		} else {
			x = Fn25648(m, l0, float64(0))
			a = m.M
			b = x
		}
	}
	m.G0 = f + 16
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = b
	u = m.G0
	g = u - 16
	m.G0 = g
	n = int64(uint64(base.I64_reinterpret_f64(l0))>>32) & 2147483647
	if 1072243195 < uint64(n) {
		if 2146435071 < uint64(n) {
			c = base.F64_sub(l0, l0)
		} else {
			v = Fn25643(m, l0, g)
			a = m.M
			j = *(*float64)(unsafe.Add(a, uint32(g)+8))
			k = *(*float64)(unsafe.Add(a, uint32(g)))
			switch v & 3 {
			default:
				D = Fn25647(m, k, j, 1)
				a = m.M
				c = D
			case 1:
				E = Fn25648(m, k, j)
				a = m.M
				c = E
			case 2:
				F = Fn25647(m, k, j, 1)
				a = m.M
				c = base.F64_neg(F)
			case 3:
				G = Fn25648(m, k, j)
				a = m.M
				c = base.F64_neg(G)
			}
		}
	} else {
		if uint64(n) < 1045430272 {
			c = l0
		} else {
			C = Fn25647(m, l0, float64(0), 0)
			a = m.M
			c = C
		}
	}
	m.G0 = g + 16
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_neg(c)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = c
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = w
	m.G0 = d + 32
	return e
}
func Fn12269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, g, c, e, h, i, j, k int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 349717712076802
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81427
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto a
	}
	h = Fn12270(m, c, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 32
	return h
a:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn12423(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 183722
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 183723
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12453(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 181013
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181014
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12489(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, d, i, c, j, k, l, n, e, f, o int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41228
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	j = Fn3631(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = j
	f = l
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[143]))
	e = n
	f = d
	goto d
a:
	return 0
}
func Fn12504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, f, b, g, d, h, i, j int32
	var e float64
	c = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177214645600257
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 177218940567552
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	e = float64(0)
	h = Fn12501(m, l0, l1, l2, l3, l4, d, c, c, e, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 48
	return h
}
func Fn12709(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 793529567674368
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[144]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = c | 1
	Fn12710(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn12717(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 793405013622784
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[145]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = c | 1
	Fn12718(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn12740(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 795097230737408
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[146]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = c | 1
	Fn12741(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn12783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 793276164603904
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[147]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = c | 1
	Fn12784(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn13076(m *base.Module) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 208576496795649
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48564
	i = Fn25510(m, 83083520)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn22907(m, i, h)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[149])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13099(m *base.Module, l0 float64, l1 float64, l2 float64, l3 float64, l4 float64) int32 {
	a := m.M
	var o, p, b, q, g, r, s, e, t, u, f, v, w int32
	var l, n int64
	var x, h, i, y, z, A, B, c, C, j, k, D, E, F, G, d float64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137413
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	g = Fn22911(m, 83102656)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137414
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	s = m.G0
	e = s - 16
	m.G0 = e
	l = int64(uint64(base.I64_reinterpret_f64(l2))>>32) & 2147483647
	if 1072243195 < uint64(l) {
		if 2146435071 < uint64(l) {
			c = base.F64_sub(l2, l2)
		} else {
			t = Fn25643(m, l2, e)
			a = m.M
			h = *(*float64)(unsafe.Add(a, uint32(e)+8))
			i = *(*float64)(unsafe.Add(a, uint32(e)))
			switch t & 3 {
			default:
				y = Fn25647(m, i, h, 1)
				a = m.M
				c = y
			case 1:
				z = Fn25648(m, i, h)
				a = m.M
				c = z
			case 2:
				A = Fn25647(m, i, h, 1)
				a = m.M
				c = base.F64_neg(A)
			case 3:
				B = Fn25648(m, i, h)
				a = m.M
				c = base.F64_neg(B)
			}
		}
	} else {
		if uint64(l) < 1045430272 {
			c = l2
		} else {
			x = Fn25647(m, l2, float64(0), 0)
			a = m.M
			c = x
		}
	}
	m.G0 = e + 16
	u = m.G0
	f = u - 16
	m.G0 = f
	n = int64(uint64(base.I64_reinterpret_f64(l2))>>32) & 2147483647
	if 1072243195 < uint64(n) {
		if 2146435071 < uint64(n) {
			d = base.F64_sub(l2, l2)
		} else {
			v = Fn25643(m, l2, f)
			a = m.M
			j = *(*float64)(unsafe.Add(a, uint32(f)+8))
			k = *(*float64)(unsafe.Add(a, uint32(f)))
			switch v & 3 {
			default:
				D = Fn25648(m, k, j)
				a = m.M
				d = D
			case 1:
				E = Fn25647(m, k, j, 1)
				a = m.M
				d = base.F64_neg(E)
			case 2:
				F = Fn25648(m, k, j)
				a = m.M
				d = base.F64_neg(F)
			case 3:
				G = Fn25647(m, k, j, 1)
				a = m.M
				d = G
			}
		}
	} else {
		if uint64(n) < 1044816030 {
			d = float64(1)
		} else {
			C = Fn25648(m, l2, float64(0))
			a = m.M
			d = C
		}
	}
	m.G0 = f + 16
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_add(l1, base.F64_mul(c, l4))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_add(l0, base.F64_mul(d, l3))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = w
	m.G0 = b + 32
	return g
}
func Fn13126(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	var j int64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 576792633016321
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134296
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		j = *(*int64)(unsafe.Add(a, uint32(c)+8))
		g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))+4))
		Fn25258(m, g, base.F32_demote_f64(l1), base.F32_demote_f64(l2))
		a = m.M
		*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = h
		m.G0 = b + 32
		return
	}
a:
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn13139(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var k, l, b, n, c, o, p, e, f, d, g, h, i, j, q, r int32
	var s int32
	var t float64
	_ = k
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 103725
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	c = Fn22907(m, 82492040, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*float64)(unsafe.Add(a, uint32(b))) = l1
	p = m.G0
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(p-16)+12)) = b
	if e < 1 {
		goto b
	}
	f = b
	d = (c + 19) & -8
	g = e
c:
	h = (f + 7) & -8
	t = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(d))) = t
	i = 8
	j = g + -1
	if j != 0 {
		f = h + i
		d = d + i
		g = j
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 103726
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	q = Fn13142(m, l0, 0, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, _consts[1])) = s
		m.G0 = b + 48
		return q
	}
a:
	return 0
}
func Fn13140(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var k, l, b, n, c, o, p, e, f, d, g, h, i, j, q, r int32
	var s int32
	var t float64
	_ = k
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 103727
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	c = Fn22907(m, 82492040, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*float64)(unsafe.Add(a, uint32(b))) = l1
	p = m.G0
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(p-16)+12)) = b
	if e < 1 {
		goto b
	}
	f = b
	d = (c + 19) & -8
	g = e
c:
	h = (f + 7) & -8
	t = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(d))) = t
	i = 8
	j = g + -1
	if j != 0 {
		f = h + i
		d = d + i
		g = j
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 103728
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	q = Fn13142(m, l0, 1, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, _consts[1])) = s
		m.G0 = b + 48
		return q
	}
a:
	return 0
}
func Fn13465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, c, l, d, n, e, f, o int32
	_, _ = g, j
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41418
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = Fn4163(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l0 == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41419
	c = Fn5741(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41420
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn13464(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	e = l1
d:
	f = e
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return f
a:
	return 0
c:
	e = d
	goto d
}
func Fn13530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, b, e, d, i int32
	var f, j, k, g, l, n float64
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 771427665969152
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if l1 == c {
		Fn22909(m)
		a = m.M
		i = m.ExcPending
		if i != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = *(*float64)(unsafe.Add(a, uint32(l1)+8))
		j = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		if base.F64_ge(f, j) == 0 {
			d = c
		} else {
			k = *(*float64)(unsafe.Add(a, uint32(l0)+24))
			if base.F64_lt(f, k) == 0 {
				d = c
			} else {
				g = *(*float64)(unsafe.Add(a, uint32(l1)+16))
				l = *(*float64)(unsafe.Add(a, uint32(l0)+16))
				if base.F64_ge(g, l) == 0 {
					d = c
				} else {
					n = *(*float64)(unsafe.Add(a, uint32(l0)+32))
					d = base.F64_lt(g, n)
				}
			}
		}
		*(*int32)(unsafe.Add(a, _consts[1])) = e
		m.G0 = b + 16
		return d
	}
}
func Fn13539(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	var i, j, k, l float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179637
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83106976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	i = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	j = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	l = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = j
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_add(l1, i)
	m.G0 = b + 32
	return c
}
func Fn13540(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	var i, j, k, l float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179639
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83106976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	i = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	j = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	l = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = j
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_add(l1, i)
	m.G0 = b + 32
	return c
}
func Fn13541(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	var i, j, k, l float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179641
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83106976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	i = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	k = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	l = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = j
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(l1, i)
	m.G0 = b + 32
	return c
}
func Fn13542(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	var i, j, k, l float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179643
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83106976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	i = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	j = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	l = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = j
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(l1, i)
	m.G0 = b + 32
	return c
}
func Fn13593(m *base.Module, l0 float64, l1 float64, l2 float64, l3 float64, l4 float64, l5 float64) float64 {
	var a, e, b, f, k, g, h, i, c, d, j, l, n, o float64
	a = base.F64_sub(l2, l0)
	e = base.F64_sub(l4, l0)
	b = base.F64_sub(l3, l1)
	f = base.F64_sub(l5, l1)
	if base.F64_le(base.F64_add(base.F64_mul(a, e), base.F64_mul(b, f)), float64(0)) == 0 {
		k = float64(0)
		g = base.F64_sub(a, e)
		h = base.F64_sub(b, f)
		i = base.F64_add(base.F64_mul(a, g), base.F64_mul(b, h))
		if base.F64_le(i, k) != 0 {
			c = g
			d = h
			j = k
		} else {
			c = g
			d = h
			j = base.F64_div(base.F64_mul(i, i), base.F64_add(base.F64_mul(a, a), base.F64_mul(b, b)))
		}
	} else {
		c = e
		d = f
		j = float64(0)
	}
	l = float64(0)
	n = base.F64_sub(base.F64_add(base.F64_mul(d, d), base.F64_mul(c, c)), j)
	if base.F64_lt(n, l) != 0 {
		o = l
	} else {
		o = n
	}
	return o
}
func Fn13628(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 92779
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92780
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13639(m *base.Module, l0 int32) float64 {
	a := m.M
	var r, s, c, t, e, u, v, w, k, o, p, i, f, j int32
	var x, y, d, z, A, g, B, C, D, h, E, l, b float64
	var q, n int64
	_ = r
	r = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 92897
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	e = Fn13638(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 92898
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	if e != 0 {
		goto d
	}
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = w
	x = *(*float64)(unsafe.Add(a, uint32(e)+32))
	y = *(*float64)(unsafe.Add(a, uint32(e)+16))
	d = base.F64_sub(x, y)
	z = *(*float64)(unsafe.Add(a, uint32(e)+24))
	A = *(*float64)(unsafe.Add(a, uint32(e)+8))
	g = base.F64_sub(z, A)
	if base.F64_eq(g, g)&base.F64_eq(d, d) != 0 {
		goto e
	}
	b = base.F64_add(d, g)
a:
	m.G0 = c + 32
	return b
e:
	q = base.I64_reinterpret_f64(g)
	k = base.I32_wrap_i64(int64(uint64(q) >> 32))
	o = base.I32_wrap_i64(q)
	if k+-1072693248|o == 0 {
		B = Fn78(m, d)
		a = m.M
		b = B
		goto a
	}
	p = int32(uint32(k)>>30) & 2
	n = base.I64_reinterpret_f64(d)
	i = p | base.I32_wrap_i64(int64(uint64(n)>>63))
	f = base.I32_wrap_i64(int64(uint64(n)>>32)) & 2147483647
	if f|base.I32_wrap_i64(n) != 0 {
		goto f
	}
	switch i {
	default:
		l = d
	case 2:
		goto g
	case 3:
		goto h
	}
c:
	b = l
	goto a
f:
	j = k & 2147483647
	if j|o != 0 {
		goto i
	}
	b = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
h:
	b = float64(-3.141592653589793)
	goto a
g:
	b = float64(3.141592653589793)
	goto a
i:
	if j != 2146435072 {
		goto j
	}
	if f == 2146435072 {
		C = *(*float64)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[150])))
		b = C
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[151])))
	l = E
	goto c
j:
	if f == 2146435072 {
		goto k
	}
	if uint32(f) <= uint32(j+67108864) {
		goto l
	}
k:
	b = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
l:
	if p == 0 {
		goto m
	}
	if uint32(f+67108864) < uint32(j) {
		h = float64(0)
		goto n
	}
m:
	D = Fn78(m, base.F64_abs(base.F64_div(d, g)))
	a = m.M
	h = D
n:
	switch i {
	default:
		l = h
		goto c
	case 1:
		goto o
	case 2:
		goto p
	case 3:
	}
	b = base.F64_add(base.F64_add(h, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
p:
	b = base.F64_sub(float64(3.141592653589793), base.F64_add(h, float64(-1.2246467991473532e-16)))
	goto a
o:
	b = base.F64_neg(h)
	goto a
}
func Fn13640(m *base.Module, l0 int32) float64 {
	a := m.M
	var r, s, c, t, e, u, v, w, k, o, p, i, f, j int32
	var x, y, d, z, A, g, B, C, D, h, E, l, b float64
	var q, n int64
	_ = r
	r = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 92899
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	e = Fn13641(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 92900
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	if e != 0 {
		goto d
	}
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = w
	x = *(*float64)(unsafe.Add(a, uint32(e)+32))
	y = *(*float64)(unsafe.Add(a, uint32(e)+16))
	d = base.F64_sub(x, y)
	z = *(*float64)(unsafe.Add(a, uint32(e)+24))
	A = *(*float64)(unsafe.Add(a, uint32(e)+8))
	g = base.F64_sub(z, A)
	if base.F64_eq(g, g)&base.F64_eq(d, d) != 0 {
		goto e
	}
	b = base.F64_add(d, g)
a:
	m.G0 = c + 32
	return b
e:
	q = base.I64_reinterpret_f64(g)
	k = base.I32_wrap_i64(int64(uint64(q) >> 32))
	o = base.I32_wrap_i64(q)
	if k+-1072693248|o == 0 {
		B = Fn78(m, d)
		a = m.M
		b = B
		goto a
	}
	p = int32(uint32(k)>>30) & 2
	n = base.I64_reinterpret_f64(d)
	i = p | base.I32_wrap_i64(int64(uint64(n)>>63))
	f = base.I32_wrap_i64(int64(uint64(n)>>32)) & 2147483647
	if f|base.I32_wrap_i64(n) != 0 {
		goto f
	}
	switch i {
	default:
		l = d
	case 2:
		goto g
	case 3:
		goto h
	}
c:
	b = l
	goto a
f:
	j = k & 2147483647
	if j|o != 0 {
		goto i
	}
	b = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
h:
	b = float64(-3.141592653589793)
	goto a
g:
	b = float64(3.141592653589793)
	goto a
i:
	if j != 2146435072 {
		goto j
	}
	if f == 2146435072 {
		C = *(*float64)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[150])))
		b = C
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[151])))
	l = E
	goto c
j:
	if f == 2146435072 {
		goto k
	}
	if uint32(f) <= uint32(j+67108864) {
		goto l
	}
k:
	b = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
l:
	if p == 0 {
		goto m
	}
	if uint32(f+67108864) < uint32(j) {
		h = float64(0)
		goto n
	}
m:
	D = Fn78(m, base.F64_abs(base.F64_div(d, g)))
	a = m.M
	h = D
n:
	switch i {
	default:
		l = h
		goto c
	case 1:
		goto o
	case 2:
		goto p
	case 3:
	}
	b = base.F64_add(base.F64_add(h, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
p:
	b = base.F64_sub(float64(3.141592653589793), base.F64_add(h, float64(-1.2246467991473532e-16)))
	goto a
o:
	b = base.F64_neg(h)
	goto a
}
func Fn13684(m *base.Module, l0 float64, l1 float64) int32 {
	b := m.M
	var f, g, a, h, c, i, d, j, k int32
	var e float64
	_ = f
	f = 0
	g = m.G0
	a = g - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = 87847
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, _consts[1])) = a + 12
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = h
	c = Fn22911(m, 83120072)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 87848
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	e = float64(0)
	d = 0
	Fn13687(m, c, l0, l1, e, e, a, d, d, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(b, uint32(a)+12))
		*(*int32)(unsafe.Add(b, _consts[1])) = k
		m.G0 = a + 32
		return c
	}
a:
	return 0
}
func Fn13686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	var l, n, o, p float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87825
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83120072)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87826
	l = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	n = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	p = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+56)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+57)))
	Fn13687(m, c, l, n, o, p, b, h, i, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn13841(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 212570816380929
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	d = Fn5600(m, c, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49495
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	i = Fn5601(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	m.G0 = b + 32
	return i
b:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn13845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49504
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83101624)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49506
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = Fn13842(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49507
	j = Fn13843(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn13485(m, c, base.F64_convert_i32_s(h), base.F64_convert_i32_s(j))
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn13871(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 396730424098817
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = Fn13481(m, c, l1, l2)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = *(*int32)(unsafe.Add(a, _consts[3]))
		n = base.I32_div_s(l0-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn14080(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	var n float32
	_ = j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 902239484903426
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = *(*float32)(unsafe.Add(a, uint32(l0)+76))
	d = Fn2022(m, n)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210071
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	j = Fn3413(m, c, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return
}
func Fn14159(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 76098
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76099
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[153])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14234(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57537
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83047504)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57538
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = 211
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 255
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57539
	i = Fn12305(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, _consts[154])) = i
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14341(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, c, d, h, i, e, j, k, l int32
	_, _ = f, j
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 434027920097280
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	d = *(*int32)(unsafe.Add(a, _consts[155]))
	if d&1 != 0 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = d | 1
	Fn14369(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	e = i
a:
	j = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = e
	k = *(*int32)(unsafe.Add(a, _consts[156]))
	l = *(*int32)(unsafe.Add(a, _consts[157]))
	m.G0 = b + 16
	return base.B2i32(l0 == k) | base.B2i32(l0 == l)
b:
	return 0
}
func Fn14437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 473554504122370
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn2054(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110260
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	j = Fn3475(m, c, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return j
}
func Fn14445(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, d, l, n int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, _consts[158]))
	if h != i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114603
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	j = Fn1714(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = 1
		goto d
	}
b:
	d = 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return d
c:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn14446(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120642
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120643
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, d, l, n int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, _consts[159]))
	if h != i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114605
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	j = Fn1714(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = 1
		goto d
	}
b:
	d = 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return d
c:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn14508(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49686
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82673568)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49687
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4057(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14642(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 76745
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76746
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[161])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14676(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 77157
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77158
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[162])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14681(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 76903
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76904
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[163])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14696(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 76951
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76952
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[165])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 558255554166786
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn2054(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129981
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	j = Fn3965(m, c, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return j
}
func Fn14981(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64478
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64479
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[167])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15015(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64126
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64127
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[169])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15025(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 63669
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[170]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = d | 1
	Fn15024(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63670
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn15174(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j int32
	var d float64
	_, _ = e, i
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 155223
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83045880)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155224
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = float64(5)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = float64(1)
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = d
	i = 0
	*(*int32)(unsafe.Add(a, _consts[171])) = c
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 32
	return
}
func Fn15187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i, j, k int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l1 != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99417
	c = Fn22911(m, 82581424)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99418
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = *(*int32)(unsafe.Add(a, _consts[172]))
	Fn1605(m, c, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99419
	Fn22925(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	m.G0 = b + 32
	k = base.I32_rem_s(l0, l1)
	return k
a:
	return 0
}
func Fn15229(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 80055
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 80056
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[174])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15230(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 80066
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 80067
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[176])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15231(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 80084
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 80085
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[178])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15232(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 80095
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 80096
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[179])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15233(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 80119
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 80120
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[181])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15239(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 111493056036864
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn15611(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25960
	c = Fn22911(m, 82687432)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn15327(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 12524
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82673568)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12525
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4057(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15477(m *base.Module, l0 int32) float64 {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l int32
	var n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109703
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+128))
	n = m.T0[i].(func(*base.Module, int32) float64)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109704
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return n
}
func Fn15556(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106399
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83198712)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106400
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn3469(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106401
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn15523(m, c, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn15558(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106404
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83199232)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106405
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn3469(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106406
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn15543(m, c, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn15581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 347857991237632
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = *(*int32)(unsafe.Add(a, _consts[182]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[182])) = c | 1
	Fn15563(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	if l0 != 0 {
		goto c
	}
	d = l1
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 16
	return d
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 80993
	Fn15569(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = l0
	goto d
}
func Fn15792(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161219
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82673568)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161220
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4057(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15901(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186943
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186944
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15926(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191758
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191759
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16291(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var i, j, b, k, d, l, n, o int32
	var p, c, e, f, g, h float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179015
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn16293(m, l0, l1, float64(0), l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179016
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto d
	}
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
d:
	p = *(*float64)(unsafe.Add(a, uint32(d)+32))
	c = base.F64_neg(p)
	e = *(*float64)(unsafe.Add(a, uint32(d)+16))
	if base.F64_ne(c, c) != 0 {
		g = c
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto a
	}
	h = e
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return h
c:
	h = g
	goto e
a:
	if base.F64_ge(c, e) != 0 {
		goto f
	}
	f = e
g:
	g = f
	goto c
f:
	f = c
	goto g
}
func Fn16323(m *base.Module) {
	a := m.M
	var e, f, b, c, g, h, i, d, j, k, l, n int32
	_, _ = e, j
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 95889439850496
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	g = int32(*(*uint8)(unsafe.Add(a, _consts[183])))
	if g&1 != 0 {
		d = c
		goto a
	}
	Fn1745(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	d = i
a:
	j = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	k = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[185])) = k
	l = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[187])) = l
	n = int32(*(*uint16)(unsafe.Add(a, _consts[188])))
	*(*uint16)(unsafe.Add(a, _consts[189])) = uint16(n)
	m.G0 = b + 16
	return
b:
	return
}
func Fn16324(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 95421288415232
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[190]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[190])) = c | 1
	Fn16323(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn16439(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, i, j, k int32
	var l, n, o, d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146809
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn16440(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146810
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn16438(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	d = base.F64_add(l, n)
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	m.G0 = b + 32
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146811
	o = Fn16438(m, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = o
		goto c
	}
a:
	return float64(0)
}
func Fn16511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 540985490669568
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn16411(m, l0, l1, l4, l5, l6, l7)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = h
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 16
	return
}
func Fn16599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57643
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn5530(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57644
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn12457(m, c, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57645
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	j = Fn16600(m, l0, l1, l2, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
a:
	return 0
}
func Fn16632(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 59563
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59564
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[192])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16653(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 61426
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[193]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61427
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[194])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16654(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 61387
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[195]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[195])) = d | 1
	Fn16653(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61388
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn16656(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62040
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62041
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[197])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16657(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62084
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62085
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[199])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16658(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62469
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62470
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[201])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16659(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62489
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62490
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[202])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16660(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62561
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62562
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[203])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16661(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62614
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62615
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[204])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16662(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62638
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[205]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62639
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[206])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16775(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62640
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[207]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[207])) = d | 1
	Fn16776(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62641
	e = *(*int32)(unsafe.Add(a, _consts[208]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9042(m, l0, e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn16799(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62135
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62136
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[209])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16820(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62830
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62831
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[211])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16882(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62235
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62236
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[213])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17021(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148306
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82840616)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148308
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = Fn17022(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148309
	j = Fn17020(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn7802(m, c, h, j+2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn17032(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 637759693783041
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = Fn17010(m, l0, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148491
	j = Fn17028(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = j
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148492
	l = Fn17027(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto c
	}
a:
	return 0
}
func Fn17129(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148779
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82840616)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148781
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = Fn17127(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148782
	j = Fn17126(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn7802(m, c, h, j+2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn17257(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	var j, k float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 150603
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn17236(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150604
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
b:
	j = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	k = *(*float64)(unsafe.Add(a, uint32(c)+16))
	m.G0 = b + 32
	return base.F64_add(base.F64_add(j, k), float64(10))
}
func Fn17489(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 670770812420098
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn17488(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156178
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	j = Fn17975(m, c, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return j
}
func Fn17490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 670783697321986
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn17488(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156181
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	j = Fn17973(m, c, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return j
}
func Fn17552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, c, h, i, j, k, l, d, e, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104522
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, _consts[214]))
	if h == i {
		d = l0
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104523
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = Fn17548(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = j
	e = l
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = e
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn17760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 668120817598465
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+108))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, l1, l2, l3, l4)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return k
	}
b:
	return 0
}
func Fn17775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 667949018906625
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+192))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, l1, l2, l3, l4)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return k
	}
b:
	return 0
}
func Fn17845(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, h, i, j, k, l int32
	var n, c, d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 671183129280512
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn17840(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		d = float64(0)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156273
	n = Fn17505(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156274
	c = Fn17506(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = base.F64_sub(n, base.F64_add(c, c))
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 16
	return d
a:
	return float64(0)
}
func Fn17885(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 761459046875136
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = base.I32_div_s(l0-g, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177292
	i = Fn17367(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 16
	return
}
func Fn17933(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, h, c, i, j int32
	var k, d, l float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 176917
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	k = Fn17503(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176918
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
b:
	d = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	l = *(*float64)(unsafe.Add(a, uint32(c)+24))
	m.G0 = b + 32
	return base.F64_add(l, base.F64_add(k, base.F64_add(d, d)))
}
func Fn17934(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, h, c, i, j int32
	var k, d, l float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 176919
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	k = Fn17505(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176920
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
b:
	d = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	l = *(*float64)(unsafe.Add(a, uint32(c)+24))
	m.G0 = b + 32
	return base.F64_add(l, base.F64_add(k, base.F64_add(d, d)))
}
func Fn18030(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 70799
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[215]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 70800
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[216])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18034(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 71552
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[215]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71553
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[217])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18036(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 71682
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[218]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71683
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[219])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18057(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 71605
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[220]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[220])) = d | 1
	Fn18036(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71606
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn18069(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 71463
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[221]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[221])) = d | 1
	Fn18034(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71464
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn18085(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 70674
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[222]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[222])) = d | 1
	Fn18030(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 70675
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn18196(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, e, c, h, d, i, j int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 401987464069121
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93596
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		*(*int32)(unsafe.Add(a, _consts[1])) = e
		i = *(*int32)(unsafe.Add(a, uint32(d)+8))
		m.G0 = b + 32
		return base.B2i32(h < i)
	}
a:
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn19005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162203
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l2 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162204
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+152))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn19006(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, d, c, h, i, j int32
	var k float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 696665170247681
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn19005(m, b, l1, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162206
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	k = *(*float64)(unsafe.Add(a, uint32(c)+16))
	m.G0 = b + 32
	return base.F64_add(k, float64(10))
}
func Fn19065(m *base.Module) {
	a := m.M
	var g, b, c, h, d, e, i, j, k, f, l, n int32
	_, _ = h, l
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[223]))
	if c&1 != 0 {
		goto a
	}
	h = 0
	d = 1
	*(*int32)(unsafe.Add(a, _consts[223])) = c | d
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 725389911523328
	i = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if i&d != 0 {
		f = e
		goto b
	}
	Fn18312(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	f = k
b:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	n = *(*int32)(unsafe.Add(a, _consts[224]))
	*(*int32)(unsafe.Add(a, _consts[225])) = n
a:
	m.G0 = b + 16
	return
c:
	return
}
func Fn19203(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, d, h, c, i, j, k, l, e, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38618
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22907(m, 82491528, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38619
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = Fn19204(m, l0, c, 0, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if 1 <= j {
		goto b
	}
	e = -1
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return e
a:
	return 0
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	e = l
	goto c
}
func Fn19307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, e, j, k int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9959
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 83347544)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9960
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn19199(m, c, e, d, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn20057(m *base.Module) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = j
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*uint8)(unsafe.Add(a, _consts[226])) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 14285
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83380360)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14286
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = *(*int32)(unsafe.Add(a, _consts[227]))
	Fn19744(m, c, h, 3)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		*(*int32)(unsafe.Add(a, _consts[228])) = c
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20327(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 45713
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45714
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, g, c, e, h, i, j, k int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 465381181358082
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108357
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto a
	}
	h = Fn2371(m, c, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 32
	return h
a:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn20610(m *base.Module, l0 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	var l, n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 102898
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn20687(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102900
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
b:
	l = Fn2380(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 102901
	n = Fn20594(m, l0, l)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	m.G0 = b + 32
	return n
}
func Fn20642(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 77960
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[229]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77961
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[230])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20644(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 77997
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[229]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77998
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[231])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20647(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 78235
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[232]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 78236
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[233])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20667(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 78485
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 78486
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[234])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20670(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 78628
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[235]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 78629
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[236])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20672(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 78586
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[237]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[237])) = d | 1
	Fn20670(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 78587
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12282(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn20673(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 78692
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 78693
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[238])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20674(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 78710
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[239]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 78711
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[240])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20843(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 89725
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83202440)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89726
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn20713(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89727
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn15628(m, c, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn20912(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, f, b, g, c, e, h, i, j int32
	var k float64
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 773935926870018
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180198
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto a
	}
	k = Fn20590(m, c, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	m.G0 = b + 32
	return k
a:
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
}
func Fn21264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i int32
	var j float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 164245
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	j = Fn21262(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164246
	c = Fn22911(m, 83102656)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164247
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = float64(0)
		*(*float64)(unsafe.Add(a, uint32(c)+8)) = j
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = i
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn21498(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1061158912
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 387577848791040
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn25510(m, 83458144)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22907(m, f, 150)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = *(*int32)(unsafe.Add(a, _consts[3]))
		n = base.I32_div_s(l0-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 112
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn21525(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, c, j, e, f, k, l int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56525
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn22907(m, 82491528, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56526
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = 0
	Fn1608(m, e, f, c, f, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn21553(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	var n int64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n + 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 407566626586625
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+128))
	m.T0[j].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn21559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191193
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn21558(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191195
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	Fn21410(m, d, c, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	m.G0 = b + 32
	return c
}
func Fn21560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191196
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn21558(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191198
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	Fn21410(m, d, c, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	m.G0 = b + 32
	return c
}
func Fn21605(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n, o int32
	_, _ = e, l
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 404736243138561
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[241]))
	d = Fn21519(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94237
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = Fn21517(m, d, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21607(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n, o int32
	_, _ = e, l
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 404753423007745
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[242]))
	d = Fn21519(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94241
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = Fn21517(m, d, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21611(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n, o int32
	_, _ = e, l
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 404719063269377
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[243]))
	d = Fn21519(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94233
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = Fn21517(m, d, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, h, b, i, e, j, k, f, l, g, n int32
	c = l1
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	e = c & 65280
	if e == d {
		goto a
	}
	if e == 61440 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 90312
	j = Fn22907(m, 82491528, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	g = j
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 16
	return g
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 90313
	f = Fn22907(m, 82491528, 1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(c)
		g = f
		goto c
	}
b:
	return 0
}
func Fn22143(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 int32) {
	a := m.M
	var c, e, b, f, g, h int32
	var d float32
	c = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 909223101726720
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 898726201655296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn21872(m, l0, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*float32)(unsafe.Add(a, uint32(l0)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = l2
	if l4 != 0 {
		d = l3
	} else {
		*(*float32)(unsafe.Add(a, uint32(l0)+60)) = l3
		d = float32(0)
	}
	*(*float32)(unsafe.Add(a, uint32(l0)+32)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	m.G0 = b + 32
	return
}
func Fn22397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 850442179313664
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[244]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[244])) = c | 1
	Fn22516(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198010
	if l0 != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k + 1
	m.G0 = b + 16
	return i
}
func Fn22398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 850450769248256
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[244]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[244])) = c | 1
	Fn22516(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198012
	if l0 != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k + -1
	m.G0 = b + 16
	return i
}
func Fn22585(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 856532442939392
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn25510(m, 83512088)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[245]))
		l = *(*int32)(unsafe.Add(a, _consts[2]))
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		o = base.I32_div_s(c-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = k
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 16
		return c
	}
a:
	return 0
}
func Fn23057(m *base.Module) int32 {
	a := m.M
	var g, h, b, i, c, j, d, e, f, k int32
	_ = g
	g = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 65472481460224
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	c = *(*int32)(unsafe.Add(a, _consts[246]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[246])) = c | 1
	Fn23056(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[247]))
	if d != 0 {
		f = d
		goto c
	}
	e = 83556692
	*(*int32)(unsafe.Add(a, _consts[247])) = e
	f = e
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	m.G0 = b + 16
	return f
b:
	return 0
}
func Fn23087(m *base.Module) {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, _consts[248])) = a
	*(*int32)(unsafe.Add(b, _consts[249])) = a
	*(*int32)(unsafe.Add(b, _consts[250])) = a
	*(*int32)(unsafe.Add(b, _consts[251])) = a
	*(*int32)(unsafe.Add(b, _consts[252])) = a
	*(*int32)(unsafe.Add(b, _consts[253])) = a
	*(*int32)(unsafe.Add(b, _consts[254])) = a
	*(*int32)(unsafe.Add(b, _consts[255])) = a
	*(*int32)(unsafe.Add(b, _consts[256])) = a
	*(*int32)(unsafe.Add(b, _consts[257])) = a
	*(*int32)(unsafe.Add(b, _consts[258])) = a
	*(*int32)(unsafe.Add(b, _consts[259])) = a
	*(*int32)(unsafe.Add(b, _consts[260])) = a
	*(*int32)(unsafe.Add(b, _consts[261])) = a
	*(*int32)(unsafe.Add(b, _consts[262])) = a
	return
}
func Fn23142(m *base.Module) {
	a := m.M
	var k, f, l, g, b, d, h, i, e, n, j, c, o int32
	k = 0
	f = *(*int32)(unsafe.Add(a, _consts[263]))
	if f == k {
		goto b
	}
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	b = f
	d = l
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if -1 < i {
		goto d
	}
	if d != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[263])) = b
	c = b
a:
	if h != 0 {
		b = h
		d = c
		goto c
	}
	if c != 0 {
		goto f
	}
b:
	o = 0
	*(*int32)(unsafe.Add(a, _consts[263])) = o
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	return
d:
	if g == 0 {
		c = d
		goto a
	}
	e = g + i<<3
g:
	n = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if n != 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if j != 0 {
		e = j
		goto g
	}
	c = d
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	c = b
	goto a
}
func Fn23163(m *base.Module) {
	a := m.M
	var k, e, l, n, o, p, b, f, c, g, d, h, i, j int32
	_ = l
	k = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e == k {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[264]))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[265])))
	b = e
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f < 1 {
		goto d
	}
	c = b + 16
	g = f + 1
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(d) < uint32(o) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if p&255 != 0 {
		goto f
	}
	if h&1073741824 != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = h | -2147483648
a:
	i = g + -1
	if 2 <= uint32(i) {
		c = c + 4
		g = i
		goto e
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		b = j
		goto c
	}
b:
	return
}
func Fn23544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 158342559301632
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = *(*int32)(unsafe.Add(a, _consts[266]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[266])) = c | 1
	Fn23481(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36868
	i = *(*int32)(unsafe.Add(a, _consts[267]))
	d = 0
	j = Fn23491(m, l1, i, l2, d, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 16
		return j
	}
b:
	return 0
}
func Fn23547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 158351149236224
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[266]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[266])) = c | 1
	Fn23481(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36870
	h = *(*int32)(unsafe.Add(a, _consts[267]))
	i = Fn23491(m, l1, h, l2, l3, 0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 16
		return i
	}
b:
	return 0
}
func Fn23553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 158359739170816
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[266]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[266])) = c | 1
	Fn23481(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36872
	h = *(*int32)(unsafe.Add(a, _consts[268]))
	i = Fn23491(m, l1, h, l2, 0, 1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 16
		return i
	}
b:
	return 0
}
func Fn23556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 158368329105408
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[266]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[266])) = c | 1
	Fn23481(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36874
	h = *(*int32)(unsafe.Add(a, _consts[268]))
	i = Fn23491(m, l1, h, l2, l3, 1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 16
		return i
	}
b:
	return 0
}
func Fn23681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 24225
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83700952)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24226
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24227
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn24404(m, c, l0, i, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return c
}
func Fn23767(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var d, e, b, f, g, c, h, i, j int32
	var k int64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 33406
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33407
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn1706(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33408
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn2078(m, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = j
		m.G0 = b + 32
		return k
	}
a:
	return 0
}
func Fn24126(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 33567
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82673568)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33568
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4057(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn24222(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, d, e, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 129446019334144
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = *(*int32)(unsafe.Add(a, _consts[269]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[269])) = c | 1
	Fn24220(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	if 65535 < l0 {
		e = 2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30140
	j = Fn24239(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	d = 1
e:
	e = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 16
	return e
a:
	return 0
d:
	d = 2
	goto e
}
func Fn24366(m *base.Module, l0 int64) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if uint64(l0+2147483648) < 4294967296 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38158
	c = Fn24364(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38160
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	Fn22925(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	m.G0 = b + 32
	return base.I32_wrap_i64(l0)
a:
	return 0
}
func Fn24400(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, j, k, e, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 114366389157888
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = 1
	d = *(*int32)(unsafe.Add(a, _consts[270]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[270])) = d | 1
	Fn24393(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	if l0 == 95 {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26629
	j = Fn1930(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = base.B2i32(j != 0)
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn24408(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, j, k, e, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 114374979092480
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = 1
	d = *(*int32)(unsafe.Add(a, _consts[270]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[270])) = d | 1
	Fn24393(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	if l0 == 95 {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26631
	j = Fn1931(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = base.B2i32(j != 0)
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn24412(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 33636
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33637
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn24416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	_ = j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 121448790228994
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn24229(m, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28279
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	j = Fn3462(m, c, l1, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return l0
}
func Fn24445(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 35011
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82673568)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35012
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4057(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn24637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 26854
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83700952)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26855
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26856
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn24404(m, c, l0, i, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return c
}
func Fn24679(m *base.Module, l0 int64) int64 {
	b := m.M
	var o, p, a, q, r int32
	var c, g, d, h, e, i, j, f, k, l, n int64
	_ = o
	o = 0
	p = m.G0
	a = p - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 141076790771712
	q = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, _consts[1])) = a
	*(*int32)(unsafe.Add(b, uint32(a))) = q
	c = 4
	g = base.I64_div_s(l0, c)
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 32848
	d = 100
	h = base.I64_div_s(l0, d)
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 32849
	e = 400
	i = base.I64_div_s(l0, e)
	j = g - base.I64_extend_i32_u(base.B2i32(c^l0 < 0)&base.B2i32(g*c != l0)) + l0 - (h - base.I64_extend_i32_u(base.B2i32(d^l0 < 0)&base.B2i32(h*d != l0))) + (i - base.I64_extend_i32_u(base.B2i32(e^l0 < 0)&base.B2i32(i*e != l0)))
	f = 7
	k = 0
	l = base.I64_rem_s(j, f)
	if l != k {
		n = f
	} else {
		n = k
	}
	r = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, _consts[1])) = r
	m.G0 = a + 16
	return (f^j)>>63&n + l
}
func Fn24756(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 469152162643969
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	d = Fn1573(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109235
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = Fn1703(m, d, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return j
b:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn24773(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109073
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82559968)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(c-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return c
}
func Fn24781(m *base.Module, l0 int32) float64 {
	a := m.M
	var d, e, b, f, g, c, h, i, j int32
	var k float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113022
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113023
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn24757(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113024
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn1983(m, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = j
		m.G0 = b + 32
		return k
	}
a:
	return float64(0)
}
func Fn25078(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, c, e, H, I, f, J, K, L, N, r, O, g, P, b, Q int32
	var R, d, s, S, T, t, u, U, V, h, W, X, v int32
	var w, Y, Z, x int64
	var aa, y, j, ab, i, z, ac, ad, k, l, n, o, p, ae, A, B float32
	var C, af, D, E, F, q, ag, ah, ai, aj float32
	_ = aa
	G = m.G0
	c = G - 16
	m.G0 = c
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	e = base.I32_wrap_i64(l0)
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H == 0 {
		goto a
	}
	I = m.G0
	f = I - 16
	m.G0 = f
	Fn25291(m, f, l1, l2, 2)
	a = m.M
d:
	J = Fn25292(m, f)
	a = m.M
	if J != 0 {
		goto e
	}
	r = 0
f:
	m.G0 = f + 16
	if r == 0 {
		goto g
	}
	aa = Fn25076(m, e, l1, l2, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
a:
	ag = *(*float32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_promote_f32(ag)
	ah = *(*float32)(unsafe.Add(a, uint32(c)+4))
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = base.F64_promote_f32(ah)
	ai = *(*float32)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(l3)+16)) = base.F64_promote_f32(ai)
	aj = *(*float32)(unsafe.Add(a, uint32(c)+12))
	*(*float64)(unsafe.Add(a, uint32(l3)+24)) = base.F64_promote_f32(aj)
	m.G0 = c + 16
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*float32)(unsafe.Add(a, uint32(e)+12))
	P = m.G0
	b = P - 48
	m.G0 = b
	Fn25291(m, b+32, l1, l2, 2)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Q < R {
		goto i
	}
	v = 0
j:
	if c == 0 {
		goto b
	}
	if v != 0 {
		goto b
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(c))) = x
b:
	m.G0 = b + 48
	goto a
k:
	r = 1
	goto f
e:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = Fn25293(m, f)
	a = m.M
	N = Fn25139(m, K, L)
	a = m.M
	if N == 0 {
		goto d
	}
	goto k
h:
	return
i:
	d = 0
	j = float32(0)
l:
	s = Fn25293(m, b+32)
	a = m.M
	if c != 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+36))
	T = *(*int32)(unsafe.Add(a, uint32(g)+52))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(S+T)+18)))
	u = 8
	U = Fn25304(m, g, s)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	h = d
	q = base.F32_mul(base.F32_div(y, base.F32_convert_i32_u((t<<(uint(u)%32)|int32(uint32(t)>>(uint(u)%32)))&65535)), base.F32_convert_i32_s(V))
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if W < X {
		d = h
		j = base.F32_add(j, q)
		goto l
	}
	v = base.B2i32(h != 0)
	goto j
m:
	Fn25308(m, g, y, s, b+28, 0, b+12)
	a = m.M
	ab = *(*float32)(unsafe.Add(a, uint32(b)+12))
	i = base.F32_add(j, ab)
	*(*float32)(unsafe.Add(a, uint32(b)+12)) = i
	z = *(*float32)(unsafe.Add(a, uint32(b)+28))
	if d == 0 {
		Y = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y
		Z = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(c))) = Z
		h = c
		q = z
		goto c
	}
	ac = *(*float32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*float32)(unsafe.Add(a, uint32(b)+24))
	k = *(*float32)(unsafe.Add(a, uint32(d)+4))
	l = *(*float32)(unsafe.Add(a, uint32(b)+16))
	if base.F32_lt(k, l) != 0 {
		goto n
	}
	n = l
o:
	*(*float32)(unsafe.Add(a, uint32(d)+4)) = n
	o = *(*float32)(unsafe.Add(a, uint32(d)))
	if base.F32_lt(o, i) != 0 {
		goto p
	}
	p = i
q:
	*(*float32)(unsafe.Add(a, uint32(d))) = p
	ae = *(*float32)(unsafe.Add(a, uint32(d)+12))
	A = base.F32_add(k, ae)
	B = base.F32_add(l, ad)
	if base.F32_gt(A, B) != 0 {
		goto r
	}
	C = B
s:
	*(*float32)(unsafe.Add(a, uint32(d)+12)) = base.F32_sub(C, n)
	af = *(*float32)(unsafe.Add(a, uint32(d)+8))
	D = base.F32_add(o, af)
	E = base.F32_add(i, ac)
	if base.F32_gt(D, E) != 0 {
		goto t
	}
	F = E
u:
	*(*float32)(unsafe.Add(a, uint32(d)+8)) = base.F32_sub(F, p)
	h = d
	q = z
	goto c
n:
	n = k
	goto o
p:
	p = o
	goto q
r:
	C = A
	goto s
t:
	F = D
	goto u
}
func Fn25102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, f, N, O, P, d, r, s, Q, t, u, g, R, v, h, e int32
	var S, w, x, i, T, j, U, V, y, z, k, W, X, l, A, Y int32
	var B, Z, n, aa, ab, o, ac, C, D, ad, b, E, ae, af, c, F int32
	var p, G, ag, q, H int32
	var I, J, K, ah int64
	_, _, _, _, _, _ = N, O, R, U, X, ad
	L = m.G0
	f = L - 16
	m.G0 = f
	N = 89449876
	O = 89449880
	P = m.G0
	d = P - 16
	m.G0 = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch r + -46 {
	case 0:
		goto g
	case 1:
		l = l0
		goto a
	default:
	}
	if r != 0 {
		g = l0
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, _consts[271]))
	if u != 0 {
		l = u
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, _consts[274])) = 48
	b = -1
b:
	m.G0 = d + 16
	E = -1
	if b != E {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[274])) = 44
	H = E
j:
	m.G0 = f + 16
	return H
k:
	Y = *(*int32)(unsafe.Add(a, _consts[272]))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = Fn25635(m, B)
	a = m.M
	n = Z + 1
	if uint32(Y) < uint32(n) {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, _consts[273]))
	C = B
	D = aa
m:
	ad = Fn60(m, D, C)
	a = m.M
	b = A
	goto b
a:
	A = Fn25094(m, l, f+12, d+12)
	a = m.M
	if A != -1 {
		goto k
	}
	b = -1
	goto b
d:
	R = 0
	v = *(*int32)(unsafe.Add(a, _consts[275]))
	h = *(*int32)(unsafe.Add(a, _consts[271]))
	e = Fn25635(m, h)
	a = m.M
	S = Fn25635(m, g)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h+e+-1))))
	x = base.B2i32(w != 47)
	i = e + S + x + 1
	T = *(*int32)(unsafe.Add(a, _consts[276]))
	if uint32(i) <= uint32(T) {
		y = v
		z = h
		goto n
	}
	j = Fn89(m, v, i)
	a = m.M
	if j == 0 {
		goto h
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[276])) = i
	*(*int32)(unsafe.Add(a, _consts[275])) = j
	V = *(*int32)(unsafe.Add(a, _consts[271]))
	y = j
	z = V
n:
	k = Fn60(m, y, z)
	a = m.M
	if w == 47 {
		goto o
	}
	W = 47
	*(*uint16)(unsafe.Add(a, uint32(k+e))) = uint16(W)
o:
	X = Fn60(m, k+e+x, g)
	a = m.M
	l = k
	goto a
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if s == 0 {
		goto e
	}
	if s == 47 {
		goto p
	}
	t = 0
q:
	g = l0 + t
	goto d
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if Q == 0 {
		goto e
	}
	t = 2
	goto q
l:
	ab = *(*int32)(unsafe.Add(a, _consts[273]))
	o = Fn89(m, ab, n)
	a = m.M
	if o == 0 {
		*(*int32)(unsafe.Add(a, _consts[274])) = 48
		b = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[272])) = n
	*(*int32)(unsafe.Add(a, _consts[273])) = o
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = ac
	D = o
	goto m
i:
	ae = *(*int32)(unsafe.Add(a, _consts[273]))
	af = m.G0
	c = af - 96
	m.G0 = c
	if 7 < uint32(l1) {
		goto r
	}
	F = Fn34(m, b, 1, ae, c+32)
	a = m.M
	if F == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[274])) = F
c:
	q = -1
f:
	m.G0 = c + 96
	H = q
	goto j
r:
	*(*int32)(unsafe.Add(a, _consts[274])) = 28
	goto c
s:
	p = 0
	if l1 == p {
		q = p
		goto f
	}
	G = Fn26(m, b, c+8)
	a = m.M
	if G != 0 {
		*(*int32)(unsafe.Add(a, _consts[274])) = G
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if ag == 3 {
		goto t
	}
	I = 2
u:
	if uint32(l1) < 4 {
		goto v
	}
	J = I
w:
	K = J | base.I64_extend_i32_u(l1<<5&64)
	ah = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if K&ah == K {
		q = p
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[274])) = 2
	goto c
t:
	I = 16384
	goto u
v:
	J = 0
	goto w
}
func Fn25103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, i, S, T, U, e, t, u, V, v, w, j, W, x, k, h int32
	var X, y, z, l, Y, n, Z, aa, A, B, o, ab, ac, p, C, ad int32
	var D, ae, q, af, ag, r, ah, E, F, ai, f, G, aj, ak, al, b int32
	var H, g, am, I, an, s, J int32
	var c, ao, ap, aq, ar, K, d, L, N, O, P, Q, as, at, au int64
	_, _, _, _, _, _ = S, T, W, Z, ac, ai
	R = m.G0
	i = R - 16
	m.G0 = i
	S = 89449876
	T = 89449880
	U = m.G0
	e = U - 16
	m.G0 = e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch t + -46 {
	case 0:
		goto f
	case 1:
		p = l0
		goto a
	default:
	}
	if t != 0 {
		j = l0
		goto c
	}
d:
	w = *(*int32)(unsafe.Add(a, _consts[271]))
	if w != 0 {
		p = w
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[274])) = 48
	f = -1
b:
	m.G0 = e + 16
	G = -1
	if f != G {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[274])) = 44
	J = G
i:
	m.G0 = i + 16
	return J
j:
	ad = *(*int32)(unsafe.Add(a, _consts[272]))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = Fn25635(m, D)
	a = m.M
	q = ae + 1
	if uint32(ad) < uint32(q) {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, _consts[273]))
	E = D
	F = af
l:
	ai = Fn60(m, F, E)
	a = m.M
	f = C
	goto b
a:
	C = Fn25094(m, p, i+12, e+12)
	a = m.M
	if C != -1 {
		goto j
	}
	f = -1
	goto b
c:
	W = 0
	x = *(*int32)(unsafe.Add(a, _consts[275]))
	k = *(*int32)(unsafe.Add(a, _consts[271]))
	h = Fn25635(m, k)
	a = m.M
	X = Fn25635(m, j)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k+h+-1))))
	z = base.B2i32(y != 47)
	l = h + X + z + 1
	Y = *(*int32)(unsafe.Add(a, _consts[276]))
	if uint32(l) <= uint32(Y) {
		A = x
		B = k
		goto m
	}
	n = Fn89(m, x, l)
	a = m.M
	if n == 0 {
		goto g
	}
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[276])) = l
	*(*int32)(unsafe.Add(a, _consts[275])) = n
	aa = *(*int32)(unsafe.Add(a, _consts[271]))
	A = n
	B = aa
m:
	o = Fn60(m, A, B)
	a = m.M
	if y == 47 {
		goto n
	}
	ab = 47
	*(*uint16)(unsafe.Add(a, uint32(o+h))) = uint16(ab)
n:
	ac = Fn60(m, o+h+z, j)
	a = m.M
	p = o
	goto a
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if u == 0 {
		goto d
	}
	if u == 47 {
		goto o
	}
	v = 0
p:
	j = l0 + v
	goto c
o:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if V == 0 {
		goto d
	}
	v = 2
	goto p
k:
	ag = *(*int32)(unsafe.Add(a, _consts[273]))
	r = Fn89(m, ag, q)
	a = m.M
	if r == 0 {
		*(*int32)(unsafe.Add(a, _consts[274])) = 48
		f = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[272])) = q
	*(*int32)(unsafe.Add(a, _consts[273])) = r
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = ah
	F = r
	goto l
h:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[273]))
	al = m.G0
	b = al - 64
	m.G0 = b
	H = Fn34(m, f, 1, ak, b)
	a = m.M
	if H == aj {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[274])) = H
	s = -1
e:
	m.G0 = b + 64
	J = s
	goto i
q:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
	ao = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aq
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = c
	ar = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = c
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = g
	K = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d = 1000000000
	L = base.I64_div_u_s(K, d)
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+48))
	O = base.I64_div_u_s(N, d)
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Q = base.I64_div_u_s(P, d)
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = Q
	as = P - Q*d
	*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(as)
	at = N - O*d
	*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(at)
	au = K - L*d
	*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(au)
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = g
	*(*int64)(unsafe.Add(a, uint32(l1)+132)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+124)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+116)) = c
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	I = (am + -1) & 255
	if 6 < uint32(I) {
		s = g
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = an
	s = g
	goto e
}
func Fn25105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, i, T, U, V, e, t, u, W, v, w, j, X, x, k, h int32
	var Y, y, z, l, Z, n, aa, ab, A, B, o, ac, ad, p, C, ae int32
	var D, af, q, ag, ah, r, ai, E, F, aj, f, G, ak, al, am, b int32
	var H, I, g, an, J, ao, s, K int32
	var c, ap, aq, ar, as, L, d, N, O, P, Q, R, at, au, av int64
	_, _, _, _, _, _ = T, U, X, aa, ad, aj
	S = m.G0
	i = S - 16
	m.G0 = i
	T = 89449876
	U = 89449880
	V = m.G0
	e = V - 16
	m.G0 = e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch t + -46 {
	case 0:
		goto f
	case 1:
		p = l0
		goto a
	default:
	}
	if t != 0 {
		j = l0
		goto c
	}
d:
	w = *(*int32)(unsafe.Add(a, _consts[271]))
	if w != 0 {
		p = w
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[274])) = 48
	f = -1
b:
	m.G0 = e + 16
	G = -1
	if f != G {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[274])) = 44
	K = G
i:
	m.G0 = i + 16
	return K
j:
	ae = *(*int32)(unsafe.Add(a, _consts[272]))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = Fn25635(m, D)
	a = m.M
	q = af + 1
	if uint32(ae) < uint32(q) {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, _consts[273]))
	E = D
	F = ag
l:
	aj = Fn60(m, F, E)
	a = m.M
	f = C
	goto b
a:
	C = Fn25094(m, p, i+12, e+12)
	a = m.M
	if C != -1 {
		goto j
	}
	f = -1
	goto b
c:
	X = 0
	x = *(*int32)(unsafe.Add(a, _consts[275]))
	k = *(*int32)(unsafe.Add(a, _consts[271]))
	h = Fn25635(m, k)
	a = m.M
	Y = Fn25635(m, j)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k+h+-1))))
	z = base.B2i32(y != 47)
	l = h + Y + z + 1
	Z = *(*int32)(unsafe.Add(a, _consts[276]))
	if uint32(l) <= uint32(Z) {
		A = x
		B = k
		goto m
	}
	n = Fn89(m, x, l)
	a = m.M
	if n == 0 {
		goto g
	}
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[276])) = l
	*(*int32)(unsafe.Add(a, _consts[275])) = n
	ab = *(*int32)(unsafe.Add(a, _consts[271]))
	A = n
	B = ab
m:
	o = Fn60(m, A, B)
	a = m.M
	if y == 47 {
		goto n
	}
	ac = 47
	*(*uint16)(unsafe.Add(a, uint32(o+h))) = uint16(ac)
n:
	ad = Fn60(m, o+h+z, j)
	a = m.M
	p = o
	goto a
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if u == 0 {
		goto d
	}
	if u == 47 {
		goto o
	}
	v = 0
p:
	j = l0 + v
	goto c
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if W == 0 {
		goto d
	}
	v = 2
	goto p
k:
	ah = *(*int32)(unsafe.Add(a, _consts[273]))
	r = Fn89(m, ah, q)
	a = m.M
	if r == 0 {
		*(*int32)(unsafe.Add(a, _consts[274])) = 48
		f = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[272])) = q
	*(*int32)(unsafe.Add(a, _consts[273])) = r
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = ai
	F = r
	goto l
h:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[273]))
	am = m.G0
	b = am - 64
	m.G0 = b
	H = -1
	I = Fn34(m, f, (l2^H)&1, al, b)
	a = m.M
	if I == ak {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[274])) = I
	s = H
e:
	m.G0 = b + 64
	K = s
	goto i
q:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
	ap = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ar
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = c
	as = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = c
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = g
	L = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d = 1000000000
	N = base.I64_div_u_s(L, d)
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+48))
	P = base.I64_div_u_s(O, d)
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	R = base.I64_div_u_s(Q, d)
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = R
	at = Q - R*d
	*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(at)
	au = O - P*d
	*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(au)
	av = L - N*d
	*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(av)
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = g
	*(*int64)(unsafe.Add(a, uint32(l1)+132)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+124)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+116)) = c
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	J = (an + -1) & 255
	if 6 < uint32(J) {
		s = g
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = ao
	s = g
	goto e
}
func Fn25133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	d := m.M
	var i, b, a, c, j, e, g, k, l, n, f, h, o, p, q int32
	_, _, _ = j, l, p
	i = m.G0
	b = i - 256
	m.G0 = b
	if l2 <= l3 {
		goto a
	}
	if l4&73728 != 0 {
		goto a
	}
	a = l2 - l3
	c = 256
	j = base.B2i32(uint32(a) < uint32(c))
	if uint32(a) < uint32(c) {
		goto c
	}
	e = c
d:
	if e == 0 {
		goto e
	}
	base.MemoryFill(m, b, l1, e)
e:
	if uint32(a) < uint32(c) {
		h = a
		goto f
	}
	g = a
g:
	k = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if k&32 != 0 {
		goto h
	}
	l = Fn25121(m, b, 256, l0)
	d = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
h:
	f = g + -256
	if 255 < uint32(f) {
		g = f
		goto g
	}
	h = f
f:
	o = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if o&32 != 0 {
		goto a
	}
	p = Fn25121(m, b, h, l0)
	d = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = b + 256
	return
c:
	e = a
	goto d
b:
	return
}
func Fn25173(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, l, h, d, n, o, i, j, e, b, f, p, k, q, r, c int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = g
	b = l
c:
	f = 1
	if b&f == 0 {
		c = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == p {
		c = f
		goto a
	}
	k = 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + 8
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(int64(q<<(uint(e)%32)) | int64(r))
	c = k
a:
	return c
b:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == n {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	j = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	e = j
	b = i
	goto c
}
func Fn25213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	l := m.M
	var d, e, b, f, g, c, a, h, i, j, k int32
	if l3 != 255 {
		goto b
	}
	if l1 == 0 {
		goto a
	}
	d = l1 << 2
	if d != 0 {
		base.MemoryFill(m, l0, int32(0), d)
		return
	}
a:
	return
b:
	if l1 < 1 {
		goto a
	}
	e = 255 - l3
	b = l0
	f = l1
c:
	g = *(*int32)(unsafe.Add(l, uint32(b)))
	c = 8
	a = 16711935
	h = int32(uint32(g)>>(uint(c)%32)) & a * e
	i = 8388736
	j = g & a * e
	*(*int32)(unsafe.Add(l, uint32(b))) = (h+int32(uint32(h)>>(uint(c)%32))&a+i)&-16711936 | int32(uint32(j+int32(uint32(j)>>(uint(c)%32))&a+i)>>(uint(c)%32))&a
	k = f + -1
	if k != 0 {
		b = b + 4
		f = k
		goto c
	}
	goto a
	goto a
}
func Fn25225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	l := m.M
	var d, e, b, f, g, c, a, h, i, j, k int32
	if l3 != 255 {
		goto b
	}
	if l1 == 0 {
		goto a
	}
	d = l1 << 2
	if d != 0 {
		base.MemoryFill(m, l0, int32(0), d)
		return
	}
a:
	return
b:
	if l1 < 1 {
		goto a
	}
	e = 255 - l3
	b = l0
	f = l1
c:
	g = *(*int32)(unsafe.Add(l, uint32(b)))
	c = 8
	a = 16711935
	h = int32(uint32(g)>>(uint(c)%32)) & a * e
	i = 8388736
	j = g & a * e
	*(*int32)(unsafe.Add(l, uint32(b))) = (h+int32(uint32(h)>>(uint(c)%32))&a+i)&-16711936 | int32(uint32(j+int32(uint32(j)>>(uint(c)%32))&a+i)>>(uint(c)%32))&a
	k = f + -1
	if k != 0 {
		b = b + 4
		f = k
		goto c
	}
	goto a
	goto a
}
func Fn25238(m *base.Module) int32 {
	a := m.M
	var e, g, b, d, f int32
	var c int64
	e = Fn84(m, 148, 4)
	a = m.M
	if e == 0 {
		g = 0
		*(*int32)(unsafe.Add(a, _consts[274])) = 48
		b = g
	} else {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(132))<<5 | 4
		b = e + 16
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1092616192
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4575657221408423936
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1065353216
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4575657222473777152
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	d = b + 80
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -4294967296
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 4575657222503137280
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 12884901888
	return b
}
func Fn25285(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, o, p, d, e, f, g, h, i, q int32
	var j, b, c, k int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n&128 == 0 {
		e = 1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == p {
		goto c
	}
	d = 2
d:
	e = d
b:
	j = 0
	b = m.T0[l].(func(*base.Module, int32, int64, int32) int64)(m, l0, j, e)
	a = m.M
	if b < j {
		k = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto e
	}
	h = 4
	i = f
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	c = b + base.I64_extend_i32_s(q-i)
g:
	if c < 2147483648 {
		k = c
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[274])) = 61
	return -1
c:
	d = 1
	goto d
a:
	return base.I32_wrap_i64(k)
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == 0 {
		c = b
		goto g
	}
	h = 20
	i = g
	goto f
}
func Fn25336(m *base.Module, l0 int32) {
	a := m.M
	var f, p, b, g, q, r, h, i, d, e, s, c, j, k, t, u int32
	var l, n int32
	var o int64
	f = 0
	p = m.G0
	b = p - 12608
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = f
	g = 8192
	q = Fn25337(m, b, b+4416, g, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != -6 {
		goto a
	}
	h = f
	i = g
c:
	d = i << 1
	if 8388608 < uint32(d) {
		goto a
	}
	e = Fn84(m, d+16, 4)
	a = m.M
	if e == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(d)<<5 | 4
	c = e + 16
e:
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	k = h - j>>31&j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = k
	t = Fn25337(m, b, c, d, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if c == 0 {
		goto f
	}
	o = *(*int64)(unsafe.Add(a, uint32(c+-8)))
	l = base.I32_wrap_i64(o)
	n = int32(1) << (uint(l) % 32)
	Fn86(m, c-n, int32(int64(n)+int64(base.I32_wrap_i64(int64(uint64(o)>>5)))), l)
	a = m.M
f:
	if t == -6 {
		h = k
		i = d
		goto c
	}
a:
	m.G0 = b + 12608
	return
b:
	return
d:
	s = 0
	*(*int32)(unsafe.Add(a, _consts[274])) = 48
	c = s
	goto e
}
func Fn25377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, b, j float32
	c = *(*float32)(unsafe.Add(a, uint32(l0)))
	d = *(*float32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*float32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*float32)(unsafe.Add(a, uint32(l0)+8))
	g = base.F32_sub(base.F32_mul(c, d), base.F32_mul(e, f))
	if l1 == 0 {
	} else {
		if base.F32_eq(g, float32(0)) != 0 {
		} else {
			h = *(*float32)(unsafe.Add(a, uint32(l0)+16))
			i = *(*float32)(unsafe.Add(a, uint32(l0)+20))
			b = base.F32_div(float32(1), g)
			*(*float32)(unsafe.Add(a, uint32(l1)+12)) = base.F32_mul(c, b)
			*(*float32)(unsafe.Add(a, uint32(l1))) = base.F32_mul(d, b)
			j = base.F32_neg(b)
			*(*float32)(unsafe.Add(a, uint32(l1)+8)) = base.F32_mul(f, j)
			*(*float32)(unsafe.Add(a, uint32(l1)+4)) = base.F32_mul(e, j)
			*(*float32)(unsafe.Add(a, uint32(l1)+20)) = base.F32_mul(b, base.F32_sub(base.F32_mul(e, h), base.F32_mul(c, i)))
			*(*float32)(unsafe.Add(a, uint32(l1)+16)) = base.F32_mul(b, base.F32_sub(base.F32_mul(f, i), base.F32_mul(d, h)))
		}
	}
	return base.F32_ne(g, float32(0))
}
func Fn25391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, i, v, j, R, w, d, e, c, S, k, b, l, x, n, o int32
	var y, p, z, A, g, B, C, D, E, F, G, H, I, q, h, T int32
	var J, U, r, f, V, K, L, s, W, X int32
	var t, N, O, P, Q int64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = l2 + 1
	v = u + i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j < v {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = u
	L = R
d:
	s = L + K<<3
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = W + i
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X + l2
	return s + 8
c:
	if j != 0 {
		goto e
	}
	w = 8
f:
	d = w
g:
	if d < v {
		d = d << 1
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = d << 3
	if c != 0 {
		goto h
	}
	Fn88(m, e)
	a = m.M
	f = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = V
	L = f
	goto d
e:
	w = j
	goto f
h:
	if e == 0 {
		S = Fn83(m, c)
		a = m.M
		f = S
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(e+-8)))
	k = base.I32_wrap_i64(t)
	b = int32(1) << (uint(k) % 32)
	l = int32(int64(b) + int64(c))
	x = l + 4
	if uint32(x) < uint32(l) {
		goto i
	}
	n = x
j:
	if uint32(b) < uint32(n) {
		goto k
	}
	o = b
l:
	y = e - b
	p = base.I32_wrap_i64(int64(uint64(t) >> 5))
	z = int32(int64(b) + int64(p))
	A = z + 4
	if uint32(b) < uint32(A) {
		goto m
	}
	g = b
n:
	if 32768 < uint32(g) {
		goto o
	}
	B = base.I32_clz(o + -1)
	if B == 0 {
		goto b
	}
	N = 1
	C = 32
	O = 65535
	if base.I32_wrap_i64(N<<(uint(base.I64_extend_i32_u(C-base.I32_clz(g+-1))&O)%64)) != base.I32_wrap_i64(N<<(uint(base.I64_extend_i32_u(C-B)&O)%64)) {
		goto b
	}
p:
	r = int32(int64(y) + int64(b))
q:
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = t&31 | base.I64_extend_i32_u(c)<<5
	f = r
	goto a
i:
	n = -1
	goto j
k:
	o = n
	goto l
b:
	H = Fn84(m, l, k)
	a = m.M
	if H == 0 {
		goto r
	}
	I = int32(int64(H) + int64(b))
	if uint32(c) < uint32(p) {
		goto s
	}
	q = p
t:
	if q == 0 {
		goto u
	}
	h = 0
v:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e+h))))
	*(*uint8)(unsafe.Add(a, uint32(I+h))) = uint8(T)
	J = h + 1
	if uint32(J) < uint32(q) {
		h = J
		goto v
	}
u:
	Fn86(m, y, z, k)
	a = m.M
	r = I
	goto q
o:
	P = 1
	D = 32
	E = 65539
	F = 16
	G = -1
	Q = 65535
	if base.I32_wrap_i64(P<<(uint(base.I64_extend_i32_u(D-base.I32_clz(int32(uint32(g+E)>>(uint(F)%32))+G))&Q)%64)) == base.I32_wrap_i64(P<<(uint(base.I64_extend_i32_u(D-base.I32_clz(int32(uint32(o+E)>>(uint(F)%32))+G))&Q)%64)) {
		goto p
	}
	goto b
m:
	g = A
	goto n
r:
	U = 0
	*(*int32)(unsafe.Add(a, _consts[274])) = 48
	f = U
	goto a
s:
	q = c
	goto t
}
func Fn25413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, i, Q, u, d, e, c, R, j, b, k, v, l, n, w int32
	var o, x, y, g, z, A, B, C, D, E, F, G, p, h, S, H int32
	var T, q, f, U, I, J, K, V int32
	var r, L, N, O, P int64
	if l0 < 1 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = s + l0
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i < t {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = s
	J = Q
e:
	K = l0 << 4
	if K == 0 {
		goto f
	}
	base.MemoryCopy(m, J+I<<4, l1, K)
f:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = V + l0
c:
	return
d:
	if i != 0 {
		goto g
	}
	u = 8
h:
	d = u
i:
	if d < t {
		d = d << 1
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = d << 4
	if c != 0 {
		goto j
	}
	Fn88(m, e)
	a = m.M
	f = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = U
	J = f
	goto e
g:
	u = i
	goto h
j:
	if e == 0 {
		R = Fn83(m, c)
		a = m.M
		f = R
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(e+-8)))
	j = base.I32_wrap_i64(r)
	b = int32(1) << (uint(j) % 32)
	k = int32(int64(b) + int64(c))
	v = k + 4
	if uint32(v) < uint32(k) {
		goto k
	}
	l = v
l:
	if uint32(b) < uint32(l) {
		goto m
	}
	n = b
n:
	w = e - b
	o = base.I32_wrap_i64(int64(uint64(r) >> 5))
	x = int32(int64(b) + int64(o))
	y = x + 4
	if uint32(b) < uint32(y) {
		goto o
	}
	g = b
p:
	if 32768 < uint32(g) {
		goto q
	}
	z = base.I32_clz(n + -1)
	if z == 0 {
		goto b
	}
	L = 1
	A = 32
	N = 65535
	if base.I32_wrap_i64(L<<(uint(base.I64_extend_i32_u(A-base.I32_clz(g+-1))&N)%64)) != base.I32_wrap_i64(L<<(uint(base.I64_extend_i32_u(A-z)&N)%64)) {
		goto b
	}
r:
	q = int32(int64(w) + int64(b))
s:
	*(*int64)(unsafe.Add(a, uint32(q+-8))) = r&31 | base.I64_extend_i32_u(c)<<5
	f = q
	goto a
k:
	l = -1
	goto l
m:
	n = l
	goto n
b:
	F = Fn84(m, k, j)
	a = m.M
	if F == 0 {
		goto t
	}
	G = int32(int64(F) + int64(b))
	if uint32(c) < uint32(o) {
		goto u
	}
	p = o
v:
	if p == 0 {
		goto w
	}
	h = 0
x:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e+h))))
	*(*uint8)(unsafe.Add(a, uint32(G+h))) = uint8(S)
	H = h + 1
	if uint32(H) < uint32(p) {
		h = H
		goto x
	}
w:
	Fn86(m, w, x, j)
	a = m.M
	q = G
	goto s
q:
	O = 1
	B = 32
	C = 65539
	D = 16
	E = -1
	P = 65535
	if base.I32_wrap_i64(O<<(uint(base.I64_extend_i32_u(B-base.I32_clz(int32(uint32(g+C)>>(uint(D)%32))+E))&P)%64)) == base.I32_wrap_i64(O<<(uint(base.I64_extend_i32_u(B-base.I32_clz(int32(uint32(n+C)>>(uint(D)%32))+E))&P)%64)) {
		goto r
	}
	goto b
o:
	g = y
	goto p
t:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[274])) = 48
	f = T
	goto a
u:
	p = c
	goto v
}
func Fn25450(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, d, n, c, o, g, b, p, q, r, s, t, h, i, j int32
	var k, u, l int64
	e = 1
	k = base.I64_extend_i32_u(e) * base.I64_extend_i32_u(int32(18456))
	if base.I32_wrap_i64(int64(uint64(k)>>32)) != 0 {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[274])) = 48
		b = n
	} else {
		f = base.I32_wrap_i64(k)
		d = Fn83(m, f)
		a = m.M
		if d != 0 {
			c = 0
			for {
				if f == c {
					g = d
					break
				}
				o = 0
				*(*uint8)(unsafe.Add(a, uint32(d+c))) = uint8(o)
				c = c + 1
				continue
				break
			}
		} else {
			g = 0
		}
		b = g
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = 10596
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = 10597
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = 10598
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = -1
		q = 255
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = uint8(q)
		r = Fn25465(m, b)
		a = m.M
		s = m.ExcPending
		if s != 0 {
			return 0
		}
		if r == 216 {
			h = e
		} else {
			t = 0
			*(*int32)(unsafe.Add(a, _consts[284])) = 68806061
			h = t
		}
		u = *(*int64)(unsafe.Add(a, uint32(l0)+180))
		*(*int64)(unsafe.Add(a, uint32(l0)+172)) = u
		if b == 0 {
		} else {
			l = *(*int64)(unsafe.Add(a, uint32(b+-8)))
			i = base.I32_wrap_i64(l)
			j = int32(1) << (uint(i) % 32)
			Fn86(m, b-j, int32(int64(j)+int64(base.I32_wrap_i64(int64(uint64(l)>>5)))), i)
			a = m.M
		}
		return h
	}
	p = 0
	*(*int32)(unsafe.Add(a, _consts[284])) = 68771575
	return p
}
func Fn25494(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, r, s, h, P, t, b, e, Q, i, c, j, u, k, l, v int32
	var n, w, x, f, y, z, A, B, C, D, E, F, o, g, R, G int32
	var S, p, d, T, H, I, U int32
	var q, J, K, L, N int64
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = r + l2
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) < uint32(s) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = r
	I = P
e:
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, I+H, l1, l2)
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U + l2
c:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	return
d:
	if h != 0 {
		goto h
	}
	t = 65536
i:
	b = t
j:
	if uint32(b) < uint32(s) {
		b = b << 1
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto k
	}
	Fn88(m, e)
	a = m.M
	d = 0
a:
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = T
	I = d
	goto e
h:
	t = h
	goto i
k:
	if e == 0 {
		Q = Fn83(m, b)
		a = m.M
		d = Q
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(e+-8)))
	i = base.I32_wrap_i64(q)
	c = int32(1) << (uint(i) % 32)
	j = int32(int64(c) + int64(b))
	u = j + 4
	if uint32(u) < uint32(j) {
		goto l
	}
	k = u
m:
	if uint32(c) < uint32(k) {
		goto n
	}
	l = c
o:
	v = e - c
	n = base.I32_wrap_i64(int64(uint64(q) >> 5))
	w = int32(int64(c) + int64(n))
	x = w + 4
	if uint32(c) < uint32(x) {
		goto p
	}
	f = c
q:
	if 32768 < uint32(f) {
		goto r
	}
	y = base.I32_clz(l + -1)
	if y == 0 {
		goto b
	}
	J = 1
	z = 32
	K = 65535
	if base.I32_wrap_i64(J<<(uint(base.I64_extend_i32_u(z-base.I32_clz(f+-1))&K)%64)) != base.I32_wrap_i64(J<<(uint(base.I64_extend_i32_u(z-y)&K)%64)) {
		goto b
	}
s:
	p = int32(int64(v) + int64(c))
t:
	*(*int64)(unsafe.Add(a, uint32(p+-8))) = q&31 | base.I64_extend_i32_u(b)<<5
	d = p
	goto a
l:
	k = -1
	goto m
n:
	l = k
	goto o
b:
	E = Fn84(m, j, i)
	a = m.M
	if E == 0 {
		goto u
	}
	F = int32(int64(E) + int64(c))
	if uint32(b) < uint32(n) {
		goto v
	}
	o = n
w:
	if o == 0 {
		goto x
	}
	g = 0
y:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e+g))))
	*(*uint8)(unsafe.Add(a, uint32(F+g))) = uint8(R)
	G = g + 1
	if uint32(G) < uint32(o) {
		g = G
		goto y
	}
x:
	Fn86(m, v, w, i)
	a = m.M
	p = F
	goto t
r:
	L = 1
	A = 32
	B = 65539
	C = 16
	D = -1
	N = 65535
	if base.I32_wrap_i64(L<<(uint(base.I64_extend_i32_u(A-base.I32_clz(int32(uint32(f+B)>>(uint(C)%32))+D))&N)%64)) == base.I32_wrap_i64(L<<(uint(base.I64_extend_i32_u(A-base.I32_clz(int32(uint32(l+B)>>(uint(C)%32))+D))&N)%64)) {
		goto s
	}
	goto b
p:
	f = x
	goto q
u:
	S = 0
	*(*int32)(unsafe.Add(a, _consts[274])) = 48
	d = S
	goto a
v:
	o = b
	goto w
}
func Fn25620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, g, h, J, p, K, i, q, r, s, j, y, z, d, A, B int32
	var t, L, u, k, v, e, C, D, N, f, c, w, l, E, n, o int32
	var F, b, G, x, H int32
	I = m.G0
	g = I - 16
	m.G0 = g
	h = 0
e:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h))))
	if J != 0 {
		h = h + 1
		goto e
	}
	p = h + 0
	K = m.G0
	i = K - 16
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	if p != 0 {
		goto f
	}
	d = 0
b:
	m.G0 = i + 16
	A = d << 1
	B = 4
	t = Fn84(m, A+20, B)
	a = m.M
	if t == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(A+B)<<5 | 4
	u = t + 16
h:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	if d < 1 {
		goto c
	}
	k = l0
	v = p
	e = u
	C = d
i:
	D = g + 8
	N = m.G0
	f = N - 16
	m.G0 = f
	if D != 0 {
		goto j
	}
	c = 98526576
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto l
	}
	if w < 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	b = -3
a:
	m.G0 = f + 16
	if b == -1 {
		goto c
	}
	G = 0
	if G < b {
		goto n
	}
	x = G
o:
	H = C + -1
	if H != 0 {
		k = k + x
		v = v - x
		e = e + 2
		C = H
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.G0 = g + 16
	return u
f:
	q = l0
	r = p
	s = 0
d:
	j = Fn25613(m, 0, q, r, i+8)
	a = m.M
	if j == -1 {
		d = s
		goto b
	}
	if j <= -1 {
		goto d
	}
	y = s + 1
	z = r - j
	if z != 0 {
		q = q + j
		r = z
		s = y
		goto d
	}
	d = y
	goto b
g:
	L = 0
	*(*int32)(unsafe.Add(a, _consts[274])) = 48
	u = L
	goto h
j:
	c = D
	goto k
l:
	if w < 1 {
		goto p
	}
	if e == 0 {
		goto q
	}
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	b = -3
	goto a
m:
	l = Fn25612(m, f+12, 68806271, 1, c)
	a = m.M
	if 4 < uint32(l) {
		b = l
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if E < 65536 {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E&1023 | 56320
	b = l
	goto a
p:
	n = Fn25612(m, f+8, k, v, c)
	a = m.M
	if 4 < uint32(n) {
		b = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if o < 65536 {
		F = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o&1023 | 56320
	F = int32(uint32(o)>>10) + 55232
r:
	if e == 0 {
		b = n
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(F)
	b = n
	goto a
n:
	x = b
	goto o
}
func Fn25675(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, a, g, h, i, j, c int32
	var k, d, l, n, e, f, s, o, t, p, q int64
	r = m.G0
	a = r - 16
	m.G0 = a
	if l1 != 0 {
		g = 31
		h = l1 >> (uint(g) % 32)
		i = l1 ^ h - h
		d = base.I64_extend_i32_u(i)
		l = 0
		j = base.I32_clz(i) ^ g
		c = 112 - j
		if c <= 63 {
			if c == 0 {
				e = d
				f = l
			} else {
				n = base.I64_extend_i32_u(c)
				e = d << (uint(n) % 64)
				f = int64(uint64(d)>>(uint(base.I64_extend_i32_u(0-c))%64)) | l<<(uint(n)%64)
			}
		} else {
			e = 0
			f = d << (uint(base.I64_extend_i32_u(c)) % 64)
		}
		*(*int64)(unsafe.Add(b, uint32(a))) = e
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
		s = *(*int64)(unsafe.Add(b, uint32(a)+8))
		if l1 < 0 {
			o = int64(-9223372036854775807 - 1)
		} else {
			o = 0
		}
		t = *(*int64)(unsafe.Add(b, uint32(a)))
		p = t
		q = base.I64_extend_i32_u(j)<<48 + (s ^ 281474976710656) + 4611404543450677248 | o
	} else {
		k = 0
		p = k
		q = k
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = p
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = q
	m.G0 = a + 16
	return
}
