package p148

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p147"
	"math"
	"unsafe"
)

func Fn490(m *base.Module) {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, q, r, s int32
	var t, u, e, v, w, x, y, z, A, B, C int32
	_, _ = f, B
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120794
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82514768)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120795
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, _consts[4])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120796
	d = Fn22911(m, 82515024)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.I32_div_s(d-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[6])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120798
	e = Fn22911(m, 82515280)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120799
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		w = *(*int32)(unsafe.Add(a, _consts[7]))
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[2]))
		z = *(*int32)(unsafe.Add(a, _consts[3]))
		A = base.I32_div_s(e-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
		B = 0
		*(*int32)(unsafe.Add(a, _consts[8])) = e
		C = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, d, o, p, q, r int32
	var s, t int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121404
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l2 == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121405
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h <= 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121406
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto e
	}
	d = 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121407
	o = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if o&1 != 0 {
		goto f
	}
	Fn25031(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121408
	if d != 0 {
		goto g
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
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.G0 = b + 32
	return t
d:
	Fn22930(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if uint32(k+-5331) < 2 {
		d = c
		goto b
	}
	l = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto b
	}
a:
	return 0
}
func Fn546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, e, l, n, d, c, o, f, p, q, g, r int32
	var s, t int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109357
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	l = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if l&e != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109358
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109359
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109360
	c = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109361
	if l1 < 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o <= l1 {
		goto c
	}
	f = (c+15)&-4 + l1<<2
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109362
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q <= l1 {
		goto c
	}
	g = p + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return g
a:
	return 0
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
}
func Fn680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, d, o, p, q, r int32
	var s, t, u int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120915
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l2 == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120916
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h <= 2 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120917
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto e
	}
	d = 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120918
	o = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if o&1 != 0 {
		goto f
	}
	Fn25031(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120920
	if d != 0 {
		goto g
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
g:
	s = Fn25037(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
d:
	Fn22930(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if uint32(k+-5515) < 2 {
		d = c
		goto b
	}
	l = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto b
	}
a:
	return 0
}
func Fn786(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, f, o, c, p, q, d, r, g, s, h int32
	var t, u, v, e, w int32
	_ = u
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 144918
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if l&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144919
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	f = Fn24955(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		e = f
		goto b
	}
	c = l0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144920
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	p = Fn24970(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144921
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn24959(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144919
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = Fn24955(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g == 0 {
		c = d
		goto d
	}
	e = g
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return e
a:
	return 0
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 144922
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = Fn24794(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = h
	goto b
}
func Fn1049(m *base.Module, l0 float64, l1 float64, l2 float64, l3 float64) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, d, e, n, o, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 116713
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if i&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 116714
	c = Fn22911(m, 82560744)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 116715
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1451(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 116716
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = l1
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 116717
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 116718
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n = Fn1454(m, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return n
	}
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
func Fn1141(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, e, j, k, l, f, c, d, n, o, p, q int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 140949
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = e | 1
	Fn994(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 140950
	k = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if k&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 140951
	if l0 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f < 0 {
		goto e
	}
	c = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 140953
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	Fn24730(m, d, c, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 < c {
		c = c + -1
		goto f
	}
e:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return
a:
	return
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
func Fn1184(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, k, l, n, f, d, e, c, o, g, p, h, q, r int32
	var s int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 152474
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if l&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152475
	if l0 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = -4294967296
	f = 0
	d = f
	e = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152476
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152477
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o <= e {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1186(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = d + 4
	if h != 256 {
		d = h
		e = e + 1
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return
a:
	return
e:
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
func Fn1274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, c, d, o int32
	var p, e, f, q, r, s, g float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 153105
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if k&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153106
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153107
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l1 == 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153108
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l2 == 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	f = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	q = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	r = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	s = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	m.G0 = b + 32
	g = base.F64_sub(base.F64_mul(base.F64_sub(p, e), base.F64_sub(s, f)), base.F64_mul(base.F64_sub(r, e), base.F64_sub(q, f)))
	if base.F64_lt(g, float64(0)) != 0 {
		goto d
	}
	c = 3
e:
	if base.F64_gt(g, float64(0)) != 0 {
		goto f
	}
	d = c
g:
	return d
b:
	return 0
a:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = 2
	goto e
f:
	d = 1
	goto g
}
func Fn1346(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, b, g, c, e, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	var x float64
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 493341418455043
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114867
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto a
	}
	Fn1220(m, c, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = x
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v
	m.G0 = b + 32
	return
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
	return
}
func Fn1453(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, c, n, d, e, f, o, p, q, r, s int32
	var t, u, g, v, w int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 113136
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = Fn25510(m, 82560744)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = Fn22907(m, k, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l0 < 1 {
		goto b
	}
	d = (c + 15) & -4
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113137
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = Fn22911(m, 82560744)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113138
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1451(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113139
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q <= e {
		goto d
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	g = e + 1
	if l0 != g {
		d = d + 4
		e = g
		goto c
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return c
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var c, u, v, d, w, x, y, z, A int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2503965933568
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82586640)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn22907(m, h, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	q = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 584
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2534030704640
	s = Fn23117(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = 0
		u = *(*int32)(unsafe.Add(a, _consts[2]))
		v = *(*int32)(unsafe.Add(a, _consts[3]))
		d = 2048
		w = base.I32_div_s(l0-v, d)
		*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
		x = *(*int32)(unsafe.Add(a, _consts[2]))
		y = *(*int32)(unsafe.Add(a, _consts[3]))
		z = base.I32_div_s(l0-y, d)
		*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		A = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1678(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, d, p, q, r int32
	var s, t int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34414
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = Fn1675(m, l0, 2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34415
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34416
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j <= 0 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34417
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(l <= 1) {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
		m.G0 = b + 32
		return o | k<<8
	}
d:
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34418
	d = Fn22911(m, 82575416)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34419
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34420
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
	return 0
}
func Fn1780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, n, d, o, c, p, q, r, e, s, f, t, g, h int32
	var i, j, u, v, w int32
	_, _ = k, o
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	o = base.B2i32(l3 < d)
	if l3 < d {
		goto c
	}
	c = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1804
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+112))
	e = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1805
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1806
	f = l2 + c
	if f < 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t <= f {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l1+l2+c+12))) = uint8(e)
	g = c + 1
	if l3 != g {
		c = g
		goto d
	}
c:
	if l3 < d {
		goto g
	}
	h = l3
h:
	j = h
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return j
b:
	Fn22930(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if c != 0 {
		goto j
	}
	i = -1
k:
	j = i
	goto i
a:
	return 0
g:
	h = -1
	goto h
j:
	i = c
	goto k
}
func Fn1981(m *base.Module, l0 float64) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q, r int32
	var s int32
	_, _ = e, i
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 21418
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21419
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 12618613915648
	Fn1571(m, c, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21420
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 12433930321921
	d = Fn1842(m, c, n, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21422
	q = Fn1573(m, d)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 48
		return q
	}
a:
	return 0
}
func Fn2078(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, d, n, o, p, q, r int32
	var s int64
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l0 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20843
	h = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if c == h {
		goto c
	}
	i = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = Fn2077(m, l0, i, j, 10)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 48
	return s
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20839
	d = Fn22911(m, 82585872)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20840
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn1605(m, d, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20841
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
	return 0
}
func Fn2110(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.M
	var k, l, b, g, n, h, c, e, o, p, q int32
	var f, i, r, s, t, j, d int64
	_ = k
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if l1 != 1 {
		goto d
	}
	d = l0
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 48
	return d
b:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1416
	e = Fn22911(m, 82581424)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1417
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	Fn1610(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1418
	Fn22925(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l0 == 1 {
		d = l1
		goto a
	}
	f = 0
	if l0 == f {
		d = f
		goto a
	}
	if l1 == 0 {
		d = f
		goto a
	}
	if l0 != int64(-9223372036854775807-1) {
		goto e
	}
	if l1 == -1 {
		goto b
	}
e:
	i = 63
	n = m.G0
	h = 16
	c = n - h
	m.G0 = c
	Fn25637(m, c, l1, l0)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r + (l0>>(uint(i)%64)*l1 + l1>>(uint(i)%64)*l0)
	m.G0 = c + h
	if base.B2i32(l0 == -1)&base.B2i32(l1 == int64(-9223372036854775807-1)) != 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j = *(*int64)(unsafe.Add(a, uint32(b)))
	if t != j>>63 {
		goto b
	}
	d = j
	goto a
c:
	return 0
}
func Fn2257(m *base.Module) {
	a := m.M
	var f, g, b, h, c, i, j, k, e, l, n, o, d, p, q, r int32
	var s int32
	var t int64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 710
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82591344)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 711
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = Fn22911(m, 82571160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(e)
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	t = int64(*(*int32)(unsafe.Add(a, _consts[15])))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[16])) = c
	*(*int32)(unsafe.Add(a, _consts[17])) = c
	*(*int32)(unsafe.Add(a, _consts[18])) = d
	*(*int32)(unsafe.Add(a, _consts[15])) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 712
	q = Fn22911(m, 82585360)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, _consts[19])) = q
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn2334(m *base.Module, l0 int64) int32 {
	a := m.M
	var i, j, b, k, e, f, l, n, c, o, g, p, d, q, r, h int32
	var s, t, u int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 21575
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	if f&e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = f | 1
	Fn2302(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	if 10 < uint64(l0) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21576
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21577
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = base.I32_wrap_i64(l0)
	if o <= g {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+g<<2)))
	h = p
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return h
a:
	return 0
e:
	Fn22930(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21578
	d = Fn22911(m, 82593744)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21579
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn2301(m, d, l0, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = d
	goto f
}
func Fn2352(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, n, e, o, p, q, r, s, t, u, v int32
	var f, g, c, d, h, i, j int64
	_ = k
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 93342524243968
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	e = *(*int32)(unsafe.Add(a, _consts[20]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = e | 1
	Fn2302(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 21734
	f = 63
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 21735
	g = 63
	c = base.I64_div_s(l0, l1)
	d = l0 - c*l1
	if d == 0 {
		j = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 21738
	h = d >> 63
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 21739
	i = l1 >> 63
	p = Fn2354(m, (d^h-h)<<1, l1^i-i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn2355(m, base.I32_wrap_i64(c)&1, base.I32_wrap_i64(l1>>(uint(g)%64)|int64(uint64(0-l1)>>(uint(g)%64)))*base.I32_wrap_i64(l0>>(uint(f)%64)|int64(uint64(0-l0)>>(uint(f)%64)))*(p+5), l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = c + base.I64_extend_i32_s(r)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 21740
	t = Fn2333(m, j, l2)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 16
		return t
	}
a:
	return 0
}
func Fn2434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, i, j, k, l, n, o, p, f, e, q, r, g, s int32
	var t, u, v, c, w, x int32
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34229
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 == d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34230
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	j = Fn1709(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j < 1 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34231
	l = Fn1709(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 3 < l {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34232
	o = Fn1709(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o < 1 {
		goto d
	}
	f = 0
	e = f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34234
	q = Fn1702(m, l1, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if uint32(q+-58) <= 4294967285 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34232
	g = e + 1
	s = Fn1709(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g < s {
		e = g
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34233
	u = Fn2052(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = base.B2i32(u < 256)
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return c
c:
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
func Fn2445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, d, e, o, p, f, g, q, r, c, s int32
	var t int32
	var h int64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 156173600817156
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	l = Fn2446(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36363
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36364
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36365
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	o = Fn3990(m, d, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36366
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	q = Fn3990(m, f, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = 1
		goto b
	}
d:
	c = 0
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return c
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
func Fn2699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, f, k, g, h, l, n, o, p, q, r, d, s, e int32
	var t, u, v, w, c, x, y int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l0 == l1 {
		c = f
		goto a
	}
	g = 0
	if l1 == g {
		c = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160387
	h = Fn1944(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160388
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	n = Fn1944(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if h != n {
		c = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160389
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-6164) < 4294967288 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160390
	e = l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if t != u {
		c = 0
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = base.B2i32(v == w)
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return c
e:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	d = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160390
	if d == 0 {
		goto e
	}
	e = d
	goto d
}
func Fn2730(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	_, _, _ = k, o, q
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160503
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160504
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = Fn3689(m, l1, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if c < 10 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160505
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160506
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	i = base.I32_rem_u_s(c, int32(100))
	j = base.I32_div_u_s(i, int32(10))
	k = Fn1586(m, l2, j|48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160507
	n = base.I32_rem_u_s(c, int32(10))
	o = Fn1586(m, l2, n|48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160508
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160509
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	q = Fn1626(m, l2, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2821(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, h, p, c, q, r, d, s, i, j, e, t, u, f int32
	var v, w, x, y, k, l, g, z, A int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 577539957325825
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == n {
		goto b
	}
	q = Fn1702(m, c, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134471
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = s
	j = d
	e = 1
d:
	t = Fn1709(m, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t <= i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134473
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = Fn1702(m, f, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != q {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = 1
	l = y + k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134471
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		i = l
		j = g
		e = e + k
		goto d
	}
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
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return e
a:
	return 0
}
func Fn2903(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var p, q, b, g, h, r, s, d, t, u, v, w, x, y, i, j int32
	var z int32
	var A, B, c, e, k, l, f, n, o int64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == 0 {
		i = l0
		j = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54839
	A = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	B = int64(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	h = *(*int32)(unsafe.Add(a, _consts[22]))
	if h&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = h | 1
	Fn2850(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54841
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54842
	c = l1 + B + A*12 + -1
	e = base.I64_extend_i32_s(int32(12))
	k = base.I64_div_s(c, e)
	t = Fn2878(m, d, k-base.I64_extend_i32_u(base.B2i32(c^e < 0)&base.B2i32(k*e != c)))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54844
	l = 0
	f = base.I64_extend_i32_s(int32(12))
	n = base.I64_rem_s(c, f)
	if n != l {
		goto e
	}
	o = l
f:
	v = int32(*(*int16)(unsafe.Add(a, uint32(l0)+14)))
	w = Fn2883(m, t, base.I32_wrap_i64((c^f)>>63&o+n)+1, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = w
	j = y
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return i
d:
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
e:
	o = f
	goto f
}
func Fn2964(m *base.Module, l0 int64) int32 {
	a := m.M
	var k, l, b, n, d, e, o, c, p, q, r, s, t int32
	var u, f, g, h, i, j int64
	_, _ = k, u
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54950
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[22]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = e | 1
	Fn2850(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54952
	c = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto c
	}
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
c:
	u = Fn2871(m, c, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54953
	f = base.I64_div_s(l0, int64(3600000000000))
	g = f*-3600000000000 + l0
	h = base.I64_div_s(g, int64(60000000000))
	i = h*-60000000000 + g
	j = base.I64_div_s(i, int64(1000000000))
	r = Fn2940(m, base.I32_wrap_i64(f), base.I32_wrap_i64(h), base.I32_wrap_i64(j), base.I32_wrap_i64(j*3294967296+i))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
}
func Fn2979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, g, l, h, e, n, o, i, p, q, f, r, d, s int32
	var t, u, v, w, x, y, z, c, A, B int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l0 == l1 {
		c = g
		goto a
	}
	h = 0
	if l1 == h {
		c = h
		goto a
	}
	e = 0
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = n + o<<3
	p = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(p+-3965) < 4294967294 {
		c = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 55114
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(q+-3965) < 4294967294 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55115
	d = l1
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s&255 != t {
		c = e
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u != v {
		c = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if w != x {
		c = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = base.B2i32(y == z)
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return c
e:
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55115
	if f == 0 {
		goto e
	}
	d = f
	goto d
b:
	return 0
}
func Fn3072(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var f, g, b, h, i, j, k, d, l, e, c, n, o int32
	var p, q, r, s, t int64
	_ = j
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 53185
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, _consts[25]))
	j = Fn4162(m, l1, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53186
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53188
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	p = Fn2897(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53190
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		goto a
	}
	q = int64(*(*int8)(unsafe.Add(a, uint32(c)+10)))
	r = int64(*(*int8)(unsafe.Add(a, uint32(c)+9)))
	s = int64(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 53191
	if l1 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	t = int64(*(*int32)(unsafe.Add(a, uint32(l1)+8)))
	m.G0 = b + 32
	return s*3600 + p*86400 + r*60 + q - t
b:
	return 0
a:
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
func Fn3119(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q, r int32
	var s int32
	_, _, _ = e, i, p
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 225691941470208
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = *(*int32)(unsafe.Add(a, _consts[26]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = c | 1
	Fn3285(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[28])) = j
	k = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[30])) = k
	l = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[32])) = l
	n = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[34])) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52549
	d = *(*int32)(unsafe.Add(a, _consts[35]))
	if d&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = d | 1
	Fn3286(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	r = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[37])) = r
	s = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[39])) = s
	m.G0 = b + 16
	return
a:
	return
}
func Fn3142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, d, n, f, o, p, q, r, s, e int32
	var g, t, u, v, w, x, y int32
	_ = w
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 51585
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = Fn22911(m, 82634336)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51586
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	l = *(*int32)(unsafe.Add(a, _consts[40]))
	d = Fn4162(m, l1, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51587
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = 0
	if d == f {
		e = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if q&-2 == 434 {
		e = d
		goto b
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
b:
	g = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51588
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	w = Fn3113(m, l0, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return l0
	}
a:
	return 0
}
func Fn3251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, g, l, h, e, n, o, i, p, q, f, r, d, s int32
	var t, u, v, w, x, y, z, c, A, B int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l0 == l1 {
		c = g
		goto a
	}
	h = 0
	if l1 == h {
		c = h
		goto a
	}
	e = 0
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = n + o<<3
	p = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(p+-3891) < 4294967294 {
		c = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53704
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(q+-3891) < 4294967294 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53705
	d = l1
d:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if s&65535 != t {
		c = e
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if u != v {
		c = e
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if w != x {
		c = e
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+14)))
	c = base.B2i32(y == z)
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return c
e:
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53705
	if f == 0 {
		goto e
	}
	d = f
	goto d
b:
	return 0
}
func Fn3316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, d, n, o, p, q, r, c int32
	var s, t, u, v int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 56122
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56123
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+136))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56127
	d = Fn2879(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56128
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = Fn3294(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return o
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 56124
	c = Fn22911(m, 82644576)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56125
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	t = *(*int32)(unsafe.Add(a, _consts[41]))
	Fn1605(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56126
	Fn22925(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	return 0
}
func Fn3324(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, d, n, o, p, q, r, c int32
	var s, t, u, v int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 56154
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56155
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+136))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56159
	d = Fn2879(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56160
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = Fn3295(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return base.I64_extend_i32_s(o)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 56156
	c = Fn22911(m, 82644576)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56157
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	t = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn1605(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56158
	Fn22925(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	return 0
}
func Fn3344(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 239792319102976
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 82642344)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55832
	h = Fn22911(m, 82642896)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55833
	j = Fn22911(m, 82643152)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55834
	l = Fn22911(m, 82643408)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55835
	o = Fn22911(m, 82643664)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55836
	q = Fn22911(m, 82643920)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55837
	s = Fn22911(m, 82644176)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, _consts[49])) = s
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn3448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, c, w, x, y int32
	_, _, _, _, _, _ = d, h, k, o, r, u
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 58553
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[50]))
	h = Fn4162(m, l0, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58554
	j = *(*int32)(unsafe.Add(a, _consts[51]))
	k = Fn4162(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58555
	n = *(*int32)(unsafe.Add(a, _consts[52]))
	o = Fn4162(m, l2, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58556
	q = *(*int32)(unsafe.Add(a, _consts[53]))
	r = Fn4162(m, l3, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58557
	t = *(*int32)(unsafe.Add(a, _consts[54]))
	u = Fn4162(m, l4, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58558
	c = Fn22911(m, 82647216)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58559
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3410(m, c, l0, l1, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn3518(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, e, q, r int32
	var s, t, u, v, w, x, y int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 173168786407425
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+128))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o <= l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40324
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto d
	}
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
d:
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+104))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return w
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 40320
	e = Fn22911(m, 82670264)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40321
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40322
	Fn22925(m, e)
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
func Fn3520(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, e, q, r int32
	var s, t, u, v, w, x, y int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 173207441113089
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+132))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l < o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40333
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto d
	}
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
d:
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+136))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return w
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 40329
	e = Fn22911(m, 82670264)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40330
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40331
	Fn22925(m, e)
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
func Fn3583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, c, j, f, k, l, n, d, o, p, q, r int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l1 < g {
		goto c
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13360
	if l0 == e {
		goto b
	}
	c = Fn4123(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13361
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13362
	f = Fn4134(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13363
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn4136(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return f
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13364
	d = Fn22911(m, 82571680)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13365
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1610(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13366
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
	return 0
}
func Fn3604(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, e, c, r, f, d, s, g, h, t, i, u, v, j int32
	var k, l, w, n, o, x, y int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == r {
		n = e
		o = p
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19513
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19514
	if c < 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s <= c {
		goto a
	}
	g = (d+15)&-4 + c<<2
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19515
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t <= c {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v + j
	k = c + j
	if k == u {
		goto e
	}
	l = k
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = w
	o = h
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return o
a:
	Fn22930(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = i
	goto f
b:
	return 0
}
func Fn3605(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, f, p, e, g, c, q, h, d, r, i, j, s, t int32
	var u, k, l, v, w int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == e {
		k = f
		l = n
		goto c
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19517
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto e
	}
	h = q
f:
	d = h + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19520
	if d < 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r <= d {
		goto a
	}
	i = (c+15)&-4 + d<<2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19521
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = u
	l = j
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return l
a:
	Fn22930(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = e
	goto f
b:
	return 0
}
func Fn3630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, f, n, g, d, e, c, o, h, p, q, r, s, i int32
	var t, u, j, v, w int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n < 1 {
		j = f
		goto c
	}
	g = 0
	d = g
	e = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3318
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3319
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o <= e {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3320
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3321
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+100))
	m.T0[r].(func(*base.Module, int32, int32))(m, l1, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = e + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i < t {
		d = d + 4
		e = i
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = u
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return
e:
	Fn22930(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	return
}
func Fn3642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, f, c, d, k, g, l, h, e, n, o, p, q, r int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l2 < l1 {
		goto c
	}
	if l2 <= l1 {
		h = f
		goto d
	}
	c = l1
	d = (l0+15)&-4 + l1<<2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 840
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 841
	if l1 < 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k <= c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	g = c + 1
	if l2 != g {
		c = g
		d = d + 4
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = l
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return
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
f:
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 842
	e = Fn22911(m, 82573472)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 843
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 844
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
	return
}
func Fn3667(m *base.Module, l0 int32) {
	a := m.M
	var z, A, e, b, B, u, f, C, c, g, d, D, h, v, i, j int32
	var k, l, n, o, p, q, r, s, w, x, t, y, E, F, G int32
	_ = z
	z = 0
	A = m.G0
	e = 32
	b = A - e
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = B + 31
	f = base.I32_div_s(u, e)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f << 5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	if u < e {
		goto a
	}
	c = f
	g = f<<2 + -4
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4417
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4418
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D < c {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+g)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4419
	if h != 0 {
		goto f
	}
	t = 32
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t < 32 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + -32
	if 2 <= c+0 {
		c = c + -1
		g = g + -4
		goto c
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return
e:
	Fn22930(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y - t
	goto a
f:
	v = 16
	i = int32(uint32(h) >> (uint(v) % 32))
	if i != 0 {
		goto i
	}
	j = 0
j:
	if i != 0 {
		goto k
	}
	k = h
l:
	l = int32(uint32(k) >> 8)
	if l != 0 {
		goto m
	}
	n = j
n:
	if l != 0 {
		goto o
	}
	o = k
p:
	p = int32(uint32(o) >> 4)
	if p != 0 {
		goto q
	}
	q = n
r:
	if p != 0 {
		goto s
	}
	r = o
t:
	s = int32(uint32(r) >> 2)
	if s != 0 {
		goto u
	}
	w = q
v:
	if s != 0 {
		goto w
	}
	x = r
x:
	t = 31 - (w | base.B2i32(1 < uint32(x)))
	goto g
i:
	j = v
	goto j
k:
	k = i
	goto l
m:
	n = j | 8
	goto n
o:
	o = l
	goto p
q:
	q = n | 4
	goto r
s:
	r = p
	goto t
u:
	w = q | 2
	goto v
w:
	x = s
	goto x
b:
	return
}
func Fn3881(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, d, o, p, q, r, s int32
	var t, e, u, v, w, x, y, z int32
	_, _ = f, s
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 16503
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16504
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16505
	k = *(*int32)(unsafe.Add(a, _consts[55]))
	l = Fn1709(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 1 {
		goto b
	}
	d = 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if int32(uint32(o)>>(uint(d)%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16507
	p = *(*int32)(unsafe.Add(a, _consts[55]))
	q = Fn1702(m, p, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn1586(m, c, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16505
	e = d + 1
	u = *(*int32)(unsafe.Add(a, _consts[55]))
	v = Fn1709(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e < v {
		d = e
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16508
	x = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return x
	}
a:
	return 0
}
func Fn3884(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, l, b, n, c, o, d, i, j, p, q, e, r, s, t, k int32
	var f, u, v, g, w, x, y int32
	h = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 72181220376577
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = h
	i = c
	j = o
d:
	p = Fn1709(m, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16808
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = Fn1702(m, e, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if uint32(s+-58) < 4294967286 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16811
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	u = Fn1702(m, f, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16806
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		d = u + d*10 + -48
		i = g
		j = w
		goto d
	}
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
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return d
a:
	return 0
}
func Fn4345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, b, j, c, d, k, g, l, n, e, o, p, q, r, s int32
	var h, t, u, v, w int32
	_ = t
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 213361090363395
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49678
	d = Fn4288(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49679
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	l = Fn4302(m, c, g, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49680
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = s
c:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	v = *(*int32)(unsafe.Add(a, _consts[56]))
	m.G0 = b + 32
	return base.B2i32(h == v)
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
a:
	return 0
}
func Fn4370(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, e, f, c, n, d, o, p, q, r, s, g, t, u int32
	var h, v, w, x, y, z, i, j, A int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		i = e
		j = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38504
	c = Fn22911(m, 82685272)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38506
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+104))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	h = 2048
	v = base.I32_div_s(c-u, h)
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(l0-x, h)
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = z
	j = c
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return j
c:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn4785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, e, l, n, f, o, c, p, q, r, s int32
	var t, u, g, v, w int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183257664585729
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == h {
		goto a
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42670
	e = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	l = Fn3669(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42671
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42673
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+104))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == base.I32_extend8_s(p^o) {
		g = 1
		goto d
	}
c:
	g = 0
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return g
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
func Fn4788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, e, l, n, f, o, c, p, q, r, s int32
	var t, u, v, g, w, x int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183231894781953
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == h {
		goto a
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42664
	e = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	l = Fn3669(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42665
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42667
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+104))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == base.I32_extend8_s(p^o) {
		g = q
		goto d
	}
c:
	g = 1
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return g
a:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn4873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, c, o, p, q, r, s int32
	var d, t, u int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38952
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l3 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38953
	if l2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38955
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+104))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if base.B2i32(l&64512 == 55296) == 0 {
		goto c
	}
	c = l1 + 1
	if h <= c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38956
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+104))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l2, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38957
	if r&64512 == 56320 {
		d = 2
		goto d
	}
c:
	d = 1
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
a:
	return 0
}
func Fn5002(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, e, i, j, c, k, f, l, n, o, d, p, q, r int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if i == g {
		goto b
	}
	if l1 < 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 < j {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3901
	c = Fn22911(m, 82571680)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3902
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn2182(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3903
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1605(m, c, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3904
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3905
	d = Fn22911(m, 82587408)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3906
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1610(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3907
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
func Fn5226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, o, p, q, e, r, s int32
	var t, f, u, v int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 8744
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l3 == d {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8745
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	j = Fn4957(m, l3, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8746
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn4958(m, l3, l, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8748
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+116))
	e = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if -1 < e {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8749
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn4958(m, l3, s, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = -1
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return f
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
func Fn5325(m *base.Module) int32 {
	a := m.M
	var i, j, b, k, c, l, d, n, e, o, p, q, f, r, g, s int32
	var t, u, v int32
	var h int64
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156263795130373
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = Fn22911(m, 82735128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36384
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 82735384)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36385
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	e = Fn22911(m, 82735640)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36386
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	p = Fn25510(m, 82734240)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = Fn22907(m, p, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36387
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	g = Fn22911(m, 82734864)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36388
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	t = Fn5314(m, c, d, e, g, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 48
		return t
	}
a:
	return 0
}
func Fn5364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, b, j, c, k, l, n, o, p, d, g, e, h, q, r int32
	var s, t int32
	var u float64
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 828460536692739
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192892
	if l1 == 0 {
		d = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if uint32(n+-6265) < 2 {
		d = l1
		goto c
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192893
	if e == 0 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192894
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn16108(m, g, d, u, 8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(h)
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return base.B2i32(h == r)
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
	return 0
}
func Fn5490(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var i, j, b, e, c, f, d, g, h, k, l int32
	var n, o, p, q int64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 134269
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134270
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l2 < 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= l2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134271
	f = l2 + 1
	if uint32(c) <= uint32(f) {
		goto a
	}
	d = l1 + 12
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d+l2))))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134272
	g = l2 + 2
	if uint32(c) <= uint32(g) {
		goto a
	}
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d+f))))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134273
	h = l2 + 3
	if !(uint32(c) <= uint32(h)) {
		p = int64(*(*uint8)(unsafe.Add(a, uint32(d+g))))
		q = int64(*(*uint8)(unsafe.Add(a, uint32(d+h))))
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		m.G0 = b + 32
		return o<<8 | n | p<<16 | q<<24
	}
a:
	Fn22930(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
func Fn5635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, j, b, k, f, l, g, c, n, o, p, q, r, s, t, u int32
	var h, i, d, v, w int32
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 50149
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l3 == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50150
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	f = Fn1709(m, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l2-l1 != f {
		d = e
		goto b
	}
	g = 1
	if f < g {
		d = g
		goto b
	}
	c = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50151
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50152
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+104))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, l1+c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50153
	t = Fn1702(m, l3, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if r != t {
		d = n
		goto b
	}
	h = 1
	i = c + h
	if f != i {
		c = i
		goto d
	}
	d = h
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return d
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
func Fn5667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, d, p, e, f, g, h, i, j, k, q, r, s int32
	var t, u int32
	var c int64
	var v float64
	_ = l
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 7133940678664
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	d = Fn22911(m, 82754072)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	v = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+56)))
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0)+13)))
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0)+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1662
	Fn5666(m, d, k, s, r, j, q, i, h, v, g, f, e, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 48
		return d
	}
a:
	return 0
}
func Fn5747(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, o, p, g, q, d, r int32
	var s, t, u, v int32
	_, _ = h, o
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 12293
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[57]))
	if f&e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = f | 1
	Fn5513(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12294
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12295
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12296
	o = Fn1586(m, c, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12297
	g = Fn1573(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12298
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = Fn5742(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12300
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto c
	}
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
	t = Fn1702(m, d, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return t
}
func Fn5770(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, b, g, e, h, i, j, c, k, l, n, o, p, q, r int32
	var s int32
	d = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 16945
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16946
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 178120883699713
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	h = Fn12477(m, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16948
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	k = Fn12481(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 48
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
func Fn6242(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, b, k, e, c, l, n, o, d, p, q, r, s, g, t int32
	var h, u, v, i, w, x int32
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 678287005188098
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == f {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157927
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157928
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(n < o) == 0 {
		i = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157929
	d = Fn3478(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157932
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-5029) {
		h = d
		goto e
	}
	g = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = g
e:
	u = Fn6058(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	i = 1
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return i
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
func Fn6297(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, b, k, e, c, l, n, o, d, p, q, r, s, g, t int32
	var h, u, v, i, w, x int32
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 678493163618306
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == f {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157975
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157976
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(n < o) == 0 {
		i = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157977
	d = Fn3478(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157980
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-5029) {
		h = d
		goto e
	}
	g = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = g
e:
	u = Fn6058(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	i = 1
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return i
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
func Fn6325(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, b, k, e, c, l, n, o, d, p, q, r, s, g, t int32
	var h, u, v, i, w, x int32
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 678140976300034
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == f {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157893
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157894
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(n < o) == 0 {
		i = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157895
	d = Fn3478(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157898
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-6771) {
		h = d
		goto e
	}
	g = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = g
e:
	u = Fn6188(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	i = 1
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return i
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
func Fn6615(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o, p int32
	var d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194130
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83119808)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194131
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn13869(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194132
	Fn13873(m, c, float64(-4), float64(10))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194133
	d = float64(0)
	Fn13873(m, c, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194134
	Fn13873(m, c, float64(4), float64(10))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194135
	Fn13873(m, c, float64(0), float64(6))
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn6616(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o, p int32
	var d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194136
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83119808)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194137
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn13869(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194138
	Fn13873(m, c, float64(-4), float64(-10))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194139
	d = float64(0)
	Fn13873(m, c, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194140
	Fn13873(m, c, float64(4), float64(-10))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194141
	Fn13873(m, c, float64(0), float64(-6))
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn6617(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o, p int32
	var d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194142
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83119808)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194143
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn13869(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194144
	Fn13873(m, c, float64(-10), float64(-4))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194145
	d = float64(0)
	Fn13873(m, c, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194146
	Fn13873(m, c, float64(-10), float64(4))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194147
	Fn13873(m, c, float64(-6), float64(0))
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn6618(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o, p int32
	var d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194148
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83119808)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194149
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn13869(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194150
	Fn13873(m, c, float64(10), float64(-4))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194151
	d = float64(0)
	Fn13873(m, c, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194152
	Fn13873(m, c, float64(10), float64(4))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194153
	Fn13873(m, c, float64(6), float64(0))
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn6770(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	var n, o, p, q, r float64
	_ = i
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190859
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190860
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190861
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	n = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	p = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	q = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	r = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 819660148703232
	Fn13485(m, c, base.F64_add(l1, q), base.F64_add(l2, r))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_add(l2, p)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = n
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 48
	return c
}
func Fn6834(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, d, j, k, l, n, o, p, c, e, q, r, s int32
	var t, u, v int32
	var f float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	f = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_gt(f, float64(0)) == g {
		c = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 194247
	d = Fn12062(m, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194248
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194249
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+192))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194251
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+120))
	m.T0[s].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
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
a:
	return
}
func Fn6845(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, j, k, l, c, n, d, o, p, q, r, e int32
	var s, t, u int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 204495
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204496
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+184))
	c = m.T0[l].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204497
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn6846(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204498
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+192))
	e = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204499
	Fn7679(m, l0, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, b, i, c, j, k, l, d, n, e, o, g, p, q, r int32
	var s int32
	var t, u float64
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 878398121443330
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+228))
	d = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204519
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn6847(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204520
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204521
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == g {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 204522
	p = Fn12063(m, base.F64_mul(base.F64_sub(t, u), float64(0.5)))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return p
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
func Fn6870(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, d, h, i, j, k, c, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 201657
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201658
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+212))
	m.T0[j].(func(*base.Module, int32, int32))(m, l1, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201660
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+148))
	m.T0[o].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201661
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+216))
	m.T0[t].(func(*base.Module, int32))(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return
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
a:
	return
}
func Fn6897(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, f, c, i, d, j, k, l, e, n, o, p int32
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 812947114819585
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	i = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 193611
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if d == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if !(1 <= j) {
		*(*int32)(unsafe.Add(a, _consts[0])) = f
		k = 1
		*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(k)
		m.G0 = b + 48
		return l0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189281
	e = Fn22911(m, 82587408)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189282
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1610(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189283
	Fn22925(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
func Fn6995(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, d, q, g, r, h, e, f, s, t, u int32
	var i, j, k, v, w, x, y, z int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 872239138340865
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203085
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Fn3618(m, c, p+-1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203088
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = r << 3
	e = *(*int32)(unsafe.Add(a, uint32(g+h)+16))
	if uint32(e+-7665) < 168 {
		goto c
	}
	if uint32(e+-7835) < 4294965232 {
		goto c
	}
	if 1785 < uint32(e+-5855) {
		i = d
		j = g
		k = h
		goto d
	}
c:
	f = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	i = f
	j = u
	k = t << 3
d:
	v = *(*int32)(unsafe.Add(a, uint32(j+k)+124))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return w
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
func Fn7151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, p, c, q, r, s int32
	var t, u, v, d, w, x int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 204960
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204961
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+124))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != l2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204962
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+224))
	c = m.T0[p].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204964
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+128))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		d = 1
		goto d
	}
c:
	d = 0
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return d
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
func Fn7167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, p, d, q, g, r, h, e, f, s int32
	var i, t, u, v, w int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 878870567845891
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == j {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+228))
	d = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 204630
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	g = Fn6761(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 204632
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = Fn7142(m, e, h, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 204634
	if f == i {
		goto b
	}
	t = Fn12188(m, f, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return t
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
a:
	return 0
}
func Fn7168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, p, d, q, g, r, h, e, f, s int32
	var i, t, u, v, w int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 878904927584259
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == j {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+228))
	d = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 204638
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	g = Fn6757(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 204640
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = Fn7138(m, e, h, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 204642
	if f == i {
		goto b
	}
	t = Fn12188(m, f, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return t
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
a:
	return 0
}
func Fn7250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	var w float64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 201466
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201467
	c = Fn7317(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201469
	if c != 0 {
		goto b
	}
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
	return
b:
	w = Fn17892(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+56)) = w
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l8
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l9
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l7
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return
}
func Fn7320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, e, f, k, c, l, n, o int32
	var p, q float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 202819
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = Fn6611(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202821
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn6611(m, e, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202822
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 202823
	if f == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202824
	q = *(*float64)(unsafe.Add(a, uint32(f)+24))
	c = Fn22911(m, 83039216)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202825
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = float64(0)
		*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_sub(p, q)
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return c
	}
a:
	return 0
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
}
func Fn7465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, d, p, f, q, r, s int32
	var t, u, e, v, w, x, y, z int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 187454
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82828632)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187456
	d = Fn4163(m, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187457
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = 0
	if d == f {
		e = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if uint32(s+-5063) < 2 {
		e = d
		goto b
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
b:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn7467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, d, p, f, q, r, s int32
	var t, u, e, v, w, x, y, z int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 187458
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82828888)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187460
	d = Fn4163(m, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187461
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = 0
	if d == f {
		e = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if uint32(s+-5063) < 2 {
		e = d
		goto b
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
b:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn7510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, c, g, b, h, i, j, k, d, l, n, o, p, q, r, s int32
	var e, t, u, v, w, x, y int32
	f = l4
	c = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 210771
	if l1 == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210772
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210773
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = Fn9669(m, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		e = l3
		goto d
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	e = s
d:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return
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
	return
}
func Fn7511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, c, g, b, h, i, j, k, d, l, n, o, p, q, r, s int32
	var e, t, u, v, w, x, y int32
	f = l4
	c = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 210630
	if l1 == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210631
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210632
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = Fn9669(m, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		e = l3
		goto d
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	e = s
d:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return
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
	return
}
func Fn7516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, p, c, q, r, s int32
	var t, u, v, d, w, x int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 210977
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210978
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+124))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != l2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210979
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+224))
	c = m.T0[p].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210981
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+128))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		d = 1
		goto d
	}
c:
	d = 0
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return d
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
func Fn7529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, d, c, j, k, l, n, o, p, f, q, r, e int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 904876594823170
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == j {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d != k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210688
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = Fn7485(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = l
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 210684
	e = Fn22911(m, 82587408)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210685
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1610(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210686
	Fn22925(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210690
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn7486(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		f = o
		goto e
	}
a:
	return 0
}
func Fn7535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, d, c, j, k, l, n, o, p, f, q, r, e int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 905529429852162
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == j {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d != k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210840
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = Fn7485(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = l
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 210836
	e = Fn22911(m, 82587408)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210837
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1610(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210838
	Fn22925(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210842
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn7486(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		f = o
		goto e
	}
a:
	return 0
}
func Fn7553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, e, f, k, c, l, n, o int32
	var p, q float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 205544
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = Fn7478(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205546
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn6611(m, e, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205547
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 205548
	if f == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205549
	q = *(*float64)(unsafe.Add(a, uint32(f)+24))
	c = Fn22911(m, 83039216)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205550
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = float64(0)
		*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_sub(p, q)
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return c
	}
a:
	return 0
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
}
func Fn7764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, k, l, n, c, d, e, o, p, f, q, r, s, g int32
	var h, t, u, v, w int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 349133596524545
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81290
	l = Fn1709(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 1 {
		goto c
	}
	c = l2
	d = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81291
	e = Fn1702(m, l1, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81292
	Fn7763(m, l0, e, c, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81293
	f = c + 1
	q = Fn7765(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 2 {
		goto e
	}
	g = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81290
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = d + 1
	t = Fn1709(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h < t {
		c = g
		d = h
		goto d
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return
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
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81294
	Fn7763(m, l0, 0, f, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = c + 2
	goto f
}
func Fn7853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, d, b, h, i, j, c, k, l, n, o, p, q, r, s int32
	var t, u, v, e, w, x int32
	f = 0
	g = m.G0
	d = 32
	b = g - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l2 < f {
		e = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 124319
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124320
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	i = Fn12493(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124321
	c = Fn12494(m, l1, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124322
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124323
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= l2 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124324
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+104))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return e
c:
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
func Fn7871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, f, k, g, h, l, n, o, p, q, r, d, s, e int32
	var t, u, v, w, c, x, y int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l0 == l1 {
		c = f
		goto a
	}
	g = 0
	if l1 == g {
		c = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186935
	h = Fn1944(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186936
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	n = Fn1944(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if h != n {
		c = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186937
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-7441) < 4294967294 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186938
	e = l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if t != u {
		c = 0
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = base.B2i32(v == w)
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return c
e:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	d = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186938
	if d == 0 {
		goto e
	}
	e = d
	goto d
}
func Fn8298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, e, l, d, n, o, p, q, r int32
	var s, t int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 7553
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82861552)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7554
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if j&1 != 0 {
		goto b
	}
	Fn9366(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7555
	e = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn5498(m, c, l2, e, l3, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7556
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 82679552)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7557
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn4225(m, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[2]))
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		s = base.I32_div_s(c-r, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(c)+132)) = d
		t = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn8678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, e, c, i, j, k, l, n, o, p, q, r, d int32
	var s, t, u, v, w, x, y int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 59931
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59932
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn21022(m, l1, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59933
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(l+j<<3)+148))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59935
	if c == 0 {
		goto b
	}
	q = Fn21030(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59936
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+108))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return v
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
func Fn9084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, j, d, e, k, l, n, o, c, p, f, g, q, r int32
	var s, t int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80405
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80406
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	e = Fn21022(m, l2, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80408
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80410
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
	return 0
c:
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if base.B2i32(o&-2 == 1472) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80410
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	f = l1
e:
	g = 0
	q = Fn10278(m, f, e, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return q
d:
	c = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80410
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	f = c
	goto e
}
func Fn9108(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, e, l, n, o, p, q, r int32
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 65444
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82898128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 65445
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = *(*int32)(unsafe.Add(a, _consts[64]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = d | 1
	Fn9109(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, _consts[65]))
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 65446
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
func Fn9377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, d, o, e, p, f, q, r, s int32
	var t int32
	var g float64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 15884
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = Fn9372(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15885
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	g = Fn9373(m, l0, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15886
	Fn9374(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15887
	d = Fn22911(m, 83096920)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15888
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto b
	}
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
b:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15889
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn13342(m, d, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15890
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	r = Fn9376(m, l0, d, l1, c, g)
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
func Fn9537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, p, e, c, q, f, d, g, h, r int32
	var s, t, u int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 178220
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178221
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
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
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-7077) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178221
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	d = e
	g = l1
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178223
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if d == 0 {
		goto b
	}
	r = Fn1714(m, d, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
d:
	c = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178221
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	d = f
	g = c
	goto e
a:
	return 0
}
func Fn9754(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, k, b, l, e, n, o, p, f, q, r, s, t int32
	var u, c, d, g, h, i, v float64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135315
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = Fn13456(m, l4, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135316
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto d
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
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135318
	u = *(*float64)(unsafe.Add(a, uint32(e)+72))
	c = float64(12)
	d = base.F64_mul(l1, float64(0.8))
	if base.F64_ne(c, c) != 0 {
		h = c
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	i = d
e:
	v = Fn9756(m, l2, float64(1), base.F64_add(i, float64(1)))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = Fn13457(m, e, base.F64_mul(u, float64(0.5)), base.F64_neg(v))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135319
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn9757(m, b, l2, l3, l4, f, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135320
	Fn9757(m, b, l2, l3, f, l5, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return
c:
	i = h
	goto e
b:
	if base.F64_le(c, d) != 0 {
		goto f
	}
	g = d
g:
	h = g
	goto c
f:
	g = c
	goto g
}
func Fn9815(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, p int32
	var d, e, f float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135443
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = Fn12007(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135444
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
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135445
	Fn12013(m, c, float64(0), float64(10))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135446
	d = float64(20)
	e = base.F64_mul(l1, float64(0.5))
	Fn12016(m, c, float64(0), d, e, d, e, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135447
	f = float64(20)
	Fn12016(m, c, e, f, l1, f, l1, float64(10))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return c
}
func Fn9950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o, p int32
	var q, r float64
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 175850
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn9951(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175852
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 582728277819392
	j = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if c == j {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	q = *(*float64)(unsafe.Add(a, uint32(c)+16))
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175854
	l = Fn13583(m, c, float64(0), base.F64_mul(base.F64_sqrt(base.F64_mul(r, q)), float64(0.42)))
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 48
		return l
	}
a:
	return 0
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
}
func Fn10046(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var i, j, b, f, c, d, k, l, n, o, e, p, q, r int32
	var g, h, s float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	if base.F64_lt(l1, g) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185598
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	h = base.F64_sub(l1, g)
	s = *(*float64)(unsafe.Add(a, uint32(c)+24))
	if base.F64_gt(h, s) == 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = f
		m.G0 = b + 32
		return h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185599
	e = Fn22911(m, 82573472)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185600
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185601
	Fn22925(m, e)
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
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185602
	d = Fn22911(m, 82573472)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185604
	Fn22925(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn10110(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var i, j, b, f, c, d, k, l, n, o, e, p, q, r int32
	var g, h, s float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	if base.F64_lt(l1, g) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179746
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	h = base.F64_sub(l1, g)
	s = *(*float64)(unsafe.Add(a, uint32(c)+24))
	if base.F64_gt(h, s) == 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = f
		m.G0 = b + 32
		return h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179747
	e = Fn22911(m, 82573472)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179748
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179749
	Fn22925(m, e)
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
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179750
	d = Fn22911(m, 82573472)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179751
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179752
	Fn22925(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn10298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var c, t, u, v int32
	var w, x, y float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103310
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+128))
	w = m.T0[i].(func(*base.Module, int32, int32) float64)(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103311
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+132))
	x = m.T0[n].(func(*base.Module, int32, int32) float64)(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103312
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+136))
	y = m.T0[r].(func(*base.Module, int32, int32) float64)(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103313
	c = Fn22911(m, 83101624)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103314
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn13485(m, c, w, base.F64_add(x, y))
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn10453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, e, n, d, o, p, q, r int32
	var s, t, u int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 7417
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82951320)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7418
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if j&1 != 0 {
		goto b
	}
	Fn9366(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7419
	l = 0
	e = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn5500(m, c, l2, e, l, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7420
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 82646704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7421
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[2]))
		s = *(*int32)(unsafe.Add(a, _consts[3]))
		t = base.I32_div_s(c-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(c)+76)) = d
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn10461(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = b
	*(*int32)(unsafe.Add(a, _consts[68])) = b
	*(*int32)(unsafe.Add(a, _consts[69])) = b
	*(*int32)(unsafe.Add(a, _consts[70])) = b
	*(*int32)(unsafe.Add(a, _consts[71])) = b
	*(*int32)(unsafe.Add(a, _consts[72])) = b
	*(*int32)(unsafe.Add(a, _consts[73])) = b
	*(*int32)(unsafe.Add(a, _consts[74])) = b
	*(*int32)(unsafe.Add(a, _consts[75])) = b
	*(*int32)(unsafe.Add(a, _consts[76])) = b
	*(*int32)(unsafe.Add(a, _consts[77])) = b
	*(*int32)(unsafe.Add(a, _consts[78])) = b
	*(*int32)(unsafe.Add(a, _consts[79])) = b
	*(*int32)(unsafe.Add(a, _consts[80])) = b
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	*(*int32)(unsafe.Add(a, _consts[82])) = b
	*(*int32)(unsafe.Add(a, _consts[83])) = b
	*(*int32)(unsafe.Add(a, _consts[84])) = b
	*(*int32)(unsafe.Add(a, _consts[85])) = b
	*(*int32)(unsafe.Add(a, _consts[86])) = b
	*(*int32)(unsafe.Add(a, _consts[87])) = b
	*(*int32)(unsafe.Add(a, _consts[88])) = b
	*(*int32)(unsafe.Add(a, _consts[89])) = b
	*(*int32)(unsafe.Add(a, _consts[90])) = b
	*(*int32)(unsafe.Add(a, _consts[91])) = b
	Fn25600(m, 82960144, 25)
	a = m.M
	return
}
func Fn10525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w int32
	var e int64
	var x, y float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 823366705479684
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = Fn22911(m, 82963176)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191707
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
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
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+192))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	y = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = y
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return c
}
func Fn10531(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, i, b, j, c, g, k, h, l, n, o, p, q, d, r, s int32
	var t, u, v, w, e, x, y int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 43288975376385
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10080
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 3
	l = *(*int32)(unsafe.Add(a, uint32(g+k<<(uint(h)%32))+100))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10081
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(g+n<<(uint(h)%32))+116))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, p+-1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10082
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-1403) < 2 {
		e = d
		goto b
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return e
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
a:
	return 0
}
func Fn10690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, h, i, j, k, l, c, n, o, p, d, q, r int32
	var s int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1|l2 == e {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
c:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108257
	d = Fn22911(m, 82573472)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108258
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108259
	Fn22925(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108254
	c = Fn22911(m, 82573472)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108255
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108256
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
	return
}
func Fn10829(m *base.Module) {
	a := m.M
	var p, q, b, r, s, t, d, u, v, w, x, h, e, y, f, g int32
	var i, j, k, z, l, A, B, c, C, n, D, o, E, F, G, H int32
	var I int32
	_ = H
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 75696
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = Fn25510(m, 82575928)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = Fn22907(m, s, 2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	x = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = x - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if h < 1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (d + 15) & -4
	g = y
	i = h
c:
	j = 4
	k = g + j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	l = i + -1
	if l != 0 {
		f = f + j
		g = k
		i = l
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75697
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = Fn3469(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = A
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 75698
	c = Fn22911(m, 82755664)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75699
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = Fn22911(m, 82990504)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75700
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
		o = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(o)
		E = *(*int32)(unsafe.Add(a, _consts[2]))
		F = *(*int32)(unsafe.Add(a, _consts[3]))
		G = base.I32_div_s(c-F, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
		H = 0
		*(*int32)(unsafe.Add(a, _consts[95])) = c
		I = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, d, n, c, e, o, p, q, r, s int32
	var t, u, v, w, x, f, y, z int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75429
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75430
c:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if l&-2 == 1458 {
		c = l1
		goto d
	}
	d = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75430
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	c = d
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+28))
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75431
	t = Fn8460(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return f
a:
	return 0
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75432
	v = *(*int32)(unsafe.Add(a, _consts[96]))
	w = Fn8458(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
	goto f
}
func Fn11017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, p, e, c, q, f, d, g, h, r int32
	var s, t, u int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161840
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161841
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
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
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-6737) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161841
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	d = e
	g = l1
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161843
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if d == 0 {
		goto b
	}
	r = Fn1714(m, d, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
d:
	c = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161841
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	d = f
	g = c
	goto e
a:
	return 0
}
func Fn11027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, p, e, c, q, f, d, g, h, r int32
	var s, t, u int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 126375
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126376
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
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
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-5887) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126376
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	d = e
	g = l1
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126378
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if d == 0 {
		goto b
	}
	r = Fn1714(m, d, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
d:
	c = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126376
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	d = f
	g = c
	goto e
a:
	return 0
}
func Fn11311(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, h, b, i, j, d, c, k, l, n, o, p, e, q, r, s int32
	var t, u, f float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157184
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	t = Fn11309(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157186
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157188
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+116))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 1 <= o {
		goto c
	}
	f = float64(0)
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return base.F64_add(t, f)
a:
	return float64(0)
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157190
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	u = Fn11099(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = base.F64_add(u, float64(6))
	goto d
}
func Fn11535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, j, k, l, c, n, o, p, q, r, e int32
	var s, t, u, v, w int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128351
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l2 == d {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if uint32(j+-6735) < 2 {
		c = l2
		goto b
	}
	k = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128352
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		e = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if p&-2 == 3960 {
		e = l3
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128354
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c != 0 {
		goto d
	}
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
d:
	Fn11019(m, c, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128355
	u = Fn8460(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return u
}
func Fn11541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, j, k, l, c, n, o, p, q, r, e int32
	var s, t, u, v, w int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128366
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l2 == d {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if uint32(j+-6735) < 2 {
		c = l2
		goto b
	}
	k = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128367
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		e = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if p&-2 == 3960 {
		e = l3
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128369
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c != 0 {
		goto d
	}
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
d:
	Fn11020(m, c, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128370
	u = Fn8460(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return u
}
func Fn11747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, c, p, e, q, r, s int32
	var d, t, u, v int32
	_, _, _ = j, n, r
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186530
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, _consts[97]))
	j = Fn4162(m, l1, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186531
	l = *(*int32)(unsafe.Add(a, _consts[98]))
	n = Fn4162(m, l2, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186532
	c = Fn22911(m, 82661232)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186533
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3819(m, c, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186534
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	r = Fn3827(m, c, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186535
	d = Fn22911(m, 83027816)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186536
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn11744(m, d, c)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn11817(m *base.Module, l0 int32, l1 float64, l2 int32, l3 float64, l4 int32) {
	a := m.M
	var i, j, b, k, c, l, d, n, o, p, e, q, r, s, t, f int32
	var u, g, h, v, w int32
	var x float64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 162486
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn22911(m, 83030584)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_mul(l1, l3)
	d = 0
	n = *(*int32)(unsafe.Add(a, _consts[99]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	e = 2048
	q = base.I32_div_s(c-p, e)
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = base.I32_div_s(l0-s, e)
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l4 != 0 {
		goto b
	}
	g = l2
	h = 162490
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	x = Fn11811(m, c, g)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		*(*float64)(unsafe.Add(a, uint32(l0)+16)) = x
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162488
	f = Fn11777(m, l4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = f
	h = 162489
	goto c
}
func Fn11832(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, i, b, j, c, k, d, l, f, n, o, g, e, p, q, r int32
	var s float64
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 157021
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157022
	k = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 456134116769793
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if d == k {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157024
	if c == l {
		goto a
	}
	n = Fn10681(m, c, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157026
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == g {
		goto a
	}
	s = Fn11109(m, e, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 48
	return s
a:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
}
func Fn11842(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, k, f, g, l, n, c, d, o, e, p, h, q, r int32
	var s, t, u, v int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100301
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[100]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = g | 1
	Fn11837(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100303
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == n {
		goto b
	}
	d = Fn395(m, c, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100305
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn405(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100307
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	h = Fn1709(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100308
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100309
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if r == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s - h
e:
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
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + h
	goto e
}
func Fn11853(m *base.Module) {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, n, o, e, p, q, r int32
	var s, t int32
	_, _ = f, s
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 40885
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 83033440)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40886
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = *(*int32)(unsafe.Add(a, _consts[102]))
	Fn11860(m, c, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 40887
	d = Fn22911(m, 83033440)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40888
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn11860(m, d, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 40889
	e = Fn22911(m, 83033440)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40890
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn11860(m, e, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 0
		*(*int32)(unsafe.Add(a, _consts[107])) = e
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12024(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, d, l, n, o, e, f, p, g, q, h, r int32
	var s, t, u int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 408872296644611
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == i {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95199
	n = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if n&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95200
	e = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn12022(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95202
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if e == 0 {
		goto b
	}
	g = Fn18232(m, e, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95204
	if d == h {
		goto b
	}
	r = Fn17680(m, d, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn12033(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var n, o, b, p, d, q, r, s, g, t, e, u, v, w, h, x int32
	var y, z int32
	var c, f, i, j, k, l float64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 615138101035009
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == n {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	g = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143224
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	c = *(*float64)(unsafe.Add(a, uint32(g)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		l = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+152))
	h = m.T0[w].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143226
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(h)+16))
	if base.F64_ne(c, c) != 0 {
		j = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto c
	}
	k = f
f:
	l = k
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return l
a:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
d:
	k = j
	goto f
c:
	if base.F64_ge(c, f) != 0 {
		goto g
	}
	i = f
h:
	j = i
	goto d
g:
	i = c
	goto h
}
func Fn12369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, g, h, e, d, r, i, j, f, s, k int32
	var l, t int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110165911142401
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if l0 == n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25652
	c = Fn1702(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = c + -48
	if uint32(g) < 10 {
		e = g
		goto b
	}
	if 5 < uint32(c+-97) {
		goto e
	}
	e = c + -87
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25653
	d = Fn1702(m, l0, l1+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = d + -48
	if uint32(i) < 10 {
		f = i
		goto c
	}
	if 5 < uint32(d+-97) {
		goto f
	}
	f = d + -87
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	k = -1
	if k < f|e {
		goto g
	}
	l = k
h:
	return l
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
a:
	return 0
e:
	if uint32(c+-65) < 6 {
		goto i
	}
	h = -1
j:
	e = h
	goto b
i:
	h = c + -55
	goto j
f:
	if uint32(d+-65) < 6 {
		goto k
	}
	j = -1
l:
	f = j
	goto c
k:
	j = d + -55
	goto l
g:
	l = f | e<<4
	goto h
}
func Fn12391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, b, n, c, d, o, p, f, g, q, r, h, i, s, t int32
	var j, k, u, v int32
	e = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 110625472643074
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25758
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25759
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25760
		p = *(*int32)(unsafe.Add(a, uint32(d)+8))
		f = o - p
		g = f >> 31
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25761
		q = *(*int32)(unsafe.Add(a, uint32(c)+12))
		r = *(*int32)(unsafe.Add(a, uint32(d)+12))
		h = q - r
		i = h >> 31
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25763
		s = *(*int32)(unsafe.Add(a, uint32(d)+16))
		t = *(*int32)(unsafe.Add(a, uint32(c)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
		j = t - s
		k = j >> 31
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return (h^i-i)*587 + (f^g-g)*299 + (j^k-k)*114
	}
a:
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
	return 0
}
func Fn12464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, l, e, n, o, c, p, q, r, s, t int32
	var u, f, v, w int32
	var g float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 802175336841217
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == h {
		goto b
	}
	k = Fn1709(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186772
	e = Fn22911(m, 83101624)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186773
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	g = float64(10)
	Fn13485(m, e, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = e
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return f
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
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186774
	c = Fn12456(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186776
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
	goto d
}
func Fn12548(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var i, j, b, k, f, g, l, n, d, c, o, p, q, h, r, s int32
	var t, u int32
	var v, e float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49833
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[110]))
	if g&f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = g | 1
	Fn12547(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	if l0 == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49835
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == n {
		goto c
	}
	c = Fn5061(m, d, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49836
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49837
	p = Fn5018(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49838
	h = Fn5012(m, c, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49839
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	v = Fn21108(m, h, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = v
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return e
a:
	return float64(0)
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
func Fn12579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, n, o, p, c, q, f, r, d, s int32
	var e, t, u, v, w int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if base.B2i32(uint32(l+-6799) < 2) == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113407
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-6799) < 2 {
		f = l1
		goto d
	}
	c = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113408
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	f = c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113409
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	e = r
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = Fn12580(m, b, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return t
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113410
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113411
	e = s
	goto e
a:
	return 0
}
func Fn12819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, f, g, l, n, d, c, o, p, q, e, r, s int32
	var t, h, u, v int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185175
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[112]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = g | 1
	Fn12820(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185177
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == n {
		goto b
	}
	c = Fn15345(m, d, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185178
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185179
	p = Fn15346(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		h = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185180
	e = Fn15347(m, c, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185182
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	s = Fn1709(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = s
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return h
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
func Fn13052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o, p, q, r int32
	var s, t int32
	_, _ = f, l
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 175170
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 83081424)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175171
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83081680)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175172
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn12181(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175173
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 752366601109504
	Fn12995(m, c, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[2]))
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		s = base.I32_div_s(c-r, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
		t = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn13078(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var f, l, b, n, g, d, o, p, q, r, s, t, u, v int32
	var c, e, h, i, j, k float64
	f = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 48656
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l1 == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48657
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = Fn13074(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48658
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48659
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48660
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48661
	c = base.F64_div(base.F64_convert_i32_s(r), base.F64_convert_i32_s(q))
	s = Fn13075(m, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		k = c
		goto e
	}
	e = float64(0.2197265625)
	if base.F64_ne(c, c) != 0 {
		i = c
		goto d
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
	j = e
f:
	k = j
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return base.F64_mul(base.F64_convert_i32_s(p), k)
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
a:
	return float64(0)
d:
	j = i
	goto f
b:
	if base.F64_ge(c, e) != 0 {
		goto g
	}
	h = e
h:
	i = h
	goto d
g:
	h = c
	goto h
}
func Fn13094(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q, r int32
	var s int32
	_ = q
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137398
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82646704)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137399
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3419(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l4
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l3
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137400
	d = Fn22911(m, 83102656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137401
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137403
	if c != 0 {
		goto b
	}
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
	return
b:
	q = Fn3413(m, c, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return
}
func Fn13631(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, c, k, l, n, o, g, p, e, q, r, f int32
	var s, t, u int32
	var v, w float64
	_ = q
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 398542900297729
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto b
	}
	c = Fn3618(m, d, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92796
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if 4294967293 < uint32(o+-6267) {
		e = c
		goto c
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
	e = g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 137467
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	f = Fn22911(m, 83102656)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(e)+8))
	w = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = w
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = v
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 48
	return f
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
func Fn13953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, d, c, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if base.I32_popcnt(l3) != d {
		goto b
	}
	if uint32(base.I32_ctz(l3)+-1) < 4 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 143316
	c = Fn22911(m, 82573472)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143317
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143318
	Fn22925(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 143319
	k = Fn25510(m, 82492552)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	n = Fn23101(m, k, b+4, 2)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[2]))
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		s = base.I32_div_s(l0-r, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13963(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, g, b, h, i, j, k, l, n, c, d, f, o, p, q, r int32
	var s, t, u int32
	var v float64
	_ = l
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186864
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186865
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+208))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186866
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186868
	if d == 0 {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = Fn13840(m, d, v)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186869
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+120))
	m.T0[r].(func(*base.Module, int32, int32))(m, l1, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn14119(m *base.Module, l0 int32) float64 {
	a := m.M
	var f, h, b, i, c, j, k, l, d, n, e, o, g, p, q int32
	var r float64
	_ = k
	f = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 685335046520833
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 684707981295617
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if c == f {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	l = *(*int32)(unsafe.Add(a, _consts[114]))
	if j != l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159568
	d = Fn14166(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159569
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	g = d + 8
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	r = *(*float64)(unsafe.Add(a, uint32(g)))
	m.G0 = b + 48
	return r
a:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159570
	e = Fn14166(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159571
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	g = e + 32
	goto d
b:
	return float64(0)
}
func Fn14141(m *base.Module) {
	a := m.M
	var p, q, b, r, s, t, d, u, v, w, x, h, e, y, f, g int32
	var i, j, k, z, l, A, B, c, C, n, D, o, E, F, G, H int32
	var I int32
	_ = H
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 76033
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = Fn25510(m, 82575928)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = Fn22907(m, s, 2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	x = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = x - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if h < 1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (d + 15) & -4
	g = y
	i = h
c:
	j = 4
	k = g + j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	l = i + -1
	if l != 0 {
		f = f + j
		g = k
		i = l
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76034
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = Fn3469(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = A
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 76035
	c = Fn22911(m, 82755664)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76036
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = Fn22911(m, 83133264)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76037
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
		o = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(o)
		E = *(*int32)(unsafe.Add(a, _consts[2]))
		F = *(*int32)(unsafe.Add(a, _consts[3]))
		G = base.I32_div_s(c-F, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
		H = 0
		*(*int32)(unsafe.Add(a, _consts[118])) = c
		I = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121796
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = Fn22911(m, 82673568)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4057(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121798
	n = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if n&1 != 0 {
		goto b
	}
	Fn10057(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[120]))
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(p)
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return
a:
	return
}
func Fn14722(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, h, b, i, f, c, j, d, k, e, l, n, o, p int32
	var q, r float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 565273530728449
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == g {
		goto a
	}
	c = Fn14749(m, f, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131614
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131615
	if c < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k <= c {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32((d+19)&-8+c<<3)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131616
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131617
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if !(l <= c) {
		r = *(*float64)(unsafe.Add(a, uint32((e+19)&-8+c<<3)))
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return base.F64_add(q, r)
	}
c:
	Fn22930(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
}
func Fn14753(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, h, b, i, f, c, j, d, k, e, l, n, o, p int32
	var q, r float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 565239170990081
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == g {
		goto a
	}
	c = Fn14748(m, f, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131606
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131607
	if c < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k <= c {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32((d+19)&-8+c<<3)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131608
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131609
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if !(l <= c) {
		r = *(*float64)(unsafe.Add(a, uint32((e+19)&-8+c<<3)))
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return base.F64_add(q, r)
	}
c:
	Fn22930(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
}
func Fn14755(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, h, b, i, f, c, j, d, k, e, l, n, o, p int32
	var q, r float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 565200516284417
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == g {
		goto a
	}
	c = Fn14740(m, f, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131597
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131598
	if c < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k <= c {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32((d+19)&-8+c<<3)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131599
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131600
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if !(l <= c) {
		r = *(*float64)(unsafe.Add(a, uint32((e+19)&-8+c<<3)))
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return base.F64_add(q, r)
	}
c:
	Fn22930(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
}
func Fn14922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64) {
	a := m.M
	var g, h, b, d, c, i, j, k, l, e, n, o, p, q, r, s int32
	var t, f, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if l2 == g {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 154986
	c = Fn22911(m, 83039216)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154987
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154988
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154989
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+192))
	e = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154990
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+148))
	m.T0[r].(func(*base.Module, int32, int32))(m, l2, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = t
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return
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
	return
}
func Fn15435(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, e, j, f, c, k, l, d, n, o, p, q, r int32
	var s, t, u, v int32
	_, _, _ = g, p, r
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 22140
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	e = Fn1568(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22141
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22142
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22143
	d = Fn1572(m, c, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22144
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22145
	p = Fn1586(m, d, 32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22146
	r = Fn1572(m, d, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 22147
	t = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return t
}
func Fn15585(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, k, l, n, c, e, o, p, q, r, d, s int32
	var t, f, u, v, w, x, y int32
	_, _ = p, v
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 114435
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn15574(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114436
	l = Fn5636(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114437
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn1902(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114439
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto b
	}
	p = Fn4344(m, c, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114441
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	s = Fn15578(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = Fn1902(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114443
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == 0 {
		goto b
	}
	v = Fn4344(m, d, f)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto c
	}
a:
	return
e:
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(r)
	goto c
}
func Fn15666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, b, i, j, d, k, c, l, n, g, o, e, p, q, r int32
	var s, t int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51365
	d = Fn15638(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == -1 {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51366
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51367
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= d {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
	g = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return g
e:
	Fn22930(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51368
	e = Fn22911(m, 82591976)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51369
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51370
	Fn22925(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn15667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, b, j, g, e, k, l, f, n, o, p, q, r, s, h int32
	var t, u, v, c, w int32
	d = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51372
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	e = Fn391(m, g, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51374
	f = Fn3618(m, e, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51375
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-1) < 2 {
		c = f
		goto a
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = r
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return c
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 51376
	h = Fn15666(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if h == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51377
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	u = Fn15655(m, h, l2)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		c = u
		goto a
	}
b:
	return 0
}
func Fn15823(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var h, o, b, p, e, q, r, s, d, t, i, g, u, v, j, w int32
	var x int32
	var c, f, k, l, n, y float64
	h = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 687843307421698
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	d = m.T0[s].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		goto e
	}
	j = d
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return j
c:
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160152
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = Fn22911(m, 83101624)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160153
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == 0 {
		goto c
	}
	c = *(*float64)(unsafe.Add(a, uint32(d)+8))
	f = base.F64_mul(base.F64_convert_i32_s(i), float64(8))
	if base.F64_ne(c, c) != 0 {
		l = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto b
	}
	n = f
g:
	y = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160154
	Fn13485(m, g, n, y)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = g
	goto f
d:
	n = l
	goto g
b:
	if base.F64_ge(c, f) != 0 {
		goto h
	}
	k = f
i:
	l = k
	goto d
h:
	k = c
	goto i
}
func Fn15934(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, l, b, n, c, o, p, q, d, r, i, f, j, e, s, k int32
	var g, t, u int32
	h = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 685768838217730
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == h {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+72))
	d = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159669
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i < 1 {
		g = 0
		goto c
	}
	f = (d + 15) & -4
	j = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159670
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159671
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if l0 == s {
		g = e
		goto c
	}
	k = j + -1
	if k != 0 {
		f = f + 4
		j = k
		goto d
	}
	g = 0
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return g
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
b:
	return 0
}
func Fn15976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, g, b, h, c, i, j, k, l, n, o, d, p, q, r, s int32
	var t, f, u, v int32
	_, _ = k, n
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 134672
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134673
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134674
	k = Fn1586(m, c, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134675
	n = Fn1586(m, c, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134676
	d = Fn1573(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 134677
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134678
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = Fn1952(m, l1, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134679
	s = Fn2169(m, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = base.B2i32(s != 0)
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return f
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
func Fn16155(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64) {
	a := m.M
	var g, h, b, i, e, j, k, l, f, n, o, p, q, r int32
	var c, d float64
	_, _ = k, o
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = base.F64_add(l1, float64(-6))
	if base.F64_gt(c, l2) == g {
		goto b
	}
	if base.F64_lt(c, l3) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188976
	e = Fn1980(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188978
	if l0 == 0 {
		goto c
	}
	k = Fn4344(m, l0, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	d = base.F64_add(l1, float64(6))
	if base.F64_gt(d, l2) == 0 {
		goto d
	}
	if base.F64_lt(d, l3) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188979
	f = Fn1980(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188981
	if l0 == 0 {
		goto c
	}
	o = Fn4344(m, l0, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return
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
a:
	return
}
func Fn16263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, e, n, o, p, q int32
	var r, s, t, u, v, w float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 725432861196290
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+152))
	d = m.T0[k].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168904
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn22911(m, 83101624)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168905
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(d)+8))
	s = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168906
	t = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	u = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	v = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	w = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	Fn13485(m, e, base.F64_add(base.F64_add(r, t), u), base.F64_add(base.F64_add(s, v), w))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return e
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
func Fn16276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, g, b, h, d, i, c, j, k, l, e, n, o, p, q, r int32
	var s, t int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l3 != 0 {
		c = l3
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179155
	d = Fn16284(m, l0, l4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	c = d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179156
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179157
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+192))
	e = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179158
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179159
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+148))
	m.T0[q].(func(*base.Module, int32, int32))(m, l2, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn16602(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, i, b, j, c, k, g, h, d, l, n, o, e, p, q, r int32
	var s, t, u, v int32
	_ = q
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 247729418665986
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + g
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h + g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 57680
	d = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57681
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57682
	o = *(*int32)(unsafe.Add(a, _consts[122]))
	e = Fn1572(m, d, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57684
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57685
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
func Fn16690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, f, k, l, c, n, g, o, p, d, q, r int32
	var s, t, u, v int32
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 60441
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 60442
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[123]))
	f = Fn15668(m, l1, j, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[124]))
	c = l
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 60443
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	n = *(*int32)(unsafe.Add(a, _consts[125]))
	g = Fn15668(m, l1, n, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[124]))
	d = p
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 60444
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	q = Fn1709(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 60445
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = Fn1709(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s + q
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
func Fn16919(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, e, n, o, p, q, r int32
	var s, t int32
	var u, v float64
	_ = o
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188154
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	u = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	v = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188155
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188156
	d = Fn1982(m, c, v)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188158
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[126]))
	e = Fn1572(m, d, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188160
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	o = Fn1982(m, e, u)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188161
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = Fn1573(m, c)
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
func Fn16968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, d, k, l, n, c, f, o, p, q, r, s int32
	var t, g, u, v int32
	var w float64
	_ = k
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 642295179247617
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149548
	d = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[127]))
	n = *(*int32)(unsafe.Add(a, _consts[128]))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if base.B2i32(d == l)|base.B2i32(d == n) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149550
	if c == 0 {
		goto a
	}
	f = Fn16975(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149551
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	w = Fn16974(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149553
	if f == 0 {
		goto a
	}
	q = Fn15501(m, f, base.F64_neg(w))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = q
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return g
a:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149555
	if c == 0 {
		goto a
	}
	s = Fn16975(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		g = s
		goto d
	}
b:
	return 0
}
func Fn17014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, b, n, c, h, d, e, o, p, i, q, f, r, j, s int32
	var t, u, v int32
	var k int64
	g = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 585962388193285
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == g {
		goto b
	}
	o = Fn17715(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136432
	if d == 0 {
		goto b
	}
	i = Fn16580(m, d, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136434
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if e == 0 {
		goto b
	}
	f = Fn18000(m, e, d, h, 0, c, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = b + 32
	k = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = k
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136436
	if f == 0 {
		goto b
	}
	s = Fn16958(m, f, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 48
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
func Fn17037(m *base.Module, l0 int32) float64 {
	a := m.M
	var h, i, b, j, k, d, l, f, e, n, c, o, p, q, r, g int32
	var s, t int32
	var u, v float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 641620869382146
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	d = Fn17039(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149391
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == 0 {
		goto b
	}
	e = Fn16958(m, d, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149393
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+200))
	u = m.T0[q].(func(*base.Module, int32) float64)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149394
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if e == g {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	v = *(*float64)(unsafe.Add(a, uint32(e)+16))
	m.G0 = b + 32
	return base.F64_add(base.F64_add(u, v), float64(10))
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
func Fn17144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, e, k, c, l, n, o, f, p, q, r int32
	var s, t int32
	var u float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148838
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = Fn17141(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148840
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	e = Fn16958(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148842
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+140))
	f = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148843
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if e == 0 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148845
	if f == 0 {
		goto b
	}
	q = Fn15501(m, f, base.F64_neg(u))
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
func Fn17169(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, j, d, k, f, e, l, n, c, o, p, q, r int32
	var s, t, u, v int32
	var w float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 640486998016002
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	d = Fn17163(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149127
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == 0 {
		goto b
	}
	e = Fn16958(m, d, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149128
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	c = Fn17166(m, l0, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149129
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if e == 0 {
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149131
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+108))
	s = m.T0[r].(func(*base.Module, int32, float64) int32)(m, c, w)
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
func Fn17522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, l, n, e, o, p, q int32
	var c, f, g, r float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 187182
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = Fn22911(m, 83101624)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = float64(13)
	if base.F64_ne(c, c) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187183
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = Fn17520(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187184
	g = Fn17520(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187185
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto e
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
	goto d
b:
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187186
	r = *(*float64)(unsafe.Add(a, uint32(e)+24))
	Fn13485(m, d, base.F64_add(base.F64_add(c, c), base.F64_add(f, f)), base.F64_add(base.F64_add(base.F64_add(base.F64_add(g, g), float64(58)), r), float64(1)))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return d
}
func Fn17561(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, h, k, e, f, c, g, l, n, d, o, p int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if k == i {
		goto c
	}
	d = 89443544
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	m.G0 = b + 32
	return o
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104546
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if f != g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104547
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != f {
		d = 89443532
		goto a
	}
f:
	d = 89443540
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104548
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != g {
		goto f
	}
	d = 89443536
	goto a
d:
	return 0
}
func Fn17620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, e, f, d, n, o, p, g, q, h, r, i int32
	var s, t, u, v int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 821700258168835
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == j {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191319
	if d == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+152))
	g = m.T0[p].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191321
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if f == 0 {
		goto a
	}
	h = Fn18206(m, f, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191323
	if e == i {
		goto a
	}
	s = Fn18206(m, e, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
a:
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
	return 0
}
func Fn17725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, h, c, n, o, d, e, p, q, r, s, f, t int32
	var u, v, w int32
	var i, x, g float64
	j = 0
	i = float64(0)
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 43940
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	h = 43947
	c = Fn17676(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		f = h
		g = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43942
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == o {
		goto c
	}
	e = Fn5061(m, d, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43944
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	q = Fn5022(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		f = h
		g = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43945
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	x = Fn1983(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = 43946
	g = x
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	t = Fn17726(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return t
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
func Fn17822(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, i, b, j, c, k, l, n, d, o, e, p, q, r, f, s int32
	var h, t, u int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 670530294251522
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+156))
	d = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156121
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156122
	p = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if p&1 != 0 {
		goto c
	}
	Fn17617(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(a, _consts[132]))
	if d != r {
		goto d
	}
	h = e
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return h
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156123
	f = Fn22911(m, 83280968)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	h = f
	goto e
}
func Fn17920(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, i, b, j, k, c, l, n, o, d, p, q, r int32
	var s, e, f, g float64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177081
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	s = Fn17505(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177082
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 0 {
		g = float64(0)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177083
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+152))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177084
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(d)+16))
	if base.F64_gt(e, float64(15)) != 0 {
		goto d
	}
	f = float64(0)
e:
	g = f
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return base.F64_add(base.F64_add(s, float64(0)), g)
a:
	return float64(0)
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
	f = base.F64_add(e, float64(-15))
	goto e
}
func Fn18117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, d, n, o, p, q, r, e, s int32
	var f, t, u, v int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 305788786573313
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 == g {
		goto b
	}
	c = l1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71198
	j = *(*int32)(unsafe.Add(a, _consts[133]))
	k = Fn1952(m, c, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71201
	n = *(*int32)(unsafe.Add(a, _consts[133]))
	o = Fn2169(m, d, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71203
	q = Fn1709(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = Fn1706(m, d, 0, q+-1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71200
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		d = e
		goto e
	}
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
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71199
	f = Fn1703(m, c, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71197
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f != 0 {
		c = f
		goto c
	}
	goto b
a:
	return 0
}
func Fn18189(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, d, g, e, n, o, h, p, i, f, q, r, c int32
	var s, t int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == j {
		goto d
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46230
	if l1 == g {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 0 {
		goto e
	}
	c = -1
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return c
a:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46232
	if l1 == h {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto f
	}
	c = 1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46231
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = Fn2006(m, d, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = n
		goto b
	}
c:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46234
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	q = Fn2167(m, f, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	c = q
	goto b
}
func Fn18460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32, l9 float64, l10 float64) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p int32
	var q float64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179448
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l2 == d {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	if base.F64_ne(q, float64(0)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179449
	c = Fn22911(m, 82573472)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179450
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179451
	Fn22925(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*float64)(unsafe.Add(a, uint32(l0)+56)) = l9
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+64)) = l10
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l8
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l4
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return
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
	return
}
func Fn18484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, c, e, d, f, g, k, l, n, o, p, q, r int32
	var s int32
	var t, u float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 820716710658050
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191089
	d = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191090
	u = *(*float64)(unsafe.Add(a, uint32(d)+16))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l2 == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191091
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	g = Fn13603(m, l2, base.F64_neg(t), base.F64_neg(u))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191093
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return p
a:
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
}
func Fn18644(m *base.Module, l0 float64) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, k, c, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110710
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if h&1 != 0 {
		goto b
	}
	Fn4157(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110711
	d = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = Fn25510(m, 82571160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn22907(m, j, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110712
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	n = Fn1980(m, base.F64_div(l0, float64(72)))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110713
	t = *(*int32)(unsafe.Add(a, _consts[136]))
	u = Fn2193(m, d, t, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return u
	}
a:
	return 0
}
func Fn18710(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 int32) {
	a := m.M
	var u, v, b, w, e, x, y, f, z, A, g, B, o, C, D, E int32
	var l, n int64
	var F, h, i, G, H, I, J, c, p, K, j, k, L, N, O, P float64
	var d, q, r, Q, s, R, t float64
	_ = u
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 189647
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	e = Fn22911(m, 83326320)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189649
	y = m.G0
	f = y - 16
	m.G0 = f
	l = int64(uint64(base.I64_reinterpret_f64(l3))>>32) & 2147483647
	if 1072243195 < uint64(l) {
		goto e
	}
	if uint64(l) < 1045430272 {
		c = l3
		goto a
	}
	F = Fn25647(m, l3, float64(0), 0)
	a = m.M
	c = F
a:
	m.G0 = f + 16
	p = *(*float64)(unsafe.Add(a, uint32(e)+8))
	A = m.G0
	g = A - 16
	m.G0 = g
	n = int64(uint64(base.I64_reinterpret_f64(l3))>>32) & 2147483647
	if 1072243195 < uint64(n) {
		goto f
	}
	if uint64(n) < 1044816030 {
		d = float64(1)
		goto b
	}
	K = Fn25648(m, l3, float64(0))
	a = m.M
	d = K
b:
	m.G0 = g + 16
	q = base.F64_add(base.F64_mul(l2, c), base.F64_mul(p, d))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = q
	r = base.F64_sub(base.F64_mul(c, p), base.F64_mul(l2, d))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189650
	if l4 == 0 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l4)+8))
	s = base.F64_add(q, Q)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = s
	R = *(*float64)(unsafe.Add(a, uint32(l4)+16))
	t = base.F64_add(r, R)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189651
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if l0 == o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189652
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	Fn13873(m, l0, s, t)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 32
		return
	}
c:
	return
e:
	if 2146435071 < uint64(l) {
		goto g
	}
	z = Fn25643(m, l3, f)
	a = m.M
	h = *(*float64)(unsafe.Add(a, uint32(f)+8))
	i = *(*float64)(unsafe.Add(a, uint32(f)))
	switch z & 3 {
	default:
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	}
	G = Fn25647(m, i, h, 1)
	a = m.M
	c = G
	goto a
g:
	c = base.F64_sub(l3, l3)
	goto a
j:
	J = Fn25648(m, i, h)
	a = m.M
	c = base.F64_neg(J)
	goto a
i:
	I = Fn25647(m, i, h, 1)
	a = m.M
	c = base.F64_neg(I)
	goto a
h:
	H = Fn25648(m, i, h)
	a = m.M
	c = H
	goto a
f:
	if 2146435071 < uint64(n) {
		goto k
	}
	B = Fn25643(m, l3, g)
	a = m.M
	j = *(*float64)(unsafe.Add(a, uint32(g)+8))
	k = *(*float64)(unsafe.Add(a, uint32(g)))
	switch B & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	L = Fn25648(m, k, j)
	a = m.M
	d = L
	goto b
k:
	d = base.F64_sub(l3, l3)
	goto b
n:
	P = Fn25647(m, k, j, 1)
	a = m.M
	d = P
	goto b
m:
	O = Fn25648(m, k, j)
	a = m.M
	d = base.F64_neg(O)
	goto b
l:
	N = Fn25647(m, k, j, 1)
	a = m.M
	d = base.F64_neg(N)
	goto b
d:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18747(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, f, o, p, g, q, r, s, t, u int32
	var v, w, h, d, i, e float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188760
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = Fn22911(m, 83325280)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188761
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn22911(m, 83102656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 != 0 {
		goto c
	}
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188763
	v = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = w
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = v
	g = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188765
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = base.F64_add(base.F64_add(l2, float64(-1.5707963267948966)), float64(1.5707963267948966))
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	d = base.F64_div(base.F64_mul(h, float64(180)), float64(3.141592653589793))
	if base.F64_lt(base.F64_abs(base.F64_neg(d)), float64(0.05)) == g {
		goto d
	}
	e = float64(0)
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = e
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return c
d:
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(90), d)), float64(0.05)) != 0 {
		e = float64(1.5707963267948966)
		goto a
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(180), d)), float64(0.05)) != 0 {
		e = float64(3.141592653589793)
		goto a
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(270), d)), float64(0.05)) != 0 {
		e = float64(4.71238898038469)
		goto a
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(360), d)), float64(0.05)) != 0 {
		goto e
	}
	i = h
f:
	e = i
	goto a
e:
	i = float64(0)
	goto f
}
func Fn18774(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p int32
	var q, r float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188812
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83331792)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4634626229029306368
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188813
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83102656)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188814
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188815
	q = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = r
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = q
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_add(l2, float64(-1.5707963267948966))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return c
}
func Fn18870(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, k, b, l, c, d, e, n, o, p, q, f, h, i, r, j int32
	var s, t, u, v int32
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 744442386448387
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == g {
		goto b
	}
	e = Fn17649(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 173330
	o = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if o&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173331
	q = 0
	f = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if c == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173333
	h = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if f == 0 {
		goto b
	}
	i = Fn18001(m, f, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173335
	if e == j {
		goto b
	}
	s = Fn17680(m, e, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn18879(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, k, b, l, c, d, e, n, o, p, q, f, h, i, r, j int32
	var s, t, u, v int32
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 744876178145283
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == g {
		goto b
	}
	e = Fn17649(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 173431
	o = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if o&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173432
	q = 0
	f = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if c == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173434
	h = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if f == 0 {
		goto b
	}
	i = Fn18001(m, f, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173436
	if e == j {
		goto b
	}
	s = Fn17680(m, e, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn18887(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, k, b, l, c, d, e, n, o, p, q, f, h, i, r, j int32
	var s, t, u, v int32
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 743570508087299
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == g {
		goto b
	}
	e = Fn17649(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 173127
	o = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if o&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173128
	q = 0
	f = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if c == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173130
	h = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if f == 0 {
		goto b
	}
	i = Fn18001(m, f, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173132
	if e == j {
		goto b
	}
	s = Fn17680(m, e, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn18977(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, d, n, o, p, e, q, f, g, h, r, i int32
	var s, t, u, v int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 741002117644291
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == j {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 172529
	o = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if o&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172530
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = 0
	f = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if e == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172532
	g = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if f == 0 {
		goto b
	}
	h = Fn18001(m, f, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172534
	if d == i {
		goto b
	}
	s = Fn17680(m, d, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn18995(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, d, n, o, p, e, q, f, g, h, r, i int32
	var s, t, u, v int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 740147419152387
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == j {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 172330
	o = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if o&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172331
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = 0
	f = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if e == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172333
	g = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if f == 0 {
		goto b
	}
	h = Fn18001(m, f, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172335
	if d == i {
		goto b
	}
	s = Fn17680(m, d, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn19040(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, d, n, o, p, e, q, f, g, h, r, i int32
	var s, t, u, v int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 739245476020227
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == j {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 172120
	o = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if o&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172121
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = 0
	f = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if e == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172123
	g = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if f == 0 {
		goto b
	}
	h = Fn18001(m, f, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172125
	if d == i {
		goto b
	}
	s = Fn17680(m, d, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn19080(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, d, l, n, o, e, f, p, g, q, h, r int32
	var s, t, u int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 736183164338179
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == i {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 171407
	n = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if n&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 171409
	e = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn18411(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 171411
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if e == 0 {
		goto b
	}
	g = Fn18232(m, e, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 171413
	if d == h {
		goto b
	}
	r = Fn17680(m, d, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn19100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, d, n, o, e, p, q, f, r int32
	var s int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 741496038883329
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = *(*int32)(unsafe.Add(a, _consts[144]))
	if j != l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172644
	d = Fn22911(m, 83101624)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172645
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn13485(m, d, float64(8), float64(80))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = d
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172646
	e = Fn22911(m, 83101624)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172647
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn13485(m, e, float64(80), float64(8))
	a = m.M
	q = m.ExcPending
	if q == 0 {
		f = e
		goto d
	}
a:
	return 0
}
func Fn19199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, b, i, e, f, j, c, k, l, n, o, p, q, d, r int32
	var s, t, u, v int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9940
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[145]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = f | 1
	Fn19198(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9941
	c = Fn4163(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9942
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		d = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-1) < 2 {
		d = c
		goto b
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
b:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return
a:
	return
}
func Fn19379(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, l, c, n, g, h, o, p, d, q, r, s, t, u int32
	var e, v, w, x, y, i, f, z, A int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80947248627713
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == j {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = c
	h = n
d:
	o = Fn19317(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o <= h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18849
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = Fn19318(m, d, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18850
	t = Fn1936(m, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18852
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = Fn19318(m, e, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 160 {
		goto c
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = y + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18847
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f != 0 {
		g = f
		h = i
		goto d
	}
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
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return
a:
	return
}
func Fn19483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, j, b, k, e, c, l, n, d, o, p, q, r, g, s, h int32
	var t, i, u, v int32
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47072841564162
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == f {
		goto a
	}
	c = Fn3585(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10961
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10962
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != 0 {
		goto e
	}
	i = 1
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return i
a:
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
	return 0
c:
	i = 0
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10963
	d = Fn4134(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10965
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if 4294967293 < uint32(r+-4387) {
		h = d
		goto g
	}
	g = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	h = g
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if t != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn19513(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, f, g, k, l, n, c, o, p, q, r, d, s int32
	var t, e, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 19228
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[146]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = g | 1
	Fn19510(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19229
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19230
	l = Fn1709(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 1 {
		e = 0
		goto b
	}
	c = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19231
	o = Fn1702(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 32 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19232
	q = Fn1702(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 9 {
		e = c
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19230
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	d = c + 1
	s = Fn1709(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d < s {
		c = d
		goto e
	}
	e = d
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return e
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
func Fn19698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, c, p, e, q, r, s int32
	var t, u, d, v, w, x, y, z int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15030
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn22911(m, 82687176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15031
	c = Fn4163(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15032
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if uint32(s+-1) < 2 {
		d = c
		goto b
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
b:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
a:
	return
}
func Fn19889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, n, c, o, p, q, r, d, s, e int32
	var f, t, u, v, w, x, y, z int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13686
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l4 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13687
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+100))
	c = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l4, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13690
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-1775) < 2 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13691
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	u = Fn19589(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13692
	w = Fn19986(m, u)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return w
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
func Fn20483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, p, e, c, q, f, d, g, h, r int32
	var s, t, u int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161173
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161174
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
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
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-6723) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161174
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	d = e
	g = l1
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161176
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if d == 0 {
		goto b
	}
	r = Fn20521(m, d, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
d:
	c = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161174
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	d = f
	g = c
	goto e
a:
	return 0
}
func Fn20629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, b, n, c, f, d, o, g, h, p, i, q, j, r, k int32
	var s, t, u, v int32
	e = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 441466803453956
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 102788
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	d = Fn12457(m, f, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 102789
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	h = Fn20605(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 102790
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn13355(m, g, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 102792
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	r = 0
	k = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if d == r {
		goto b
	}
	s = Fn12499(m, d, i, k, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn20868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
	a := m.M
	var f, g, b, h, d, i, j, k, l, c, n, e, o, p, q, r int32
	var s, t, u int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176225
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn12025(m, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176226
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176227
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+192))
	c = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176228
	e = Fn13825(m, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176230
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+120))
	m.T0[r].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn20871(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, l, d, n, e, o, p, q, r int32
	var s, t int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176248
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 83039216)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176249
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176250
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176251
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+192))
	d = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176253
	if d == e {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+120))
	m.T0[q].(func(*base.Module, int32, int32))(m, d, l4)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return
	}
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
func Fn20973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, c, o, f, p, g, d, q, r, s int32
	var t, u, v, e, w, x int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190553
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l1 == h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190554
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+104))
	c = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190555
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	f = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p == f {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190556
	g = 0
	d = Fn3618(m, c, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190557
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = g
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-1) < 2 {
		e = d
		goto b
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return e
c:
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
func Fn20976(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 818470442762240
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[148]))
	g = Fn398(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190566
	i = *(*int32)(unsafe.Add(a, _consts[150]))
	j = Fn398(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190567
	l = *(*int32)(unsafe.Add(a, _consts[152]))
	n = Fn398(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190568
	p = *(*int32)(unsafe.Add(a, _consts[154]))
	q = Fn398(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190569
	s = *(*int32)(unsafe.Add(a, _consts[156]))
	t = Fn398(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190570
	v = *(*int32)(unsafe.Add(a, _consts[158]))
	w = Fn398(m, v)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, _consts[159])) = w
		y = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn20995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, j, k, l, n, c, o, p, q, r, s int32
	var e, t, u int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, _consts[160]))
	if d == i {
		goto c
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = *(*int32)(unsafe.Add(a, _consts[161]))
	if d != k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88874
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88875
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	l = Fn15346(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
e:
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 88879
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88880
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	r = Fn15595(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88876
	c = Fn22911(m, 82587408)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88877
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88878
	Fn22925(m, c)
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
func Fn21016(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n, o, p, e, q, r int32
	var s, t, u, v int32
	_ = o
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44692
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82646704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44693
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3419(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44694
	d = Fn22911(m, 83347544)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44695
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn19194(m, d, l0, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44697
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
	return 0
b:
	o = Fn3413(m, c, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44698
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn22911(m, 83434128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.I32_div_s(e-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return e
}
func Fn21119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, e, f, n, o, d, p, q, r, s int32
	var t, c, u int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105552
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = Fn4163(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[114]))
	if j != l {
		goto c
	}
	c = l0
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return c
c:
	e = *(*int32)(unsafe.Add(a, _consts[162]))
	if l0 == e {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[164]))
	if l0 == f {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, _consts[163]))
	if l0 == n {
		c = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[165]))
	if l0 == o {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105553
	d = Fn22911(m, 82587408)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105554
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105555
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
	return 0
d:
	t = *(*int32)(unsafe.Add(a, _consts[163]))
	c = t
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[165]))
	c = s
	goto b
}
func Fn21243(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, b, k, d, e, l, n, g, c, o, h, p, q, r, i int32
	var s, t, u, v, w, x int32
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 695484054241282
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == f {
		goto b
	}
	e = Fn21244(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161932
	n = 0
	g = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if e == n {
		goto b
	}
	c = Fn17681(m, e, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161934
	if c == h {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+144))
	i = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161935
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	t = *(*int32)(unsafe.Add(a, _consts[167]))
	u = Fn1736(m, t, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn21310(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, q, b, g, r, h, f, c, s, i, d, t, u, v, w, j int32
	var x, k, y, l, n, z, A, o, p, B int32
	e = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 535084205604866
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l1 == e {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r < 1 {
		o = e
		p = g
		goto c
	}
	h = 0
	f = h
	c = h
d:
	if c == 0 {
		i = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = s + f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124585
	d = Fn3618(m, l1, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124587
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-6247) {
		k = d
		goto f
	}
	j = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if j == 0 {
		goto a
	}
	k = j
f:
	y = *(*int32)(unsafe.Add(a, uint32(k)+36))
	l = y + i
	n = c + 1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n < z {
		f = l
		c = n
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = l
	p = A
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return o
a:
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn21418(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, k, d, l, n, c, o, e, f, p, q, g, r, s int32
	var t, u, v int32
	var h int64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 405474977513473
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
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
b:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 94408
	Fn21621(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94409
	c = Fn22911(m, 83460344)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4812096201845374976
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
		e = 0
		f = *(*int32)(unsafe.Add(a, _consts[168]))
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		q = *(*int32)(unsafe.Add(a, _consts[3]))
		g = 2048
		r = base.I32_div_s(c-q, g)
		*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
		s = *(*int32)(unsafe.Add(a, _consts[2]))
		t = *(*int32)(unsafe.Add(a, _consts[3]))
		u = base.I32_div_s(l0-t, g)
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21629(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 817242082115584
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[169]))
	g = Fn21396(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190280
	i = *(*int32)(unsafe.Add(a, _consts[171]))
	j = Fn21396(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190281
	l = *(*int32)(unsafe.Add(a, _consts[173]))
	n = Fn21396(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[174])) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190282
	p = *(*int32)(unsafe.Add(a, _consts[175]))
	q = Fn21396(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[176])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190283
	s = *(*int32)(unsafe.Add(a, _consts[177]))
	t = Fn21396(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190284
	v = *(*int32)(unsafe.Add(a, _consts[179]))
	w = Fn21396(m, v)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, _consts[180])) = w
		y = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn21670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, e, b, l, n, c, f, o, g, h, p, q, r, i, s int32
	var t, d, u, v, w int32
	_ = j
	j = 0
	k = m.G0
	e = 32
	b = k - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l1 == e {
		goto d
	}
	if 189 < uint32(l1+-9985) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90254
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90255
	f = l1 + -9984
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o <= f {
		goto f
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c+f)+12)))
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 90256
	h = Fn22907(m, 82491528, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(g)
	d = h
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return d
f:
	Fn22930(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 90258
	i = Fn22907(m, 82491528, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 32
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(t)
	d = i
	goto c
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 90257
	q = Fn22907(m, 82491528, 0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = q
		goto c
	}
a:
	return 0
}
func Fn22142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, b, h, f, i, j, d, k, l, c, n, o, p, q, r int32
	var s, t, u float32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 203606
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203608
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = Fn22004(m, b, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 203609
	d = Fn22911(m, 83483616)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203610
	t = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*float32)(unsafe.Add(a, uint32(l0)+24))
	Fn22143(m, d, s, t, u, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203611
	c = Fn22911(m, 83491128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203612
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn22249(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203613
	Fn22244(m, c, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 13
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return c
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
	return 0
}
func Fn22188(m *base.Module) {
	a := m.M
	var g, h, b, i, e, j, f, k, c, l, n, d, o, p, q, r int32
	_, _ = g, q
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 200600
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = Fn22911(m, 83489552)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 200601
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = *(*int32)(unsafe.Add(a, _consts[182]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[182])) = f | 1
	Fn22188(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[183])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 200602
	c = Fn22911(m, 82645600)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 200603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3393(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[184])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 200604
	d = Fn22911(m, 82645600)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 200605
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3393(m, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = 0
		*(*int32)(unsafe.Add(a, _consts[185])) = d
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn22243(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var g, h, b, i, e, f, j, k, c, l, d, n, o, p, q, r int32
	var s, t int32
	var u float32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 203421
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[186]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[186])) = f | 1
	Fn22240(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203422
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203423
	if l0 < 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= l0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l0<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203425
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
	return float32(0)
e:
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+100))
	u = m.T0[r].(func(*base.Module, int32, int32) float32)(m, d, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return u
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
func Fn22286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, g, h, i, j, b, k, l, n, c, o, p, d, q, r, e int32
	var s, t, u, v, w int32
	_ = i
	f = l2
	g = l3
	h = l4
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 206833
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(l)
	n = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(n)
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206834
	c = Fn22911(m, 83493472)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206835
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn22287(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = c
c:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206836
	d = Fn22911(m, 83493472)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206837
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn22288(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		goto c
	}
a:
	return
}
func Fn22459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, k, c, l, n, o, d, p, q, r int32
	var s int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 198691
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[188]))
	if f&e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = f | 1
	Fn22516(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198692
	if l0 == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198696
	c = Fn22911(m, 83485816)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198697
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return c
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198693
	d = Fn22911(m, 83492960)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198694
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = *(*int32)(unsafe.Add(a, _consts[189]))
	Fn1605(m, d, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198695
	Fn22925(m, d)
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
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, h, e, f, g, p, i, j, c, q, d, k, r int32
	var s, t, u int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = h
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194955
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	g = Fn1846(m, f, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 92 {
		c = i
		goto d
	}
	j = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	c = j
d:
	if g == l1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c < q {
		e = c
		goto c
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if g != l1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194957
	if d == 0 {
		goto a
	}
	k = c + -1
g:
	r = Fn1854(m, d, h, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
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
b:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194959
	if d == 0 {
		goto a
	}
	k = c
	goto g
}
func Fn22818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, e, j, k, l, c, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 207124
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l1 == f {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = 0
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = base.I32_div_s(l1-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207126
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+100))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(l1-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = d
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return q
a:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn22924(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, c, p, q, r, d int32
	var s, t, u int32
	var v, w, x, y int64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	v = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	h = Fn25285(m, base.I32_wrap_i64(v))
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	i = Fn25563(m, w, 2, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	k = Fn25285(m, base.I32_wrap_i64(x))
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	l = Fn25563(m, y, 0, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185979
	d = Fn22911(m, 82571424)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185980
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185981
	Fn22925(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185982
	c = Fn22911(m, 82571424)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185983
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185984
	Fn22925(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn22929(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, g, e, h, c, d, p, f, i, j, k, q, l, r int32
	var s int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	e = 1
	h = n
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 15141
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15142
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15143
	if c < 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p <= c {
		goto b
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32((d+13)&-2+c<<1))))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 15144
	if uint32(f) < 92 {
		goto e
	}
	i = -34
f:
	if 33 < uint32(f) {
		goto g
	}
	j = -32
h:
	k = f + j
	q = base.I32_div_s(k, int32(2))
	l = q*e + h
	if k&-2147483647 == 1 {
		e = e * 46
		h = l
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return l
b:
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = -33
	goto f
g:
	j = i
	goto h
c:
	return 0
}
func Fn23319(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	var B int64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 36247
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 6)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = (d + 15) & -4
	k = *(*int32)(unsafe.Add(a, _consts[190]))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	r = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36248
	B = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	s = Fn2076(m, B)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[2]))
		w = *(*int32)(unsafe.Add(a, _consts[3]))
		x = base.I32_div_s(d-w, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
		y = *(*int32)(unsafe.Add(a, _consts[192]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn23323(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, i, j, d, k, b, l, n, e, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	_ = f
	f = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 144581484085248
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	i = Fn25510(m, 82571160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = Fn22907(m, i, 10)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = (d + 15) & -4
		l = *(*int32)(unsafe.Add(a, _consts[193]))
		*(*int32)(unsafe.Add(a, uint32(b))) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		e = 0
		o = *(*int32)(unsafe.Add(a, _consts[2]))
		p = *(*int32)(unsafe.Add(a, _consts[3]))
		q = base.I32_div_s(d-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
		r = *(*int32)(unsafe.Add(a, _consts[194]))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
		t = *(*int32)(unsafe.Add(a, _consts[195]))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
		u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
		v = *(*int32)(unsafe.Add(a, _consts[196]))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
		w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
		x = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		y = *(*int32)(unsafe.Add(a, _consts[197]))
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
		m.G0 = c + 16
		return d
	}
a:
	return 0
}
func Fn23350(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	var B int64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 33676
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 6)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = (d + 15) & -4
	k = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	r = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	t = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33677
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	B = int64(*(*int32)(unsafe.Add(a, uint32(l0)+24)))
	u = Fn2076(m, B)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[2]))
		y = *(*int32)(unsafe.Add(a, _consts[3]))
		z = base.I32_div_s(d-y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
		A = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn23616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, c, d, l, n, o, e, p, f, q, r, g, h int32
	var s, t, u int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 36659
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[201]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[201])) = d | 1
	Fn23481(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36660
	n = *(*int32)(unsafe.Add(a, _consts[202]))
	Fn23484(m, n, l2, 0, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36661
	if l2 == 0 {
		goto c
	}
	e = 1
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36662
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	f = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36663
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	q = Fn24206(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		g = e
		goto e
	}
d:
	g = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36664
	if g != 0 {
		goto f
	}
	h = 89435048
g:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return s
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
f:
	h = 89435044
	goto g
}
func Fn23646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, c, d, k, l, e, n, o, f, p, q, g, r int32
	var s, t, u int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 37238
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[201]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[201])) = d | 1
	Fn23481(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37239
	l = *(*int32)(unsafe.Add(a, _consts[203]))
	e = 1
	Fn23484(m, l, l2, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37240
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37241
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o <= 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37242
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	p = Fn23917(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 37243
	if p != 0 {
		goto e
	}
	g = 89435048
f:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return r
a:
	return 0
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
e:
	g = 89435044
	goto f
}
func Fn23671(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, g, d, e, h, c, n, o, p, f, q, i, r, j int32
	var s int32
	var t int64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 36419
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if l1 == k {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = t + base.I64_extend_i32_s(d)
	if d < 1 {
		j = g
		goto d
	}
	e = (l1 + 15) & -4
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36420
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if p&-2 == 738 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36422
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	Fn3599(m, f, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
b:
	i = h + -1
	if i != 0 {
		e = e + 4
		h = i
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = r
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return
a:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn23952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, d, n, o, p, q, r int32
	var s int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34925
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = *(*int32)(unsafe.Add(a, _consts[204]))
	Fn23933(m, h, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34926
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34927
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34928
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34929
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l <= 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34930
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn23934(m, d, c, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34931
	o = Fn1573(m, c)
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
c:
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
func Fn24117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, b, l, e, g, n, o, p, c, q, h, r, s, t, u int32
	var i, v, j, w, f, x, y int32
	d = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 144388210556930
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 144177757159424
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	g = Fn24119(m, l1, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33620
	if e == o {
		goto c
	}
	c = Fn4067(m, e, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33621
	if c == h {
		f = d
		goto b
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967293 < uint32(u+-2651) {
		j = c
		goto d
	}
	i = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == 0 {
		f = r
		goto b
	}
	j = i
d:
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	f = w
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 48
	return f
a:
	return 0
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
}
func Fn24148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, e, k, c, l, n, o, p, q, d, r int32
	var s, t, u, v, w int32
	_ = s
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39857
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = int32(*(*uint8)(unsafe.Add(a, _consts[205])))
	if i&1 != 0 {
		goto c
	}
	Fn24110(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39858
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39859
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k <= e {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39861
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if 4294967293 < uint32(o+-2531) {
		d = c
		goto b
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
b:
	Fn24109(m, l1, d, l2, 0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		u = *(*int32)(unsafe.Add(a, _consts[206]))
		m.G0 = b + 32
		return u
	}
a:
	return 0
e:
	Fn22930(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
func Fn24151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, e, k, c, l, n, o, p, q, d, r int32
	var s, t, u, v, w int32
	_ = s
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39862
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = int32(*(*uint8)(unsafe.Add(a, _consts[205])))
	if i&1 != 0 {
		goto c
	}
	Fn24110(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39863
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39864
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k <= e {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39866
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if 4294967293 < uint32(o+-2531) {
		d = c
		goto b
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
b:
	Fn24109(m, l1, d, l2, l3)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		u = *(*int32)(unsafe.Add(a, _consts[206]))
		m.G0 = b + 32
		return u
	}
a:
	return 0
e:
	Fn22930(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
func Fn24167(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	var p, q, r, s int64
	_, _ = d, k
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 30438
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = Fn24168(m, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30439
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30440
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if c == 0 {
		goto b
	}
	p = int64(*(*int32)(unsafe.Add(a, uint32(l1)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30441
	q = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	Fn24161(m, p+q)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30442
	if l0 == 0 {
		goto b
	}
	r = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30443
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	Fn23673(m, l0, r)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30444
	s = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	Fn23669(m, l0, s<<3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 30446
	k = Fn3482(m, l1, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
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
}
func Fn24388(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, k, b, l, c, n, o, p, h, q, r, s, i, t, d, j int32
	var e, u, v, w, x, y, f, z, A int32
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 164261024235521
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = Fn1709(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o <= n {
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38246
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = Fn24221(m, h, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38247
	i = Fn24222(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38249
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = Fn1706(m, d, j, j+i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v + i
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if w == 0 {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38250
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	x = Fn24229(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return f
b:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn24661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, b, j, k, d, l, n, f, o, g, p, q, r, s, t int32
	var h, c, u, v int32
	e = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == e {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28681
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	l = Fn3965(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		c = 3
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 28682
	f = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 122982093553664
	g = Fn24652(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	if g&17 == q {
		c = f
		goto a
	}
	if g&12 != 0 {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28683
	s = Fn24652(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s&32 != 0 {
		goto d
	}
	h = 1
e:
	c = h
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 48
	return c
c:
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
	return 0
d:
	h = 2
	goto e
}
func Fn24739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, d, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119071
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn22907(m, h, 3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119072
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = Fn2054(m, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119073
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+112))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, c)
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
}
func Fn24809(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, e, k, c, l, n, f, o, p, g, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111617
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[207]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[207])) = e | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111618
	c = Fn24802(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111619
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto c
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111620
	f = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	o = Fn24810(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111621
	g = Fn24805(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111622
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	r = Fn24810(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111623
	t = Fn24811(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return o - (r + t)
}
func Fn25223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	v := m.M
	var c, a, i, j, k, l, f, g, n, d, o, h, e, b, p, q int32
	var r, s, t, u int32
	if l3 != 255 {
		c = 8
		a = 16711935
		i = int32(uint32(l2)>>(uint(c)%32)) & a * l3
		j = 8388736
		k = i + int32(uint32(i)>>(uint(c)%32))&a + j
		l = l2 & a * l3
		f = k&-16711936 | int32(uint32(l+int32(uint32(l)>>(uint(c)%32))&a+j)>>(uint(c)%32))&a
		g = int32(uint32(k)>>24) - l3 + 255
	} else {
		f = l2
		g = int32(uint32(l2) >> 24)
	}
	if l1 < 1 {
	} else {
		n = 16711935
		d = l0
		o = l1
		for {
			h = *(*int32)(unsafe.Add(v, uint32(d)))
			e = 8
			b = 16711935
			p = -1
			q = int32(uint32(h^p) >> 24)
			r = int32(uint32(h)>>(uint(e)%32))&b*g + q*(int32(uint32(f)>>8)&n)
			s = 8388736
			t = q*(f&n) + h&b*g
			*(*int32)(unsafe.Add(v, uint32(d))) = (r+int32(uint32(r)>>(uint(e)%32))&b+s)&-16711936 | int32(uint32(t+int32(uint32(t)>>(uint(e)%32))&b+s)>>(uint(e)%32))&b
			u = o + p
			if u != 0 {
				d = d + 4
				o = u
				continue
			}
			break
			break
		}
	}
	return
}
func Fn25523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, b, k, c, d, f, g, h, l, i int32
	j = m.G0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = j - 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	if e < 1 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		c = (l0 + 15) & -4
		d = k
		f = e
		for {
			g = 4
			h = d + g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
			l = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			i = f + -1
			if i != 0 {
				c = c + g
				d = h
				f = i
				continue
			}
			break
			break
		}
	}
	return l0
}
func Fn25593(m *base.Module, l0 int32) {
	a := m.M
	var af, i, l, ag, f, B, n, o, p, c, d, q, C, D, E, F int32
	var G, e, ah, r, b, s, H, t, u, I, v, J, K, j, L, N int32
	var O, P, Q, R, S, T, w, k, ai, U, aj, x, g, y, z, V int32
	var W, X, h, ak, al, am, an, Y, Z int32
	var A, aa, ab, ac, ad, ae int64
	_ = am
	af = m.G0
	i = af - 16
	m.G0 = i
	l = Fn84(m, 528, 4)
	a = m.M
	if l == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(512))<<5 | 4
	f = l + 16
e:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if B != 0 {
		goto f
	}
	X = f
	h = f
g:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = ak
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	al = *(*int32)(unsafe.Add(a, _consts[209]))
	am = Fn25587(m, al, 68767622, i)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto h
	}
	if h == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(h+-8)))
	Y = base.I32_wrap_i64(ae)
	Z = int32(1) << (uint(Y) % 32)
	Fn86(m, h-Z, int32(int64(Z)+int64(base.I32_wrap_i64(int64(uint64(ae)>>5)))), Y)
	a = m.M
i:
	m.G0 = i + 16
	return
d:
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[208])) = 48
	f = ag
	goto e
f:
	n = l0
	o = f
	p = B
	c = f
	d = 128
	q = 1
j:
	C = p & 65535
	if p&64512 != 55296 {
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if D&64512 != 56320 {
		goto c
	}
	E = 4
	F = C<<10&1047552 | D&1023 + 65536
k:
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	G = n + E
	if q == d {
		goto l
	}
	y = o + 4
	z = c
	V = d
m:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if W != 0 {
		n = G
		o = y
		p = W
		c = z
		d = V
		q = q + 1
		goto j
	}
	X = y
	h = z
	goto g
c:
	E = 2
	F = C
	goto k
l:
	e = d << 3
	if e != 0 {
		goto n
	}
	Fn88(m, c)
	a = m.M
	g = 0
a:
	y = g + d<<2
	z = g
	V = d << 1
	goto m
n:
	if c == 0 {
		ah = Fn83(m, e)
		a = m.M
		g = ah
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(c+-8)))
	r = base.I32_wrap_i64(A)
	b = int32(1) << (uint(r) % 32)
	s = int32(int64(b) + int64(e))
	H = s + 4
	if uint32(H) < uint32(s) {
		goto o
	}
	t = H
p:
	if uint32(b) < uint32(t) {
		goto q
	}
	u = b
r:
	I = c - b
	v = base.I32_wrap_i64(int64(uint64(A) >> 5))
	J = int32(int64(b) + int64(v))
	K = J + 4
	if uint32(b) < uint32(K) {
		goto s
	}
	j = b
t:
	if 32768 < uint32(j) {
		goto u
	}
	L = base.I32_clz(u + -1)
	if L == 0 {
		goto b
	}
	aa = 1
	N = 32
	ab = 65535
	if base.I32_wrap_i64(aa<<(uint(base.I64_extend_i32_u(N-base.I32_clz(j+-1))&ab)%64)) != base.I32_wrap_i64(aa<<(uint(base.I64_extend_i32_u(N-L)&ab)%64)) {
		goto b
	}
v:
	x = int32(int64(I) + int64(b))
w:
	*(*int64)(unsafe.Add(a, uint32(x+-8))) = A&31 | base.I64_extend_i32_u(e)<<5
	g = x
	goto a
o:
	t = -1
	goto p
q:
	u = t
	goto r
b:
	S = Fn84(m, s, r)
	a = m.M
	if S == 0 {
		goto x
	}
	T = int32(int64(S) + int64(b))
	if uint32(e) < uint32(v) {
		goto y
	}
	w = v
z:
	if w == 0 {
		goto A
	}
	k = 0
B:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+k))))
	*(*uint8)(unsafe.Add(a, uint32(T+k))) = uint8(ai)
	U = k + 1
	if uint32(U) < uint32(w) {
		k = U
		goto B
	}
A:
	Fn86(m, I, J, r)
	a = m.M
	x = T
	goto w
u:
	ac = 1
	O = 32
	P = 65539
	Q = 16
	R = -1
	ad = 65535
	if base.I32_wrap_i64(ac<<(uint(base.I64_extend_i32_u(O-base.I32_clz(int32(uint32(j+P)>>(uint(Q)%32))+R))&ad)%64)) == base.I32_wrap_i64(ac<<(uint(base.I64_extend_i32_u(O-base.I32_clz(int32(uint32(u+P)>>(uint(Q)%32))+R))&ad)%64)) {
		goto v
	}
	goto b
s:
	j = K
	goto t
x:
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[208])) = 48
	g = aj
	goto a
y:
	w = e
	goto z
h:
	return
}
