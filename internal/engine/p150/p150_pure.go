package p150

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p149"
	"math"
	"unsafe"
)

func Fn74(m *base.Module, l0 int32) int64 {
	d := m.M
	var e, a, b, c int64
	e = *(*int64)(unsafe.Add(d, uint32(l0)))
	a = e + -7046029254386353131
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	b = (int64(uint64(a)>>30) ^ a) * -4658895280553007687
	c = (int64(uint64(b)>>27) ^ b) * -7723592293110705685
	return int64(uint64(c)>>31) ^ c
}
func Fn626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, n, e, o, p, f, c, q, g, r, s, t, u int32
	var h, v, i, w, d, x, y int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110789
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	o = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if o&e != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110790
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110791
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	c = Fn24990(m, l0, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110792
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = 0
	if c == g {
		d = g
		goto b
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if u&-2 == 5366 {
		i = c
		goto e
	}
	h = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h == 0 {
		d = r
		goto b
	}
	i = h
e:
	w = *(*int32)(unsafe.Add(a, uint32(i)+20))
	d = w
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return d
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, g, b, h, i, j, k, l, n, c, f, d, o, p, q, r int32
	var s, t int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121358
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == e {
		c = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if k&-2 == 5422 {
		c = l1
		goto a
	}
	l = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = l
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121359
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121360
	d = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return
b:
	return
c:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, d, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, c, x, y, z int32
	_, _, _, _, _ = e, l, p, s, v
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120409
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	i = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if i&d != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120410
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = Fn24794(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120411
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = Fn24794(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120412
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = Fn24794(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120413
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	v = Fn24794(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120414
	c = Fn22911(m, 82591976)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120415
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120416
	Fn22925(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, b, i, j, e, k, l, c, n, o, p, d, q, r, s int32
	var f, t, u, v int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146494
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	k = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if k&e != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146495
	c = Fn22911(m, 83713752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146496
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn24747(m, c, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146497
	d = Fn514(m, l0, l1, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	f = 30
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146499
	t = Fn771(m, l0, l1, l2, l3, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return t
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146498
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = Fn24782(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
	goto d
}
func Fn806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 147542
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 147543
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = Fn1247(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 147544
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 147545
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	d = Fn1247(m, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 147546
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 147547
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	e = Fn1242(m, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 147548
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	l = Fn807(m, l0, c, d, e, l4, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return l
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn877(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, b, i, j, g, k, l, n, o, c, p, q, d, r, s int32
	var e, t, u int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 116724
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	k = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if k&g != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116725
	n = Fn24908(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116726
	c = Fn24891(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116727
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1 < q {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 116728
	d = Fn24916(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116729
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s < 2 {
		e = f
		goto b
	}
e:
	e = 1
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return e
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1154(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, d, e, k, l, n, c, o, p, q, f, r, g int32
	var s, t int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 141469
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = e | 1
	Fn994(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141470
	l = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if l&1 != 0 {
		goto d
	}
	Fn25009(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141471
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141473
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-5349) < 2 {
		g = c
		goto e
	}
	f = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	g = f
e:
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1155(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, e, k, l, n, c, o, p, q, f, r, g int32
	var s, t, u int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 141464
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = e | 1
	Fn994(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141465
	l = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if l&1 != 0 {
		goto d
	}
	Fn25009(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141466
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141468
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-5349) < 2 {
		g = c
		goto e
	}
	f = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	g = f
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	t = *(*int32)(unsafe.Add(a, uint32(g)+88))
	m.G0 = b + 32
	return t
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1284(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, c, o, f, d, g, e, p, q, r, s int32
	var t, h, u int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 153151
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = Fn25510(m, 82547648)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = Fn22907(m, l, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f < 1 {
		goto b
	}
	d = (c + 15) & -4
	g = f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153152
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = Fn22911(m, 82547648)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153153
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153154
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	h = g + -1
	if h != 0 {
		d = d + 4
		g = h
		goto c
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn1343(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q, r int32
	var s, t, u int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113238
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113239
	c = Fn22911(m, 82553200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113240
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1344(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113241
	d = Fn22911(m, 82553200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113242
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1344(m, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		s = *(*int32)(unsafe.Add(a, _consts[4]))
		t = base.I32_div_s(l0-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1401(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, n, e, o, p, q, r int32
	var s int32
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120761
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120762
	c = Fn22911(m, 82544760)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120763
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 518174919360512
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	d = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	e = 2048
	o = base.I32_div_s(c-n, e)
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = base.I32_div_s(l0-q, e)
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 48
	return
}
func Fn1447(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, d, n, o, p, q, r int32
	var s int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120487
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120488
	c = Fn22911(m, 82545344)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120489
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120490
	d = Fn22911(m, 82545344)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120491
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[3]))
		q = *(*int32)(unsafe.Add(a, _consts[4]))
		r = base.I32_div_s(l0-q, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1451(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, d, n, o, p, q, r int32
	var s int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113119
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113120
	c = Fn22911(m, 82545344)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113121
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113122
	d = Fn22911(m, 82545344)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113123
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[3]))
		q = *(*int32)(unsafe.Add(a, _consts[4]))
		r = base.I32_div_s(l0-q, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1488(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, d, n, o, p, q, r int32
	var s, t int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113193
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113194
	c = Fn22911(m, 82545344)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113195
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113196
	d = Fn22911(m, 82560744)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113197
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1451(m, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[3]))
		r = *(*int32)(unsafe.Add(a, _consts[4]))
		s = base.I32_div_s(l0-r, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1520(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q, r int32
	var s, t, u int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121327
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121328
	c = Fn22911(m, 82553200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121329
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1344(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121330
	d = Fn22911(m, 82553200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121331
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1344(m, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		s = *(*int32)(unsafe.Add(a, _consts[4]))
		t = base.I32_div_s(l0-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1694(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, d, h, c, i, j, k, l, n, o, p, q, r int32
	var s, t, u int32
	_, _, _ = e, j, q
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 6356551598081
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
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
	c = Fn1572(m, d, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1482
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 13344463388672
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+136))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, c, l, 10)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1483
	Fn1793(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn1738(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, e, f, g, h, i, j, q, c, k, r, l, s int32
	var d, t, u, v int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	if e != 0 {
		d = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[13]))
	if f != 0 {
		h = f
		goto c
	}
	g = 82592228
	*(*int32)(unsafe.Add(a, _consts[13])) = g
	h = g
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13207
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == i {
		c = i
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	c = q
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13208
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn23090(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13209
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = Fn23091(m, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = l
	d = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13210
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	t = Fn1918(m, d, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return t
	}
a:
	return 0
}
func Fn1966(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	b = 3
	return base.B2i32(a != 1210) & (base.B2i32(a&16382 != 832) & (base.B2i32(4294959814 < uint32(a+-8291)) & base.B2i32(uint32(b) < uint32(a+-822))) & base.B2i32(26 < uint32(a+-836)) & base.B2i32(6 < uint32(a+-865)) & base.B2i32(8 < uint32(a+-874)) & base.B2i32(7 < uint32(a+-887)) & base.B2i32(uint32(b) < uint32(a+-903)) & base.B2i32(14 < uint32(a+-909)) & base.B2i32(281 < uint32(a+-926))) & (base.B2i32(uint32(a+-1497) < 4294967012) & base.B2i32(uint32(a+-1509) < 4294967294)) & (base.B2i32(uint32(a+-1745) < 4294967064) & base.B2i32(uint32(a+-1821) < 4294967224)) & (base.B2i32(uint32(a+-2155) < 4294966964) & base.B2i32(uint32(a+-3896) < 4294965567)) & (base.B2i32(uint32(a+-4351) < 4294966845) & base.B2i32(uint32(a+-4495) < 4294967156)) & (base.B2i32(uint32(a+-5085) < 4294966708) & base.B2i32(uint32(a+-6289) < 4294966094)) & (base.B2i32(uint32(a+-6923) < 4294966664) & base.B2i32(uint32(a+-7245) < 4294966976)) & (base.B2i32(uint32(a+-8053) < 4294966490) & base.B2i32(uint32(a+-8289) < 4294967206))
}
func Fn2320(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var r, s, b, t, g, h, c, u, v, i, d, w, e, f, j, k int32
	var l, x, n, o, p, y, q, z, A, B, C, D int32
	var E int64
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = base.I32_wrap_i64(l2)
	if uint64(l2) < 4294967296 {
		goto a
	}
	h = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 33805
	c = Fn22907(m, 82492552, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	E = int64(uint64(l2) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(E)
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	v = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = v - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if i < 1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = w
	j = i
d:
	k = 4
	l = f + k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	n = j + -1
	if n != 0 {
		e = e + k
		f = l
		j = n
		goto d
	}
c:
	q = c
e:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = base.I32_div_s(l0-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return
a:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 33806
	p = Fn22907(m, 82492552, o)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32((p+15)&-4))) = g
		q = p
		goto e
	}
b:
	return
}
func Fn2694(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, n, o, p, q, d, r, s int32
	var e, t, u, v, w, x, y, z, A int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160556
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn25510(m, 82571160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn22907(m, i, 3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160557
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if s != 0 {
		goto b
	}
	e = 89435048
c:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = base.I32_div_s(c-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160558
	y = Fn3430(m, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return y
	}
a:
	return 0
b:
	e = 89435044
	goto c
}
func Fn2701(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, p, q, r, d int32
	var s, t, u, v, w, x, y, z, A, B int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160391
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn22907(m, h, 2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160392
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn2054(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = base.I32_div_s(c-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160393
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = Fn2054(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160394
	z = Fn3430(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return z
	}
a:
	return 0
}
func Fn2727(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, n, o, p, q, d, r, s int32
	var e, t, u, v, w, x, y, z, A int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160412
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn25510(m, 82571160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn22907(m, i, 3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160413
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if s != 0 {
		goto b
	}
	e = 89435048
c:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = base.I32_div_s(c-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160414
	y = Fn3430(m, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return y
	}
a:
	return 0
b:
	e = 89435044
	goto c
}
func Fn2814(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var g, h, b, i, c, j, k, d, l, f, e, n, o, p, q, r int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 20920
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 82590736)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20921
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20922
	d = Fn22911(m, 82618760)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20925
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	if l0 == f {
		goto b
	}
	e = Fn2749(m, l0, l1, c, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20927
	if e == 0 {
		goto b
	}
	o = Fn1573(m, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return o
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2897(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, p, b, f, c, g, q, r, d, s, t, u, v, w, x, h int32
	var i, j, k, y, l, n, o int64
	e = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = base.I64_extend_i32_s(c)
	j = i * 365
	g = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if c < e {
		goto a
	}
	q = base.I32_div_u_s(c+99, int32(100))
	r = base.I32_div_u_s(c+399, int32(400))
	k = j - base.I64_extend_i32_u(q) + int64(uint64(i+3)>>2) + base.I64_extend_i32_u(r)
b:
	u = base.I32_div_s(g*367+-362, int32(12))
	y = int64(*(*int16)(unsafe.Add(a, uint32(l0)+14)))
	l = k + base.I64_extend_i32_s(u+-1) + y
	if g < 3 {
		h = f
		o = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54900
	v = Fn2889(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if v != 0 {
		goto e
	}
	n = -2
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	h = x
	o = n + l
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return o + -719528
a:
	d = 0 - c
	s = base.I32_div_u_s(d, int32(100))
	t = base.I32_div_u_s(d, int32(400))
	k = j + base.I64_extend_i32_u(s) - base.I64_extend_i32_u(int32(uint32(d)>>2)+t)
	goto b
d:
	return 0
e:
	n = -1
	goto f
}
func Fn2942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, e, j, k, l, n, o, p, q, r, s int32
	var t, u, v, c, w int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == d {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = h + i<<3
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if j&-2 != 426 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52959
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(e)+140))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52960
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+180))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = base.B2i32(r != 0)
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return c
c:
	c = 1
	goto a
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52961
	t = *(*int32)(unsafe.Add(a, uint32(e)+128))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		c = d
		goto a
	}
	goto c
b:
	return 0
}
func Fn2946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, l, n, c, o, p, d, q, r, s int32
	var t, e, u, v int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 == f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if k&-2 != 426 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52971
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	l = Fn2947(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52973
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	o = Fn2948(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52976
	s = Fn2893(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52975
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	q = Fn2891(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = q
		goto d
	}
a:
	return 0
}
func Fn3016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, f, g, k, l, c, n, o, d, p, e, q, r int32
	var s int32
	var t, u int64
	_, _, _ = h, t, u
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 181006
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = g | 1
	Fn2850(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181008
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == l {
		goto b
	}
	t = Fn2871(m, c, base.I64_extend_i32_s(l0))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181010
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == o {
		goto b
	}
	u = Fn2871(m, d, base.I64_extend_i32_s(l1))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 181011
	e = Fn22911(m, 82626496)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return e
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3118(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o, p, q, r int32
	var s int32
	_ = q
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 51581
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82634080)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51582
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = *(*int32)(unsafe.Add(a, _consts[17]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = d | 1
	Fn3125(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	e = 0
	k = *(*int32)(unsafe.Add(a, _consts[18]))
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51584
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = Fn3113(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return l0
	}
a:
	return 0
}
func Fn3293(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, c, k, e, l, f, n, o, p, q int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 55321
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, _consts[20]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = d | 1
	Fn3285(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55322
	c = Fn3092(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55323
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = *(*int32)(unsafe.Add(a, _consts[21]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = e | 1
	Fn2873(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55325
	f = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c != 0 {
		goto d
	}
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
d:
	o = Fn3095(m, c, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return o
}
func Fn3420(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, g, c, d, h, i, e, j, p, k, f, q, r, s int32
	var t, u, v, w, l, x int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13988708483073
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == n {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l1 <= d {
		l = g
		goto c
	}
	if 1073741822 < d {
		k = 2147483647
		f = c
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3259
	h = d << 1
	i = 5
	if i < h {
		goto e
	}
	e = i
f:
	if e < l1 {
		goto g
	}
	j = e
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = j
	f = p
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3260
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	q = Fn3577(m, f, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = w
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = h
	goto f
g:
	j = l1
	goto h
a:
	return
}
func Fn3621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, i, c, j, d, e, k, l, n, o, p, q, r int32
	var s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3264
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	Fn3619(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3265
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3266
	if l1 < 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j <= l1 {
		goto b
	}
	d = (c+15)&-4 + l1<<2
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3267
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k <= l1 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return e
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, f, c, d, j, k, l, g, e, n, o, p, q, r int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 < h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4391
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	d = int32(uint32(l1) >> 5)
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j <= d {
		g = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4392
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k <= d {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
	g = int32(uint32(l)>>(uint(l1)%32)) & 1
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return g
e:
	Fn22930(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4393
	e = Fn22911(m, 82571680)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4394
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4395
	Fn22925(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn3764(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, c, d int32
	a = *(*int32)(unsafe.Add(e, uint32(l1)+16))
	b = -354
	c = -12
	d = -76
	return base.B2i32(uint32(a+-953) < 6844) & base.B2i32(uint32(a+-1309) < uint32(b)) & (base.B2i32(uint32(a+-2863) < 4294965744) & base.B2i32(uint32(a+-3885) < 4294966276)) & (base.B2i32(uint32(a+-3979) < 4294967204) & base.B2i32(uint32(a+-3993) < uint32(c))) & (base.B2i32(uint32(a+-3997) < 4294967294) & base.B2i32(uint32(a+-4089) < 4294967206)) & (base.B2i32(uint32(a+-4615) < 4294966772) & base.B2i32(uint32(a+-4675) < 4294967238)) & (base.B2i32(uint32(a+-4901) < 4294967072) & base.B2i32(uint32(a+-5257) < uint32(b))) & (base.B2i32(uint32(a+-5611) < 4294966944) & base.B2i32(uint32(a+-6217) < 4294966692)) & (base.B2i32(uint32(a+-6295) < uint32(d)) & base.B2i32(uint32(a+-6627) < 4294966966)) & (base.B2i32(uint32(a+-6899) < 4294967026) & base.B2i32(uint32(a+-6913) < uint32(c))) & (base.B2i32(uint32(a+-7425) < 4294966786) & base.B2i32(uint32(a+-7443) < 4294967280)) & (base.B2i32(uint32(a+-7523) < uint32(d)) & base.B2i32(uint32(a+-7591) < 4294967230)) & (base.B2i32(uint32(a+-7619) < 4294967270) & base.B2i32(uint32(a+-7795) < 4294967122)) & 1
}
func Fn3822(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, e, g, c, k, f, l, n, o, p, q int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 757469022257153
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == h {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176363
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176364
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	c = Fn3595(m, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176365
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176366
	if f < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(l <= f) {
		n = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+f<<2)))
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return n
	}
c:
	Fn22930(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn4050(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, n, o, p, e, q, r int32
	var s int32
	_ = o
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18248
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18249
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18250
	k = *(*int32)(unsafe.Add(a, _consts[23]))
	d = Fn1572(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18252
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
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
b:
	o = Fn1626(m, d, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18253
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn1573(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18254
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1605(m, l0, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return
}
func Fn4055(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1305) < 6658) & base.B2i32(uint32(a+-1777) < 4294966828) & (base.B2i32(uint32(a+-1799) < 4294967276) & base.B2i32(uint32(a+-1841) < 4294967256)) & (base.B2i32(uint32(a+-3044) < 4294966095) & base.B2i32(uint32(a+-3055) < 4294967291)) & (base.B2i32(uint32(a+-4017) < 4294966336) & base.B2i32(uint32(a+-4042) < 4294967273)) & (base.B2i32(uint32(a+-4058) < 4294967286) & base.B2i32(uint32(a+-4077) < 4294967281)) & (base.B2i32(uint32(a+-4095) < 4294967282) & base.B2i32(uint32(a+-4099) < 4294967294)) & (base.B2i32(uint32(a+-4611) < 4294966786) & base.B2i32(uint32(a+-4669) < 4294967240)) & (base.B2i32(uint32(a+-5663) < 4294966304) & base.B2i32(uint32(a+-5979) < 4294966986)) & (base.B2i32(uint32(a+-6525) < 4294966752) & base.B2i32(uint32(a+-6539) < 4294967284)) & (base.B2i32(uint32(a+-6719) < 4294967118) & base.B2i32(uint32(a+-6939) < 4294967078)) & (base.B2i32(uint32(a+-7161) < 4294967076) & base.B2i32(uint32(a+-7617) < 4294966842)) & (base.B2i32(uint32(a+-7623) < 4294967292) & base.B2i32(uint32(a+-7961) < 4294966960)) & 1
}
func Fn4063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, b, c, g, h, j, p, q, k, l, r, i, s, n, d int32
	var e int32
	f = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l1 == f {
		goto c
	}
	if g == 0 {
		d = f
		e = c
		goto a
	}
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3665
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3667
	p = Fn1714(m, l1, j)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	if p == 0 {
		goto f
	}
	l = 1
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = l
	e = r
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return d
c:
	if g == 0 {
		d = f
		e = c
		goto a
	}
	i = g
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3664
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if s != 0 {
		goto i
	}
	d = 1
	e = c
	goto a
j:
	l = 0
	goto g
f:
	k = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if k != 0 {
		h = k
		goto d
	}
	goto j
e:
	return 0
b:
	d = f
	e = c
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if n != 0 {
		i = n
		goto h
	}
	goto b
	goto b
}
func Fn4068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, b, h, i, j, d, k, l, e, n, o, p, q, r, f int32
	var s, t, u int32
	c = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 15792594747394
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l0 == c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3678
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+36)))
	d = Fn4061(m, l0, l1, l2, 0, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3679
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+220))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3680
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn4069(m, l0, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return d
c:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn4094(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, i, j, e, c, k, l, n, o, d, p, q, r int32
	var s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40250
	Fn4092(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40252
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	Fn4069(m, c, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o + 1
	m.G0 = b + 32
	return
c:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40253
	d = Fn22911(m, 82587408)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40254
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1610(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40255
	Fn22925(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn4124(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, c, k, d, l, e, f, n, o, p, q, r, s int32
	var t, u, v, w, g, x int32
	_ = h
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 57247619088384
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	c = Fn22911(m, 82675456)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	l = 0
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if d == l {
		p = base.I32_div_s(l0-f, int32(2048))
		q = 0
		*(*uint8)(unsafe.Add(a, uint32(e+p))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	} else {
		n = base.I32_div_s(d-f, int32(2048))
		o = 0
		*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w + g
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x + g
	m.G0 = b + 16
	return
}
func Fn4158(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = b
	*(*int32)(unsafe.Add(a, _consts[25])) = b
	*(*int32)(unsafe.Add(a, _consts[26])) = b
	*(*int32)(unsafe.Add(a, _consts[27])) = b
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, _consts[29])) = b
	*(*int32)(unsafe.Add(a, _consts[30])) = b
	*(*int32)(unsafe.Add(a, _consts[31])) = b
	*(*int32)(unsafe.Add(a, _consts[32])) = b
	*(*int32)(unsafe.Add(a, _consts[33])) = b
	*(*int32)(unsafe.Add(a, _consts[34])) = b
	*(*int32)(unsafe.Add(a, _consts[35])) = b
	*(*int32)(unsafe.Add(a, _consts[36])) = b
	*(*int32)(unsafe.Add(a, _consts[37])) = b
	*(*int32)(unsafe.Add(a, _consts[38])) = b
	*(*int32)(unsafe.Add(a, _consts[39])) = b
	*(*int32)(unsafe.Add(a, _consts[40])) = b
	*(*int32)(unsafe.Add(a, _consts[41])) = b
	*(*int32)(unsafe.Add(a, _consts[42])) = b
	*(*int32)(unsafe.Add(a, _consts[43])) = b
	*(*int32)(unsafe.Add(a, _consts[44])) = b
	*(*int32)(unsafe.Add(a, _consts[45])) = b
	*(*int32)(unsafe.Add(a, _consts[46])) = b
	Fn25600(m, 82676400, 23)
	a = m.M
	return
}
func Fn4463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, o, p, c, d, e, f, g, h, i, j, k, l int32
	var q, r, s, t, y, n, z, A, B, C int32
	var D, u int64
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if l1 < o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15135
	if l1 != 0 {
		goto c
	}
	s = 32
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15136
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15137
	D = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	u = D*25214903917 + 11
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u & 281474976710655
	t = base.I32_wrap_i64(int64(uint64(u)>>16)) & (int32(base.Ui32(int32(-2147483648))>>(uint(s)%32))&l1<<1 + -1)
	if l1 <= t {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return t
e:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15138
	n = Fn22911(m, 82573472)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15139
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn1610(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15140
	Fn22925(m, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = 16
	c = int32(uint32(l1) >> (uint(p) % 32))
	if c != 0 {
		goto g
	}
	d = 0
h:
	if c != 0 {
		goto i
	}
	e = l1
j:
	f = int32(uint32(e) >> 8)
	if f != 0 {
		goto k
	}
	g = d
l:
	if f != 0 {
		goto m
	}
	h = e
n:
	i = int32(uint32(h) >> 4)
	if i != 0 {
		goto o
	}
	j = g
p:
	if i != 0 {
		goto q
	}
	k = h
r:
	l = int32(uint32(k) >> 2)
	if l != 0 {
		goto s
	}
	q = j
t:
	if l != 0 {
		goto u
	}
	r = k
v:
	s = 31 - (q | base.B2i32(1 < uint32(r)))
	goto d
g:
	d = p
	goto h
i:
	e = c
	goto j
k:
	g = d | 8
	goto l
m:
	h = f
	goto n
o:
	j = g | 4
	goto p
q:
	k = i
	goto r
s:
	q = j | 2
	goto t
u:
	r = l
	goto v
a:
	return 0
}
func Fn4623(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, d, l, n, e, o, f, p, q, r int32
	var s int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9502
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = Fn22911(m, 82690712)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9503
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4486(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9504
	d = Fn4487(m, c, 97, 122)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9506
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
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
b:
	e = Fn4487(m, d, 65, 90)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9508
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn4487(m, e, 48, 57)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9510
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	q = Fn4488(m, f, 95)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return q
}
func Fn4753(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, l, c, n, o, p, d, q, r, f, g, h, s int32
	var t, e, u, v int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l == i {
		goto c
	}
	e = l0
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return e
d:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4643
	c = Fn22911(m, 82713160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if o != 0 {
		d = 0
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = p
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4645
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn4809(m, c, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4648
	if c == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	f = r & 255
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f == g {
		goto f
	}
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(g == h))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(base.B2i32(s == h))
f:
	if f == 0 {
		e = c
		goto b
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(t)
	e = c
	goto b
a:
	return 0
}
func Fn4849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, d, j, k, l, n, o, p, q, r, s, t int32
	var f, e, u, v int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = l0 + -2
	if l1 <= c {
		goto c
	}
	e = l0 + -1
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return e
d:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4255
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4257
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	d = l0 + -1
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+104))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l2, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if base.B2i32(n&64512 == 56320) == 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4258
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+104))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l2, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4259
	if s&64512 == 55296 {
		goto e
	}
	f = d
f:
	e = f
	goto b
a:
	return 0
e:
	f = c
	goto f
}
func Fn4862(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, e, i, c, j, k, l, d, n, o, p, q, r int32
	var s, t int32
	_, _ = f, p
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 38821
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	e = Fn4861(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38822
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38823
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38824
	l = *(*int32)(unsafe.Add(a, _consts[47]))
	d = Fn1572(m, c, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38826
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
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
b:
	p = Fn1572(m, d, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 38827
	r = Fn1573(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
}
func Fn4936(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, e, i, c, j, k, l, d, n, o, p, q, r int32
	var s, t int32
	_, _ = f, p
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 38731
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	e = Fn4935(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38732
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38733
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38734
	l = *(*int32)(unsafe.Add(a, _consts[48]))
	d = Fn1572(m, c, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38736
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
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
b:
	p = Fn1572(m, d, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 38737
	r = Fn1573(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
}
func Fn5016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, i, c, j, e, k, f, l, n, o, p, q, g, r int32
	var s, t, u, v int32
	_ = s
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 15272903704578
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == d {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3557
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = 3
	l = *(*int32)(unsafe.Add(a, uint32(e+k<<(uint(f)%32))+108))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3558
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(e+n<<(uint(f)%32))+100))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, c, j, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3559
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3560
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	s = Fn1849(m, l1, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return l1
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn5073(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	c = 0
	d = m.G0
	b = d - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 40033390166017
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 18266495909888
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	Fn4668(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9322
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
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9323
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+128))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(t)
	m.G0 = b + 48
	return
}
func Fn5074(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	c = 0
	d = m.G0
	b = d - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 20014547599361
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 18266495909888
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	Fn4668(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4661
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
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4662
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+128))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(t)
	m.G0 = b + 48
	return
}
func Fn5075(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	c = 0
	d = m.G0
	b = d - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 166034845728769
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 18266495909888
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	Fn4668(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38659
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
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38660
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+128))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(t)
	m.G0 = b + 48
	return
}
func Fn5090(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, c, d, e, f, g, h, i, j, k, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 < c {
		h = c
		goto a
	}
	d = c
b:
	e = 1
	f = d << (uint(e) % 32)
	g = f | e
	if f < l1 {
		d = g
		goto b
	}
	h = g
a:
	i = 1
	j = h << (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j | i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7718
	k = j + 2
	p = Fn22907(m, 82492552, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7719
	v = Fn22907(m, 82492552, k)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[3]))
		z = *(*int32)(unsafe.Add(a, _consts[4]))
		A = base.I32_div_s(l0-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
		B = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 16
		return
	}
c:
	return
}
func Fn5216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, e, f, o, c, p, q, r, s, t, d, u, v, g int32
	var h, w, i, x, j, k, y int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	f = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o < f {
		j = e
		k = f
		goto b
	}
	c = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4249
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4250
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+104))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l1, l2+c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4252
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto c
	}
	u = Fn1702(m, d, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if s != u {
		goto d
	}
	g = 1
	h = c + g
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w <= h {
		i = g
		goto e
	}
	c = h
	goto f
c:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return k
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = x
	k = i
	goto b
d:
	i = 0
	goto e
a:
	return 0
	goto d
}
func Fn5277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, c int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 39128
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l2 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39129
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+104))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39130
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+104))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l2, l1+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 39133
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = Fn1920(m, k<<10&1047552|q&1023+65536)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn1738(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	if s == v {
		goto c
	}
	c = -1
d:
	return c
a:
	return 0
c:
	c = 2
	goto d
}
func Fn5367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, e, d, l, f, n, o, p, q, g, r int32
	var s, t int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k <= c {
		g = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45851
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45852
	if c < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l <= c {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+c<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45854
	if l1 == 0 {
		goto b
	}
	n = Fn5368(m, l1, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = base.B2i32(p < q)
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return g
c:
	Fn22930(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn5571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 96633
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82915808)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96634
	if l1 == 0 {
		goto b
	}
	d = 0
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = base.I32_div_s(l1-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96635
	if l2 == d {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = base.I32_div_s(l2-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 96636
	q = Fn8460(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return q
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, b, j, c, g, k, l, h, d, n, o, e, p, q, r int32
	var s, t, u, v int32
	_ = q
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 415069934452738
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto b
	}
	g = 1
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + g
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = l + g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 96642
	d = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96643
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96644
	e = Fn1572(m, d, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96646
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	q = Fn1626(m, e, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96647
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = Fn1573(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn5588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, e, f, g, h, i, j, p, q, r, s int32
	var t, u int32
	var d int64
	var v float64
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 7125350744071
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 82754072)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1660
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+12)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+13)))
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0)+56)))
	v = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn5666(m, c, j, p, q, i, r, h, g, v, f, e, l1, s)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn5599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
	a := m.M
	var e, g, b, h, i, j, k, c, l, f, n, o, p, q, r, d int32
	var s, t, u, v, w int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(e)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49510
	c = Fn4163(m, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49511
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = 0
	if c == f {
		d = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if p&-2 == 392 {
		d = c
		goto b
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
b:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return
a:
	return
}
func Fn5999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, e, l, f, n, o, p, q, r int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 68430
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 83433288)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68431
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68433
	d = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[49]))
	e = Fn17676(m, d, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68434
	f = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn20993(m, c, e, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68435
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	o = Fn20994(m, c, l2)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return o
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6054(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, b, k, e, g, c, l, n, o, h, i, p, q, d, r int32
	var s int32
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 455408267296769
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == f {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g == 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106034
	c = Fn3618(m, e, g+-1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106035
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		d = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(h+-5062) < 4294967261 {
		goto c
	}
	i = h + -5031
	if uint32(i) <= 24 {
		goto e
	}
	d = c
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return d
d:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = p
	goto a
e:
	if int32(1)<<(uint(i)%32)&16908289 == 0 {
		d = c
		goto a
	}
	goto c
	goto c
}
func Fn6138(m *base.Module) {
	a := m.M
	var g, h, b, i, j, k, d, l, n, o, p, c, q, e, r, f int32
	var s, t, u, v, w int32
	_ = v
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 72234
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn25510(m, 82575928)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn22907(m, j, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 72235
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = Fn3469(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 72236
	c = Fn22911(m, 82755664)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 72237
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 82789512)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 72238
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
		s = *(*int32)(unsafe.Add(a, _consts[3]))
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = base.I32_div_s(c-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		v = 0
		*(*int32)(unsafe.Add(a, _consts[53])) = c
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, o, e, p, q, r, s int32
	var t, f, u, v int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 73104
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == d {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if k&-2 == 1454 {
		c = l1
		goto b
	}
	l = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73105
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	o = *(*int32)(unsafe.Add(a, _consts[54]))
	e = Fn6387(m, c, l3, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73107
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto d
	}
	q = Fn6068(m, c, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return f
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 73108
	s = Fn8461(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
	goto e
}
func Fn6771(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	var n, o, p, q float64
	_ = i
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190862
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = Fn22911(m, 82797704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190863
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190864
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	n = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	p = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	q = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 819660148703232
	Fn13485(m, c, q, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = n
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 48
	return c
}
func Fn6785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, b, j, c, k, l, n, d, o, g, p, e, q, h, r int32
	var s, t, u int32
	var v float64
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 900762016153602
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+228))
	d = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209726
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = Fn6786(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209728
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == 0 {
		goto b
	}
	e = Fn6768(m, d, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209730
	if e == h {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	r = Fn6771(m, e, v)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn6811(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, c, o, p, d, q, r int32
	var s, t, u int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 194467
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l1 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194468
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+204))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c)
		o = *(*int32)(unsafe.Add(a, _consts[3]))
		p = *(*int32)(unsafe.Add(a, _consts[4]))
		d = 2048
		q = base.I32_div_s(l0-p, d)
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		s = *(*int32)(unsafe.Add(a, _consts[4]))
		t = base.I32_div_s(l0-s, d)
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(c)
		*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l3
		*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn6847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, l, n, c, o, e, p, q, f, r, s int32
	var t, g, u float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 878376646606849
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == h {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+228))
	c = m.T0[n].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204514
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_lt(t, g) != 0 {
		goto c
	}
	f = c
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return f
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204515
	e = Fn22911(m, 83101624)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204516
	u = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn13485(m, e, g, u)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = e
	goto d
}
func Fn6948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 782298228195328
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn12186(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182144
	l = Fn12279(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182145
	s = Fn12457(m, l3, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[3]))
		w = *(*int32)(unsafe.Add(a, _consts[4]))
		x = base.I32_div_s(l0-w, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
		y = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn7240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, d, e, q, f, g, h, i, j, k, r int32
	var s int32
	l = 0
	n = m.G0
	b = n - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	base.MemoryFill(m, b+28, l, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204328
	c = Fn22911(m, 82817664)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204329
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = Fn6602(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204330
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	Fn7250(m, c, d, e, k, j, i, h, g, f, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 64
		return c
	}
a:
	return 0
}
func Fn7241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, d, e, q, f, g, h, i, j, k, r int32
	var s int32
	l = 0
	n = m.G0
	b = n - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	base.MemoryFill(m, b+28, l, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204334
	c = Fn22911(m, 82817664)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204335
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = Fn6602(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204336
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	Fn7250(m, c, d, e, k, j, i, h, l1, f, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 64
		return c
	}
a:
	return 0
}
func Fn7242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, d, e, q, f, g, h, i, j, k, r int32
	var s int32
	l = 0
	n = m.G0
	b = n - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	base.MemoryFill(m, b+28, l, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204331
	c = Fn22911(m, 82817664)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204332
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = Fn6602(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204333
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	Fn7250(m, c, d, e, k, j, i, h, g, l1, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 64
		return c
	}
a:
	return 0
}
func Fn7244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, d, e, q, f, g, h, i, j, k, r int32
	var s int32
	l = 0
	n = m.G0
	b = n - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	base.MemoryFill(m, b+28, l, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204420
	c = Fn22911(m, 82818192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204421
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = Fn6602(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204422
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	Fn7250(m, c, d, e, k, j, i, h, f, l1, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 64
		return c
	}
a:
	return 0
}
func Fn7245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, d, e, q, f, g, h, i, j, k, r int32
	var s int32
	l = 0
	n = m.G0
	b = n - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	base.MemoryFill(m, b+28, l, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204423
	c = Fn22911(m, 82818192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204424
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = Fn6602(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204425
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	Fn7250(m, c, d, e, k, j, i, h, l1, f, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 64
		return c
	}
a:
	return 0
}
func Fn7313(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, d, e, q, f, g, h, i, j, k, r int32
	var s int32
	l = 0
	n = m.G0
	b = n - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	base.MemoryFill(m, b+28, l, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204417
	c = Fn22911(m, 82818192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204418
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = Fn6602(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204419
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	Fn7250(m, c, d, e, k, j, i, h, f, g, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 64
		return c
	}
a:
	return 0
}
func Fn7317(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, d, n, o, p, q, e, r int32
	var s, t, u, v int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 201460
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn6602(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201462
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+196))
	d = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201463
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+180))
	e = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201465
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	s = Fn17680(m, d, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return s
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var n, o, b, p, d, q, r, s, f, t, u, v int32
	var c, e, g, h, i, w, j, k, l float64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 209036
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if l2 == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209037
	if l3 == 0 {
		goto a
	}
	c = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	e = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	if base.F64_ne(c, c) != 0 {
		h = c
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto b
	}
	i = e
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209039
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+228))
	f = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209040
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	w = *(*float64)(unsafe.Add(a, uint32(f)+16))
	m.G0 = b + 32
	j = base.F64_sub(i, w)
	k = float64(0)
	if base.F64_gt(j, k) != 0 {
		goto f
	}
	l = k
g:
	return l
a:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = h
	goto e
b:
	if base.F64_ge(c, e) != 0 {
		goto h
	}
	g = e
i:
	h = g
	goto c
h:
	g = c
	goto i
d:
	return float64(0)
f:
	l = j
	goto g
}
func Fn7719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, d, e, q, f, g, h, i, j, k, r int32
	var s int32
	l = 0
	n = m.G0
	b = n - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	base.MemoryFill(m, b+28, l, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204530
	c = Fn22911(m, 82837480)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204531
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = Fn6602(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204532
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	Fn7250(m, c, d, e, k, j, i, l1, h, f, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 64
		return c
	}
a:
	return 0
}
func Fn7720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, d, e, q, f, g, h, i, j, k, r int32
	var s int32
	l = 0
	n = m.G0
	b = n - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	base.MemoryFill(m, b+28, l, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204533
	c = Fn22911(m, 82837480)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204534
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = Fn6602(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204535
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	Fn7250(m, c, d, e, k, j, i, h, g, f, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 64
		return c
	}
a:
	return 0
}
func Fn7721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, d, e, q, f, g, h, i, j, k, r int32
	var s int32
	l = 0
	n = m.G0
	b = n - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	base.MemoryFill(m, b+28, l, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204536
	c = Fn22911(m, 82837480)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204537
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = Fn6602(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204538
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	Fn7250(m, c, d, e, k, j, i, h, g, l1, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 64
		return c
	}
a:
	return 0
}
func Fn7753(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, b, e, f, g, h, i, j, k, o int32
	var c, d float64
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 67718749356032
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if l1 == l {
		Fn22909(m)
		a = m.M
		o = m.ExcPending
		if o != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		c = *(*float64)(unsafe.Add(a, uint32(l1)+8))
		if base.F64_lt(base.F64_abs(c), float64(2.147483648e+09)) == 0 {
			if base.F64_gt(c, float64(0)) != 0 {
				f = 2147483647
			} else {
				f = -2147483648
			}
			if base.F64_ne(c, c) != 0 {
				g = 0
			} else {
				g = f
			}
			h = g
		} else {
			h = base.I32_trunc_sat_f64_s(c)
		}
		d = *(*float64)(unsafe.Add(a, uint32(l1)+16))
		if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
			if base.F64_gt(d, float64(0)) != 0 {
				i = 2147483647
			} else {
				i = -2147483648
			}
			if base.F64_ne(d, d) != 0 {
				j = 0
			} else {
				j = i
			}
			k = j
		} else {
			k = base.I32_trunc_sat_f64_s(d)
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		m.G0 = b + 16
		return
	}
}
func Fn7795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, b, i, j, k, c, d, l, n, o, e, f, p, q, r int32
	var s int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 130873
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l3 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130874
	j = Fn1709(m, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j < 1 {
		goto c
	}
	c = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130875
	d = Fn7791(m, l0, l1+c, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130876
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	n = Fn1702(m, l3, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130877
	if d == 0 {
		goto b
	}
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 130874
	f = c + e
	p = Fn1709(m, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f < p {
		c = f
		goto d
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn7873(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, p, q, r, d int32
	var s, t, u, v, w, x, y, z, A, B int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186939
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn22907(m, h, 2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186940
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn2054(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = base.I32_div_s(c-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186941
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = Fn2054(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186942
	z = Fn3430(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return z
	}
a:
	return 0
}
func Fn7879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, e, b, f, o, g, p, c, q, d, r, s, t, u, j int32
	var v, k, w, x, y, h, i, z int32
	l = 0
	n = m.G0
	e = 32
	b = n - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = o + l2
	if g < l {
		h = f
		i = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124132
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if q <= g {
		h = f
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124133
	d = Fn3618(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124136
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967293 < uint32(u+-6017) {
		k = d
		goto d
	}
	j = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	k = j
d:
	w = Fn7877(m, k, p+l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = y
	i = w
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return i
b:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn7925(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var f, g, c, h, b, i, j, d, k, l, e, n, o, p, q, r int32
	var s, t, u, v int32
	f = 0
	g = m.G0
	c = g - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 103258
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	b = Fn22911(m, 82845416)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = 0
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	e = 2048
	n = base.I32_div_s(b-l, e)
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	o = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = base.I32_div_s(b-r, e)
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	m.G0 = c + 32
	return b
}
func Fn7952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	var x float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 521860001300481
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[3]))
		j = *(*int32)(unsafe.Add(a, _consts[4]))
		k = base.I32_div_s(l1-j, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c
		l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(l)
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(n)
		o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+30)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(o)
		p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+31)) = uint8(p)
		q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		*(*int32)(unsafe.Add(a, uint32(l1)+32)) = q
		r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = r
		s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		*(*int32)(unsafe.Add(a, uint32(l1)+40)) = s
		t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = t
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+48)) = uint8(u)
		x = *(*float64)(unsafe.Add(a, uint32(l0)+56))
		*(*float64)(unsafe.Add(a, uint32(l1)+56)) = x
		v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(v)
		w = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return l1
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7960(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, j, b, f, k, c, d, l, n, o, g, p, q, r, s, h int32
	var i, t int32
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 99088
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l0 == e {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99089
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 99090
	l = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if l&1 != 0 {
		goto d
	}
	Fn4157(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99092
	o = 0
	g = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if d == o {
		goto a
	}
	p = Fn2186(m, d, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = p
	i = r
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return h
a:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = *(*int32)(unsafe.Add(a, _consts[56]))
	h = s
	i = f
	goto e
b:
	return 0
}
func Fn8156(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, k, l, n, o, p, q, r, s int32
	var t, u, c, v, w int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126716
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126717
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	h = Fn1709(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h < 2 {
		c = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126718
	d = Fn1702(m, l0, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 39 {
		goto d
	}
	if d != 34 {
		c = l0
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126720
	k = Fn1709(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn1702(m, l0, k+-1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126721
	p = Fn1702(m, l0, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if n != p {
		c = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126723
	r = Fn1709(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn1706(m, l0, 1, r+-1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn8566(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, b, j, c, d, f, k, l, n, e, o, p, q, r int32
	var s int32
	g = l1
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c < h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91769
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f <= c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91770
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(k <= c) {
		*(*uint8)(unsafe.Add(a, uint32(d+c)+12)) = uint8(g)
		l = base.I32_rem_u_s(c+1, f)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 91771
	e = Fn22911(m, 82587408)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91772
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91773
	Fn22925(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn9133(m *base.Module) {
	a := m.M
	var g, h, b, i, j, k, d, l, n, o, p, c, q, e, r, f int32
	var s, t, u, v, w int32
	_ = v
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 68544
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn25510(m, 82575928)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn22907(m, j, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 68545
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = Fn3469(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 68546
	c = Fn22911(m, 82755664)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 68547
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 82899440)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 68548
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
		s = *(*int32)(unsafe.Add(a, _consts[3]))
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = base.I32_div_s(c-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		v = 0
		*(*int32)(unsafe.Add(a, _consts[60])) = c
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn9155(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, e, j, k, l, n, o, p, q, r int32
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 67240
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82900472)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67241
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn9152(m, l0, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67242
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 193118909497344
	Fn9043(m, c, 1, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn9180(m *base.Module) {
	a := m.M
	var g, h, b, i, j, k, d, l, n, o, p, c, q, e, r, f int32
	var s, t, u, v, w int32
	_ = v
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 67606
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn25510(m, 82575928)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn22907(m, j, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67607
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = Fn3469(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 67608
	c = Fn22911(m, 82755664)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67609
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 82902288)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67610
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
		s = *(*int32)(unsafe.Add(a, _consts[3]))
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = base.I32_div_s(c-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		v = 0
		*(*int32)(unsafe.Add(a, _consts[62])) = c
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn9338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, d, o, p, g, q, r int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57636
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[63]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = f | 1
	Fn9337(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57637
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57638
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57639
	l = Fn5771(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	g = l0
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return g
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57640
	d = Fn22911(m, 82843032)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	g = d
	goto e
}
func Fn9484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o, d, p, q int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 174969
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, _consts[64]))
	if c&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = c | 1
	Fn9477(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174970
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174971
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	i = Fn1952(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		d = l0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174972
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174973
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	k = Fn1709(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174974
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n = Fn1703(m, l0, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return d
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, g, b, h, i, j, k, c, l, e, n, o, p, q, r, d int32
	var s, t, u, v, w int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108208
	c = Fn4163(m, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108209
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967293 < uint32(p+-4915) {
		d = c
		goto b
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
b:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return
a:
	return
}
func Fn9862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, e, k, l, c, n, o, p, q, r, f int32
	var s, t int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 754501199855617
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == g {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if j != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 175672
	e = Fn22911(m, 83101624)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175673
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn13485(m, e, float64(40), float64(15))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = e
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return f
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175675
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+152))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		f = q
		goto d
	}
a:
	return 0
}
func Fn10045(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p, q int32
	var r, s float64
	_ = i
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185595
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82942440)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185596
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	r = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	s = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 797133045235712
	Fn12995(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = s
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		p = base.I32_div_s(c-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*float64)(unsafe.Add(a, uint32(c)+24)) = r
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn10109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p, q int32
	var r, s float64
	_ = i
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179743
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82945288)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179744
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	r = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	s = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 771998896619520
	Fn12995(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = s
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		p = base.I32_div_s(c-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*float64)(unsafe.Add(a, uint32(c)+24)) = r
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn10128(m *base.Module) {
	a := m.M
	var g, h, b, i, j, k, d, l, n, o, p, c, q, e, r, f int32
	var s, t, u, v, w int32
	_ = v
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 70336
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn25510(m, 82575928)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn22907(m, j, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 70337
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = Fn3469(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 70338
	c = Fn22911(m, 82755664)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 70339
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 82946584)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 70340
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
		s = *(*int32)(unsafe.Add(a, _consts[3]))
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = base.I32_div_s(c-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		v = 0
		*(*int32)(unsafe.Add(a, _consts[67])) = c
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, e, j, k, l, n, c, o, p, q, r int32
	var s, t int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 69426
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 69427
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	d = Fn15667(m, l1, l2, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 69428
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn5754(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 69429
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	k = Fn5742(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 69431
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[68]))
	p = *(*int32)(unsafe.Add(a, _consts[69]))
	q = Fn2175(m, c, o, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return q
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[69]))
	c = n
	goto d
a:
	return 0
}
func Fn10256(m *base.Module) {
	a := m.M
	var g, h, b, i, j, k, d, l, n, o, p, c, q, e, r, f int32
	var s, t, u, v, w int32
	_ = v
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80288
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn25510(m, 82575928)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn22907(m, j, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80289
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = Fn3469(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80290
	c = Fn22911(m, 82755664)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80291
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 82951784)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80292
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
		s = *(*int32)(unsafe.Add(a, _consts[3]))
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = base.I32_div_s(c-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		v = 0
		*(*int32)(unsafe.Add(a, _consts[72])) = c
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10264(m *base.Module) {
	a := m.M
	var g, h, b, i, j, k, d, l, n, o, p, c, q, e, r, f int32
	var s, t, u, v, w int32
	_ = v
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80266
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn25510(m, 82575928)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn22907(m, j, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80267
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = Fn3469(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80268
	c = Fn22911(m, 82755664)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80269
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 82952304)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80270
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
		s = *(*int32)(unsafe.Add(a, _consts[3]))
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = base.I32_div_s(c-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		v = 0
		*(*int32)(unsafe.Add(a, _consts[74])) = c
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, e, j, d, k, l, n int32
	var o, p float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 45512
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22907(m, 82492040, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45513
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = Fn10637(m, l0, 0, l1, e, float64(-21), float64(0), c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45514
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 83101624)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32((c+19)&-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45515
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn13485(m, d, base.F64_add(p, float64(2)), o)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn10730(m *base.Module, l0 int32) float64 {
	a := m.M
	var f, i, b, j, d, e, k, l, g, c, n, h, o, p, q, r int32
	var s, t int32
	var u float64
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 529260229951490
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == f {
		goto b
	}
	e = Fn11100(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123230
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if e == l {
		goto b
	}
	c = Fn17681(m, e, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123232
	if c == h {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+132))
	u = m.T0[q].(func(*base.Module, int32) float64)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return base.F64_mul(u, float64(1.6))
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn11386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, d, k, l, e, n, c, o, p, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 549369266831362
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l2 != 0 {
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127911
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	d = Fn390(m, l2, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127912
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[77]))
	e = Fn390(m, l2, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127913
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	c = Fn22911(m, 83002608)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127914
	p = Fn10689(m, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return p
	}
a:
	return 0
}
func Fn11737(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, c, o, p, q, r int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186703
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186704
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	j = Fn2977(m, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186705
	c = Fn22911(m, 82573472)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186706
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = *(*int32)(unsafe.Add(a, _consts[78]))
	Fn1605(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186707
	Fn22925(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
func Fn11775(m *base.Module) int32 {
	a := m.M
	var g, h, b, i, j, k, c, l, n, o, e, d, p, f, q, r int32
	var s, t int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106081
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if j&1 != 0 {
		goto c
	}
	Fn2865(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106082
	c = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	l = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if l&1 != 0 {
		goto d
	}
	Fn3046(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106084
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == o {
		goto b
	}
	d = Fn3052(m, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106086
	if d == f {
		goto b
	}
	q = Fn3058(m, d)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return q
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11823(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, h, b, i, c, j, d, k, e, l, n, o, p int32
	var q, f float64
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 162516
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162517
	j = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 456134116769793
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if d == j {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162519
	if c == k {
		goto a
	}
	l = Fn10681(m, c, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		f = float64(0)
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	f = q
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 48
	return f
a:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
}
func Fn12117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, b, A, B, e, C, D int32
	var c, j, o, p, l, d, k, q, r, n, E, F, f, G, H, h float64
	var s, t, u, I, J, g, K, L, i, v, w, x float64
	_ = y
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95810
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	if l1 != 0 {
		goto i
	}
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_ne(c, c) != 0 {
		p = c
		goto e
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto a
	}
	l = j
k:
	d = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	k = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_ne(d, d) != 0 {
		r = d
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto b
	}
	n = k
l:
	E = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	F = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	f = base.F64_add(E, F)
	G = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	H = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	h = base.F64_add(G, H)
	if base.F64_ne(f, f) != 0 {
		t = f
		goto g
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), h), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	u = h
m:
	I = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	J = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	g = base.F64_add(I, J)
	K = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	L = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	i = base.F64_add(K, L)
	if base.F64_ne(g, g) != 0 {
		w = g
		goto h
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), i), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	x = i
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95811
	e = Fn22911(m, 83108928)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95812
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_sub(x, n)
		*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_sub(u, l)
		*(*float64)(unsafe.Add(a, uint32(e)+16)) = n
		*(*float64)(unsafe.Add(a, uint32(e)+8)) = l
		D = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 32
		return e
	}
j:
	return 0
e:
	l = p
	goto k
a:
	if base.F64_ge(c, j) != 0 {
		goto o
	}
	o = j
p:
	p = o
	goto e
o:
	o = c
	goto p
f:
	n = r
	goto l
b:
	if base.F64_ge(d, k) != 0 {
		goto q
	}
	q = k
r:
	r = q
	goto f
q:
	q = d
	goto r
g:
	u = t
	goto m
c:
	if base.F64_le(f, h) != 0 {
		goto s
	}
	s = h
t:
	t = s
	goto g
s:
	s = f
	goto t
h:
	x = w
	goto n
d:
	if base.F64_le(g, i) != 0 {
		goto u
	}
	v = i
v:
	w = v
	goto h
u:
	v = g
	goto v
}
func Fn12331(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, j, e, k, c, l, n, o, p, q, r int32
	var s, t, u int32
	_, _ = o, q
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 22060
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn1944(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22062
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto b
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
b:
	e = Fn1945(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22063
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22064
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22065
	o = Fn1586(m, c, 63)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22066
	q = Fn1572(m, c, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 22067
	s = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
}
func Fn12511(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, e, o, d, p, f, q, r int32
	var s int32
	_ = g
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 41328
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82840616)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41330
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	k = Fn12510(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41331
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if o != 0 {
		f = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 41242
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = p
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	Fn7802(m, c, k, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 48
		return c
	}
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12549(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, f, g, k, l, d, c, n, o, p, q, r, e int32
	var s, t int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49840
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[83]))
	if g&f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = g | 1
	Fn12547(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	if l0 == 0 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49842
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == l {
		goto c
	}
	c = Fn5061(m, d, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49843
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49844
	o = Fn5018(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	e = 0
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return e
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49845
	q = Fn5012(m, c, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
	goto b
}
func Fn12580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, n, b, g, h, o, p, c, d, q, e, i, j, r, k, l int32
	var s, t int32
	f = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == f {
		k = g
		l = f
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113412
	h = *(*int32)(unsafe.Add(a, _consts[85]))
	if h&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = h | 1
	Fn12581(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113413
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == p {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113414
	if d < 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q <= d {
		goto b
	}
	e = 2
	i = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<(uint(e)%32))))
	if i == 1 {
		goto f
	}
	j = base.B2i32(i == e)
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = r
	l = j
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return l
b:
	Fn22930(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	j = e
	goto g
}
func Fn12636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, d, k, e, l, f, g, n, o, p, q int32
	var r, s float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 829701782241283
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193181
	d = Fn22911(m, 83101624)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193183
	if e == 0 {
		goto b
	}
	r = Fn13851(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193185
	if f == g {
		goto b
	}
	s = Fn13850(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 193186
	Fn13485(m, d, r, s)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn12853(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, h, b, i, c, f, j, k, l, n, o, d, p, g, q, r int32
	var s int32
	var t float64
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 808609197850626
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		goto b
	}
	f = Fn12854(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188270
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188271
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[87]))
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	d = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l1, f, k)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188272
	if d != g {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		t = *(*float64)(unsafe.Add(a, uint32(d)+8))
		r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		m.G0 = b + 32
		return base.F64_mul(t, base.F64_convert_i32_s(r))
	}
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn12900(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, d, c, o, e, p, f, g, q, r int32
	var s, t int32
	_, _ = h, n
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 25432
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if k&1 != 0 {
		goto b
	}
	Fn12398(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25434
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c != 0 {
		goto c
	}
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
c:
	e = Fn12363(m, c, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 25435
	f = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn12181(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25436
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	r = Fn12901(m, l0, e, f, g, 8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
}
func Fn13091(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, c, j, e, k, l, n, o, d, p, f, q, r int32
	var s, t, u int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 92756
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = Fn22911(m, 83047504)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92757
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 170
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 255
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 92758
	d = Fn22911(m, 83047504)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92759
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		f = 30
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = 255
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		s = *(*int32)(unsafe.Add(a, _consts[4]))
		t = base.I32_div_s(l0-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13161(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, f, b, g, h, i, j, k, l, d, n, o, p, q, r, e int32
	var s, t int32
	c = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110006
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l1 == c {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if j&-2 == 4368 {
		d = l1
		goto a
	}
	k = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110007
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l6 == 0 {
		e = c
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(l6)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967293 < uint32(p+-5919) {
		e = l6
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110008
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn13159(m, b, d, l2, l3, l4, l5, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn13165(m *base.Module, l0 float64, l1 float64, l2 float64, l3 float64, l4 float64, l5 float64) int32 {
	a := m.M
	var n, o, b, p, d, q, r, c, s, f, t, g, h, e, i, j int32
	var k, l, u, v, w int32
	var x float64
	n = 0
	o = m.G0
	b = o - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 103716
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	d = Fn22911(m, 83086968)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 103717
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	Fn13138(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 103718
	c = Fn22907(m, 82492040, 6)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b+40))) = l5
	*(*float64)(unsafe.Add(a, uint32(b+32))) = l4
	*(*float64)(unsafe.Add(a, uint32(b+24))) = l3
	f = 16
	*(*float64)(unsafe.Add(a, uint32(b+f))) = l2
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*float64)(unsafe.Add(a, uint32(b))) = l0
	t = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(t-f)+12)) = b
	if g < 1 {
		goto b
	}
	h = b
	e = (c + 19) & -8
	i = g
c:
	j = (h + 7) & -8
	x = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(e))) = x
	k = 8
	l = i + -1
	if l != 0 {
		h = j + k
		e = e + k
		i = l
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 103719
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	u = Fn13142(m, d, 4, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+56))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 80
		return u
	}
a:
	return 0
}
func Fn13213(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, e, j, f, c, k, d, l, n, o, p, q, r int32
	var s, t int32
	_ = q
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 490279106772995
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == g {
		goto b
	}
	Fn3626(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114153
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 83096320)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = 0
	l = *(*int32)(unsafe.Add(a, _consts[92]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114156
	if f == d {
		goto b
	}
	q = Fn3413(m, f, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn13238(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, f, b, g, h, i, j, k, l, d, n, o, p, q, r, e int32
	var s, t int32
	c = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 114064
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l1 == c {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if j&-2 == 4366 {
		d = l1
		goto a
	}
	k = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114065
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l6 == 0 {
		e = c
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(l6)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967293 < uint32(p+-5089) {
		e = l6
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114066
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn13233(m, b, d, l2, l3, l4, l5, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn13275(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, f, b, g, h, i, j, k, l, d, n, o, p, q, r, e int32
	var s, t int32
	c = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 113930
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l1 == c {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if uint32(j+-4579) < 2 {
		d = l1
		goto a
	}
	k = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113931
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l6 == 0 {
		e = c
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(l6)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967293 < uint32(p+-5089) {
		e = l6
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113932
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn13272(m, l0, d, l2, l3, l4, l5, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn13525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, b, A, e, B, C, D int32
	var f, h, l, n, o, g, i, p, q, r, c, j, s, t, u, d float64
	var k, v, w, x float64
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179602
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	e = Fn22911(m, 83106976)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l0 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179604
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l1 == 0 {
		goto f
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(f, f) != 0 {
		n = f
		goto g
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(base.F64_div(float64(1), h), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	o = h
k:
	g = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	i = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	if base.F64_ne(g, g) != 0 {
		q = g
		goto h
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(base.F64_div(float64(1), i), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	r = i
l:
	c = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(c, c) != 0 {
		t = c
		goto i
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto c
	}
	u = j
m:
	d = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	k = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	if base.F64_ne(d, d) != 0 {
		w = d
		goto j
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto d
	}
	x = k
n:
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = x
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = u
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = o
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return e
e:
	return 0
f:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = n
	goto k
a:
	if base.F64_le(f, h) != 0 {
		goto o
	}
	l = h
p:
	n = l
	goto g
o:
	l = f
	goto p
h:
	r = q
	goto l
b:
	if base.F64_le(g, i) != 0 {
		goto q
	}
	p = i
r:
	q = p
	goto h
q:
	p = g
	goto r
i:
	u = t
	goto m
c:
	if base.F64_ge(c, j) != 0 {
		goto s
	}
	s = j
t:
	t = s
	goto i
s:
	s = c
	goto t
j:
	x = w
	goto n
d:
	if base.F64_ge(d, k) != 0 {
		goto u
	}
	v = k
v:
	w = v
	goto j
u:
	v = d
	goto v
}
func Fn13616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, i, c, j, e, k, l, n, o, f, p, q, r, s int32
	var t, g, u, v int32
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17281
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17282
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn1944(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == c {
		g = e
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17283
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+104))
	f = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	g = f
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return g
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn14040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n, o, p, q, r int32
	var s int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 6745
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = Fn22911(m, 83128360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6746
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn9313(m, c, l1, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1065353216
	j = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6747
	d = *(*int32)(unsafe.Add(a, _consts[93]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = d | 1
	Fn14035(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[94]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	r = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn14049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n, o, p, q, r int32
	var s int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 6674
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = Fn22911(m, 83129224)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6675
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn9313(m, c, l1, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1065353216
	j = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6676
	d = *(*int32)(unsafe.Add(a, _consts[93]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = d | 1
	Fn14035(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[94]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	r = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn14084(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, f, c, k, d, l, n, o, p, q, e, r, s, t int32
	var u, g, h, v int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if c == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210145
	d = Fn22911(m, 83047504)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210146
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210147
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = 255
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q & e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n & e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o & e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p & e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210148
	r = Fn12305(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = t
	h = r
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return h
c:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = f
	h = u
	goto d
a:
	return 0
}
func Fn14281(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var e, f, b, g, d, h, c, i, j, k int32
	var l, n, o, p float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 101304
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = *(*int32)(unsafe.Add(a, _consts[96]))
	if d&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = d | 1
	Fn14275(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101305
	c = Fn22911(m, 83102656)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101306
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101307
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l1 == 0 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 101308
	n = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	p = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(o, base.F64_mul(l2, p))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(l, base.F64_mul(l2, n))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return c
a:
	return 0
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
}
func Fn14308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, b, i, e, j, k, f, c, g, l, n, o, p int32
	d = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 56737
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56738
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	e = Fn14256(m, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56739
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	k = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 243679264505857
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if c == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56740
	g = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	l = Fn14244(m, e, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 48
	return l
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn14320(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o, d, p, q, r int32
	var s, t, u int32
	_ = s
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 114517
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82646704)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114518
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3419(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	o = 99
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114519
	d = Fn22911(m, 83145856)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114520
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn14446(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114522
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	s = Fn3413(m, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
}
func Fn14370(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, h, b, i, d, e, j, k, c, l, n, o, p int32
	var q, f float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101090
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[97]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = e | 1
	Fn14369(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101091
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101092
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	k = *(*int32)(unsafe.Add(a, _consts[98]))
	c = Fn14256(m, l0, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	f = float64(16)
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return f
a:
	return float64(0)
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101093
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	q = Fn14251(m, c, float64(0.11))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = base.F64_mul(q, float64(144))
	goto e
}
func Fn14394(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, e, k, l int32
	var n, o, p, q, f float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 101028
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 83102656)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101029
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	n = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101030
	if e == 0 {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101031
	p = *(*float64)(unsafe.Add(a, uint32(d)+16))
	q = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	f = float64(0.5)
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(p, base.F64_mul(q, f))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(n, base.F64_mul(o, f))
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return c
a:
	return 0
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
}
func Fn14529(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, d, f, n, g, c, o, p, h, q, i, e, r int32
	var s int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48768
	f = Fn14529(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	i = g
	e = f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48770
	Fn14510(m, e, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 48766
	c = Fn22911(m, 83150376)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48767
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn14508(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48769
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c != 0 {
		i = h
		e = c
		goto c
	}
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn14530(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, d, f, n, g, c, o, p, h, q, i, e, r int32
	var s int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48773
	f = Fn14530(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	i = g
	e = f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48775
	Fn14510(m, e, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 48771
	c = Fn22911(m, 83150376)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48772
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn14508(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48774
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c != 0 {
		i = h
		e = c
		goto c
	}
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn14668(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, e, l, f, n, c, o, h, p, q, r, s int32
	var t, g, u, v int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 522955217960961
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		goto b
	}
	e = Fn4073(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn4107(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121764
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	c = Fn4100(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121765
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	if c == h {
		g = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if 4294967293 < uint32(r+-5685) {
		g = c
		goto c
	}
	s = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return g
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn14752(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, c, p, q, r, s int32
	var t, u int32
	var v, d float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 131575
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131576
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+128))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131577
	n = Fn14729(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	d = float64(0)
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131579
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+204))
	v = m.T0[r].(func(*base.Module, int32) float64)(m, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		d = v
		goto d
	}
a:
	return float64(0)
}
func Fn14920(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, h, b, i, d, j, k, c, l, e, n, o, p, q int32
	var r, s, t, f float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 665685571141633
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == g {
		goto b
	}
	j = Fn14729(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154994
	if c == 0 {
		goto b
	}
	r = Fn14722(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154996
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	s = Fn14752(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = base.F64_add(r, base.F64_mul(s, float64(0.5)))
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return f
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154998
	if c == 0 {
		goto b
	}
	t = Fn14722(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = t
	goto d
}
func Fn15002(m *base.Module) {
	a := m.M
	var g, h, b, i, j, k, d, l, n, o, p, c, q, e, r, f int32
	var s, t, u, v, w int32
	_ = v
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 64005
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn25510(m, 82575928)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn22907(m, j, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 64006
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = Fn3469(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 64007
	c = Fn22911(m, 82755664)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 64008
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 83171008)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 64009
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
		s = *(*int32)(unsafe.Add(a, _consts[3]))
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = base.I32_div_s(c-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		v = 0
		*(*int32)(unsafe.Add(a, _consts[101])) = c
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15105(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, f, b, g, h, i, j, k, l, d, n, o, p, q, r, e int32
	var s, t int32
	c = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 92502
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l1 == c {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if j&-2 == 4366 {
		d = l1
		goto a
	}
	k = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92503
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l6 == 0 {
		e = c
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(l6)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-4505) < 2 {
		e = l6
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92504
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn15104(m, b, d, l2, l3, l4, l5, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn15255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, f, g, l, d, n, h, o, p, c, q, r, e int32
	var s, t, u, v int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 80142
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[102]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = g | 1
	Fn15235(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 80144
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto d
	}
	d = Fn4067(m, l1, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 80146
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	h = 0
	if d == h {
		e = h
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(uint32(c+-1) < 7076)&base.B2i32(uint32(c+-841) < 4294966458)&(base.B2i32(uint32(c+-964) < 4294967179)&base.B2i32(uint32(c+-3637) < 4294964629))&base.B2i32(uint32(c+-3983) < 4294966952)&(base.B2i32(uint32(c+-6483) < 4294964798)&base.B2i32(uint32(c+-7075) < 4294966706)) != 0 {
		e = d
		goto b
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
b:
	s = Fn21098(m, e, l2)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return s
	}
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15543(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, d, h, i, c, j, k, l, n, o, p, q, r int32
	var s, t int32
	_, _ = e, r
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146920
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = Fn15524(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146921
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn15476(m, l0, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146922
	c = Fn22911(m, 82646704)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146923
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 9218868437227405311
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146925
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	r = Fn3482(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return
}
func Fn15584(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, h, b, i, j, k, c, d, l, n, f, o, p, q, g, r int32
	var s, t, u int32
	_ = p
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 114429
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114430
	j = Fn1709(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j < 1 {
		goto c
	}
	c = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114432
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	l = Fn1702(m, l1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = Fn1902(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114434
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if d == 0 {
		goto b
	}
	p = Fn4344(m, d, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 114430
	g = c + 1
	r = Fn1709(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g < r {
		c = g
		goto d
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn15638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, g, h, q, i, c, e, d, r, f, s, t, j, u int32
	var k, v, l, n, w, x int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h <= q {
		goto c
	}
	l = g
	n = -1
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return n
e:
	Fn22930(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = 0
	c = i
	e = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51330
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51331
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r <= c {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+e)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51333
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	s = Fn1714(m, f, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		k = c
		goto g
	}
	j = c + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j < u {
		c = j
		e = e + 4
		goto f
	}
	k = -1
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = v
	n = k
	goto d
a:
	return 0
}
func Fn15697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, e, c, j, k, l, n, o, p, f, d, q, r int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 427469505036289
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == g {
		goto c
	}
	c = Fn3606(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99529
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		f = g
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if uint32(n+-1898) < 28 {
		f = c
		goto b
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99530
	d = Fn22911(m, 83204752)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99531
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = Fn13753(m, d, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
c:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn15878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, g, h, i, b, j, d, k, c, l, e, n, o, p, q, r int32
	var s, t, u int32
	_ = h
	f = l3
	g = l4
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4609434218613702656
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 20
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 160155
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	d = Fn12900(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160156
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn12484(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160158
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if c != 0 {
		goto b
	}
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
b:
	o = Fn12499(m, c, d, e, l5)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
}
func Fn16154(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var i, j, b, k, d, e, l, f, g, h, c, n, o int32
	var p, q, r, s, t, u, v, w float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 181561
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[104]))
	if e&d != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = e | 1
	Fn16080(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181562
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181563
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l1 == 0 {
		goto c
	}
	f = 0
	p = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_lt(p, base.F64_add(l2, q)) == f {
		c = f
		goto a
	}
	g = 0
	r = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	s = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(r, base.F64_sub(s, l2)) == g {
		c = g
		goto a
	}
	h = 0
	t = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	u = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	if base.F64_lt(t, base.F64_add(l2, u)) == h {
		c = h
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	w = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	c = base.F64_gt(v, base.F64_sub(w, l2))
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
b:
	return 0
c:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16215(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, g, b, h, d, i, c, f, j, k, l int32
	var n, o float64
	e = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 789024146980865
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 788843758354433
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if d == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183710
	if c == 0 {
		goto a
	}
	f = 8
d:
	n = *(*float64)(unsafe.Add(a, uint32(c+f)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183712
	o = Fn16222(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 48
	return base.F64_add(n, o)
a:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183711
	if c == 0 {
		goto a
	}
	f = 16
	goto d
b:
	return float64(0)
}
func Fn16216(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, g, b, h, d, i, c, f, j, k, l int32
	var n, o float64
	e = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 789041326850049
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 788843758354433
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if d == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183714
	if c == 0 {
		goto a
	}
	f = 24
d:
	n = *(*float64)(unsafe.Add(a, uint32(c+f)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183716
	o = Fn16222(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 48
	return base.F64_sub(n, o)
a:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183715
	if c == 0 {
		goto a
	}
	f = 32
	goto d
b:
	return float64(0)
}
func Fn16302(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, p, b, g, h, i, c, j, d, e, q, r, s, k, l, t int32
	var n, o, u int32
	f = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179150
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l0 == f {
		goto b
	}
	h = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i < h {
		n = g
		o = h
		goto d
	}
	c = (l0 + 15) & -4
	j = i
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179151
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179152
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn2179(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179154
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	r = Fn1708(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	l = 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = t
	o = l
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return o
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = 1
	goto f
c:
	k = j + -1
	if k != 0 {
		c = c + 4
		j = k
		goto e
	}
	goto g
a:
	return 0
}
func Fn16372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, d, e, k, f, l, n, o, p, q, r, s, g int32
	var c, t, u int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 47970
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[105]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = e | 1
	Fn16368(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 47971
	f = Fn16376(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != -1 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 47972
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 47973
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[106]))
	o = Fn1714(m, l1, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		c = 80
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 47974
	q = *(*int32)(unsafe.Add(a, _consts[107]))
	r = Fn1714(m, l1, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	g = -1
f:
	c = g
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return c
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = 443
	goto f
}
func Fn16374(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, f, k, l, d, c, n, o, p, q, r, s int32
	var g, t, u int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 47999
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[105]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = f | 1
	Fn16368(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48001
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == l {
		goto b
	}
	c = Fn5061(m, d, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48002
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48003
	o = Fn5018(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		g = l0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48004
	q = *(*int32)(unsafe.Add(a, _consts[109]))
	r = Fn5017(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return g
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16418(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, f, l, c, n, d, o, p, e, q, g, r, s, t int32
	var u, h, i, v int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104648
	c = Fn12482(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104649
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 83240208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104651
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto b
	}
	e = Fn12492(m, c, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104653
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if e == 0 {
		goto b
	}
	r = Fn12490(m, e, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = r
	i = t
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return h
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = u
	i = f
	goto d
a:
	return 0
}
func Fn16449(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, j, b, k, f, g, h, c, l, i, n, o, p, q, r, d int32
	var s, t int32
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 630707357483010
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == e {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146850
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto c
	}
	c = Fn4067(m, h, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146851
	if c == i {
		d = 0
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967293 < uint32(p+-6387) {
		d = c
		goto a
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = q
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return d
c:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn16865(m *base.Module) {
	a := m.M
	var g, h, b, i, j, k, d, l, n, o, p, c, q, e, r, f int32
	var s, t, u, v, w int32
	_ = v
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 59865
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn25510(m, 82575928)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn22907(m, j, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59866
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = Fn3469(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 59867
	c = Fn22911(m, 82755664)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59868
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 83258408)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59869
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
		s = *(*int32)(unsafe.Add(a, _consts[3]))
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = base.I32_div_s(c-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		v = 0
		*(*int32)(unsafe.Add(a, _consts[112])) = c
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16935(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, n, o, p, d, q, r int32
	var s, t int32
	var u, v float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148523
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+188))
	c = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148525
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	u = Fn15477(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148526
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+140))
	d = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148528
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	v = Fn15477(m, d)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return base.F64_mul(base.F64_add(u, v), float64(0.5))
	}
a:
	return float64(0)
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, k, l, n, c, o, p, q, e, r, s int32
	var f, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 637729629011969
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == g {
		goto a
	}
	j = Fn16417(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148484
	l = Fn17010(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148485
	if c == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f = o
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return f
a:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148489
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	r = Fn16975(m, e, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = r
		goto c
	}
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148487
	if c == 0 {
		goto a
	}
	p = Fn17030(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	f = p
	goto c
}
func Fn17092(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, f, d, n, g, e, o, p, q, r int32
	var s int32
	var t float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 641251502194690
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	c = Fn17079(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149305
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	d = Fn16958(m, c, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149306
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	e = Fn17082(m, l0, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149307
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149309
	if e == 0 {
		goto b
	}
	p = Fn15501(m, e, t)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return p
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17205(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, e, l, n, o, p, q, r int32
	var s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 150273
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn17204(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150274
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82840616)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150275
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150276
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k <= 1 {
		goto b
	}
	e = (c + 15) & -4
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150277
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n <= 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 150278
	Fn7802(m, d, l-o+1, 2)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return d
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17224(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, j, c, k, f, d, l, e, n, o, p, q, r int32
	var s float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 649562263912450
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = Fn17217(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151240
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	d = Fn16958(m, c, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151241
	e = Fn17221(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151242
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 151244
	if e == 0 {
		goto b
	}
	o = Fn15501(m, e, s)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return o
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17374(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l, e, n, o, p, f, q, r int32
	var s, t int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 151607
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn17373(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151608
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82840616)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151609
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151610
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= 1 {
		goto b
	}
	e = (c + 15) & -4
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151611
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o <= 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 151612
	f = 1
	Fn7802(m, d, n-p+f, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return d
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17460(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, c, f, n, o, p, q, g, d, r, s int32
	var t, h, u, v int32
	var w float64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 650146379464706
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn17455(m, l0, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151375
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+120))
	w = m.T0[p].(func(*base.Module, int32, int32) float64)(m, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151377
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto c
	}
	r = Fn15501(m, d, w)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return h
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = t
	goto d
}
func Fn17571(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, e, f, g, h, i, j, p, q, r, s int32
	var t int32
	var d int64
	var u float64
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 449120435175431
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 83263904)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104570
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+32)))
	u = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn16896(m, c, j, i, h, g, f, e, p, u, base.B2i32(q == 0), r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn17654(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, d, e, i, j, k, l, n, o, c, p, q, r int32
	var s, t, u, v int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 46300
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[113]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = e | 1
	Fn17657(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[114]))
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46301
	c = Fn22911(m, 82686584)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46302
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4392(m, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = 0
		s = *(*int32)(unsafe.Add(a, _consts[3]))
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = base.I32_div_s(l0-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17736(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, c, j, k, l, n, o, p, q, r, s, t int32
	var e, u, v, w, d, x int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 43983
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[115]))
	c = Fn17676(m, l0, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43984
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = *(*int32)(unsafe.Add(a, _consts[116]))
	l = Fn1736(m, k, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43985
	o = *(*int32)(unsafe.Add(a, _consts[117]))
	p = Fn1736(m, o, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43986
	r = *(*int32)(unsafe.Add(a, _consts[118]))
	s = Fn1736(m, r, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	e = 89444128
f:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	d = u
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return d
a:
	return 0
c:
	w = *(*int32)(unsafe.Add(a, _consts[119]))
	d = w
	goto b
d:
	v = *(*int32)(unsafe.Add(a, _consts[120]))
	d = v
	goto b
e:
	e = 89444124
	goto f
}
func Fn17919(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, n, o, p, q int32
	var r, s, e, t float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c != 0 {
		goto b
	}
	e = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177080
	t = Fn17503(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return base.F64_add(e, t)
d:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177077
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+152))
	d = m.T0[k].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177078
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = Fn17124(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177079
	if d == 0 {
		goto d
	}
	s = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e = base.F64_add(base.F64_add(r, float64(0)), s)
	goto c
a:
	return float64(0)
}
func Fn19025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, g, b, h, i, j, k, c, l, e, n, o, p, q, r, d int32
	var s, t, u, v, w int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162399
	c = Fn4163(m, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162400
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-6817) < 2 {
		d = c
		goto b
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
b:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return
a:
	return
}
func Fn19153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, e, j, k, l, c, n, o int32
	var p, q float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 133388
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn22911(m, 83116056)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133389
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn13783(m, d, e, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133390
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	p = Fn13851(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133391
	q = Fn13850(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 133392
	c = Fn22911(m, 83346136)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*float64)(unsafe.Add(a, uint32(c)+40)) = q
		*(*float64)(unsafe.Add(a, uint32(c)+32)) = p
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = l3
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn19272(m *base.Module, l0 int32) int64 {
	a := m.M
	var h, i, b, j, d, e, k, l, c, n, o, p, q, r int32
	var s, f, t, g int64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13271
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[121]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = e | 1
	Fn19273(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13272
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == l {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l0 < n {
		goto e
	}
	s = *(*int64)(unsafe.Add(a, _consts[123]))
	if l0 == 160 {
		goto f
	}
	f = 0
g:
	g = f
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return g
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13273
	if l0 < 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o <= l0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32((c+19)&-8+l0<<3)))
	g = t
	goto h
f:
	f = s
	goto g
}
func Fn19289(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, f, k, c, l, g, n, o, p, q, r, s int32
	var d, t, u int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 19011
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[124]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = f | 1
	Fn19285(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19012
	c = Fn19286(m, l0, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19013
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19014
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = -1
	n = Fn1709(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n <= c {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19015
	p = Fn1702(m, l0, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 33 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19016
	r = Fn19286(m, l0, c+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return d
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19296(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, f, k, l, n, c, d, o, p, q, r, s int32
	var t, g, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 19005
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[124]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = f | 1
	Fn19285(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19006
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19007
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	l = Fn1709(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
e:
	if 1 <= c {
		goto f
	}
	g = 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return g
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19010
	s = Fn1702(m, l0, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = base.B2i32(s == 58)
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19009
	d = c + -1
	o = Fn1702(m, l0, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn1936(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = d
		goto e
	}
	goto b
	goto b
}
func Fn19473(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 46952582479872
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 82675720)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10933
	l = Fn22911(m, 82675720)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10934
	s = Fn22911(m, 82675720)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[3]))
		w = *(*int32)(unsafe.Add(a, _consts[4]))
		x = base.I32_div_s(l0-w, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
		y = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn19487(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, c, l, n, o, g, h, p, f, q, r, d int32
	var s, t int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 54193897340929
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == i {
		goto c
	}
	c = Fn3383(m, e, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12619
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(g+-1785) < 4294967084 {
		goto e
	}
	if 63 < uint32(g+-1719) {
		d = c
		goto b
	}
e:
	h = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto b
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto f
	}
	d = 0
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return d
c:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12620
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	q = Fn19487(m, f, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
	goto b
}
func Fn19511(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, d, k, l, n, e, o, f, p, q, r, g int32
	var s, t int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 19392
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[125]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = d | 1
	Fn19510(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19393
	l = Fn19521(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19394
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19395
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	e = Fn19315(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19396
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = 1
	p = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if p&f != 0 {
		goto e
	}
	Fn19339(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = *(*int32)(unsafe.Add(a, _consts[127]))
	if e == r {
		g = f
		goto f
	}
c:
	g = 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return g
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20032(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, f, k, l, n, d, o, g, p, q, r, s int32
	var e, t int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto d
	}
	if c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15378
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if l&1 != 0 {
		goto e
	}
	Fn11861(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15379
	d = Fn22911(m, 83035000)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15380
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = Fn1867(m, k, 10)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15381
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn11923(m, d, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = d
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15383
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	r = Fn11852(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
	goto c
d:
	if c == 0 {
		e = f
		goto c
	}
	goto b
a:
	return 0
}
func Fn20263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, n, c, o, p, q, r, d, s, e int32
	var f, t, u, v, w, x int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 14769
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l4 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14770
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+100))
	c = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l4, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14773
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if 4294967293 < uint32(r+-1777) {
		e = c
		goto c
	}
	d = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	e = d
c:
	f = Fn19924(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14774
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	u = Fn19912(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return u
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn20511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, h, b, i, j, k, l, c, n, o, e, d, p, q, f, r int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	if l5 != 0 {
		e = l5
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 176090
	c = Fn22911(m, 82646704)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176091
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	if l6 != 0 {
		f = l6
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 176092
	d = Fn22911(m, 82646704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176093
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return
a:
	return
}
func Fn20596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, f, d, c, j, k, l, n, o, p, q, r, s int32
	var e, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 98461
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 == g {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f != 0 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 98463
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	c = Fn17678(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 98464
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+188))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		e = c
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 98465
	q = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if q&1 != 0 {
		goto e
	}
	Fn12398(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, _consts[89]))
	e = s
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return e
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn20615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, d, l, e, n, f, o, p, q, r, s int32
	var t, u int32
	var g int64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 727541690138628
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	c = Fn22911(m, 83429568)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169395
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 != 0 {
		goto b
	}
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169396
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	e = Fn12188(m, l1, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169397
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	o = Fn12188(m, l1, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return c
}
func Fn20623(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, j, d, e, k, l, n, o, p, q, r int32
	var s int32
	_ = i
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 441432443715585
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	i = Fn4344(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 102780
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102781
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, _consts[129]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = e | 1
	Fn20574(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	l = *(*int32)(unsafe.Add(a, _consts[130]))
	if d == l {
		goto d
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn20649(m *base.Module) {
	a := m.M
	var g, h, b, i, j, k, d, l, n, o, p, c, q, e, r, f int32
	var s, t, u, v, w int32
	_ = v
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 78316
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn25510(m, 82575928)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn22907(m, j, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78317
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = Fn3469(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 78318
	c = Fn22911(m, 82755664)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78319
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 83428768)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78320
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
		s = *(*int32)(unsafe.Add(a, _consts[3]))
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = base.I32_div_s(c-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		v = 0
		*(*int32)(unsafe.Add(a, _consts[132])) = c
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21141(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, b, i, f, j, c, k, l, n, o, p, q, d, r, g int32
	var s, t, u, v int32
	_ = s
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 69745973919746
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == e {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = Fn3618(m, f, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16240
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-1403) < 2 {
		d = c
		goto c
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16242
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	s = Fn3413(m, g, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn21334(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, n, c, o, d, p, q, r, s, f, t int32
	var g, u, h, v, w int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 182201102630913
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == i {
		goto a
	}
	l = Fn3474(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		h = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42423
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42424
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Fn3618(m, c, o+-1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42426
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if s&-2 == 738 {
		g = d
		goto d
	}
	f = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	g = f
d:
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = u
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return h
a:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn21354(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, e, f, i, j, k, d, l, n, o, p, q, c, r int32
	var s int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, _consts[133]))
	if f == i {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[134]))
	if f != j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32212
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto e
	}
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32216
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = q
	goto d
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32213
	d = Fn22911(m, 82587408)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32214
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[135]))
	Fn1605(m, d, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32215
	Fn22925(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.G0 = b + 32
	return s
}
func Fn21720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, i, e, t, u, v, j, w, x, h, y, k, l, n int32
	var z, f, g, A int32
	var c, d, o, p, q float64
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l0 == l1 {
		f = i
		g = e
		goto a
	}
	if l1 != 0 {
		goto c
	}
	f = 0
	g = e
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return f
d:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = u + v<<3
	w = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if w&-2 != 3938 {
		f = t
		g = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190182
	x = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if x&-2 != 3938 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	k = l1
f:
	c = *(*float64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190184
	d = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	l = base.F64_gt(c, d) - base.F64_gt(d, c)
	if l != 0 {
		n = l
		goto g
	}
	o = float64(1)
	p = base.F64_div(o, c)
	q = base.F64_div(o, d)
	n = base.F64_eq(d, d) - base.F64_eq(c, c) + base.F64_gt(p, q) - base.F64_gt(q, p)
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = base.B2i32(n == 0)
	g = z
	goto a
e:
	h = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190183
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto d
	}
	k = h
	goto f
b:
	return 0
}
func Fn21792(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, i, j, d, c, k, e, l, n, o, p, q, r int32
	var s int64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 830105509167105
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l2 == f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193275
	Fn21527(m, l2, base.I32_extend8_s(i))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if l1+-1 < 0 {
		goto c
	}
	d = l1
	c = l1<<3 + -8
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193276
	s = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	Fn21527(m, l2, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(s)>>(uint(base.I64_extend_i32_u(c&56))%64)))))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = d + -1
	if e != 0 {
		d = e
		c = c + -8
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193277
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn21527(m, l2, l<<16>>24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193278
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+28)))
	Fn21527(m, l2, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn21917(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p int32
	var q, r float32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 199481
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = Fn22911(m, 83471944)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199482
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	q = *(*float32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, _consts[136]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = d | 1
	Fn21856(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(n)
	*(*float32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*float32)(unsafe.Add(a, uint32(c)+20)) = r
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn21935(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, e, c, j, k, l, n, o, p, d, f, q, r int32
	var s, t, u int32
	_, _ = g, s
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 211426
	c = Fn22911(m, 82646704)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211427
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3419(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c
	d = c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211428
	f = Fn2054(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211430
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	s = Fn3413(m, d, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
}
func Fn22016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, k, c, l, d, n, o, p int32
	var q float32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 199694
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[136]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = f | 1
	Fn21856(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199695
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199696
	if l1 < 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= l1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l1<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199697
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto e
	}
d:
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
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	q = *(*float32)(unsafe.Add(a, uint32(d)+56))
	m.G0 = b + 32
	return base.F32_gt(q, float32(1e-07))
b:
	Fn22930(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22067(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4550437066072129535
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208111
	c = Fn22911(m, 83493472)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208112
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn22287(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return
b:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	goto c
a:
	return
}
func Fn22241(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, e, f, j, k, c, l, d, n, o, p, q, r int32
	var s int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 203373
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[138]))
	if f&e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = f | 1
	Fn22240(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	if l0 < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203374
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == k {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l0 < l {
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203375
	d = Fn22911(m, 83486592)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203376
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[139]))
	Fn1605(m, d, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203377
	Fn22925(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return
d:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 float32, l6 int32) {
	a := m.M
	var e, f, g, b, h, i, j, k, l, c, n, o, p, q, r, s int32
	var t int32
	var d float32
	_ = f
	e = l6
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 206550
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206551
	c = Fn22911(m, 83490080)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206552
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = float32(0)
	Fn22236(m, c, l4, d, l5, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[3]))
		r = *(*int32)(unsafe.Add(a, _consts[4]))
		s = base.I32_div_s(l0-r, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn22294(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, k, b, g, c, l, d, n, o, p, q, h, r, e, s, t int32
	var u, v, w, x, i, j, y int32
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 886962286231553
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l == 0 {
		i = f
		j = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206514
	d = Fn3580(m, c, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206517
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-8053) < 146 {
		e = d
		goto d
	}
	h = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	e = h
d:
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+112))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = v
	j = x
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return i
b:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn22296(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, g, c, h, d, n, o, p, q, i, r, e, s, t int32
	var u, v, w, x, j, k, y int32
	f = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 886988056035329
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h == 0 {
		j = f
		k = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206520
	d = Fn3580(m, c, h+-1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206523
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-8053) < 146 {
		e = d
		goto d
	}
	i = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	e = i
d:
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+104))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = v
	k = x
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return j
b:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn22519(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, f, g, o, p, d, c, q, h, r, s, t, i int32
	var u, j, v, e, w, x int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 203378
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[138]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = g | 1
	Fn22240(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203380
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == p {
		goto d
	}
	c = Fn3383(m, d, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203381
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 2
	if c == 0 {
		e = h
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if t&-2 == 738 {
		j = c
		goto e
	}
	i = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i == 0 {
		e = h
		goto b
	}
	j = i
e:
	v = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = v
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return e
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22532(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, j, c, k, l, n, e, o, f, p, q, d, r int32
	var s, t, u, v int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if j == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194564
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if n&-2 == 7972 {
		f = c
		goto d
	}
	e = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = e
d:
	Fn21885(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194559
	d = Fn22911(m, 83492960)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194560
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	s = *(*int32)(unsafe.Add(a, _consts[142]))
	Fn1605(m, d, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194561
	Fn22925(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn22675(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var f, g, b, h, d, e, i, j, k, c, l, n int32
	var o, p float32
	_ = f
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209100
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = *(*int32)(unsafe.Add(a, _consts[143]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = e | 1
	Fn22242(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209101
	if l1 == 0 {
		goto b
	}
	j = 0
	o = *(*float32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209102
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 907810057486337
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if c == j {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, uint32(c)+20))
	m.G0 = b + 48
	return base.F32_div(base.F32_mul(o, float32(65536)), p)
a:
	return float32(0)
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
}
func Fn22678(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var f, g, b, h, d, e, i, j, k, c, l, n int32
	var o, p float32
	_ = f
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209103
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = *(*int32)(unsafe.Add(a, _consts[143]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = e | 1
	Fn22242(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209104
	if l1 == 0 {
		goto b
	}
	j = 0
	o = *(*float32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209105
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 907810057486337
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if c == j {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, uint32(c)+20))
	m.G0 = b + 48
	return base.F32_div(base.F32_mul(o, float32(0.996264)), p)
a:
	return float32(0)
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
}
func Fn22681(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var f, g, b, h, d, e, i, j, k, c, l, n int32
	var o, p float32
	_ = f
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209106
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = *(*int32)(unsafe.Add(a, _consts[143]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = e | 1
	Fn22242(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209107
	if l1 == 0 {
		goto b
	}
	j = 0
	o = *(*float32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209108
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 907810057486337
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if c == j {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, uint32(c)+20))
	m.G0 = b + 48
	return base.F32_div(base.F32_mul(o, float32(1.0660349)), p)
a:
	return float32(0)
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
}
func Fn22684(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var f, g, b, h, d, e, i, j, k, c, l, n int32
	var o, p float32
	_ = f
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209109
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = *(*int32)(unsafe.Add(a, _consts[143]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = e | 1
	Fn22242(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209110
	if l1 == 0 {
		goto b
	}
	j = 0
	o = *(*float32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209111
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 907810057486337
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if c == j {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, uint32(c)+20))
	m.G0 = b + 48
	return base.F32_div(base.F32_mul(o, float32(12.792419)), p)
a:
	return float32(0)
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
}
func Fn22699(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var f, g, b, h, d, e, i, j, k, c, l, n int32
	var o, p float32
	_ = f
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209084
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = *(*int32)(unsafe.Add(a, _consts[143]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = e | 1
	Fn22242(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209085
	if l1 == 0 {
		goto b
	}
	j = 0
	o = *(*float32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209086
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 907810057486337
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if c == j {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, uint32(c)+20))
	m.G0 = b + 48
	return base.F32_div(base.F32_mul(o, float32(12)), p)
a:
	return float32(0)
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
}
func Fn22705(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var f, g, b, h, d, e, i, j, k, c, l, n int32
	var o, p float32
	_ = f
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209091
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = *(*int32)(unsafe.Add(a, _consts[143]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = e | 1
	Fn22242(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209092
	if l1 == 0 {
		goto b
	}
	j = 0
	o = *(*float32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209093
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 907810057486337
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if c == j {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, uint32(c)+20))
	m.G0 = b + 48
	return base.F32_div(base.F32_mul(o, float32(28.346457)), p)
a:
	return float32(0)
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
}
func Fn22708(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var f, g, b, h, d, e, i, j, k, c, l, n int32
	var o, p float32
	_ = f
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209094
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = *(*int32)(unsafe.Add(a, _consts[143]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = e | 1
	Fn22242(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209095
	if l1 == 0 {
		goto b
	}
	j = 0
	o = *(*float32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209096
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 907810057486337
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if c == j {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, uint32(c)+20))
	m.G0 = b + 48
	return base.F32_div(base.F32_mul(o, float32(2.8346457)), p)
a:
	return float32(0)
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
}
func Fn22711(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var f, g, b, h, d, e, i, j, k, c, l, n int32
	var o, p float32
	_ = f
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209097
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = *(*int32)(unsafe.Add(a, _consts[143]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = e | 1
	Fn22242(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209098
	if l1 == 0 {
		goto b
	}
	j = 0
	o = *(*float32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209099
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 907810057486337
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if c == j {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, uint32(c)+20))
	m.G0 = b + 48
	return base.F32_div(base.F32_mul(o, float32(72)), p)
a:
	return float32(0)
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
}
func Fn22926(m *base.Module) {
	a := m.M
	var F, l, g, G, n, b, c, H, o, p, I, q, r, s, d, h int32
	var J, t, K, L, N, u, v, w, e, i, O, x, j, P, Q, y int32
	var R, z, A, B, f, k, S, C, T, U, V, W, X, D, E int32
	F = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l == F {
		goto g
	}
	g = l
h:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = *(*int32)(unsafe.Add(a, uint32(G<<3)+uint32(_consts[145])))
	if n == 0 {
		goto i
	}
	b = n
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto k
	}
	Fn25593(m, 68766740)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 68766754
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p == 0 {
		j = o
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I == 0 {
		j = o
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		goto l
	}
	t = 0
m:
	Fn25593(m, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn25593(m, 68766750)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(N)))
	if u != 0 {
		goto n
	}
	x = 0
o:
	j = x
b:
	Fn25593(m, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn25593(m, 68766788)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if R < 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		goto p
	}
	C = 0
q:
	Fn25593(m, C)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn25593(m, 68766792)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25595(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	Fn25593(m, 68766796)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D != 0 {
		b = D
		goto j
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if E != 0 {
		g = E
		goto h
	}
g:
	return
a:
	return
l:
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d = s << 1
	h = Fn83(m, d+2)
	a = m.M
	if s == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, h, (r+13)&-2, d)
d:
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(h+d))) = uint16(J)
	t = h
	goto m
n:
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	e = w << 1
	i = Fn83(m, e+2)
	a = m.M
	if w == 0 {
		goto e
	}
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, i, (v+13)&-2, e)
e:
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(i+e))) = uint16(O)
	x = i
	goto o
p:
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	f = B << 1
	k = Fn83(m, f+2)
	a = m.M
	if B == 0 {
		goto f
	}
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, k, (A+13)&-2, f)
f:
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(k+f))) = uint16(S)
	C = k
	goto q
}
func Fn23619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, d, j, k, e, l, n, f, o, p, q, r int32
	var s int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 37097
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[146]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = d | 1
	Fn23481(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37098
	k = *(*int32)(unsafe.Add(a, _consts[147]))
	e = 1
	Fn23484(m, k, l2, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37099
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37100
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n <= 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37101
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	o = Fn24248(m, f)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return o
	}
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23759(m *base.Module, l0 int64) {
	a := m.M
	var h, i, b, e, f, j, c, k, l, g, n, d, o, p, q int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l0 < 1 {
		goto c
	}
	if uint64(l0) < 3652060 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33348
	f = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	j = *(*int32)(unsafe.Add(a, _consts[150]))
	c = Fn24163(m, f, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33350
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	Fn22925(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33351
	g = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	n = *(*int32)(unsafe.Add(a, _consts[149]))
	d = Fn24163(m, g, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33353
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	Fn22925(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return
a:
	return
}
func Fn23760(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var g, h, b, i, c, j, k, d, l, n, o, p, q, r, s int32
	var e, f, t, u, v int64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 33355
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 86400
	f = base.I64_div_s(l1, e)
	c = Fn24671(m, f-base.I64_extend_i32_u(base.B2i32(e^l1 < 0)&base.B2i32(f*e != l1)))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33356
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33357
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k <= 0 {
		goto b
	}
	d = (c + 19) & -8
	t = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33358
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= 1 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33359
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n <= 2 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 33360
	o = Fn23732(m, l0, t, u, v)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return o
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, e, j, k, l, n, o, p, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37464
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37465
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37466
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i <= 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37467
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn23737(m, c, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37468
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	k = *(*int32)(unsafe.Add(a, _consts[151]))
	l = *(*int32)(unsafe.Add(a, _consts[152]))
	n = Fn23748(m, b, e, k, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return n
c:
	Fn22930(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn23894(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, l, n, c, o, p, q, r, f, g, s int32
	var t, d, u, v int32
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 36103
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l0 == e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36104
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = Fn1708(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36105
	l = Fn1709(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 1 {
		d = 1
		goto b
	}
	c = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36106
	o = Fn1702(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o < 48 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36107
	q = Fn1702(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if 58 <= q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36105
	f = 1
	g = c + f
	s = Fn1709(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s <= g {
		d = f
		goto b
	}
	c = g
	goto e
d:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return d
a:
	return 0
c:
	d = 0
	goto b
}
func Fn24026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, d, i, j, k, l, e, n, c, o, p, q, r, s int32
	var t int32
	var f float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34794
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, _consts[153]))
	Fn23967(m, j, l2, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34795
	f = Fn23956(m, l2, 0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if base.F64_lt(f, float64(0)) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34796
	e = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = *(*int32)(unsafe.Add(a, _consts[154]))
	c = Fn24163(m, e, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34798
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	Fn22925(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34799
	q = Fn1980(m, base.F64_sqrt(f))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return q
}
func Fn24032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, t, H, I, J, K, u, L, h, N, O, v, w, i int32
	var x, P, Q, R, S int32
	var f, j, g, y, z, c, k, l, A, B, C, n, o, d, D, E float64
	var e, p, q, r, s int64
	_ = F
	F = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34822
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	I = *(*int32)(unsafe.Add(a, _consts[155]))
	Fn23967(m, I, l2, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34823
	f = Fn23956(m, l2, 0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if base.F64_le(f, float64(0)) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34824
	u = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	L = *(*int32)(unsafe.Add(a, _consts[154]))
	h = Fn24163(m, u, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34826
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto e
	}
	Fn22925(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34827
	e = base.I64_reinterpret_f64(f)
	if 4503599627370496 <= e {
		goto f
	}
	v = base.F64_eq(f, float64(0))
	if v != 0 {
		goto g
	}
	j = math.Float64frombits(uint64(0x7ff8000000000000))
h:
	if v != 0 {
		g = j
		goto b
	}
	if e < 0 {
		g = j
		goto b
	}
	r = int64(uint64(base.I64_reinterpret_f64(base.F64_mul(f, float64(1.8014398509481984e+16)))) >> 32)
	i = -1077
	s = e & 4294967295
c:
	x = base.I32_wrap_i64(r) + 614242
	y = base.F64_convert_i32_s(int32(uint32(x)>>20) + i)
	z = base.F64_mul(y, float64(0.30102999566361177))
	c = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(x&1048575+1072079006)<<32|s), float64(-1))
	k = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	l = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(c, k)) & -4294967296)
	A = float64(0.4342944818781689)
	B = base.F64_mul(l, A)
	C = base.F64_add(z, B)
	n = base.F64_div(c, base.F64_add(c, float64(2)))
	o = base.F64_mul(n, n)
	d = base.F64_mul(o, o)
	D = base.F64_add(base.F64_sub(base.F64_sub(c, l), k), base.F64_mul(n, base.F64_add(k, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(o, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	E = base.F64_add(C, base.F64_add(base.F64_add(B, base.F64_sub(z, C)), base.F64_add(base.F64_mul(D, A), base.F64_add(base.F64_mul(y, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(D, l), float64(2.5082946711645275e-11))))))
i:
	P = Fn1980(m, E)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return P
b:
	E = g
	goto i
f:
	if 9218868437227405311 < uint64(e) {
		g = f
		goto b
	}
	p = e & 4294967295
	w = -1023
	q = int64(uint64(e) >> 32)
	if q != 1072693248 {
		r = q
		i = w
		s = p
		goto c
	}
	if p != 0 {
		r = q
		i = w
		s = p
		goto c
	}
	g = float64(0)
	goto b
g:
	j = math.Float64frombits(uint64(0xfff0000000000000))
	goto h
}
func Fn24096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, k, c, l, n, o, d, p, q, r int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 37696
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[156]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[156])) = f | 1
	Fn23996(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37697
	if l0 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k <= l1 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37698
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l1 <= -1 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32((l0+15)&-4+l1<<2)))
	l = *(*int32)(unsafe.Add(a, _consts[157]))
	if c == l {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37699
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	n = Fn24179(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return d
a:
	return 0
e:
	Fn22930(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, l, c, n, g, o, p, q, h, d, r int32
	var s int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30134
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[158]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = f | 1
	Fn24220(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30135
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30136
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn1702(m, l0, l1+-1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l1 < 2 {
		d = c
		goto b
	}
	if c&-2048 != 55296 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30137
	g = Fn24221(m, l0, l1+-2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30138
	p = Fn24222(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 2 {
		goto e
	}
	h = c
f:
	d = h
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return d
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = g
	goto f
}
func Fn24604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, g, b, h, i, c, f, j, k, l, n, o, d, p, q, r int32
	var s, t, u int32
	_ = q
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 40042
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l2 == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40043
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i <= 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40045
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = 0
	if c == f {
		d = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if 4294967293 < uint32(l+-2657) {
		d = c
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	Fn24549(m, l1, d, l2, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	s = *(*int32)(unsafe.Add(a, _consts[157]))
	m.G0 = b + 32
	return s
d:
	Fn22930(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn24618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, d, o, e, p, c, q, f, g, r, s int32
	var h, t, u int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = l + n<<3
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(o+-2537) < 4294967294 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33642
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(p+-2537) < 4294967294 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33643
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	f = l1
d:
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33644
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	r = Fn3425(m, e, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		h = 1
		goto e
	}
b:
	h = 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return h
f:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33643
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto f
	}
	f = c
	goto d
a:
	return 0
}
func Fn24755(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, e, i, c, j, k, l, d, n, o, p, q, r int32
	var s, t int32
	_, _ = f, p
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 109225
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	e = Fn24756(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109226
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109227
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109228
	l = *(*int32)(unsafe.Add(a, _consts[159]))
	d = Fn1572(m, c, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109230
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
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
b:
	p = Fn1572(m, d, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 109231
	r = Fn1573(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
}
func Fn24801(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, c, j, k, l, n, o, e, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 111589
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	if d&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = d | 1
	Fn24793(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111590
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111591
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if j != 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111592
	k = Fn24799(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return e
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111593
	n = Fn24800(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
	goto e
}
func Fn24816(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111631
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111632
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111634
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5347) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24818(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111639
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111640
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111642
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5347) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24831(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, d, e, k, c, l, n, o, f, p, g, q, r int32
	var s int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111691
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = e | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111692
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111693
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111694
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5347) < 2 {
		g = c
		goto e
	}
	f = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111694
	if f == 0 {
		goto b
	}
	g = f
e:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	*(*int32)(unsafe.Add(a, uint32(g)+136)) = base.B2i32(l1 != q)
	m.G0 = b + 32
	return
}
func Fn24840(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111727
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111728
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111730
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5347) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24842(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111735
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111736
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111738
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5347) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24844(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111743
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111744
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111746
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5347) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24852(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111773
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111774
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111776
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5347) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24856(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111789
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111790
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111792
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5347) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24861(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111809
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111810
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111812
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5347) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24865(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111825
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111826
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111828
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5347) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24875(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111865
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111866
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111868
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5349) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24877(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111873
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111874
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111876
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5349) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24881(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111889
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111890
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111892
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5349) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24894(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111941
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111942
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111944
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5349) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24903(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, d, e, k, c, l, n, o, f, p, g, q, r int32
	var s int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111977
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = e | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111978
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111979
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111980
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5349) < 2 {
		g = c
		goto e
	}
	f = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111980
	if f == 0 {
		goto b
	}
	g = f
e:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = base.B2i32(l1 != q)
	m.G0 = b + 32
	return
}
func Fn24907(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111993
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111994
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111996
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5349) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24912(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, d, e, k, c, l, n, o, f, p, g, q, r int32
	var s int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112013
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = e | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112014
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112015
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112016
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5349) < 2 {
		g = c
		goto e
	}
	f = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112016
	if f == 0 {
		goto b
	}
	g = f
e:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	*(*int32)(unsafe.Add(a, uint32(g)+116)) = base.B2i32(l1 != q)
	m.G0 = b + 32
	return
}
func Fn24920(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112045
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112046
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112048
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5349) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24924(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112061
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112062
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112064
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5349) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112065
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112066
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112068
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5349) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24935(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112109
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112110
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112112
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5349) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, e, f, l, c, n, o, p, g, q, h, d, r int32
	var s, t int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112169
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112170
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112172
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-5351) < 2 {
		h = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112174
	d = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	Fn1346(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return
	}
b:
	return
a:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24952(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112179
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112180
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112182
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5351) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24958(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, e, f, l, c, n, o, p, g, q, h, d, r int32
	var s, t int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112207
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112208
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112210
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-5351) < 2 {
		h = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112212
	d = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	Fn1346(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return
	}
b:
	return
a:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24960(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112217
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112218
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112220
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5351) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24962(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, g, p, d, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112225
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112226
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112228
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5351) < 2 {
		d = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	t := m.M
	var c, a, h, i, j, d, k, l, e, n, g, f, b, o, p, q int32
	var r, s int32
	if l3 == 255 {
		d = l2
	} else {
		c = 8
		a = 16711935
		h = int32(uint32(l2)>>(uint(c)%32)) & a * l3
		i = 8388736
		j = l2 & a * l3
		d = (h+int32(uint32(h)>>(uint(c)%32))&a+i)&-16711936 | int32(uint32(j+int32(uint32(j)>>(uint(c)%32))&a+i)>>(uint(c)%32))&a
	}
	if l1 < 1 {
	} else {
		k = int32(uint32(d^-1) >> 24)
		l = 16711935
		e = l0
		n = l1
		for {
			g = *(*int32)(unsafe.Add(t, uint32(e)))
			f = 8
			b = 16711935
			o = int32(uint32(g) >> 24)
			p = int32(uint32(g)>>(uint(f)%32))&b*k + o*(int32(uint32(d)>>8)&l)
			q = 8388736
			r = g&b*k + o*(d&l)
			*(*int32)(unsafe.Add(t, uint32(e))) = (p+int32(uint32(p)>>(uint(f)%32))&b+q)&-16711936 | int32(uint32(r+int32(uint32(r)>>(uint(f)%32))&b+q)>>(uint(f)%32))&b
			s = n + -1
			if s != 0 {
				e = e + 4
				n = s
				continue
			}
			break
			break
		}
	}
	return
}
func Fn25224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	u := m.M
	var c, a, h, i, j, d, k, l, e, n, g, f, b, o, p, q int32
	var r, s, t int32
	if l3 == 255 {
		d = l2
	} else {
		c = 8
		a = 16711935
		h = int32(uint32(l2)>>(uint(c)%32)) & a * l3
		i = 8388736
		j = l2 & a * l3
		d = (h+int32(uint32(h)>>(uint(c)%32))&a+i)&-16711936 | int32(uint32(j+int32(uint32(j)>>(uint(c)%32))&a+i)>>(uint(c)%32))&a
	}
	if l1 < 1 {
	} else {
		k = int32(uint32(d^-1) >> 24)
		l = 16711935
		e = l0
		n = l1
		for {
			g = *(*int32)(unsafe.Add(u, uint32(e)))
			f = 8
			b = 16711935
			o = -1
			p = int32(uint32(g^o) >> 24)
			q = int32(uint32(g)>>(uint(f)%32))&b*k + p*(int32(uint32(d)>>8)&l)
			r = 8388736
			s = g&b*k + p*(d&l)
			*(*int32)(unsafe.Add(u, uint32(e))) = (q+int32(uint32(q)>>(uint(f)%32))&b+r)&-16711936 | int32(uint32(s+int32(uint32(s)>>(uint(f)%32))&b+r)>>(uint(f)%32))&b
			t = n + o
			if t != 0 {
				e = e + 4
				n = t
				continue
			}
			break
			break
		}
	}
	return
}
func Fn25541(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var t, k, d, l, b, n, o, e, p, f, i, q, g, u, r, s int32
	var j, h, v, w, x, a int32
	if l0 != 14 {
		goto e
	}
	t = *(*int32)(unsafe.Add(c, uint32(l1)))
	if t != 0 {
		goto f
	}
	k = 68806068
g:
	return k
e:
	d = l0 >> 16
	l = 65535
	b = l0 & l
	if b != l {
		goto c
	}
	if 5 < d {
		goto c
	}
	n = *(*int32)(unsafe.Add(c, uint32(l1+d<<2)))
	if n != 0 {
		goto h
	}
	o = 68806190
i:
	return o
f:
	k = 68806194
	goto g
c:
	e = 68806271
	switch d + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		a = e
	case 3:
		goto l
	case 4:
		goto m
	}
a:
	return a
h:
	o = n + 8
	goto i
d:
	v = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if v == 0 {
		a = h
		goto a
	}
	w = *(*int32)(unsafe.Add(c, uint32(l1+d<<2)))
	x = Fn25514(m, h, w)
	c = m.M
	a = x
	goto a
b:
	if b == 0 {
		j = f
		goto n
	}
	i = f
	q = b
o:
	g = 0
p:
	u = int32(*(*uint8)(unsafe.Add(c, uint32(i+g))))
	if u != 0 {
		g = g + 1
		goto p
	}
	r = i + (g + 0) + 1
	s = q + -1
	if s != 0 {
		i = r
		q = s
		goto o
	}
	j = r
n:
	if d == 1 {
		a = j
		goto a
	}
	h = j
	goto d
m:
	if 3 < uint32(b) {
		a = e
		goto a
	}
	f = 82483760
	goto b
l:
	p = 68806271
	if b == 0 {
		h = p
		goto d
	}
	a = p
	goto a
k:
	if 49 < uint32(b) {
		a = e
		goto a
	}
	f = 82483440
	goto b
j:
	if 1 < uint32(b) {
		a = e
		goto a
	}
	f = 82483424
	goto b
}
