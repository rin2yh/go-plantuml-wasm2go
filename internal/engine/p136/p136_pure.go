package p136

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p135"
	"math"
	"unsafe"
)

func Fn281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, r, b, s, t, u, v, w, c, d, x, y, z, i, A, B int32
	var C, D, j, k, E, l, n, F, o, p, q, f, g, G, e, H int32
	var I, J int32
	h = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104318
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	if l1 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t-u == l2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104320
	v = Fn220(m, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104321
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104323
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+132))
	i = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if B == D {
		goto f
	}
	j = base.B2i32(i == C)
g:
	if j == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104324
	k = 89434444
	E = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if l&1 == E {
		f = k
		g = l
		goto c
	}
	e = k
d:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return H
b:
	Fn22909(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = g | 1
	Fn277(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = f
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104326
	p = 89434436
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if q&1 != 0 {
		e = p
		goto d
	}
	f = p
	g = q
	goto c
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104325
	n = 89434436
	F = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o&1 == F {
		f = n
		g = o
		goto c
	}
	e = n
	goto d
f:
	j = i
	goto g
}
func Fn428(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, e, q, r, h, s, t, u, i, j, f, c, d int32
	var v, w, x, y, z, g, k, A, l, B, C, D int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89354
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	e = Fn22911(m, 82501400)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89355
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn247(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89357
	if l1 == h {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i < 1 {
		goto c
	}
	j = i
	f = (l1 + 15) & -4
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89358
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89360
	if d == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if 4294967293 < uint32(x+-4531) {
		g = d
		goto f
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89361
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89363
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if g == 0 {
		goto b
	}
	Fn249(m, g, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = j + -1
	if l != 0 {
		j = l
		f = f + 4
		goto d
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89361
	if c == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89363
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	goto b
}
func Fn467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, l, n, o, p, c, q, r, s, t, u int32
	var d, v, w, f, x, y, z, A, B, C, D, E, F, G, g, H int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l5 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if 0 < l6 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115020
	e = 0
	if l2 == e {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if n&-2 == 5120 {
		c = l2
		goto b
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115021
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		d = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if s&-2 == 5120 {
		d = l3
		goto c
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115022
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	v = Fn24778(m, c, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = v
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return g
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 115026
	B = *(*int32)(unsafe.Add(a, uint32(l5)))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, uint32(D+B<<3)+128))
	F = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l5, l0, l1, l2, l3, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115023
	f = Fn22911(m, 82591976)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115024
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn1605(m, f, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115025
	Fn22925(m, f)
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
func Fn516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, b, n, f, o, p, q, g, r, c, s, h, i, t, j int32
	var u, d, v, w, x, e, y, z, A, B, C int32
	_, _ = k, y
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 111331
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = f | 1
	Fn503(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111332
	p = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if p&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111333
	g = Fn554(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111334
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111335
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111336
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn512(m, l0, g, s, l2, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111337
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn554(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111338
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111339
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	w = Fn512(m, l0, j, v, l2, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111340
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = Fn513(m, l0, l1, e, l3)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = 0
		B = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return A
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, c, s, f, g, t, u, h, d, v, i int32
	var w, x, y, z, A, e, j, B, C, D, E, F, G, k, H, I int32
	var l int64
	_ = t
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 476414952341508
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if q&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110925
	c = Fn527(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		k = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110926
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110927
	f = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	t = Fn445(m, g, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110928
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	d = Fn24990(m, l0, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110929
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = 0
	if d == i {
		e = i
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-5335) < 2 {
		e = d
		goto b
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110930
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	B = Fn452(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	k = e
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return k
a:
	return 0
e:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, c, s, f, g, t, u, h, d, v, i int32
	var w, x, y, z, A, e, j, B, C, D, E, F, G, k, H, I int32
	var l int64
	_ = t
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 476479376850948
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if q&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110940
	c = Fn527(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		k = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110941
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110942
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	t = Fn445(m, g, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110943
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	d = Fn24990(m, l0, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110944
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = 0
	if d == i {
		e = i
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-5335) < 2 {
		e = d
		goto b
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110945
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	B = Fn452(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	k = e
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return k
a:
	return 0
e:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, e, f, j, t, g, h, u, k, l, c int32
	var v, d, w, x, y, i, n, z, A int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 111087
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	r = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if r&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111088
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111089
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111091
	if l2 == j {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	g = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111093
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+28))
	k = t - u
	if k != 0 {
		i = k
		goto e
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111094
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == l {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111095
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = *(*int32)(unsafe.Add(a, uint32(d)+28))
	i = x - y
e:
	if i == 0 {
		goto b
	}
	n = i>>31 | 1
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return n
c:
	return 0
a:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = 0
	goto f
}
func Fn656(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, b, l, n, o, g, p, q, r, d, s, t, u, v, w int32
	var x, y, h, c, z, i, A, B, C, e, f, D, E int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 111502
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if n&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111503
	if l0 == 0 {
		goto a
	}
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111504
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(s+-4) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111506
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(v+t<<3)+16))
	if uint32(w+-5335) < 2 {
		h = l0
		goto e
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = x
e:
	c = Fn24801(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111507
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	i = 0
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111508
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == i {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111509
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l2
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return
b:
	return
a:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn793(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, p, b, q, r, j, s, t, u, v, w, x, e, y, z, c int32
	var A, B, k, f, g, C, d, D, E, F, G, H, I, h, J, K int32
	var l, n, L, N, o, O, P int32
	i = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 129042
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	s = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if s&j != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129043
	u = Fn543(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l0 == u {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129044
	w = Fn24836(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129045
	e = Fn24836(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129046
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+68))
	c = base.B2i32(z != 0)
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129047
	A = Fn24857(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 1 {
		o = c
		goto f
	}
	k = c
	f = 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129048
	g = Fn24821(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129050
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	d = Fn24729(m, g, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129052
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto h
	}
	h = 0
d:
	J = Fn793(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129047
	l = J + k
	n = f + 1
	L = Fn24857(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if n <= L {
		k = l
		f = n
		goto g
	}
	o = l
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return o
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if uint32(G+-5331) < 2 {
		h = d
		goto d
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = H
	goto d
}
func Fn948(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, p, h, q, r, s, t, f, u, d, v, w, x int32
	var i, y, j, z, k, A, g, B, C, D, e, E, F, G, H, I int32
	var J, c, K, L int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 144933
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	q = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if q&h != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 144934
	s = Fn24880(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 144935
	f = Fn24880(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 144936
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 144938
	d = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-5347) < 2 {
		j = d
		goto e
	}
	i = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	j = i
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+176)))
	if z != 0 {
		c = l0
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 144939
	k = Fn24880(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 144940
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	g = Fn24866(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 144942
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 144943
	C = Fn24810(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = Fn24729(m, g, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 144944
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto f
	}
	c = 0
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return c
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if uint32(H+-5333) < 2 {
		c = e
		goto b
	}
	I = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = I
	goto b
}
func Fn1790(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, d, f, b, g, h, i, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	_ = l
	e = l2
	d = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+j))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1439
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1440
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 12618613915648
	Fn1571(m, c, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1441
	u = Fn22907(m, 82491784, 32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = base.I32_div_s(l0-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1442
	A = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if A&1 != 0 {
		goto b
	}
	Fn2616(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = base.I32_div_s(l0-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 48
	return
a:
	return
}
func Fn2184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, w, b, j, k, l, x, y, n, e, o, c, d, z, A, p int32
	var B, q, C, r, D, E, f, F, G, H, I, s, t, g, u, v int32
	var J, h, K int32
	var L int64
	i = 0
	w = m.G0
	b = w - 208
	m.G0 = b
	j = -1
	k = i
	l = i
d:
	if j == 1 {
		c = k
		d = l
		goto e
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 184
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = y
	e = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	o = b + 12
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	c = x
	d = b + 188
e:
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 315
	if l1 != 0 {
		goto h
	}
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	I = int32(m.ExcTag)
	L = int64(m.ExcVals[0])
	m.ExcPending = 0
	if I == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	return 0
k:
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 319
	f = Fn22911(m, 82580296)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 320
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	Fn1610(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 321
	Fn22925(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 317
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l1
	q = Fn2516(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 318
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = q
	r = Fn2185(m, l0, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = r
	m.G0 = b + 208
	return r
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(A)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if uint32(c) < 3 {
		goto k
	}
	Fn95(m, p, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
i:
	s = int32(L)
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(s+4)))
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	u = b + 12
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if v == 0 {
		goto c
	}
	if u == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J == u {
		goto l
	}
	h = 0
m:
	if h != 0 {
		goto n
	}
	Fn95(m, g, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j = h
	k = t
	l = d
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h = v
	goto m
}
func Fn2322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, d, q, g, r, i, s, j, k, t, h int32
	var u, v, w, x, e, y, z, f, A, B, C int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if l1 == l {
		goto e
	}
	if l1 < 0 {
		goto f
	}
	c = int32(uint32(l1) >> 5)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p <= c {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33863
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33864
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q <= c {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+c<<2)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if -1 < r {
		k = g
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 33865
	i = Fn2362(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c < i {
		f = 0
		goto b
	}
	if i == c {
		goto i
	}
	j = g ^ -1
j:
	k = j
h:
	f = int32(uint32(k)>>(uint(l1&31)%32)) & 1
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return f
d:
	Fn22930(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33869
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33870
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y <= 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32((e+15)&-4)))
	f = z & 1
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 33866
	h = Fn22911(m, 82581424)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33867
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn1605(m, h, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33868
	Fn22925(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = int32(uint32(t) >> 31)
	goto b
a:
	return 0
i:
	j = 0 - g
	goto j
}
func Fn2446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, d, e, q, r, f, g, s, t, u, v, h, w int32
	var x, y, z, A, i, j, B, C, D, E, F, G, k, c, H, I int32
	var l int64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 156220845457412
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l1 == n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36374
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36375
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	q = Fn3990(m, d, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36376
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	s = Fn3990(m, f, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36377
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	u = Fn2452(m, b, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		c = 0
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h != -1 {
		i = h
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 36378
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+100))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = z
d:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if j != -1 {
		k = j
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 36379
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, uint32(D+B<<3)+100))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = F
e:
	c = base.B2i32(i == k)
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn2473(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, f, n, d, o, p, q, g, r, s, t, i, u int32
	var v, w, c, x, e, y, z, h, A, B, C int32
	_ = s
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if -1 < l0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3925
	f = Fn22911(m, 82573472)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3926
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	d = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3927
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3928
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	g = Fn1572(m, d, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3930
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	s = Fn1626(m, g, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3931
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn1573(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3932
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1605(m, f, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3934
	c = Fn22907(m, 82491528, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3935
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = Fn22911(m, 82599784)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3936
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	h = 0
	Fn2474(m, e, h, c, h, c, (c+15)&-4, z, h)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0
		B = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return e
	}
a:
	return 0
}
func Fn2718(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, n, b, o, d, p, f, q, g, c, h, i, r, s, t, u int32
	var v, j, w, x, y, k, l, z, A, B, C, D, E int32
	var F int64
	_, _, _, _, _ = r, u, x, z, B
	e = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160430
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160431
	d = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	F = Fn3693(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160433
	if d == 0 {
		goto b
	}
	f = Fn3996(m, d, F)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = base.I32_div_s(f, int32(60000))
	if -60000 < f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160434
	if l2 == 0 {
		goto b
	}
	c = 0 - g
	h = 45
	i = 160435
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	r = Fn1586(m, l2, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160438
	t = base.I32_div_u_s(c, int32(600))
	u = Fn1626(m, l2, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160439
	j = base.I32_div_u_s(c, int32(60))
	w = base.I32_rem_u_s(j, int32(10))
	x = Fn1626(m, l2, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160440
	k = c - j*60
	l = base.I32_div_u_s(k&255, int32(10))
	z = Fn1626(m, l2, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160441
	B = Fn1626(m, l2, (k-l*10)&255)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160436
	if l2 == 0 {
		goto b
	}
	c = g
	h = 43
	i = 160437
	goto d
}
func Fn2974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, s, g, d, h, i, t, j, e, k, u int32
	var f, v, l, w, x, y, z, A, c, B, C int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l1 == n {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if s&-2 == 3852 {
		goto e
	}
d:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53102
	if l0 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53103
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53105
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == 0 {
		goto b
	}
	i = Fn2923(m, d, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53107
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	k = Fn2970(m, e, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if k != 0 {
		c = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 53108
	f = Fn2967(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53110
	l = Fn2967(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53112
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if f == 0 {
		goto b
	}
	x = Fn2924(m, f, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return c
b:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 53113
	z = Fn2975(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = z
		goto c
	}
a:
	return 0
}
func Fn3060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, i, u, v, w, j, x, y, k, e, z, l, d int32
	var f, n, A, B, o, g, C, D, p, q, h, E, F, c, G, H int32
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if l0 == l1 {
		c = 1
		goto b
	}
	i = 0
	if l1 == i {
		c = i
		goto b
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = v + w<<3
	x = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if x&-2 != 3800 {
		c = u
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 50891
	y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if y&-2 != 3800 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50892
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	d = l1
	f = k
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50894
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if f == 0 {
		goto c
	}
	A = Fn2978(m, f, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50896
	if g == 0 {
		goto c
	}
	C = Fn3042(m, g, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50898
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == q {
		goto c
	}
	E = Fn3042(m, h, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		c = 1
		goto b
	}
d:
	c = 0
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50892
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if e == 0 {
		goto c
	}
	d = e
	f = l
	goto f
a:
	return 0
}
func Fn3434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, i, u, v, w, j, x, y, k, e, z, l, d int32
	var f, n, A, B, o, g, C, D, p, q, h, E, F, c, G, H int32
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if l1 == l0 {
		c = 1
		goto b
	}
	i = 0
	if l1 == i {
		c = i
		goto b
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = v + w<<3
	x = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(x+-7787) < 4294967294 {
		c = u
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 192926
	y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(y+-7787) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192927
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	d = l1
	f = k
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192929
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if f == 0 {
		goto c
	}
	A = Fn2978(m, f, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192931
	if g == 0 {
		goto c
	}
	C = Fn3042(m, g, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192933
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == q {
		goto c
	}
	E = Fn3042(m, h, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		c = 1
		goto b
	}
d:
	c = 0
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192927
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if e == 0 {
		goto c
	}
	d = e
	f = l
	goto f
a:
	return 0
}
func Fn3581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, g, n, o, p, d, h, q, r, s, t int32
	var e, u, v, w, f, x, y, z, A int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l1 < i {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13341
	if l0 == 0 {
		goto b
	}
	c = Fn4123(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13342
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13343
	g = Fn4134(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13344
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn4135(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13345
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		h = 0
		q = *(*int32)(unsafe.Add(a, _consts[4]))
		r = *(*int32)(unsafe.Add(a, _consts[5]))
		s = base.I32_div_s(d-r, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(h)
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
		t = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return g
	}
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13349
	f = Fn22911(m, 82571680)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13350
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn1610(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13351
	Fn22925(m, f)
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13346
	e = Fn22911(m, 82587408)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13347
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn1610(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13348
	Fn22925(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3835(m *base.Module, l0 int32) {
	a := m.M
	var n, o, b, i, c, g, d, e, p, j, q, f, r, k, s, t int32
	var u, v, l, h, w, x, y, z, A int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c < n {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121448
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121449
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121450
	e = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121451
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p <= c {
		goto c
	}
	j = e + c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if q == 0 {
		l = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121452
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121453
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if r <= c {
		goto c
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32((f+15)&-4+c<<2))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121454
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s <= c {
		goto c
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(j+12))) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u + -1
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = v
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
	m.G0 = b + 32
	return
c:
	Fn22930(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 121455
	h = Fn22911(m, 82587408)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121456
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn1610(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121457
	Fn22925(m, h)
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
func Fn4069(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, l, b, n, c, o, g, e, h, i, d, j, p, q, r, s int32
	var t, k, u, v, w, x, y, z, A, B, C, D, E int32
	f = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3708
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l1 == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3709
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3710
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = o & (g + -1)
	if e < 0 {
		goto a
	}
	if g <= e {
		goto a
	}
	h = (c+15)&-4 + e<<2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == l1 {
		goto e
	}
	d = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3711
c:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22930(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A + -1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3713
	Fn4070(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3712
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= e {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	goto d
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	goto d
g:
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if j != l1 {
		d = j
		goto f
	}
	goto h
b:
	return
}
func Fn4151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, i, u, v, w, j, x, y, k, e, z, l, d int32
	var f, n, A, B, o, g, C, D, p, q, h, E, F, c, G, H int32
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if l1 == l0 {
		c = 1
		goto b
	}
	i = 0
	if l1 == i {
		c = i
		goto b
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = v + w<<3
	x = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(x+-1823) < 4294967294 {
		c = u
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 16361
	y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(y+-1823) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16362
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	d = l1
	f = k
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16364
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if f == 0 {
		goto c
	}
	A = Fn1714(m, f, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16366
	if g == 0 {
		goto c
	}
	C = Fn1714(m, g, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16368
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == q {
		goto c
	}
	E = Fn1714(m, h, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		c = 1
		goto b
	}
d:
	c = 0
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16362
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if e == 0 {
		goto c
	}
	d = e
	f = l
	goto f
a:
	return 0
}
func Fn4817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, p, q, r, s, t, c, u, e, v int32
	var f, w, d, h, x, y, z, A, B, C, D, E, g, F int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l2 == i {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if base.B2i32(uint32(o+-1) < 2) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9266
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-1) < 2 {
		c = l2
		goto f
	}
	s = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9267
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	e = l1
g:
	if u <= e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9268
	if c == 0 {
		goto b
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9269
	f = Fn1730(m, c, v, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9271
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	h = f + 1
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+116))
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, h, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A <= -1 {
		e = h
		goto g
	}
	g = f
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return g
d:
	g = -1
	goto e
b:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9272
	C = Fn4670(m, l0, l1, l2, l3)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		g = C
		goto e
	}
a:
	return 0
}
func Fn4818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, s, t, u, v, w, d, g, h int32
	var i, x, c, y, e, z, A, B, C, D, j, E, F, G, f, H int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l3 == k {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(uint32(q+-1) < 2) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9273
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(t+r<<3)+16))
	if uint32(u+-1) < 2 {
		d = l3
		goto f
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
f:
	if l2 < l1 {
		goto d
	}
	g = 0
	if g < l1 {
		goto g
	}
	h = g
h:
	i = l2
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9274
	if d == 0 {
		goto e
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9275
	c = Fn1731(m, d, x, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c < h {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9277
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+116))
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, c+1, l3, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C <= -1 {
		goto j
	}
	f = c
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return f
d:
	f = -1
	goto b
e:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9278
	E = Fn4671(m, l0, l1, l2, l3, l4)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		f = E
		goto b
	}
a:
	return 0
g:
	h = l1
	goto h
j:
	j = -1
	if l1 < c {
		i = c + j
		goto i
	}
	f = j
	goto b
}
func Fn4956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, b, q, r, i, s, t, u, v, w, d, j, e, f, c int32
	var x, y, z, A, k, B, g, C, D, E, l, F, n, G, H, h int32
	var I, J int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == o {
		h = -1
		goto c
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4075
	if l3 == i {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4076
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	t = Fn4957(m, l3, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4077
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn4958(m, l3, v, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4078
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j < 1 {
		goto d
	}
	e = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4081
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	c = Fn3618(m, f, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4084
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-971) < 154 {
		g = c
		goto f
	}
	k = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	g = k
f:
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+116))
	l = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, l1, l2, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 0 <= l {
		h = l
		goto c
	}
	n = e + 1
	if j != n {
		e = n
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4079
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn4958(m, l3, G, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = -1
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return h
b:
	Fn22909(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn5036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, c, e, o, f, p, q, r, s, t int32
	var u, v, w, x, y, z, A, d, B, C, D, E, F, G, g, H int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 38943
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l3 == h {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if l1 == k {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+45)))
	if l == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if l1 == n {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38944
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38946
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = 3
	p = *(*int32)(unsafe.Add(a, uint32(e+o<<(uint(f)%32))+104))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38947
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(e+q<<(uint(f)%32))+104))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l2, l1+-1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38948
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+104))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, c, s, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38950
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+116))
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l1, l2, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return g
c:
	g = -1
	goto f
b:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn5056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, o, b, p, q, r, s, t, u, d, i, e, f, c, v, w int32
	var x, y, j, z, g, A, B, C, k, D, l, E, F, n, G, H int32
	h = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9304
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if l3 == h {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9305
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	r = Fn4900(m, l3, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9306
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn4898(m, l3, t, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9307
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i < 1 {
		goto c
	}
	e = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9310
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	c = Fn3618(m, f, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9313
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-971) < 154 {
		g = c
		goto e
	}
	j = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	g = j
e:
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+116))
	k = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, l1, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 <= k {
		n = k
		goto f
	}
	l = e + 1
	if i != l {
		e = l
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9308
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn4898(m, l3, E, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = -1
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return n
b:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn5083(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, b, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, f, E, g, h, F, G, c, H, I, J, K int32
	var i, L, j, N, O, d, P, Q int32
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9093
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l0 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9094
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	n = Fn1944(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn25522(m, 82713416)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if n == p {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9095
	r = Fn1944(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn25522(m, 82715744)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if r == t {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9097
	v = Fn1944(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn25522(m, 82713928)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn5242(m, l0, base.B2i32(v == x))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9101
	c = Fn22911(m, 82733112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9103
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if 4294967293 < uint32(K+-1023) {
		j = l0
		goto f
	}
	i = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9104
	N = int32(*(*uint16)(unsafe.Add(a, uint32(j)+28)))
	Fn5082(m, c, N)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		d = c
		goto c
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9099
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if 4294967293 < uint32(D+-1031) {
		g = l0
		goto g
	}
	f = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	g = f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9100
	h = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	F = Fn5242(m, h, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
	goto c
}
func Fn5504(m *base.Module) {
	a := m.M
	var e, g, b, h, i, j, f, k, l, d, n, o, p, q, r, s int32
	var c, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 105018
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if i&1 != 0 {
		goto b
	}
	Fn5900(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105019
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	k = Fn25510(m, 82764592)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = Fn22907(m, k, 12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.I32_div_s(d-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(o)
	c = (d + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	t = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	v = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	w = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	x = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	y = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	z = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	A = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	B = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	C = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	D = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	E = Fn3856(m, f, d)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		*(*int32)(unsafe.Add(a, _consts[28])) = E
		G = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = G
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn5507(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, d, k, l, e, f, c, v, n, w, o, p, g int32
	var x, y, z, h, i, q, A, j, B, C, D, E, F, G, H, r int32
	var I, J int32
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 412845141393409
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	d = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == s {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if k+-1 < 0 {
		goto d
	}
	l = k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96128
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = l + -1
	c = Fn3618(m, e, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96129
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	o = w << 3
	p = *(*int32)(unsafe.Add(a, uint32(n+o)+16))
	if uint32(p+-5319) < 4294966954 {
		goto f
	}
	if 337 < uint32(p+-4979) {
		h = c
		i = n
		q = o
		goto g
	}
f:
	g = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	h = g
	i = z
	q = y << 3
g:
	A = *(*int32)(unsafe.Add(a, uint32(i+q)+16))
	if 4294967293 < uint32(A+-4979) {
		goto h
	}
c:
	if 1 <= f {
		l = f
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 96124
	j = Fn22911(m, 82587408)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96125
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn1610(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96126
	Fn22925(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96130
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(i+E<<3)+16))
	if 4294967293 < uint32(F+-4979) {
		r = h
		goto i
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = G
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return r
a:
	return 0
}
func Fn5579(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, o, g, p, c, q, r, s, e, t, u int32
	var v, w, i, x, h, y, f, z, A, B, C, D, E, F, G int32
	_, _ = j, B
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96744
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	d = Fn22911(m, 82646704)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96745
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96746
	g = Fn5519(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96748
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	c = Fn3477(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96749
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96750
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(r < s) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96751
	e = Fn3478(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96753
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-4975) < 2 {
		h = e
		goto f
	}
	i = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	h = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96754
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if y == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96755
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = Fn5523(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96757
	if d == 0 {
		goto b
	}
	B = Fn3413(m, d, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96750
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D < E {
		goto e
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return d
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5896(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, f, g, k, c, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, E, F, G, d, H int32
	var I int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105026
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
	Fn5894(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105027
	c = Fn5741(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105028
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105029
	n = *(*int32)(unsafe.Add(a, _consts[29]))
	o = Fn1952(m, c, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105030
	q = *(*int32)(unsafe.Add(a, _consts[30]))
	r = Fn1952(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105031
	t = *(*int32)(unsafe.Add(a, _consts[31]))
	u = Fn1952(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105032
	w = Fn25522(m, 82764592)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = Fn2007(m, w, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105033
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto h
	}
	d = 0
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return d
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = *(*int32)(unsafe.Add(a, _consts[16]))
	d = G
	goto b
f:
	F = *(*int32)(unsafe.Add(a, _consts[32]))
	d = F
	goto b
g:
	E = *(*int32)(unsafe.Add(a, _consts[17]))
	d = E
	goto b
h:
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if B&-2 == 536 {
		d = e
		goto b
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto b
}
func Fn6407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, e, C, D, E, F, G, H int32
	var I int32
	_, _, _, _, _, _ = f, l, q, t, z, D
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74550
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74551
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74552
	k = *(*int32)(unsafe.Add(a, _consts[33]))
	l = Fn1723(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74553
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74554
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	o = *(*int32)(unsafe.Add(a, _consts[34]))
	d = Fn15667(m, l2, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74555
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = Fn1723(m, c, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74556
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = *(*int32)(unsafe.Add(a, _consts[35]))
	t = Fn1723(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74557
	v = *(*int32)(unsafe.Add(a, _consts[36]))
	w = Fn15667(m, l2, v, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74558
	y = *(*int32)(unsafe.Add(a, _consts[37]))
	z = Fn1723(m, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74559
	B = *(*int32)(unsafe.Add(a, _consts[36]))
	e = Fn15667(m, l2, B, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74560
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	D = Fn1723(m, c, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74561
	F = Fn1573(m, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 32
		return F
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, k, b, l, n, o, p, q, r, c, s, d, t, e, f, g int32
	var u, v, w, i, x, y, z, A, j, B, C int32
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74705
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l1 == h {
		c = h
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if p&-2 == 1454 {
		c = l1
		goto d
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74706
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74707
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	s = *(*int32)(unsafe.Add(a, _consts[36]))
	d = Fn15667(m, l3, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74708
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74709
	e = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74711
	f = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn12281(m, f, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74712
	v = Fn8461(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return j
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74716
	z = Fn8460(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74713
	i = Fn9666(m, g, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74715
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn6078(m, c, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6764(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, o, d, p, q, r, e, s, t int32
	var f, u, g, v, w, x, y, z, A, B int32
	var C, D, E float64
	_, _, _ = n, q, w
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 819595724193794
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l0 == h {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190828
	C = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	D = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	E = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190829
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190830
	n = Fn1586(m, c, 91)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190831
	d = Fn1982(m, c, E)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190832
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190833
	q = Fn1586(m, d, 120)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190834
	e = Fn1982(m, d, D)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190836
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[38]))
	f = Fn1572(m, e, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190838
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1982(m, f, C)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190840
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	w = Fn1586(m, g, 93)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190841
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	y = Fn1573(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return y
b:
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn6854(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, b, k, l, n, o, d, p, q, r, s, t, u, c, v int32
	var w, x, y, h, z, e, A, B, C, D, E, f, F, g, G, H int32
	var I, J, K, L int32
	_ = J
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194259
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194260
	d = Fn22911(m, 82646704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194261
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194262
	c = Fn4163(m, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194265
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-861) < 86 {
		e = c
		goto c
	}
	h = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	e = h
c:
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+116))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194270
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f != 0 {
		goto e
	}
b:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	J = Fn3482(m, f, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194266
	g = Fn22911(m, 82573472)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194267
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1610(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194268
	Fn22925(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7132(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var k, u, b, v, d, w, x, y, e, z, l, A, n, g, h, B int32
	var C, D, o, p, q, E, i, F, G, H, I, J int32
	var c, f, r, s, j, t float64
	k = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 867256976277506
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	if l0 == k {
		goto a
	}
	d = Fn3477(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201925
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201926
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if x < y {
		goto f
	}
	t = float64(0)
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return t
a:
	Fn22909(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
f:
	c = float64(0)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201927
	e = Fn3478(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201930
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	n = A << 3
	g = *(*int32)(unsafe.Add(a, uint32(l+n)+16))
	if uint32(g+-7665) < 168 {
		goto d
	}
	if uint32(g+-7835) < 4294965232 {
		goto d
	}
	if 1785 < uint32(g+-5855) {
		o = e
		p = l
		q = n
		goto i
	}
d:
	h = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if h == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	o = h
	p = D
	q = C << 3
i:
	E = *(*int32)(unsafe.Add(a, uint32(p+q)+228))
	i = m.T0[E].(func(*base.Module, int32, int32) int32)(m, o, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201931
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(i)+40))
	if base.F64_ne(c, c) != 0 {
		s = c
		goto e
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
	j = f
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201926
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G < H {
		c = j
		goto h
	}
	t = j
	goto g
e:
	j = s
	goto j
c:
	if base.F64_ge(c, f) != 0 {
		goto k
	}
	r = f
l:
	s = r
	goto e
k:
	r = c
	goto l
}
func Fn7180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, d, g, l, n, c, o, p, q, r, e, s int32
	var t, f, u, v, w, x int32
	var y, z, A float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 202491
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	y = Fn7184(m, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202493
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	g = Fn3491(m, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if g == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202494
	z = Fn7185(m, l0, g, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202495
	c = Fn22911(m, 83039216)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202496
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202497
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+228))
	e = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202498
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	A = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 202499
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = z
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_mul(base.F64_sub(y, A), float64(0.5))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return c
a:
	return 0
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202500
	f = Fn22911(m, 82573472)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202501
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1610(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202502
	Fn22925(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7184(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var l, v, b, w, g, d, x, y, z, e, A, n, B, o, h, i int32
	var C, D, E, p, q, r, F, j, G, H, I, J, K int32
	var c, f, s, t, k, u float64
	l = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 870194733907970
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == l {
		goto a
	}
	d = Fn3477(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202609
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202610
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if y < z {
		goto f
	}
	u = float64(0)
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return u
a:
	Fn22909(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
f:
	c = float64(0)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202611
	e = Fn3478(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202614
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	o = B << 3
	h = *(*int32)(unsafe.Add(a, uint32(n+o)+16))
	if uint32(h+-7665) < 168 {
		goto d
	}
	if uint32(h+-7835) < 4294965232 {
		goto d
	}
	if 1785 < uint32(h+-5855) {
		p = e
		q = n
		r = o
		goto i
	}
d:
	i = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if i == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	p = i
	q = E
	r = D << 3
i:
	F = *(*int32)(unsafe.Add(a, uint32(q+r)+228))
	j = m.T0[F].(func(*base.Module, int32, int32) int32)(m, p, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202615
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(j)+8))
	if base.F64_ne(c, c) != 0 {
		t = c
		goto e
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
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202610
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if H < I {
		c = k
		goto h
	}
	u = k
	goto g
e:
	k = t
	goto j
c:
	if base.F64_ge(c, f) != 0 {
		goto k
	}
	s = f
l:
	t = s
	goto e
k:
	s = c
	goto l
}
func Fn7319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, h, o, c, p, d, q, r, s, e, t, u int32
	var i, f, v, w, x int32
	var j, y, z, A, B, C float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 871049432399875
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == k {
		goto b
	}
	h = Fn6611(m, g, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202808
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn6611(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202810
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+228))
	e = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202811
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if h == 0 {
		goto b
	}
	j = *(*float64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 202812
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202813
	if e == 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202814
	z = *(*float64)(unsafe.Add(a, uint32(e)+16))
	A = Fn7323(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202817
	B = *(*float64)(unsafe.Add(a, uint32(e)+24))
	C = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	f = Fn22911(m, 83039216)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202818
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_add(j, base.F64_mul(base.F64_sub(base.F64_sub(base.F64_sub(y, j), z), A), float64(0.5)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_sub(C, B)
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return f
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
func Fn7363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, e, o, f, g, p, c, q, r, s, h, t, u int32
	var v, i, d, w, x, y int32
	var z, A, B, j float64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 192201
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	e = Fn7364(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192203
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	g = Fn13616(m, f, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192205
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+228))
	h = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192206
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if e == 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 192207
	if h == 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(h)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, _consts[39]))
	if u != v {
		j = float64(0)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192208
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if g == i {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(g)+8))
	j = base.F64_add(B, float64(20))
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192209
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn22911(m, 83039216)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192210
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
		*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_mul(base.F64_sub(z, A), float64(0.5))
		*(*float64)(unsafe.Add(a, uint32(d)+8)) = j
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return d
	}
b:
	return 0
a:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, l, b, n, e, f, o, p, q, r, i, j, s, c, t, g int32
	var k, u, v, w, x, y, z, A, d, B, C, D, E, F, G, H int32
	var I, J, K, L int32
	h = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 804322820489220
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == h {
		goto b
	}
	f = Fn17649(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187272
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	p = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if p&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187274
	r = 0
	i = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if f == r {
		goto b
	}
	j = Fn17680(m, f, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187275
	c = Fn22911(m, 82826792)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187276
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(k)
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187277
	d = Fn22911(m, 83334680)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = base.I32_div_s(d-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return c
b:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn7453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, l, b, n, e, f, o, p, q, r, i, j, s, c, t, g int32
	var k, u, v, w, x, y, z, A, d, B, C, D, E, F, G, H int32
	var I, J, K, L int32
	h = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 804361475194884
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == h {
		goto b
	}
	f = Fn17649(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187281
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	p = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if p&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187283
	r = 0
	i = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if f == r {
		goto b
	}
	j = Fn17680(m, f, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187284
	c = Fn22911(m, 82827056)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187285
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(k)
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187286
	d = Fn22911(m, 83334416)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187287
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = base.I32_div_s(d-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return c
b:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn7521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, f, c, n, o, p, q, g, r, s, t, u, v int32
	var d, e, w, x, y, h, z, i, A, B, C, D, E int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 904434213191682
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == j {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f == n {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if f != o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210582
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	p = Fn7485(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210589
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+228))
	h = m.T0[y].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210591
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn6757(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210593
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto b
	}
	B = Fn12188(m, d, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return B
b:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210587
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = Fn7486(m, c, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 210583
	g = Fn22911(m, 82587408)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210584
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1610(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210585
	Fn22925(m, g)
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
func Fn7616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, e, f, r, c, j, g, s, d, t, h, u, i int32
	var k, v, w, x int32
	var y, z, A, B, C, l, n, D float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 865895471644675
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == o {
		goto a
	}
	f = Fn12595(m, e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201608
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	z = *(*float64)(unsafe.Add(a, uint32(c)+16))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201610
	if f == j {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)+32))
	B = *(*float64)(unsafe.Add(a, uint32(c)+24))
	g = Fn13583(m, f, base.F64_add(A, z), base.F64_add(B, y))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201612
	if g == 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	d = Fn13587(m, g, C, float64(0))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201613
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	h = Fn22911(m, 82797704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201614
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if d == 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201615
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201616
	n = *(*float64)(unsafe.Add(a, uint32(d)+16))
	D = *(*float64)(unsafe.Add(a, uint32(i)+16))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	Fn6731(m, h, base.F64_add(l, D), n, base.F64_mul(l, float64(0.5)), float64(0), n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return h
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
func Fn7898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, r, h, s, t, i, u, c, v, d, e, w, j int32
	var k, x, l, y, z, f, g, A, B, C, n, D, E int32
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 787121476468739
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 787117181501440
	r = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	h = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if r&1 != 0 {
		i = h
		goto d
	}
	Fn18312(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = t
d:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if l1 == u {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if v == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 183268
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	e = Fn17649(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 183270
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if c == 0 {
		goto b
	}
	k = Fn18001(m, c, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 183272
	if e == l {
		goto b
	}
	y = Fn17680(m, e, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = y
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 48
	return n
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 183274
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	g = Fn17649(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 183276
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	B = Fn17680(m, g, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = B
	goto e
}
func Fn7990(m *base.Module) {
	a := m.M
	var n, o, b, p, d, q, r, c, s, t, e, f, u, g, v, h int32
	var i, w, l, x, j, k, y, z, A, B int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 175225
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	d = Fn8037(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175226
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 175227
	c = Fn22907(m, 82492552, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175228
	t = 0
	e = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == t {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 175229
	if f < 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= f {
		goto a
	}
	g = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(g+f<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175230
	v = 0
	h = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == v {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 175231
	if i < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= i {
		goto a
	}
	l = 2
	*(*int32)(unsafe.Add(a, uint32(g+i<<(uint(l)%32)))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175232
	x = 0
	j = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == x {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 175233
	if k < 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y <= k {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+k<<2))) = 3
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
b:
	return
a:
	Fn22930(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8003(m *base.Module) {
	a := m.M
	var n, o, b, p, d, q, r, c, s, t, e, f, u, g, v, h int32
	var i, w, l, x, j, k, y, z, A, B int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 175243
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	d = Fn8037(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175244
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 175245
	c = Fn22907(m, 82492552, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175246
	t = 0
	e = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == t {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 175247
	if f < 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= f {
		goto a
	}
	g = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(g+f<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175248
	v = 0
	h = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == v {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 175249
	if i < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= i {
		goto a
	}
	l = 2
	*(*int32)(unsafe.Add(a, uint32(g+i<<(uint(l)%32)))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175250
	x = 0
	j = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == x {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 175251
	if k < 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y <= k {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+k<<2))) = 3
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
b:
	return
a:
	Fn22930(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8020(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, d, s, i, j, t, k, f, c, u, v, w, e int32
	var x, y, z, A, l, B, g, h, n, C, D, E, F, G int32
	var o int64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 706234357383172
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	d = Fn22911(m, 82854648)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164434
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn7995(m, d, j, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164436
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == k {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164437
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164438
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(v < w) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164439
	e = Fn3478(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164441
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if 4294967293 < uint32(A+-6843) {
		g = e
		goto e
	}
	l = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	g = l
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164442
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn7997(m, d, h, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164438
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D < E {
		goto d
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return d
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8021(m *base.Module) {
	a := m.M
	var n, o, b, p, d, q, r, c, s, t, e, f, u, g, v, h int32
	var i, w, l, x, j, k, y, z, A, B int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 175234
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	d = Fn8037(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175235
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 175236
	c = Fn22907(m, 82492552, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175237
	t = 0
	e = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == t {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 175238
	if f < 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= f {
		goto a
	}
	g = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(g+f<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175239
	v = 0
	h = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == v {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 175240
	if i < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= i {
		goto a
	}
	l = 2
	*(*int32)(unsafe.Add(a, uint32(g+i<<(uint(l)%32)))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175241
	x = 0
	j = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == x {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 175242
	if k < 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y <= k {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+k<<2))) = 3
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
b:
	return
a:
	Fn22930(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8139(m *base.Module) {
	a := m.M
	var n, o, b, p, d, q, r, c, s, t, e, f, u, g, v, h int32
	var i, w, l, x, j, k, y, z, A, B int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188259
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	d = Fn8102(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188260
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188261
	c = Fn22907(m, 82492552, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188262
	t = 0
	e = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == t {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188263
	if f < 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= f {
		goto a
	}
	g = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(g+f<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188264
	v = 0
	h = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == v {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188265
	if i < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= i {
		goto a
	}
	l = 2
	*(*int32)(unsafe.Add(a, uint32(g+i<<(uint(l)%32)))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188266
	x = 0
	j = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == x {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188267
	if k < 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y <= k {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+k<<2))) = 3
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
b:
	return
a:
	Fn22930(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8442(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, g, o, h, p, i, q, c, r, s, t, u, d int32
	var v, w, e, x, f, y, j, z, A, B, C, D, E, F int32
	_, _, _ = k, t, A
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 66005
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = *(*int32)(unsafe.Add(a, _consts[54]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = g | 1
	Fn8439(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66006
	h = Fn8438(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66007
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn8438(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66008
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66009
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66010
	t = Fn1586(m, c, 40)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66011
	d = Fn1572(m, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66013
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[55]))
	e = Fn1572(m, d, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66015
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66017
	if f == j {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[56]))
	A = Fn1572(m, f, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 66018
	C = Fn1573(m, c)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return C
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, n, b, o, p, q, r, s, g, h, i, j, k, c, t, u int32
	var v, d, w, x, y, e, z, l, A, B, C, D, E, F, G int32
	_, _ = x, B
	f = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 85443
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85444
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = Fn20800(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 3 <= p {
		goto c
	}
	i = 89351092
	j = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85446
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85447
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85448
	v = *(*int32)(unsafe.Add(a, _consts[57]))
	d = Fn1572(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85449
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85450
	x = Fn1626(m, d, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85451
	e = Fn1572(m, d, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85453
	if e == l {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[58]))
	B = Fn1572(m, e, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 85454
	D = Fn1573(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return D
b:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85445
	r = Fn20800(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r + -2
	if g == 1 {
		goto e
	}
	h = 40884
f:
	i = 89310208 + h
	j = g
	goto d
a:
	return 0
e:
	h = 40880
	goto f
}
func Fn8983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, c, s, d, e, t, u, f, v, g int32
	var w, x, h, i, j, y, z, A, B, C, D int32
	var k int64
	_, _ = l, x
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 358857402482692
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83554
b:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if base.B2i32(uint32(r+-1429) < 50) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83555
	e = Fn5530(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83556
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83557
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	u = *(*int32)(unsafe.Add(a, _consts[59]))
	f = Fn15668(m, l3, u, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83558
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn12457(m, e, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83559
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = Fn5794(m, l2, g, h, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83560
	Fn5770(m, d, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 83561
	A = Fn8460(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return A
d:
	c = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83554
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	d = c
	goto e
a:
	return 0
}
func Fn9316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, o, f, c, p, q, r, e, s, t, u int32
	var v, g, w, h, i, x, y, z, A, B, C, D, E, F, G int32
	_, _, _ = j, x, z
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 12085
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	d = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12086
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12088
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12089
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12090
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(q < r) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12091
	e = Fn3478(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12093
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(v+-1403) < 2 {
		h = e
		goto e
	}
	g = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = g
e:
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12094
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	x = Fn1723(m, d, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12095
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	z = Fn1723(m, d, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12090
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B < C {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12096
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	D = Fn1573(m, d)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 32
		return D
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9582(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var r, s, b, t, g, d, u, v, w, h, x, i, l, e, y, n int32
	var z, A, B, j, C, D, E, F, G int32
	var c, f, o, p, k, q float64
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 803081574940675
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == r {
		goto b
	}
	d = Fn11937(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186983
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186984
	v = Fn11938(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	q = float64(0)
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return q
b:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
e:
	c = float64(0)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186985
	h = Fn11939(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186986
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if h == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186988
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if i == 0 {
		goto b
	}
	e = Fn9571(m, i, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186990
	if e == n {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+152))
	j = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186991
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(j)+8))
	if base.F64_ne(c, c) != 0 {
		p = c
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
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186984
	D = Fn11938(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		c = k
		goto g
	}
	q = k
	goto f
d:
	k = p
	goto h
c:
	if base.F64_ge(c, f) != 0 {
		goto i
	}
	o = f
j:
	p = o
	goto d
i:
	o = c
	goto j
}
func Fn9738(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64, l6 float64) {
	a := m.M
	var h, i, b, j, e, k, c, l, n, o, p, q, f, r, s, t int32
	var u, d, v, g, w, x, y, z, A, B, C int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135227
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	e = Fn13684(m, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135229
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	c = Fn13685(m, e, l6)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135230
	if c == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135231
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135232
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+120))
	m.T0[p].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if base.F64_eq(l5, float64(0)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135233
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn12062(m, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135234
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+192))
	d = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135235
	g = Fn13825(m, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135237
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+120))
	m.T0[z].(func(*base.Module, int32, int32))(m, d, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, b, i, j, k, l, c, n, o, p, d, q, r, s, t int32
	var e, u, v, w, x, y int32
	var f, z float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185495
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185496
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+192))
	c = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l1, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185497
	Fn9940(m, l0, c, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185498
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185499
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+30)))
	if base.B2i32(p == 61) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185500
	d = Fn12062(m, float64(2))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185501
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185502
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+192))
	e = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185503
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9940(m, l0, e, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185504
	f = float64(0)
	z = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn13823(m, l2, c, f, base.F64_add(z, float64(-10)), f, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn10059(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = b
	*(*int32)(unsafe.Add(a, _consts[63])) = b
	*(*int32)(unsafe.Add(a, _consts[64])) = b
	*(*int32)(unsafe.Add(a, _consts[65])) = b
	*(*int32)(unsafe.Add(a, _consts[66])) = b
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
	*(*int32)(unsafe.Add(a, _consts[92])) = b
	*(*int32)(unsafe.Add(a, _consts[93])) = b
	*(*int32)(unsafe.Add(a, _consts[94])) = b
	*(*int32)(unsafe.Add(a, _consts[95])) = b
	*(*int32)(unsafe.Add(a, _consts[96])) = b
	*(*int32)(unsafe.Add(a, _consts[97])) = b
	*(*int32)(unsafe.Add(a, _consts[98])) = b
	*(*int32)(unsafe.Add(a, _consts[99])) = b
	Fn25600(m, 82942976, 38)
	a = m.M
	return
}
func Fn10068(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, b, i, j, k, l, g, n, e, o, c, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, d, L, N int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 == f {
		d = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 96836
	j = *(*int32)(unsafe.Add(a, _consts[100]))
	k = Fn1952(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = l1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96840
	p = *(*int32)(unsafe.Add(a, _consts[101]))
	q = Fn1952(m, c, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96841
	s = *(*int32)(unsafe.Add(a, _consts[102]))
	t = Fn2169(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96843
	v = Fn1709(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn1706(m, c, 1, v+-2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return d
g:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96837
	g = Fn1703(m, l1, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96838
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	e = Fn5754(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96839
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto g
	}
	c = e
	goto f
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96844
	z = *(*int32)(unsafe.Add(a, _consts[103]))
	A = Fn1952(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96845
	C = *(*int32)(unsafe.Add(a, _consts[104]))
	D = Fn2169(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96847
	F = Fn1709(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn1706(m, c, 1, F+-2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = H
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96848
	J = Fn5511(m, l0, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = J
	goto b
}
func Fn10324(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var t, u, b, v, i, w, e, x, y, z, A, B, j, C, f, D int32
	var E, F, G, H, k, I, J, K int32
	var L, d, g, l, n, o, c, h, p, q, r, s float64
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162812
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	i = Fn10319(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162813
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	L = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162814
	d = base.F64_add(L, float64(10))
	e = Fn10321(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[105]))
	if e == y {
		c = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162816
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+152))
	j = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162817
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	g = *(*float64)(unsafe.Add(a, uint32(j)+8))
	if base.F64_ne(d, d) != 0 {
		n = d
		goto e
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto c
	}
	o = g
h:
	c = o
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162818
	f = Fn10323(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[105]))
	if f == E {
		s = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162820
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+152))
	k = m.T0[H].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162821
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(k)+8))
	if base.F64_ne(c, c) != 0 {
		q = c
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto d
	}
	r = h
j:
	s = r
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return s
a:
	return float64(0)
b:
	Fn22909(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = n
	goto h
c:
	if base.F64_ge(d, g) != 0 {
		goto k
	}
	l = g
l:
	n = l
	goto e
k:
	l = d
	goto l
f:
	r = q
	goto j
d:
	if base.F64_ge(c, h) != 0 {
		goto m
	}
	p = h
n:
	q = p
	goto f
m:
	p = c
	goto n
}
func Fn10640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, o, b, p, e, f, q, r, s, t, j, c, u, k, g, v int32
	var h, l, d, w, n, x, y, z, A, B, C int32
	var D float64
	i = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 195683004973058
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == i {
		goto b
	}
	f = Fn17649(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 45562
	r = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if r&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45564
	t = 0
	j = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if f == t {
		goto b
	}
	c = Fn17680(m, f, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45565
	if c == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45566
	g = Fn18269(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45567
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	D = *(*float64)(unsafe.Add(a, uint32(g)+24))
	if base.F64_le(D, float64(0)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45568
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45569
	l = *(*int32)(unsafe.Add(a, uint32(h)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	d = Fn18274(m, c, l1, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45571
	if d == n {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+120))
	m.T0[z].(func(*base.Module, int32, int32))(m, d, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn10679(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, h, i, r, j, k, s, c, t, u, v, d, w int32
	var e, x, l, y, f, z, g, A, n, B, C, D, E, F, G, H int32
	_ = C
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 758787577217028
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	i = Fn1583(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176670
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = Fn1583(m, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176671
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176672
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176673
	v = *(*int32)(unsafe.Add(a, _consts[107]))
	d = Fn1572(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176675
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176677
	if e == l {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[108]))
	f = Fn1572(m, e, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176679
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176681
	if g == n {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[109]))
	C = Fn1572(m, g, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 176682
	E = Fn1573(m, c)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = G
		m.G0 = b + 32
		return E
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, n, b, o, f, g, e, p, q, r, s, l, t, c, u, h int32
	var v, w, x, y, z, A, d, i, j, B, C, D, E int32
	_ = B
	k = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 419120088612866
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97586
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	e = Fn4067(m, g, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97587
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-6737) {
		d = e
		goto c
	}
	l = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 97588
	c = Fn22911(m, 82978704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97589
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = Fn22911(m, 82978960)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97590
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn10778(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	d = c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97591
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97593
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	B = Fn4068(m, j, l1, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn10957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, k, b, l, n, o, p, q, r, c, s, g, t, d, e, u int32
	var v, w, h, x, i, j, y, z, A, B, C, D, E int32
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75448
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l1 == f {
		c = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if p&-2 == 1458 {
		c = l1
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75449
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75450
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	s = *(*int32)(unsafe.Add(a, _consts[110]))
	g = Fn15667(m, l3, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75451
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if c == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75452
	d = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn22911(m, 82676136)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75453
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	v = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if v&1 != 0 {
		goto d
	}
	Fn4157(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75454
	h = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn4150(m, e, g, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75455
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if d == i {
		goto b
	}
	j = 0
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = base.I32_div_s(d-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75456
	B = Fn8460(m)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 32
		return B
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, n, b, i, o, f, p, d, q, j, e, r, s, t, u, c int32
	var v, g, w, x, y, z, k, l, A int32
	var B, C, D, E, F float64
	h = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == h {
		k = i
		l = h
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 163970
	f = Fn11123(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 163972
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	d = Fn13616(m, f, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 163974
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+100))
	B = m.T0[t].(func(*base.Module, int32, int32) float64)(m, e, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 163975
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c = Fn22911(m, 82994912)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 163976
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = Fn11121(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 163978
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	C = Fn15477(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 163979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	D = Fn11182(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 163980
	if d == 0 {
		goto b
	}
	E = *(*float64)(unsafe.Add(a, uint32(d)+8))
	F = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = F
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = E
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(C, D)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = B
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = z
	l = c
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return l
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
func Fn11221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var u, v, c, w, e, x, y, z, g, A, B, C, D, E, o, F int32
	var G, i, f, H, h, I, J, K, a, p, d, q, r, s, j, k int32
	var l, t, L, N, n, O, P int32
	u = 0
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 3
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 154728
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = c + 4
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = w
	e = Fn22911(m, 82996352)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 154729
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	y = Fn25510(m, 82571160)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = Fn22907(m, y, 2)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(b, _consts[4]))
	D = *(*int32)(unsafe.Add(b, _consts[5]))
	E = base.I32_div_s(g-D, int32(2048))
	*(*uint8)(unsafe.Add(b, uint32(C+E))) = uint8(B)
	o = (g + 15) & -4
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(o))) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 154730
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = g
	F = Fn3430(m, g)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 154731
	i = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = i
	f = Fn22911(m, 82996608)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = l2
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 154733
	if i == 0 {
		goto c
	}
	h = Fn4161(m, i, e, f)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 154734
	if h == 0 {
		n = u
		goto b
	}
	J = *(*int32)(unsafe.Add(b, _consts[2]))
	K = *(*int32)(unsafe.Add(b, uint32(h)))
	a = *(*int32)(unsafe.Add(b, uint32(J+K<<3)+16))
	p = -28
	d = -2
	q = -4
	r = -42
	s = -12
	j = -14
	k = -22
	l = -10
	t = -20
	if base.B2i32(uint32(a+-1415) < 6894)&base.B2i32(uint32(a+-1432) < 4294967291)&(base.B2i32(uint32(a+-1462) < uint32(p))&base.B2i32(uint32(a+-1839) < 4294966921))&(base.B2i32(uint32(a+-1843) < uint32(d))&base.B2i32(uint32(a+-2051) < uint32(d)))&(base.B2i32(uint32(a+-2183) < 4294967166)&base.B2i32(uint32(a+-3705) < 4294965776))&(base.B2i32(uint32(a+-3769) < 4294967234)&base.B2i32(uint32(a+-4049) < 4294967018))&(base.B2i32(uint32(a+-4371) < 4294966976)&base.B2i32(uint32(a+-4381) < uint32(q)))&(base.B2i32(uint32(a+-4719) < 4294966960)&base.B2i32(uint32(a+-4865) < 4294967152))&(base.B2i32(uint32(a+-4875) < 4294967288)&base.B2i32(uint32(a+-5019) < 4294967154))&(base.B2i32(uint32(a+-5109) < 4294967208)&base.B2i32(uint32(a+-5607) < 4294966800))&(base.B2i32(uint32(a+-5703) < 4294967202)&base.B2i32(uint32(a+-5711) < uint32(d)))&base.B2i32(uint32(a&-9+-5717) < uint32(d))&(base.B2i32(uint32(a+-5771) < uint32(r))&base.B2i32(uint32(a+-6061) < 4294967090))&(base.B2i32(uint32(a+-6529) < 4294966832)&base.B2i32(uint32(a+-6763) < 4294967064))&(base.B2i32(uint32(a+-6819) < 4294967246)&base.B2i32(uint32(a+-6835) < uint32(s)))&(base.B2i32(uint32(a+-6857) < 4294967278)&base.B2i32(uint32(a+-6873) < uint32(j)))&(base.B2i32(uint32(a+-6901) < uint32(k))&base.B2i32(uint32(a+-6915) < uint32(l)))&(base.B2i32(uint32(a+-6925) < uint32(d))&base.B2i32(uint32(a+-6955) < uint32(p)))&(base.B2i32(uint32(a+-7069) < 4294967226)&base.B2i32(uint32(a+-7073) < uint32(d)))&(base.B2i32(uint32(a+-7191) < 4294967180)&base.B2i32(uint32(a+-7203) < uint32(l)))&(base.B2i32(uint32(a+-7221) < 4294967280)&base.B2i32(uint32(a+-7247) < 4294967272))&(base.B2i32(uint32(a+-7341) < 4294967204)&base.B2i32(uint32(a+-7363) < uint32(t)))&(base.B2i32(uint32(a+-7377) < uint32(s))&base.B2i32(uint32(a+-7391) < uint32(q)))&(base.B2i32(uint32(a+-7431) < 4294967258)&base.B2i32(uint32(a+-7447) < uint32(l)))&(base.B2i32(uint32(a+-7455) < 4294967290)&base.B2i32(uint32(a+-7483) < uint32(k)))&(base.B2i32(uint32(a+-7641) < 4294967140)&base.B2i32(uint32(a+-7707) < uint32(r)))&(base.B2i32(uint32(a+-7717) < uint32(d))&base.B2i32(uint32(a+-7741) < uint32(k)))&(base.B2i32(uint32(a+-7797) < uint32(t))&base.B2i32(uint32(a+-7813) < uint32(j)))&(base.B2i32(uint32(a+-7817) < uint32(d))&base.B2i32(uint32(a+-7833) < uint32(j)))&base.B2i32(uint32(a+-8307) < 4294966824) != 0 {
		n = h
		goto b
	}
	L = Fn25607(m)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = L
b:
	O = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, _consts[0])) = O
	m.G0 = c + 32
	return n
a:
	return 0
c:
	Fn22909(m)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11254(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, k, b, l, c, n, o, f, p, q, r, s, g, t, u, h int32
	var v, w, x, y, i, z, A, B, C int32
	var D, j, d float64
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 674722182332418
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		goto b
	}
	D = Fn11099(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157097
	Fn11249(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157098
	j = float64(2)
	d = base.F64_add(D, j)
	f = Fn12062(m, base.F64_add(d, j))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157099
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157100
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+192))
	g = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157101
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn11250(m, l0, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157102
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn12062(m, base.F64_add(base.F64_add(d, d), float64(3)))
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157103
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+192))
	i = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157104
	Fn11248(m, l0, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn11277(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var h, i, b, j, k, c, l, d, n, f, o, p, q, r, g, s int32
	var t, u, v, w, x, y, z int32
	var A, B, e float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157439
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	Fn11278(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157441
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	A = Fn11102(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157443
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	B = Fn11101(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157444
	e = base.F64_add(A, float64(2))
	f = Fn12062(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157445
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157446
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+192))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157447
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn11279(m, l0, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157449
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	Fn11225(m, l0, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157450
	Fn11216(m, l0, l1, float64(0))
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157451
	Fn11216(m, l0, l1, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157452
	Fn11216(m, l0, l1, base.F64_add(base.F64_add(e, B), float64(2)))
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return
	}
a:
	return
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
}
func Fn11672(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = b
	*(*int32)(unsafe.Add(a, _consts[114])) = b
	*(*int32)(unsafe.Add(a, _consts[115])) = b
	*(*int32)(unsafe.Add(a, _consts[116])) = b
	*(*int32)(unsafe.Add(a, _consts[117])) = b
	*(*int32)(unsafe.Add(a, _consts[118])) = b
	*(*int32)(unsafe.Add(a, _consts[119])) = b
	*(*int32)(unsafe.Add(a, _consts[120])) = b
	*(*int32)(unsafe.Add(a, _consts[121])) = b
	*(*int32)(unsafe.Add(a, _consts[122])) = b
	*(*int32)(unsafe.Add(a, _consts[123])) = b
	*(*int32)(unsafe.Add(a, _consts[124])) = b
	*(*int32)(unsafe.Add(a, _consts[125])) = b
	*(*int32)(unsafe.Add(a, _consts[126])) = b
	*(*int32)(unsafe.Add(a, _consts[127])) = b
	*(*int32)(unsafe.Add(a, _consts[128])) = b
	*(*int32)(unsafe.Add(a, _consts[129])) = b
	*(*int32)(unsafe.Add(a, _consts[130])) = b
	*(*int32)(unsafe.Add(a, _consts[131])) = b
	*(*int32)(unsafe.Add(a, _consts[132])) = b
	*(*int32)(unsafe.Add(a, _consts[133])) = b
	Fn25600(m, 83022976, 21)
	a = m.M
	return
}
func Fn11869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, c, d, n, i, o, e, p, q, f, r, s, t int32
	var g, u, v, w, x, h, y, z, A, B, C int32
	_, _ = p, r
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l1 == j {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13018
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13020
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == i {
		goto b
	}
	Fn11870(m, d, l1, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13022
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	p = Fn3413(m, e, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13024
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	r = Fn3413(m, f, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return l0
b:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13028
	h = Fn22911(m, 82572704)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13029
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	z = *(*int32)(unsafe.Add(a, _consts[134]))
	Fn1605(m, h, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13030
	Fn22925(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13025
	g = Fn22911(m, 82572704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13026
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	v = *(*int32)(unsafe.Add(a, _consts[135]))
	Fn1605(m, g, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13027
	Fn22925(m, g)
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
func Fn11894(m *base.Module) {
	a := m.M
	var f, g, b, h, e, i, j, d, k, l, c, n, o, p, q, r int32
	var s, t int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 95853
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn22911(m, 83037656)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95854
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn11995(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 95855
	d = Fn22907(m, 82491784, 2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95856
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn3644(m, d, 32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95857
	c = Fn22911(m, 83037400)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95858
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn11995(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[4]))
		r = *(*int32)(unsafe.Add(a, _consts[5]))
		s = base.I32_div_s(c-r, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
		*(*int32)(unsafe.Add(a, _consts[137])) = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		t = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn11995(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, c, d, h, i, e int32
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 411681205256192
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	d = *(*int32)(unsafe.Add(a, _consts[138]))
	if d&1 != 0 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = d | 1
	Fn11894(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	e = i
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 16
	return
b:
	return
}
func Fn12468(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, g, q, r, s, h, t, u, d, v, i, c, e int32
	var w, x, y, j, z, A, f, B, C, k, D, l, E, F int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 177577
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	g = *(*int32)(unsafe.Add(a, _consts[139]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = g | 1
	Fn12538(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	if l0 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = r + s<<3
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(t+-1863) < 4294967294 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177578
	u = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if 4294967293 < uint32(u+-1863) {
		i = l0
		goto e
	}
	d = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177579
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto c
	}
	i = d
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 177580
	c = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = Fn22911(m, 83060928)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177581
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177583
	x = Fn1702(m, c, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = Fn12539(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177584
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn12537(m, e, c, j, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = e
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return l
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177585
	f = Fn22911(m, 83060928)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177586
	C = 0
	k = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	Fn12537(m, f, C, k, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = f
	goto f
}
func Fn12854(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, t, b, u, g, e, c, v, w, x, k, f, y, z, A, B int32
	var l, C, n, h, D, E, F, d, i, G, o, H, p, q, r, I int32
	var J, s, K, L int32
	j = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 109255378075651
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if g == j {
		goto b
	}
	c = Fn3591(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25439
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25440
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	w = Fn3592(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = e
		goto c
	}
	k = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25441
	f = Fn3593(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25444
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if B&-2 == 346 {
		n = f
		goto e
	}
	l = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	n = l
e:
	h = Fn13392(m, n, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25440
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	E = Fn3592(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		k = h
		goto d
	}
	d = h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25445
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[141]))
	if i == G {
		s = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25446
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if d == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25447
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = H + -3
	q = 2
	if q < p {
		goto g
	}
	r = q
h:
	I = Fn13412(m, d, base.F32_convert_i32_u(r))
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = I
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return s
b:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	r = p
	goto h
}
func Fn13082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, e, q, r, s, t, u, c, f, v, w, g, h int32
	var x, y, d, z, A, B, C int32
	var i, j, D, k, l float64
	_ = q
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 48535
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	e = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48536
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = Fn13413(m, l1, l2, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48537
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = base.F64_convert_i32_s(s)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48538
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48539
	t = Fn1709(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if 1 <= t {
		goto c
	}
	l = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 48543
	d = Fn22911(m, 83101624)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48544
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn13485(m, d, base.F64_mul(base.F64_mul(i, float64(0.0625)), l), i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	c = 0
	j = float64(0)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48540
	f = Fn2165(m, l2, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48541
	D = Fn13077(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48542
	if 65535 < f {
		goto f
	}
	g = 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48539
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	k = base.F64_add(j, D)
	h = g + c
	x = Fn1709(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h < x {
		c = h
		j = k
		goto e
	}
	l = k
	goto d
f:
	g = 2
	goto g
}
func Fn13147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 float64, l8 float64) {
	a := m.M
	var g, h, b, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, c, x, y, z, A, B, e, d, f, C, D, E, F int32
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185805
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185806
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+188))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185807
	if l1 != 0 {
		goto e
	}
	c = 0
c:
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185808
	x = Fn13132(m, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185810
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l6
	if l6 == 0 {
		goto b
	}
	Fn19241(m, l6, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185813
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 672119432151041
	B = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == B {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185814
	Fn13137(m, f, l6)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185816
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l6
	if l6 == 0 {
		goto b
	}
	Fn19245(m, l6, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 48
	return
b:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185811
	Fn13148(m, l6, l7, l8, l2, l3, l4, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto g
e:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = Fn12349(m, 83053136, q+r<<3)
	a = m.M
	if s != p {
		c = 1
		goto c
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = Fn12351(m, 83053392, u+v<<3)
	a = m.M
	c = base.B2i32(w != t)
	goto c
}
func Fn13665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, e, s, t, u, v, d, w, f, j, x, y, i int32
	var z, A, B, C, g, D, E, F, G int32
	var H, c, h, k, l, n, o float64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 18221
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	e = Fn13661(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18223
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+152))
	d = m.T0[v].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	x = *(*int32)(unsafe.Add(a, _consts[143]))
	if j == x {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[144]))
	if j != y {
		goto d
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18224
	i = Fn22911(m, 83101624)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto b
	}
	H = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18226
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = *(*float64)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = base.F64_convert_i32_s(B)
	if base.F64_ne(c, c) != 0 {
		l = c
		goto e
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	n = h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 18227
	Fn13485(m, i, base.F64_add(base.F64_add(H, float64(30)), base.F64_convert_i32_s(A)), n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = i
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18229
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	o = float64(10)
	D = Fn13583(m, g, o, o)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 32
		return D
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = d
	goto h
e:
	n = l
	goto g
c:
	if base.F64_ge(c, h) != 0 {
		goto i
	}
	k = h
j:
	l = k
	goto e
i:
	k = c
	goto j
}
func Fn13888(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var j, k, b, f, c, l, n, o, p, q, r, s, t, u, g, h int32
	var v int32
	var d, w, i, x, y, z, A, e float64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if base.F64_ne(l1, float64(0)) != 0 {
		goto b
	}
	g = f
	h = l0
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return h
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87851
	c = Fn12007(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87852
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87853
	d = base.F64_mul(l1, float64(0.5))
	Fn12013(m, c, d, float64(0))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87854
	w = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn12015(m, c, base.F64_sub(w, d), float64(0))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87855
	i = float64(0)
	x = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn12152(m, c, d, d, i, i, float64(1), x, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87856
	y = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	z = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	Fn12015(m, c, y, z)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87857
	A = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	Fn12015(m, c, float64(0), A)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87858
	Fn12015(m, c, float64(0), d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87859
	e = float64(0)
	Fn12152(m, c, d, d, e, e, float64(1), d, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		g = u
		h = c
		goto c
	}
a:
	return 0
}
func Fn13999(m *base.Module) int32 {
	a := m.M
	var o, p, b, q, g, r, h, i, c, s, t, u, v, w, d, x int32
	var e, y, j, z, A, k, l, f, B, C, n, D int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 168213
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	g = *(*int32)(unsafe.Add(a, _consts[145]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = g | 1
	Fn13990(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[146]))
	if h != 0 {
		n = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168214
	i = 0
	c = Fn5107(m, i, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168215
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn5109(m, c, 48, 58)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168216
	Fn5109(m, c, 65, 91)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168217
	Fn5109(m, c, 95, 96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168218
	Fn5109(m, c, 97, 123)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168219
	d = Fn5120(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168220
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn5127(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168221
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	j = Fn5133(m, d, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168222
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	A = *(*int32)(unsafe.Add(a, _consts[147]))
	k = 0
	l = -1
	f = Fn5102(m, A, k, j, k, l, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168223
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn5103(m, d, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = f
	n = f
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return n
a:
	return 0
}
func Fn14170(m *base.Module, l0 int32, l1 float64, l2 float64) float64 {
	a := m.M
	var o, p, b, q, h, r, c, s, t, u, v, w, x, y, z, A int32
	var e, B, C, D, E, i, F, j, G, H, I, J, K, L, N int32
	var d, f, k, l, g, n float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 182736
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	h = Fn14175(m, l0, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182738
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn4343(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 182739
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182740
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+108))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto e
	}
	n = float64(-1.7976931348623157e+308)
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return n
a:
	return float64(0)
b:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = float64(-1.7976931348623157e+308)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182741
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	e = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182743
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if 4294967293 < uint32(E+-7275) {
		j = e
		goto h
	}
	i = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
h:
	f = *(*float64)(unsafe.Add(a, uint32(j)+24))
	if base.F64_ne(d, d) != 0 {
		l = d
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto c
	}
	g = f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 182740
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+108))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		d = g
		goto g
	}
	n = g
	goto f
d:
	g = l
	goto i
c:
	if base.F64_ge(d, f) != 0 {
		goto j
	}
	k = f
k:
	l = k
	goto d
j:
	k = d
	goto k
}
func Fn14222(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, u, b, v, f, c, w, l, x, y, n, g, h, d, z, A int32
	var B, C, o, D, p, e, E, q, i, F, r, G, H, s, t, j int32
	var I, J, K, L int32
	k = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 534452845412354
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == k {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124438
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124439
	l = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(x < y) == 0 {
		s = l
		t = l
		goto c
	}
	n = 0
	g = n
	h = n
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124440
	d = Fn3478(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124443
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-6029) < 2 {
		p = d
		goto e
	}
	o = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	p = o
e:
	e = Fn7797(m, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124444
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124445
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q < h {
		goto f
	}
	i = q
g:
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124439
	r = F + (g + base.B2i32(0 < g))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G < H {
		g = r
		h = i
		goto d
	}
	s = r
	t = i
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 124446
	j = Fn22911(m, 82840616)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124447
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn7802(m, j, t, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return j
b:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	i = h
	goto g
}
func Fn14352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, d, i, e, s, f, j, k, l, c, t, u, g int32
	var v, h, w, n, x, y, z, A, B, C int32
	var o int64
	_ = x
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 245397251424260
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if l1 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 57137
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 57138
	if e == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 57139
	if s != 0 {
		goto c
	}
	j = 3404
d:
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 57140
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 57141
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 57142
	g = Fn1572(m, c, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 57144
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 57146
	if h == n {
		goto b
	}
	x = Fn1572(m, h, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 57147
	z = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return z
b:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = 28096
	goto d
a:
	return 0
}
func Fn14379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64) int32 {
	a := m.M
	var l, n, b, o, e, p, d, q, r, s int32
	var f int64
	var t, u, v, c, g, h, i, j, k, w, x, y, z, A float64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 245822453186564
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	e = *(*int32)(unsafe.Add(a, _consts[149]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = e | 1
	Fn14234(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 57236
	d = Fn22911(m, 83102656)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 57237
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 57238
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if l1 == 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 57239
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if l2 == 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 57240
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	if l3 == 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 57241
	c = base.F64_sub(float64(1), l4)
	g = base.F64_mul(c, base.F64_mul(c, c))
	h = base.F64_mul(c, float64(3))
	i = base.F64_mul(l4, base.F64_mul(c, h))
	j = base.F64_mul(l4, base.F64_mul(l4, h))
	k = base.F64_mul(l4, base.F64_mul(l4, l4))
	w = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	x = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	y = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	z = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	A = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(base.F64_add(base.F64_add(base.F64_mul(g, x), base.F64_mul(i, y)), base.F64_mul(j, z)), base.F64_mul(k, A))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(base.F64_add(base.F64_add(base.F64_mul(g, t), base.F64_mul(i, u)), base.F64_mul(v, j)), base.F64_mul(k, w))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return d
b:
	return 0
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
}
func Fn15197(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, d, e, g, h, r, i, s, t, c, u, v, w int32
	var x, y, z, f, A, B, j, k, C, D, E, l, F, G, H, I int32
	var n int64
	_ = B
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 666437190418438
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if d == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155169
	g = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if e == 0 {
		goto b
	}
	h = Fn17976(m, e, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155170
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	s = Fn25510(m, 82583304)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = Fn22907(m, s, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155171
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	f = Fn12483(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155172
	B = 0
	j = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	k = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	C = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if C&1 != 0 {
		goto c
	}
	Fn12095(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155174
	E = 0
	l = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if f == E {
		goto b
	}
	F = Fn12503(m, f, h, k, i, j, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 48
	return F
b:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn15544(m *base.Module, l0 int32) float64 {
	a := m.M
	var v, w, b, k, g, d, x, y, z, A, l, B, n, C, h, i int32
	var e, D, f, E, F, G, H, o, I, p, J, j, K, L, q int32
	var r, N, c, s, t, u float64
	_ = v
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	r = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_ne(r, float64(1.7976931348623157e+308)) != 0 {
		q = k
		u = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146927
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	d = Fn3618(m, g, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146930
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if 4294967279 < uint32(A+-5279) {
		n = d
		goto d
	}
	l = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	n = l
d:
	N = Fn15477(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146931
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = h
	c = N
	e = 1
e:
	D = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if D <= e {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146932
	f = Fn3618(m, i, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146935
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if 4294967279 < uint32(H+-5279) {
		p = f
		goto g
	}
	o = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	p = o
g:
	s = Fn15477(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146931
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if base.F64_lt(s, c) != 0 {
		goto h
	}
	t = c
i:
	if j != 0 {
		i = j
		c = t
		e = e + 1
		goto e
	}
b:
	Fn22909(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return u
f:
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = c
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = L
	u = c
	goto c
a:
	return float64(0)
h:
	t = s
	goto i
}
func Fn15571(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, f, n, e, w, x, g, y, z, o, c, h, A int32
	var B, i, C, D, p, j, d, q, E, F, k, G, H, r, l, I int32
	var s, J int32
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 348051264765953
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == t {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = n + 1
	w = Fn1709(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w <= e {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81039
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	y = Fn1702(m, g, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 94 {
		goto d
	}
	o = e
e:
	c = o
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81041
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	A = Fn1709(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A <= c {
		p = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81043
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	C = Fn1702(m, i, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	p = c + base.B2i32(C == 93)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81045
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto a
	}
	d = p
	q = j
g:
	E = Fn1709(m, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if d < E {
		goto h
	}
	s = -1
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return s
a:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
d:
	o = n + 2
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81047
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto a
	}
	G = Fn1702(m, k, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	switch G + -92 {
	case 0:
		goto j
	case 1:
		s = d
		goto i
	default:
		r = 1
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81045
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l != 0 {
		d = d + r
		q = l
		goto g
	}
	goto a
j:
	r = 2
	goto k
}
func Fn15573(m *base.Module, l0 int32) {
	a := m.M
	var o, p, b, q, c, r, s, t, d, u, i, v, j, w, e, x int32
	var k, y, z, l, n, f, A, B, g, C, D, E, h, F, G, H int32
	var I, J, K int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 348124279209985
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == o {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = Fn1709(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s <= r {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81056
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = Fn1702(m, d, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = i + -42
	if 21 < uint32(j) {
		goto d
	}
	if int32(1)<<(uint(j)%32)&2097155 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = w
e:
	n = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81060
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	A = Fn1709(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A <= n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81062
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = Fn1702(m, g, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 63 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81064
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = Fn1702(m, h, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 43 {
		goto c
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I + 1
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	if i != 123 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81058
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = Fn1730(m, e, 125, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if -1 < k {
		l = k
		goto e
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(z)
	goto c
}
func Fn15610(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, l, b, n, g, e, o, p, q, j, r, s, t, u, k, v int32
	var h, w, c, f, x, y, z, A, B, C, D, E, F, G, H, d int32
	var I, J int32
	i = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 111879603093506
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == i {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26050
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if 4294967293 < uint32(q+-1569) {
		d = e
		goto b
	}
	j = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto b
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 26051
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+100))
	k = m.T0[u].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26052
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	h = Fn15447(m, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26053
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 0 {
		goto e
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B + 1
	d = h
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return d
c:
	Fn22909(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26054
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if 4294967293 < uint32(F+-1569) {
		d = f
		goto b
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
	goto b
}
func Fn15686(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, g, p, d, c, q, h, i, e, r, j, s, t int32
	var u, v, w, k, x, y, z, A, B, C int32
	var f int64
	_ = l
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 428208239411206
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	g = Fn15722(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99701
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	c = Fn22911(m, 82954984)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99702
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4616189618054758400
	j = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99703
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	v = Fn13790(m, l1, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99705
	if d != 0 {
		goto b
	}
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
	return
b:
	Fn3599(m, d, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 48
	return
}
func Fn15867(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) int32 {
	a := m.M
	var l, n, b, o, p, f, q, c, h, i, d, j, k, e, r, s int32
	var t, g, u, v, w, x, y int32
	var z, A, B float64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161262
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	Fn15868(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161263
	f = Fn22911(m, 83101624)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161264
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161265
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h <= 0 {
		goto c
	}
	i = -8
	z = *(*float64)(unsafe.Add(a, uint32((c+19)&i+h<<3+i)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161266
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161267
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j <= 0 {
		goto c
	}
	k = -8
	A = *(*float64)(unsafe.Add(a, uint32((d+19)&k+j<<3+k)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161269
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+152))
	g = m.T0[t].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161270
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		goto d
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
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161271
	B = *(*float64)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn13485(m, f, z, base.F64_add(A, B))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return f
c:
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
func Fn16196(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	a := m.M
	var I, J, b, K, L, e, N, O, f, P, n, w, x, y, g, Q int32
	var R, S, T, h, z, o, A, p, q, U, B, r, C, s, V, W int32
	var t, u int64
	var X, i, j, Y, Z, aa, ab, c, ac, k, l, ad, ae, af, ag, d float64
	var D, ah, E, F, v, ai, G, H float64
	_ = I
	I = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	L = m.G0
	e = L - 16
	m.G0 = e
	t = int64(uint64(base.I64_reinterpret_f64(l1))>>32) & 2147483647
	if 1072243195 < uint64(t) {
		goto e
	}
	if uint64(t) < 1045430272 {
		c = l1
		goto a
	}
	X = Fn25647(m, l1, float64(0), 0)
	a = m.M
	c = X
a:
	m.G0 = e + 16
	O = m.G0
	f = O - 16
	m.G0 = f
	u = int64(uint64(base.I64_reinterpret_f64(l1))>>32) & 2147483647
	if 1072243195 < uint64(u) {
		goto f
	}
	if uint64(u) < 1044816030 {
		d = float64(1)
		goto b
	}
	ac = Fn25648(m, l1, float64(0))
	a = m.M
	d = ac
b:
	m.G0 = f + 16
	n = base.F64_gt(base.F64_abs(d), base.F64_abs(c))
	if n != 0 {
		goto g
	}
	w = 89442780
h:
	if n != 0 {
		goto i
	}
	x = 89442788
j:
	if n != 0 {
		goto k
	}
	D = c
l:
	if base.F64_gt(D, float64(0)) != 0 {
		goto m
	}
	y = x
n:
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if l2 == 0 {
		s = g
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188443
	ah = Fn16195(m, l0, l2, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188444
	R = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if R&1 != 0 {
		goto o
	}
	Fn16163(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188445
	T = 0
	h = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == T {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if z < 1 {
		s = g
		goto d
	}
	E = float64(2)
	if base.F64_lt(base.F64_abs(ah), E) != 0 {
		goto q
	}
	F = E
r:
	v = F
	o = g
	A = z
	p = (h + 15) & -4
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188446
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188447
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	ai = Fn16195(m, l0, l2, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	G = base.F64_abs(ai)
	B = base.F64_lt(G, v)
	if B != 0 {
		goto t
	}
	H = v
u:
	if B != 0 {
		goto v
	}
	r = o
w:
	C = A + -1
	if C != 0 {
		v = H
		o = r
		A = C
		p = p + 4
		goto s
	}
	s = r
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
	return s
e:
	if 2146435071 < uint64(t) {
		goto x
	}
	N = Fn25643(m, l1, e)
	a = m.M
	i = *(*float64)(unsafe.Add(a, uint32(e)+8))
	j = *(*float64)(unsafe.Add(a, uint32(e)))
	switch N & 3 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	}
	Y = Fn25647(m, j, i, 1)
	a = m.M
	c = Y
	goto a
x:
	c = base.F64_sub(l1, l1)
	goto a
A:
	ab = Fn25648(m, j, i)
	a = m.M
	c = base.F64_neg(ab)
	goto a
z:
	aa = Fn25647(m, j, i, 1)
	a = m.M
	c = base.F64_neg(aa)
	goto a
y:
	Z = Fn25648(m, j, i)
	a = m.M
	c = Z
	goto a
f:
	if 2146435071 < uint64(u) {
		goto B
	}
	P = Fn25643(m, l1, f)
	a = m.M
	k = *(*float64)(unsafe.Add(a, uint32(f)+8))
	l = *(*float64)(unsafe.Add(a, uint32(f)))
	switch P & 3 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	}
	ad = Fn25648(m, l, k)
	a = m.M
	d = ad
	goto b
B:
	d = base.F64_sub(l1, l1)
	goto b
E:
	ag = Fn25647(m, l, k, 1)
	a = m.M
	d = ag
	goto b
D:
	af = Fn25648(m, l, k)
	a = m.M
	d = base.F64_neg(af)
	goto b
C:
	ae = Fn25647(m, l, k, 1)
	a = m.M
	d = base.F64_neg(ae)
	goto b
g:
	w = 89442776
	goto h
i:
	x = 89442784
	goto j
k:
	D = d
	goto l
m:
	y = w
	goto n
p:
	Fn22909(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
q:
	F = float64(0)
	goto r
t:
	H = G
	goto u
v:
	r = q
	goto w
}
func Fn16609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, n, f, o, h, p, g, q, c, r, d int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 57743
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = Fn22911(m, 82754072)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57744
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn5665(m, e, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57745
	f = Fn22911(m, 83273712)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57746
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn17462(m, f, l0, h, e, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 57747
	g = Fn22911(m, 83274232)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57748
	c = Fn9338(m, g, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57749
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 82843552)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57750
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn7875(m, d, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57752
	if c != 0 {
		goto b
	}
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
b:
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+100))
	m.T0[x].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 57753
	Fn7880(m, d, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57754
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	A = Fn7755(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return A
}
func Fn16717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, q, r, s int32
	var t, u, v, e, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I int32
	_, _, _, _, _, _, _ = f, l, r, t, y, A, D
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62520
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62521
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62522
	k = *(*int32)(unsafe.Add(a, _consts[156]))
	l = Fn1723(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62523
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62524
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	o = *(*int32)(unsafe.Add(a, _consts[157]))
	d = Fn15667(m, l2, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62525
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = *(*int32)(unsafe.Add(a, _consts[158]))
	r = Fn1723(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62526
	t = Fn1723(m, c, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62527
	v = *(*int32)(unsafe.Add(a, _consts[159]))
	e = Fn15667(m, l2, v, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62528
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	x = *(*int32)(unsafe.Add(a, _consts[160]))
	y = Fn1723(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62529
	A = Fn1723(m, c, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62530
	C = *(*int32)(unsafe.Add(a, _consts[161]))
	D = Fn1723(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62531
	F = Fn1573(m, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 32
		return F
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16955(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var k, l, b, n, e, d, o, g, p, h, q, c, r, i, s, t int32
	var u, v, f, w, x, y, z int32
	var j int64
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if base.F64_lt(l1, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(l2, float64(0)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142461
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142463
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == 0 {
		goto b
	}
	d = Fn15495(m, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142465
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	g = Fn15501(m, d, base.F64_neg(l1))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142467
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	h = Fn15495(m, d, base.F64_sub(l2, l1))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142468
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	c = Fn22911(m, 83262824)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 48
	return c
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142470
	f = Fn22911(m, 82573472)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142471
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1610(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142472
	Fn22925(m, f)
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
func Fn16977(m *base.Module, l0 int32) {
	a := m.M
	var p, q, b, r, s, d, t, k, e, u, l, f, c, v, w, x int32
	var n, g, h, y, i, j, o, z, A, B, C int32
	var D float64
	_ = v
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 642187805065218
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	d = Fn16957(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149523
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if d == 0 {
		goto a
	}
	e = Fn16958(m, d, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149524
	if e == l {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149525
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149527
	c = *(*int32)(unsafe.Add(a, uint32(f)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[162]))
	x = *(*int32)(unsafe.Add(a, _consts[163]))
	if base.B2i32(c == w)|base.B2i32(c == x) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149529
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	h = Fn16975(m, g, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149530
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149532
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto a
	}
	o = Fn15501(m, j, D)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149534
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if h == 0 {
		goto a
	}
	Fn15496(m, h, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
b:
	return
a:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16996(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, e, f, u, v, i, j, k, g, w, x, l, n int32
	var o, h, y, p, q, z, A, B, C, D int32
	var c, d float64
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 642771920617473
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == r {
		goto b
	}
	f = Fn16991(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149659
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	c = Fn15477(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(c), float64(2.147483648e+09)) == 0 {
		goto c
	}
	k = base.I32_trunc_sat_f64_s(c)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 149660
	g = Fn16987(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149662
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	d = Fn15477(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
		goto e
	}
	o = base.I32_trunc_sat_f64_s(d)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 149663
	h = Fn22911(m, 82840616)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149665
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	p = o - k
	q = p >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149666
	z = Fn16985(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn7802(m, h, p^q-q, z+2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return h
b:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	if base.F64_gt(c, float64(0)) != 0 {
		goto g
	}
	i = -2147483648
h:
	if base.F64_ne(c, c) != 0 {
		goto i
	}
	j = i
j:
	k = j
	goto d
g:
	i = 2147483647
	goto h
i:
	j = 0
	goto j
e:
	if base.F64_gt(d, float64(0)) != 0 {
		goto k
	}
	l = -2147483648
l:
	if base.F64_ne(d, d) != 0 {
		goto m
	}
	n = l
n:
	o = n
	goto f
k:
	l = 2147483647
	goto l
m:
	n = 0
	goto n
}
func Fn17121(m *base.Module, l0 int32) float64 {
	a := m.M
	var s, t, b, u, v, e, w, x, y, z, A, h, i, B, j, k int32
	var f, C, l, n, g, D, E int32
	var o, F, d, c, p, q, r float64
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 638695996653570
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	e = Fn17100(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148709
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148710
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
c:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
e:
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if base.B2i32(A&-2 == 6552) == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	k = h
	f = e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148712
	o = Fn17122(m, f, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if base.F64_eq(o, float64(0)) != 0 {
		d = float64(0)
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148713
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 670749337583617
	g = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	F = *(*float64)(unsafe.Add(a, uint32(g)+32))
	d = base.F64_add(o, F)
h:
	c = float64(42)
	if base.F64_ne(c, c) != 0 {
		q = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto b
	}
	r = d
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 48
	return r
f:
	i = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148710
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if i == 0 {
		goto c
	}
	k = j
	f = i
	goto g
d:
	r = q
	goto i
b:
	if base.F64_ge(c, d) != 0 {
		goto j
	}
	p = d
k:
	q = p
	goto d
j:
	p = c
	goto k
}
func Fn17698(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, r, d, s, t, u, e, v, w, c, x int32
	var y, f, g, z, j, A, h, i, B, k, C, D, E int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 178286
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if p&1 != 0 {
		goto d
	}
	Fn17532(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178288
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == r {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+72))
	e = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178289
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 178290
	c = Fn22907(m, 82492552, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178291
	y = 0
	f = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == y {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 178292
	if g < 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z <= g {
		goto c
	}
	j = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(j+g<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178293
	A = 0
	h = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == A {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 178294
	if i < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B <= i {
		goto c
	}
	k = 2
	*(*int32)(unsafe.Add(a, uint32(j+i<<(uint(k)%32)))) = k
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return
a:
	return
c:
	Fn22930(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, i, g, q, e, r, s, t, c, u, j, d, v int32
	var w, k, x, y, z, f, A, B, h, C, D, E, F, G, l, H int32
	var I, J int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198680892145666
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	g = Fn3648(m, i, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if -1 < g {
		l = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46260
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	r = Fn25510(m, 83298680)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46261
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = Fn22907(m, r, t+1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46262
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = 0
	d = g ^ -1
	Fn1608(m, e, j, c, j, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 46263
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= d {
		goto d
	}
	k = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46265
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == k {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn1608(m, f, d, c, 0-g, A-d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 46266
	h = Fn22911(m, 83298936)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = base.I32_div_s(h-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	l = h
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return l
d:
	Fn22930(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn18310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, q, c, r, h, d, s, e, t, f, u, v, i, w int32
	var x, g, y, z, A, B, C, j, k, l, D, E, F, G, H, I int32
	var J, K, L int32
	var n int64
	_, _ = o, v
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 185757335552004
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	c = Fn22911(m, 83308112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43251
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	d = Fn18010(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43252
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn18010(m, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43253
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43254
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43255
	f = Fn18189(m, d, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = base.B2i32(f < 0)
	if f < 0 {
		goto c
	}
	i = 43257
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	w = Fn25510(m, 83298680)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = Fn22907(m, w, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = base.I32_div_s(g-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	j = (g + 15) & -4
	if f < 0 {
		goto e
	}
	k = d
f:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	if f < 0 {
		goto g
	}
	l = e
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43258
	D = Fn18188(m, h, g)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[4]))
		I = *(*int32)(unsafe.Add(a, _consts[5]))
		J = base.I32_div_s(c-I, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
		K = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = K
		m.G0 = b + 32
		return c
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = 43256
	goto d
e:
	k = e
	goto f
g:
	l = d
	goto h
}
func Fn18354(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, h, i, j, k, r, c, s, t, d, u, v, w int32
	var e, x, l, y, f, z, g, A, n, B, C, D, E, F, G int32
	_, _ = v, B
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 401996054003716
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	k = Fn1583(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93598
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93599
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93600
	d = Fn1572(m, c, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93601
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93602
	v = Fn1586(m, d, 47)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93603
	e = Fn1572(m, d, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93605
	if e == l {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[169]))
	f = Fn1572(m, e, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93607
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93609
	if g == n {
		goto b
	}
	B = Fn1586(m, g, 41)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 93610
	D = Fn1573(m, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 32
		return D
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18632(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, f, q, g, h, r, i, j, s, c, t, u, d int32
	var v, w, x, e, y, k, z, A, B, C, D, E, F, G int32
	var l int64
	_, _, _, _ = n, w, z, B
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 722649722388484
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	f = Fn1568(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168256
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn1583(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168257
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = Fn1583(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168258
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168259
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168260
	d = Fn1572(m, c, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168261
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168262
	w = Fn1586(m, d, 32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168263
	e = Fn1572(m, d, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168264
	if e == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168265
	z = Fn1586(m, e, 32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168266
	B = Fn1572(m, e, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 168267
	D = Fn1573(m, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 32
		return D
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, r, b, s, c, t, u, v, w, x, y, z, A int32
	var d, h, e, i, g, f, l, j, n, o, p, q, B float64
	k = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191146
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	if l3 == k {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191147
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	if l1 == 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191148
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l2 == 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191149
	e = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	f = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	c = Fn22911(m, 83102656)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191150
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = base.F64_sub(f, h)
	j = base.F64_sub(h, g)
	n = base.F64_sub(g, f)
	o = base.F64_add(base.F64_mul(e, l), base.F64_add(base.F64_mul(d, j), base.F64_mul(i, n)))
	p = base.F64_div(base.F64_add(base.F64_mul(l, base.F64_mul(e, e)), base.F64_add(base.F64_mul(base.F64_mul(d, d), j), base.F64_mul(n, base.F64_add(base.F64_mul(i, i), base.F64_mul(j, base.F64_sub(h, f)))))), base.F64_add(o, o))
	q = float64(0.5)
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_sub(base.F64_mul(base.F64_add(g, f), q), base.F64_mul(base.F64_div(base.F64_sub(d, e), base.F64_sub(f, g)), base.F64_sub(p, base.F64_mul(base.F64_add(d, e), q))))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = p
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191151
	B = Fn13602(m, c, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = B
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
a:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn18964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, p, b, q, c, r, s, t, e, u, i, j, k, d, v, w int32
	var x, y, f, z, l, g, A, B, C, D, E int32
	var n, o float64
	h = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 742170348748804
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == h {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+152))
	e = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172801
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	d = Fn13751(m, j, i, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172803
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+152))
	f = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172804
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172806
	n = *(*float64)(unsafe.Add(a, uint32(e)+16))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if f == l {
		goto b
	}
	g = Fn13587(m, f, float64(0), base.F64_add(n, n))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172808
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto b
	}
	o = float64(20)
	B = Fn13583(m, g, o, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return B
b:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn19016(m *base.Module, l0 float64, l1 float64) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, e, o, p, q, r, s, t, u int32
	var d, f, g float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 113561
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = Fn12007(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113562
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113563
	d = base.F64_add(l0, float64(-10))
	Fn12013(m, c, d, float64(0))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if base.F64_eq(l1, float64(0)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113564
	f = base.F64_mul(l1, float64(0.25))
	Fn12015(m, c, d, base.F64_sub(float64(10), f))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113565
	e = Fn22911(m, 83102656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113566
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = float64(10)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(d, f)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113567
	g = float64(0)
	Fn12153(m, c, e, f, g, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113569
	Fn12015(m, c, l0, float64(10))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113570
	Fn12015(m, c, d, float64(0))
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return c
	}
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113568
	Fn12015(m, c, d, float64(10))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, l, b, n, o, p, q, r, s, t, k, u, c, v, w, x int32
	var e, y, z, A, f, g, B, h, C, i, D, E, d, F, G int32
	_ = z
	j = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 194519
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194520
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[170]))
	p = Fn1952(m, l1, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194522
	r = *(*int32)(unsafe.Add(a, _consts[170]))
	s = Fn1709(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = Fn1703(m, l1, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194523
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194524
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194525
	x = *(*int32)(unsafe.Add(a, _consts[171]))
	e = Fn1572(m, c, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194527
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	z = Fn1572(m, e, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 194528
	g = Fn1573(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g == 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194529
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn19209(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h == 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194530
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn22911(m, 82574504)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194531
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1648(m, i, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = i
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return d
c:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn19376(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, o, d, p, q, r, s, f, t, u int32
	var g, v, w, x, y, e, z, h, A, B, C, D, E, F, G int32
	_ = r
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18808
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18809
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = Fn19375(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18810
	d = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18811
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18812
	r = Fn1586(m, d, n)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18813
	f = Fn1573(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18814
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1721(m, c, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18816
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	v = Fn1846(m, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn19337(m, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18817
	e = Fn22911(m, 83355544)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18818
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	A = *(*int32)(unsafe.Add(a, _consts[172]))
	Fn19355(m, e, A, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18819
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18820
	Fn19377(m, l0, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18821
	E = Fn1573(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return E
}
func Fn19527(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, f, k, c, l, n, o, p, q, d, e, r, s int32
	var t, u, v, g, w, x, y, z, A, B, C, D int32
	_, _, _ = s, u, y
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 19374
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	f = *(*int32)(unsafe.Add(a, _consts[173]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[173])) = f | 1
	Fn19510(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19375
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19376
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = *(*int32)(unsafe.Add(a, _consts[161]))
	Fn1721(m, c, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19377
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19378
	p = Fn1709(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 1 {
		goto d
	}
	d = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19379
	e = Fn1702(m, l0, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == 92 {
		goto f
	}
	if e != 34 {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19380
	s = Fn1586(m, c, 92)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19381
	u = Fn1586(m, c, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19378
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = d + 1
	w = Fn1709(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g < w {
		d = g
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19382
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	y = Fn1586(m, c, 34)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19383
	A = Fn1573(m, c)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return A
	}
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, c, s, t, u, v, g, w, h int32
	var i, x, d, y, e, z, A, B, f, C, j, D, E, F, G, H int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13670
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l4 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13671
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+100))
	c = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l4, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13674
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(v+-1775) < 2 {
		h = c
		goto c
	}
	g = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = g
c:
	i = Fn19924(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13675
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	d = Fn22911(m, 83378312)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13676
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn22911(m, 83347544)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13677
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn19194(m, e, i, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13678
	Fn19363(m, d, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13679
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn19368(m, d, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13680
	if f == j {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13681
	E = Fn19986(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return E
b:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn20465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, k, b, l, n, g, o, c, d, h, p, q, r, s, i, t int32
	var u, v, w, x, j, y, z, A, B, C, D, E, F, G int32
	var e float64
	_ = q
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 105453
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l4 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105454
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	n = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if n <= 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32((l4+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105455
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	e = Fn21108(m, g, float64(0))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105456
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105457
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	h = Fn1980(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105459
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == 0 {
		goto b
	}
	q = Fn4289(m, d, l1, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	j = s
e:
	if j != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 105461
	y = Fn1980(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = base.I32_div_s(l0-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = y
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return
c:
	Fn22930(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 105460
	i = Fn1980(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = i
	j = i
	goto e
}
func Fn20573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, f, k, l, n, o, p, q, c, r, s, t int32
	var u, v, w, g, x, y, d, z, A, B, C int32
	var D int64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106471
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[174]))
	if f&e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[174])) = f | 1
	Fn20574(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	l = *(*int32)(unsafe.Add(a, _consts[175]))
	if l0 == l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[176]))
	if l0 == n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106472
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106473
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	p = Fn2376(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return g
a:
	return 0
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106478
	d = Fn22911(m, 82581424)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106479
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	A = *(*int32)(unsafe.Add(a, _consts[177]))
	Fn1605(m, d, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106480
	Fn22925(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106474
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106475
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = Fn2377(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106476
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106477
	s = Fn2311(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if 64 <= s {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106481
	D = Fn2312(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106482
	v = Fn20575(m, l0, D)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = v
	goto e
}
func Fn20580(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, o, b, p, d, e, q, r, i, s, t, u, j, v, k, f int32
	var w, x, l, c, y, g, n, z, A, B, C, D, E, F int32
	_ = r
	h = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 422079321079810
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto b
	}
	e = Fn17649(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98274
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	r = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 422070731145216
	s = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if s&1 != 0 {
		j = i
		goto c
	}
	Fn18312(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j = u
c:
	v = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98276
	k = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if e == v {
		goto b
	}
	f = Fn17680(m, e, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98278
	x = 0
	l = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if f == x {
		goto b
	}
	c = Fn17681(m, f, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98279
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98281
	n = *(*int32)(unsafe.Add(a, uint32(g)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if c == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+100))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 48
	return C
b:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn20907(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var l, r, b, s, h, d, t, u, v, e, w, n, x, y, z, A int32
	var B, i, f, C, D, E, F, j, G, H, I, J, K int32
	var c, g, o, p, k, q float64
	l = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 775018258628610
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == l {
		goto b
	}
	d = Fn3477(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180449
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180450
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u < v {
		goto f
	}
	q = float64(0)
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return q
b:
	Fn22909(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
f:
	c = float64(0)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180451
	e = Fn3478(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180453
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = 0
	if e == n {
		i = n
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-6721) < 2 {
		i = e
		goto d
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = A
d:
	f = Fn20916(m, l0, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180455
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+152))
	j = m.T0[F].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180456
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	g = *(*float64)(unsafe.Add(a, uint32(j)+16))
	if base.F64_ne(c, c) != 0 {
		p = c
		goto e
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto c
	}
	k = g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180450
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if H < I {
		c = k
		goto h
	}
	q = k
	goto g
e:
	k = p
	goto i
c:
	if base.F64_ge(c, g) != 0 {
		goto j
	}
	o = g
k:
	p = o
	goto e
j:
	o = c
	goto k
}
func Fn20942(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var l, r, b, s, h, d, t, u, v, e, w, n, x, y, z, A int32
	var B, i, f, C, D, E, F, j, G, H, I, J, K int32
	var c, g, o, p, k, q float64
	l = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 773064048508930
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == l {
		goto b
	}
	d = Fn3477(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179994
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179995
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u < v {
		goto f
	}
	q = float64(0)
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return q
b:
	Fn22909(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
f:
	c = float64(0)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179996
	e = Fn3478(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179998
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = 0
	if e == n {
		i = n
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-1) < 2 {
		i = e
		goto d
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = A
d:
	f = Fn20867(m, l0, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180000
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+152))
	j = m.T0[F].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180001
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	g = *(*float64)(unsafe.Add(a, uint32(j)+8))
	if base.F64_ne(c, c) != 0 {
		p = c
		goto e
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto c
	}
	k = g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179995
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if H < I {
		c = k
		goto h
	}
	q = k
	goto g
e:
	k = p
	goto i
c:
	if base.F64_ge(c, g) != 0 {
		goto j
	}
	o = g
k:
	p = o
	goto e
j:
	o = c
	goto k
}
func Fn21346(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, i, o, e, p, d, f, j, q, r, s, t, g int32
	var u, v, h, w, x, y, z, A, c, B, C, D int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 32155
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	i = *(*int32)(unsafe.Add(a, _consts[180]))
	if i&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = i | 1
	Fn21347(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32156
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if e == p {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32157
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32158
	if f < 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q <= f {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+f<<2)))
	switch r + -1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 32164
	y = Fn1568(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return c
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	A = *(*int32)(unsafe.Add(a, _consts[182]))
	c = A
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32163
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	w = Fn3545(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32161
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	u = Fn3631(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 32159
	s = Fn21343(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
	goto c
}
func Fn21788(m *base.Module) int32 {
	a := m.M
	var t, u, b, v, l, w, f, x, d, y, z, n, e, A, B, C int32
	var o, c, D, E, h, p, F, q, i, j, g, k, G, r, H, I int32
	var J, K, L, N, s int64
	_, _ = A, B
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 91438
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	l = *(*int32)(unsafe.Add(a, _consts[183]))
	if l&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = l | 1
	Fn21773(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91439
	f = Fn22907(m, 82491528, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91440
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	d = Fn22911(m, 82678352)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91442
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	z = m.G0
	n = 16
	e = z - n
	m.G0 = e
	A = Fn25631(m, 82484268, e)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(e)))
	K = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	m.G0 = e + n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91443
	B = 0
	C = m.G0
	o = 16
	c = C - o
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 3264175144960
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	L = Fn25633(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = c + o
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = (K+J*1000000000^L)&281474976710655 ^ 25214903917
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91444
	if d == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h == 0 {
		goto b
	}
	p = h + -1
	if p < -3 {
		goto b
	}
	F = base.I32_div_s(p, int32(4))
	q = 0
	i = q
	j = q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91446
	N = *(*int64)(unsafe.Add(a, uint32(d)+8))
	s = N*25214903917 + 11
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s & 281474976710655
	g = i
	k = 0
f:
	if h <= g {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91447
	G = base.I32_wrap_i64(int64(uint64(s)>>16)) >> (uint(k) % 32)
	*(*uint8)(unsafe.Add(a, uint32(f+12+g))) = uint8(G)
g:
	r = k + 8
	if r != 32 {
		g = g + 1
		k = r
		goto f
	}
	if j != F {
		i = i + 4
		j = j + 1
		goto e
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return f
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21793(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, k, l, n, c, o, p, q, r, s, t, u, d int32
	var v, w, x, y, z, A, B, e, C, D, E, F, G, H, I, f int32
	var J, g, K, L, N, O int32
	var P int64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 193266
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = Fn25510(m, 82571160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = Fn22907(m, l, 3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193267
	P = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	p = Fn2076(m, P)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193268
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = Fn2054(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193269
	if k == 65535 {
		goto b
	}
	e = 110
c:
	C = Fn1902(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193270
	I = *(*int32)(unsafe.Add(a, _consts[184]))
	f = Fn2192(m, I, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193271
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn21396(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193273
	if l1 != 0 {
		goto d
	}
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	e = 102
	goto c
d:
	Fn21552(m, l1, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return
}
func Fn21952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, q, e, f, r, s, t, u, g, h, v, i, j int32
	var w, c, x, y, z, A, B, d, C, D, E, k, F int32
	var l float64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto d
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 206853
	if l1 == e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f == 0 {
		goto e
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206855
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = int32(*(*int8)(unsafe.Add(a, uint32(l1)+36)))
	j = Fn21953(m, l0, h, v, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206856
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = Fn22911(m, 83472496)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206857
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn21862(m, c, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 206858
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	A = Fn1927(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206859
	d = Fn22911(m, 83503736)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206860
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	l = float64(0.800000011920929)
	Fn22610(m, d, c, l, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = d
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return k
c:
	k = c
	goto g
b:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206854
	if l1 == g {
		goto b
	}
	goto f
a:
	return 0
}
func Fn22044(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, q, f, r, g, s, t, h, u, v int32
	var d, w, e, x, y, z, A, B int32
	var i, C, D, E, j float32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 894538608541699
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == k {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+100))
	f = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 208277
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208279
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = Fn22004(m, b, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208280
	C = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	D = Fn22243(m, h, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208281
	E = Fn22243(m, 3, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 208282
	d = Fn22911(m, 83480456)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208283
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn22911(m, 83480456)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208284
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn22045(m, e, f, base.F32_mul(i, float32(0.75)), base.F32_mul(C, D))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208285
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = base.F32_mul(i, float32(1.5))
	Fn22045(m, d, e, j, base.F32_add(j, base.F32_mul(E, float32(0.5))))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn22321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, c, n, d, o, p, f, q, g, r, h int32
	var s, t, u, v, w, x, y, z, A int32
	_ = i
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197241
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, _consts[185]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[185])) = e | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197242
	c = Fn22911(m, 83496800)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197243
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197244
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197245
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197246
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	q = *(*int32)(unsafe.Add(a, _consts[186]))
	g = 0
	Fn22530(m, d, l0, f, q, g, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197247
		h = *(*int32)(unsafe.Add(a, uint32(d)+20))
		s = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
		t = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 886180602183680
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[4]))
		w = *(*int32)(unsafe.Add(a, _consts[5]))
		x = base.I32_div_s(c-w, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
		y = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 48
		return c
	}
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn22329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, c, l, d, n, o, f, p, g, q, r int32
	var s, t, u, v, w, x, y int32
	_ = h
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198189
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, _consts[185]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[185])) = e | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198190
	c = Fn22911(m, 83496800)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198191
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198192
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198193
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198194
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198195
		g = *(*int32)(unsafe.Add(a, uint32(d)+20))
		q = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
		r = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 886180602183680
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = *(*int32)(unsafe.Add(a, _consts[5]))
		v = base.I32_div_s(c-u, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 48
		return c
	}
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn22331(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, c, l, d, n, o, f, p, g, q, r int32
	var s, t, u, v, w, x, y int32
	_ = h
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198249
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, _consts[185]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[185])) = e | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198250
	c = Fn22911(m, 83500128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198251
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198252
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198253
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198254
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198255
		g = *(*int32)(unsafe.Add(a, uint32(d)+20))
		q = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
		r = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 889650935758848
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = *(*int32)(unsafe.Add(a, _consts[5]))
		v = base.I32_div_s(c-u, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 48
		return c
	}
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn22333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, c, l, d, n, o, f, p, g, q, r int32
	var s, t, u, v, w, x, y int32
	_ = h
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198221
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, _consts[185]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[185])) = e | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198222
	c = Fn22911(m, 83499872)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198223
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198224
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198225
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198226
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198227
		g = *(*int32)(unsafe.Add(a, uint32(d)+20))
		q = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
		r = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 889693885431808
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = *(*int32)(unsafe.Add(a, _consts[5]))
		v = base.I32_div_s(c-u, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 48
		return c
	}
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn22411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, e, p, q, h, r, i, d, s, t, u int32
	var c, v, w, x, y, z, A, j, B, C, D, E, F, f, G, H int32
	var I int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 198287
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	g = *(*int32)(unsafe.Add(a, _consts[185]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[185])) = g | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198288
	e = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198289
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198290
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198291
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn22521(m, e, l0, h, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == i {
		f = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967294 <= uint32(u+-8061) {
		goto f
	}
	f = d
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return f
a:
	return 0
e:
	Fn22930(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198292
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83473872)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198294
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-8061) {
		j = d
		goto g
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z
g:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	f = c
	goto b
}
func Fn22412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, e, p, q, h, r, i, d, s, t, u int32
	var c, v, w, x, y, z, A, j, B, C, D, E, F, f, G, H int32
	var I int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 198295
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	g = *(*int32)(unsafe.Add(a, _consts[185]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[185])) = g | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198296
	e = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198297
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198298
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198299
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn22521(m, e, l0, h, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == i {
		f = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967294 <= uint32(u+-8061) {
		goto f
	}
	f = d
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return f
a:
	return 0
e:
	Fn22930(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198300
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83473872)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198302
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-8061) {
		j = d
		goto g
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z
g:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	f = c
	goto b
}
func Fn22413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, e, p, q, h, r, i, d, s, t, u int32
	var c, v, w, x, y, z, A, j, B, C, D, E, F, f, G, H int32
	var I int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 198303
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	g = *(*int32)(unsafe.Add(a, _consts[185]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[185])) = g | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198304
	e = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198305
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198306
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198307
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn22521(m, e, l0, h, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == i {
		f = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967294 <= uint32(u+-8061) {
		goto f
	}
	f = d
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return f
a:
	return 0
e:
	Fn22930(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198308
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83473872)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198310
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-8061) {
		j = d
		goto g
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z
g:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	f = c
	goto b
}
func Fn22414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, e, p, q, h, r, i, d, s, t, u int32
	var c, v, w, x, y, z, A, j, B, C, D, E, F, f, G, H int32
	var I int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 198311
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	g = *(*int32)(unsafe.Add(a, _consts[185]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[185])) = g | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198312
	e = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198313
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198314
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198315
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn22521(m, e, l0, h, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == i {
		f = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967294 <= uint32(u+-8061) {
		goto f
	}
	f = d
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return f
a:
	return 0
e:
	Fn22930(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198316
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83473872)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198318
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-8061) {
		j = d
		goto g
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z
g:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	f = c
	goto b
}
func Fn22492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, c, l, d, n, o, f, p, g, q, r int32
	var s, t, u, v, w, x, y int32
	_ = h
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199175
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, _consts[185]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[185])) = e | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199176
	c = Fn22911(m, 83502432)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199177
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199178
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199179
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199180
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199181
		g = *(*int32)(unsafe.Add(a, uint32(d)+20))
		q = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
		r = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 895268752982016
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = *(*int32)(unsafe.Add(a, _consts[5]))
		v = base.I32_div_s(c-u, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 48
		return c
	}
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn22615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, p, f, h, q, d, r, i, g, s, e, t, u int32
	var v, w, x, c, y, z, A, B, j, C, D int32
	var k int64
	_ = z
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206331
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206333
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	h = Fn21917(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206334
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	d = Fn22616(m, l1, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206335
	if d == i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206336
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206338
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+100))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, e, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	j = w
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 48
	return j
a:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206339
	c = Fn22911(m, 83490600)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206340
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 898807806033920
	Fn21921(m, c)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(c)+28)) = k
		*(*int64)(unsafe.Add(a, uint32(c)+20)) = k
		j = c
		goto d
	}
b:
	return 0
}
func Fn22645(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32) {
	a := m.M
	var e, r, b, s, t, c, u, v, w, x, y, z int32
	var f, A, g, h, B, C, D, E, F, G, i, j, H, I, J, K float64
	var k, L, l, N, n, O, P, Q, R, o, p, S, T, U, V, W float64
	var X float64
	var Y, d, q float32
	e = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 909686958194690
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	if l0 == e {
		goto a
	}
	Fn21924(m, l0, l1, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+64))
	if base.F64_eq(f, float64(0)) != 0 {
		goto c
	}
	A = *(*float64)(unsafe.Add(a, uint32(l0)+72))
	if base.F64_eq(A, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(f, float64(0)) == 0 {
		d = float32(0)
		goto d
	}
	Y = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	d = Y
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211804
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211805
	g = base.F64_promote_f32(base.F32_add(l2, d))
	h = base.F64_promote_f32(l3)
	B = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	C = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	D = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	*(*float64)(unsafe.Add(a, uint32(l1)+48)) = base.F64_add(B, base.F64_add(base.F64_mul(g, C), base.F64_mul(h, D)))
	E = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	F = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	G = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	*(*float64)(unsafe.Add(a, uint32(l1)+56)) = base.F64_add(E, base.F64_add(base.F64_mul(g, F), base.F64_mul(h, G)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211806
	i = *(*float64)(unsafe.Add(a, uint32(l0)+64))
	j = *(*float64)(unsafe.Add(a, uint32(l0)+72))
	H = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = base.F64_mul(i, H)
	I = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(l1)+24)) = base.F64_mul(i, I)
	J = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	*(*float64)(unsafe.Add(a, uint32(l1)+32)) = base.F64_mul(j, J)
	K = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	*(*float64)(unsafe.Add(a, uint32(l1)+40)) = base.F64_mul(j, K)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211808
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	q = float32(0)
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+100))
	m.T0[w].(func(*base.Module, int32, int32, float32, float32))(m, c, l1, q, q)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211809
	k = float64(1)
	L = *(*float64)(unsafe.Add(a, uint32(l0)+64))
	l = base.F64_div(k, L)
	N = *(*float64)(unsafe.Add(a, uint32(l0)+72))
	n = base.F64_div(k, N)
	O = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = base.F64_mul(l, O)
	P = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(l1)+24)) = base.F64_mul(l, P)
	Q = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	*(*float64)(unsafe.Add(a, uint32(l1)+32)) = base.F64_mul(n, Q)
	R = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	*(*float64)(unsafe.Add(a, uint32(l1)+40)) = base.F64_mul(n, R)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211810
	o = base.F64_promote_f32(base.F32_sub(base.F32_neg(l2), d))
	p = base.F64_promote_f32(base.F32_neg(l3))
	S = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	T = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	U = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	*(*float64)(unsafe.Add(a, uint32(l1)+48)) = base.F64_add(S, base.F64_add(base.F64_mul(o, T), base.F64_mul(p, U)))
	V = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	W = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	X = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	*(*float64)(unsafe.Add(a, uint32(l1)+56)) = base.F64_add(V, base.F64_add(base.F64_mul(o, W), base.F64_mul(p, X)))
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return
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
	return
}
func Fn22766(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, k, d, v, w, l, n, f, g, x, y, z, h, A int32
	var o, p, q, r, i, c, B, C, D, E, s, F, j, G, H, I int32
	var J, e, K, L int32
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = k + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w <= d {
		goto d
	}
	l = d
f:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 195171
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == n {
		goto c
	}
	g = Fn1846(m, f, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if uint32(g&-33+-65) < 26 {
		goto g
	}
	if g != 64 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if y == 0 {
		goto e
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h < A {
		l = h
		goto f
	}
e:
	if g == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o != d {
		q = o
		goto h
	}
	p = k + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	q = p
h:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 195173
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == r {
		goto c
	}
	c = Fn1854(m, i, d, q)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 195174
	C = *(*int32)(unsafe.Add(a, _consts[187]))
	D = Fn1714(m, C, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		e = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if F <= s {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 195176
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto c
	}
	G = Fn1846(m, j, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 32 {
		e = c
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I + 1
	e = c
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[112]))
	e = J
	goto b
a:
	return 0
}
func Fn22943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, b, t, u, f, g, h, i, j, k, l, n, o, p, v int32
	var w, x, y, c, O, z, q, A, r, s, B, e, C, D, E, F int32
	var G, P, H, Q, d, R, I, S, T, U, V, J, K, W int32
	L = 0
	N = m.G0
	b = N - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if l0 == L {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 21405
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if l0 != 0 {
		goto c
	}
	x = 32
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21406
	y = base.I32_div_s(l1-x+31, l1)
	c = Fn22907(m, 82491784, y)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	z = (y + -1) * l1
	if z < 0 {
		goto e
	}
	q = int32(1) << (uint(l1) % 32)
	A = -1
	r = (c + 13) & -2
	s = z
	B = A
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21408
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = int32(uint32(l0)>>(uint(s)%32)) & int32(int64(q)+int64(A))
	if 9 < uint32(e) {
		goto g
	}
	C = 48
h:
	if uint32(int32(int64(q)+int64(int32(-2)))) < 35 {
		goto i
	}
	D = 0
j:
	if -1 < e {
		goto k
	}
	E = 0
l:
	if e < q {
		goto m
	}
	F = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21407
	G = B + 1
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P <= G {
		goto o
	}
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(F)
	H = s - l1
	if -1 < H {
		r = r + 2
		s = H
		B = G
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21409
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Q = *(*int32)(unsafe.Add(a, _consts[188]))
	d = Fn22908(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[188]))
	if I == 0 {
		goto p
	}
	base.MemoryFill(m, d, int32(0), I)
p:
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32(82575928-S) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21410
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1720(m, d, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = U
	K = d
q:
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return K
o:
	Fn22930(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = *(*int32)(unsafe.Add(a, _consts[189]))
	J = t
	K = V
	goto q
c:
	u = 16
	f = int32(uint32(l0) >> (uint(u) % 32))
	if f != 0 {
		goto r
	}
	g = 0
s:
	if f != 0 {
		goto t
	}
	h = l0
u:
	i = int32(uint32(h) >> 8)
	if i != 0 {
		goto v
	}
	j = g
w:
	if i != 0 {
		goto x
	}
	k = h
y:
	l = int32(uint32(k) >> 4)
	if l != 0 {
		goto z
	}
	n = j
A:
	if l != 0 {
		goto B
	}
	o = k
C:
	p = int32(uint32(o) >> 2)
	if p != 0 {
		goto D
	}
	v = n
E:
	if p != 0 {
		goto F
	}
	w = o
G:
	x = 31 - (v | base.B2i32(1 < uint32(w)))
	goto d
r:
	g = u
	goto s
t:
	h = f
	goto u
v:
	j = g | 8
	goto w
x:
	k = i
	goto y
z:
	n = j | 4
	goto A
B:
	o = l
	goto C
D:
	v = n | 2
	goto E
F:
	w = p
	goto G
a:
	return 0
g:
	C = 87
	goto h
i:
	D = (C + e) & 65535
	goto j
k:
	E = D
	goto l
m:
	F = E
	goto n
}
func Fn22944(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var P, Q, b, w, x, R, k, S, l, T, n, U, o, V, y, z int32
	var A, c, W, B, p, C, q, r, D, e, E, F, G, H, I, X int32
	var J, Y, d, Z, K, aa, ab, ac, ad, L, N, ae int32
	var f, s, g, t, h, u, i, v, j, O int64
	_, _, _, _, _, _ = P, R, S, T, U, V
	P = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if l0 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 21411
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if base.B2i32(l0 == 0) == x {
		goto c
	}
	z = 64
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21412
	A = base.I32_div_s(l1-z+63, l1)
	c = Fn22907(m, 82491784, A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	B = (A + -1) * l1
	if B < 0 {
		goto e
	}
	p = int32(1) << (uint(l1) % 32)
	C = -1
	q = (c + 13) & -2
	r = B
	D = C
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21414
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = int32(int64(p)+int64(C)) & base.I32_wrap_i64(int64(uint64(l0)>>(uint(base.I64_extend_i32_u(r))%64)))
	if 9 < uint32(e) {
		goto g
	}
	E = 48
h:
	if uint32(int32(int64(p)+int64(int32(-2)))) < 35 {
		goto i
	}
	F = 0
j:
	if -1 < e {
		goto k
	}
	G = 0
l:
	if e < p {
		goto m
	}
	H = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21413
	I = D + 1
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X <= I {
		goto o
	}
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(H)
	J = r - l1
	if -1 < J {
		q = q + 2
		r = J
		D = I
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21415
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Y = *(*int32)(unsafe.Add(a, _consts[188]))
	d = Fn22908(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[188]))
	if K == 0 {
		goto p
	}
	base.MemoryFill(m, d, int32(0), K)
p:
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32(82575928-aa) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21416
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1720(m, d, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = ac
	N = d
q:
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return N
o:
	Fn22930(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = *(*int32)(unsafe.Add(a, _consts[189]))
	L = w
	N = ad
	goto q
c:
	f = int64(uint64(l0) >> 32)
	R = base.B2i32(f == 0)
	if f == 0 {
		goto r
	}
	k = 32
s:
	if f == 0 {
		goto t
	}
	s = f
u:
	g = int64(uint64(s) >> 16)
	S = base.B2i32(g == 0)
	if g == 0 {
		goto v
	}
	l = k | 16
w:
	if g == 0 {
		goto x
	}
	t = g
y:
	h = int64(uint64(t) >> 8)
	T = base.B2i32(h == 0)
	if h == 0 {
		goto z
	}
	n = l | 8
A:
	if h == 0 {
		goto B
	}
	u = h
C:
	i = int64(uint64(u) >> 4)
	U = base.B2i32(i == 0)
	if i == 0 {
		goto D
	}
	o = n | 4
E:
	if i == 0 {
		goto F
	}
	v = i
G:
	j = int64(uint64(v) >> 2)
	V = base.B2i32(j == 0)
	if j == 0 {
		goto H
	}
	y = o | 2
I:
	if j == 0 {
		goto J
	}
	O = j
K:
	z = 63 - (y | base.B2i32(1 < uint64(O)))
	goto d
r:
	k = 0
	goto s
t:
	s = l0
	goto u
v:
	l = k
	goto w
x:
	t = s
	goto y
z:
	n = l
	goto A
B:
	u = t
	goto C
D:
	o = n
	goto E
F:
	v = u
	goto G
H:
	y = o
	goto I
J:
	O = v
	goto K
a:
	return 0
g:
	E = 87
	goto h
i:
	F = (E + e) & 65535
	goto j
k:
	G = F
	goto l
m:
	H = G
	goto n
}
func Fn22991(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, e, n, o, c, p, q, f, r, s, g int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, d, H int32
	var I int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l0 == h {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = k + l<<3
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if 4294967293 < uint32(n+-1771) {
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 93635
	o = *(*int32)(unsafe.Add(a, _consts[190]))
	c = Fn22908(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	f = *(*int32)(unsafe.Add(a, _consts[190]))
	if f == q {
		goto e
	}
	base.MemoryFill(m, c, int32(0), f)
e:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(83520760-s) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93636
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l0 == r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93637
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn22992(m, c, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93638
	v = *(*int32)(unsafe.Add(a, _consts[191]))
	w = Fn25510(m, 83521016)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn22907(m, w, v+1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	d = c
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return d
f:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 93639
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if 4294967293 < uint32(E+-1771) {
		d = l0
		goto b
	}
	F = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		d = F
		goto b
	}
a:
	return 0
}
func Fn23001(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var l, n, b, o, e, c, p, q, i, f, j, r, s, t, g, k int32
	var u, v, h, w, x, d, y, z, A int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 394978077442049
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	c = Fn3422(m, e, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	if -1 < c {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91964
	if e == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c^-1 < q {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91965
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91966
	if c == -1 {
		goto b
	}
	j = -2 - c
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if r <= j {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+j<<2)))
	d = s
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return d
b:
	Fn22930(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91969
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91970
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if w <= c {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32((h+15)&-4+c<<2)))
	d = x
	goto c
d:
	return 0
f:
	if c != -1 {
		goto h
	}
	d = 0
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = t
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91967
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91968
	k = -2 - c
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if u <= k {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32((g+15)&-4+k<<2)))
	d = v
	goto c
}
func Fn23135(m *base.Module, l0 int32) {
	a := m.M
	var F, n, G, o, g, H, p, q, r, I, J, s, K, L, N, t int32
	var O, u, h, P, Q, v, R, S, T, U, V, W, X, i, Y, w int32
	var Z int32
	var j, aa, b, e, ab, ac, ad, c, ae, af, f, x, k, y, d, z int64
	var A, B, ag, C, D, l, ah, E, ai, aj int64
	_ = L
	Fn23136(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	j = 0
	if l0 == 0 {
		b = j
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[192]))
	if n < 1 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[193]))
	o = n
	g = G
f:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if l0 == p {
		b = j
		goto a
	}
	if l0+8 <= p {
		b = j
		goto a
	}
	q = o + -1
	if q != 0 {
		o = q
		g = g + 4
		goto f
	}
e:
	r = *(*int32)(unsafe.Add(a, _consts[194]))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if I != 0 {
		s = l0
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = l0 - J
g:
	aa = *(*int64)(unsafe.Add(a, _consts[195]))
	b = aa + base.I64_extend_i32_s(s)
a:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[196])))
	if K != 0 {
		goto h
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[197]))
	t = N + 1
	*(*int32)(unsafe.Add(a, _consts[197])) = t
	if t < 2 {
		goto c
	}
	e = *(*int64)(unsafe.Add(a, _consts[195]))
	if e < b {
		goto i
	}
	ab = int64(*(*int32)(unsafe.Add(a, _consts[198])))
	ac = base.I64_div_s(e, int64(2))
	if e-ab <= ac {
		goto c
	}
i:
	O = 0
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[196])) = uint8(u)
	ad = base.I64_div_s(e, int64(2048))
	h = base.I32_wrap_i64(ad) + u
	if h == O {
		goto j
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, Q, P, h)
j:
	v = h << 1
	if v == 0 {
		goto k
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[199]))
	base.MemoryFill(m, S, R, v)
k:
	Fn23136(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
h:
	U = 0
	*(*int32)(unsafe.Add(a, _consts[197])) = U
c:
	V = 0
	*(*uint8)(unsafe.Add(a, _consts[196])) = uint8(V)
	c = *(*int64)(unsafe.Add(a, _consts[195]))
	ae = base.I64_div_s(c, int64(2))
	af = int64(*(*int32)(unsafe.Add(a, _consts[198])))
	f = c - af
	if c < b {
		goto l
	}
	if f <= ae {
		goto m
	}
l:
	x = f << 1
	if x < b {
		goto n
	}
	k = x
o:
	y = *(*int64)(unsafe.Add(a, _consts[200]))
	if k < y {
		goto p
	}
	d = y
q:
	if d == c {
		goto d
	}
	z = 8
	A = base.I64_rem_s(d, z)
	if A == 0 {
		goto r
	}
	B = d - A + z
s:
	E = B
t:
	Fn23138(m, E)
	a = m.M
d:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[193]))
	i = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, _consts[201])) = i
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, _consts[202])) = i + Y
	ai = *(*int64)(unsafe.Add(a, _consts[195]))
	aj = base.I64_div_s(ai, int64(2048))
	w = base.I32_wrap_i64(aj) + 1
	if w == W {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, Z, int32(1), w)
u:
	return
b:
	return
m:
	ag = base.I64_div_s(c, int64(4))
	if ag <= f {
		goto d
	}
	C = f * 3
	D = *(*int64)(unsafe.Add(a, _consts[203]))
	if D < C {
		goto v
	}
	l = D
w:
	ah = base.I64_rem_s(l, int64(8))
	E = l - ah
	goto t
n:
	k = b
	goto o
p:
	d = k
	goto q
r:
	B = d
	goto s
v:
	l = C
	goto w
}
func Fn23244(m *base.Module) {
	a := m.M
	var j, k, b, l, n, d, o, p, f, g, q, r, s, t, u, v int32
	var w, c, x, y, h, z, A, B, C, D, E, F, G, e, H, I int32
	var J, K, L, N, i, O int32
	_, _ = j, v
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 36250
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = *(*int32)(unsafe.Add(a, _consts[204]))
	d = Fn22908(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[204]))
	if f == p {
		goto b
	}
	base.MemoryFill(m, d, int32(0), f)
b:
	g = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32(83532488-q) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36251
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = *(*int32)(unsafe.Add(a, _consts[205]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = base.I32_div_s(d-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	v = 0
	*(*int32)(unsafe.Add(a, _consts[206])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 36252
	w = *(*int32)(unsafe.Add(a, _consts[204]))
	c = Fn22908(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	h = *(*int32)(unsafe.Add(a, _consts[204]))
	if h == y {
		goto c
	}
	base.MemoryFill(m, c, int32(0), h)
c:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(83532488-A) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36253
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	B = *(*int32)(unsafe.Add(a, _consts[207]))
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = base.I32_div_s(c-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, _consts[208])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36254
	F = Fn25510(m, 83532488)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = Fn22907(m, F, 2)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = 0
		J = *(*int32)(unsafe.Add(a, _consts[206]))
		K = *(*int32)(unsafe.Add(a, _consts[4]))
		L = *(*int32)(unsafe.Add(a, _consts[5]))
		N = base.I32_div_s(e-L, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(I)
		i = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(i))) = J
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[209])) = e
		O = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = O
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn23256(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, d, l, c, n, o, p, q, r, s, t int32
	var u, v, w, e, x, f, y, z, A, B, C, D, E, F, G, H int32
	var I int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33664
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn25510(m, 82571160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn22907(m, j, 10)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = (d + 15) & -4
	n = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.I32_div_s(d-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	t = *(*int32)(unsafe.Add(a, _consts[211]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	v = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33665
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	w = *(*int32)(unsafe.Add(a, _consts[213]))
	e = Fn22908(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[213]))
	if f == 0 {
		goto b
	}
	base.MemoryFill(m, e, int32(0), f)
b:
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e))) = int32(uint32(82646704-y) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33666
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3419(m, e)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[4]))
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		D = base.I32_div_s(d-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
		E = *(*int32)(unsafe.Add(a, _consts[214]))
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
		F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
		G = *(*int32)(unsafe.Add(a, _consts[215]))
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
		H = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn23607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, f, p, q, r, s, c, g, d, t, h, i, j int32
	var u, v, w, k, x, y, e, z, A, B int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37070
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	f = *(*int32)(unsafe.Add(a, _consts[216]))
	if f&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[216])) = f | 1
	Fn23481(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37071
	q = *(*int32)(unsafe.Add(a, _consts[217]))
	Fn23484(m, q, l2, 2, 3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37072
	if l2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s <= 1 {
		goto b
	}
	c = (l2 + 15) & -4
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37074
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	d = Fn23494(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37075
	if h <= 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37076
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = Fn23495(m, i, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37077
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v <= 2 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = w
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return e
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37078
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37079
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	x = Fn24479(m, k, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
	goto c
}
func Fn23736(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) {
	a := m.M
	var l, n, b, g, h, o, c, p, q, i, r, d, s, t, j, u int32
	var e, v, w, k, x, f, y, z, A int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if 23 < uint64(l0) {
		goto c
	}
	if 59 < uint64(l1) {
		goto d
	}
	if 59 < uint64(l2) {
		goto e
	}
	if uint64(l3) <= 999999 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32902
	h = *(*int32)(unsafe.Add(a, _consts[218]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	o = *(*int32)(unsafe.Add(a, _consts[220]))
	c = Fn24163(m, h, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32904
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	Fn22925(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32911
	k = *(*int32)(unsafe.Add(a, _consts[218]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	x = *(*int32)(unsafe.Add(a, _consts[219]))
	f = Fn24163(m, k, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32913
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	Fn22925(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32908
	j = *(*int32)(unsafe.Add(a, _consts[218]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	u = *(*int32)(unsafe.Add(a, _consts[221]))
	e = Fn24163(m, j, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32910
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	Fn22925(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32905
	i = *(*int32)(unsafe.Add(a, _consts[218]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	r = *(*int32)(unsafe.Add(a, _consts[222]))
	d = Fn24163(m, i, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32907
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	Fn22925(m, d)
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
func Fn23743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, g, h, s, c, t, u, d, v, w, e int32
	var x, y, z, i, j, A, f, B, k, C, D, E, F, G int32
	var l int64
	_, _ = n, y
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 141613661683716
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = Fn24207(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32973
	g = *(*int32)(unsafe.Add(a, _consts[223]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	h = Fn24180(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32974
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32975
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32976
	d = Fn1572(m, c, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32978
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[224]))
	e = Fn1572(m, d, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32980
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	y = Fn1572(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32981
	j = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32982
	f = Fn24163(m, g, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32984
	if f == k {
		goto b
	}
	Fn22925(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32985
	D = Fn24209(m, l0)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 32
		return D
	}
a:
	return 0
}
func Fn23915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, o, p, d, q, r, s, t, u, v int32
	var w, e, f, x, y, z, g, A, B, C, D int32
	var h int64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 85229331021828
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if l1 == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19845
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19846
	l = Fn25510(m, 82571160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d = Fn22907(m, l, o+p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l5 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if l4 != r {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if -1 < s {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if -1 < t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19847
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1608(m, l2, l3, d, 0, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if e < 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19849
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	x = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Fn1608(m, f, 0, d, x, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19850
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn23904(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19851
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	A = Fn23907(m, l0, c, d, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return A
c:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19848
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn23920(m, b, l1, d, l2, l3, l4, l5, l6)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn24493(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, e, r, h, s, d, t, u, v, f, w int32
	var g, x, i, y, z, j, A, k, B, C, D, E, F int32
	var l int64
	_ = y
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 97701916049413
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	c = Fn24488(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22749
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = Fn22911(m, 83700952)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22750
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	h = Fn1583(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22751
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	d = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22752
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Fn1584(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22753
	v = *(*int32)(unsafe.Add(a, _consts[225]))
	f = Fn1572(m, d, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22755
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22757
	if g == i {
		goto b
	}
	y = Fn1586(m, g, 39)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22758
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	j = Fn1573(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22759
	if c == k {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 22760
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn24404(m, e, j, B, C)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 48
		return e
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, k, b, l, n, c, f, o, g, d, p, q, h, i, r, s int32
	var j, t, u, v int32
	var w int64
	e = 0
	k = m.G0
	b = k - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 151298812936196
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l2 == e {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n < 2 {
		goto c
	}
	c = (l2+15)&-4 + 4
	f = 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35228
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35229
	o = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 150379689934849
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	if d == o {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35230
	if l0 == p {
		goto a
	}
	w = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35231
	Fn23673(m, l0, w)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35232
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35233
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	i = Fn24545(m, l0, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35234
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Fn24450(m, l1, i, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35227
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	j = f + 1
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j < t {
		c = c + 4
		f = j
		goto d
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 64
	return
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
	return
}
func Fn24716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, r, s, g, t, h, u, v, w, i, e int32
	var f, d, j, x, y, z, A, B, C, k, D, E, F int32
	var l int64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 517358875574276
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = Fn22911(m, 83712392)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120458
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	r = Fn25510(m, 82571160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = Fn22907(m, r, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120459
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	if l0 < 1 {
		goto c
	}
	i = 0
	e = i
	f = i
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120460
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120461
	j = Fn24717(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120462
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120463
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y <= f {
		goto e
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = base.I32_div_s(d-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4+e))) = j
	k = f + 1
	if l0 != k {
		e = e + 4
		f = k
		goto d
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return c
a:
	return 0
e:
	Fn22930(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24725(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, l, g, n, e, o, p, q, f, r, s int32
	var t, u, c, v, w, x, y, z, A, B, C, D, E, F int32
	_, _, _, _ = s, w, y, A
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 517187076882435
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == h {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120418
	g = Fn1583(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120419
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	e = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120420
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120421
	q = *(*int32)(unsafe.Add(a, _consts[226]))
	f = Fn1572(m, e, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120422
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120423
	s = Fn1626(m, f, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120424
	u = *(*int32)(unsafe.Add(a, _consts[227]))
	c = Fn1572(m, f, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120425
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120426
	w = Fn1626(m, c, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120427
	y = Fn1586(m, c, 93)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120428
	A = Fn1572(m, c, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 120429
	C = Fn1573(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return C
b:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn25171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, F, f, g, h, j, k, l, n, o, G, H, p, q, e, r int32
	var s, I, t, u, v, J, K, w, x, c, y, i, L, z, A, B int32
	var N, C, D, E, O, P, d int32
	b = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if !(b < 0) {
		F = (b + l2) & 127
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
		return 1
	}
	f = 1
	if uint32(b) < 4294967232 {
		d = f
		goto a
	}
	g = l2&32767 - l2&32768 + 16777216
	h = b & 255
	if 4294967263 < uint32(b) {
		goto b
	}
	if l1 < 2 {
		d = f
		goto a
	}
	j = 6
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	l = 63
	n = h<<(uint(j)%32)&1984 | k&l + g
	o = 192
	G = n&l | k&o
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(G)
	H = int32(uint32(n)>>(uint(j)%32))&31 | o
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	return 2
a:
	return d
b:
	if 4294967279 < uint32(b) {
		goto c
	}
	if l1 < 3 {
		d = l1
		goto a
	}
	p = 12
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	e = 63
	r = h<<(uint(p)%32)&61440 + g + q&e
	s = 192
	I = r&e | q&s
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(I)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	u = 6
	v = r + t&e<<(uint(u)%32)
	J = int32(uint32(v)>>(uint(u)%32))&e | t&s
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(J)
	K = int32(uint32(v)>>(uint(p)%32))&15 | 224
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	return 3
c:
	if 4294967287 < uint32(b) {
		d = f
		goto a
	}
	if l1 < 4 {
		d = l1
		goto a
	}
	w = 18
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	c = 63
	y = h<<(uint(w)%32)&1835008 + g + x&c
	i = 192
	L = y&c | x&i
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(L)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	A = 6
	B = y + z&c<<(uint(A)%32)
	N = int32(uint32(B)>>(uint(A)%32))&c | z&i
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(N)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	D = 12
	E = B + C&c<<(uint(D)%32)
	O = int32(uint32(E)>>(uint(D)%32))&c | C&i
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(O)
	P = int32(uint32(E)>>(uint(w)%32))&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	d = 4
	goto a
}
func Fn25235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.M
	var f, o, i, p, b, a, q, g, r, s, t, j, u, v, w, x int32
	var y, z, A, h, B, k, l, e, c, n, C, D, E, F, G, H int32
	var I, J, K int32
	if l3 == 255 {
		if l1 < 1 {
		} else {
			h = l0
			B = l1
			k = l2
			for {
				l = *(*int32)(unsafe.Add(d, uint32(h)))
				e = 8
				c = 16711935
				n = *(*int32)(unsafe.Add(d, uint32(k)))
				C = 24
				D = int32(uint32(n) >> (uint(C) % 32))
				E = -1
				F = int32(uint32(l^E) >> (uint(C) % 32))
				G = int32(uint32(l)>>(uint(e)%32))&c*D + int32(uint32(n)>>(uint(e)%32))&c*F
				H = 8388736
				I = F*(n&c) + l&c*D
				*(*int32)(unsafe.Add(d, uint32(h))) = (G+int32(uint32(G)>>(uint(e)%32))&c+H)&-16711936 | int32(uint32(I+int32(uint32(I)>>(uint(e)%32))&c+H)>>(uint(e)%32))&c
				J = 4
				K = B + E
				if K != 0 {
					h = h + J
					B = K
					k = k + J
					continue
				}
				break
				break
			}
		}
	} else {
		if l1 < 1 {
		} else {
			f = l0
			o = l1
			i = l2
			for {
				p = *(*int32)(unsafe.Add(d, uint32(i)))
				b = 8
				a = 16711935
				q = int32(uint32(p)>>(uint(b)%32)) & a * l3
				g = 8388736
				r = q + int32(uint32(q)>>(uint(b)%32))&a + g
				s = 24
				t = int32(uint32(r)>>(uint(s)%32)) - l3 + 255
				j = *(*int32)(unsafe.Add(d, uint32(f)))
				u = p & a * l3
				v = -1
				w = int32(uint32(j^v) >> (uint(s) % 32))
				x = t*(j&a) + int32(uint32(u+int32(uint32(u)>>(uint(b)%32))&a+g)>>(uint(b)%32))&a*w
				y = t*(int32(uint32(j)>>(uint(b)%32))&a) + int32(uint32(r)>>(uint(b)%32))&a*w
				*(*int32)(unsafe.Add(d, uint32(f))) = int32(uint32(x+int32(uint32(x)>>(uint(b)%32))&a+g)>>(uint(b)%32))&a | (y+int32(uint32(y)>>(uint(b)%32))&a+g)&-16711936
				z = 4
				A = o + v
				if A != 0 {
					f = f + z
					o = A
					i = i + z
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn25236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.M
	var f, q, i, r, b, a, s, g, t, j, k, u, v, w, x, y int32
	var z, A, B, h, C, l, n, e, c, o, p, D, E, F, G, H int32
	var I, J, K int32
	if l3 == 255 {
		if l1 < 1 {
		} else {
			h = l0
			C = l1
			l = l2
			for {
				n = *(*int32)(unsafe.Add(d, uint32(l)))
				e = 8
				c = 16711935
				o = *(*int32)(unsafe.Add(d, uint32(h)))
				p = -1
				D = 24
				E = int32(uint32(o^p) >> (uint(D) % 32))
				F = int32(uint32(n^p) >> (uint(D) % 32))
				G = int32(uint32(n)>>(uint(e)%32))&c*E + int32(uint32(o)>>(uint(e)%32))&c*F
				H = 8388736
				I = F*(o&c) + n&c*E
				*(*int32)(unsafe.Add(d, uint32(h))) = (G+int32(uint32(G)>>(uint(e)%32))&c+H)&-16711936 | int32(uint32(I+int32(uint32(I)>>(uint(e)%32))&c+H)>>(uint(e)%32))&c
				J = 4
				K = C + p
				if K != 0 {
					h = h + J
					C = K
					l = l + J
					continue
				}
				break
				break
			}
		}
	} else {
		if l1 < 1 {
		} else {
			f = l0
			q = l1
			i = l2
			for {
				r = *(*int32)(unsafe.Add(d, uint32(i)))
				b = 8
				a = 16711935
				s = int32(uint32(r)>>(uint(b)%32)) & a * l3
				g = 8388736
				t = s + int32(uint32(s)>>(uint(b)%32))&a + g
				j = *(*int32)(unsafe.Add(d, uint32(f)))
				k = -1
				u = 24
				v = int32(uint32(j^k) >> (uint(u) % 32))
				w = int32(uint32(t^k) >> (uint(u) % 32))
				x = int32(uint32(t)>>(uint(b)%32))&a*v + w*(int32(uint32(j)>>(uint(b)%32))&a)
				y = r & a * l3
				z = w*(j&a) + int32(uint32(y+int32(uint32(y)>>(uint(b)%32))&a+g)>>(uint(b)%32))&a*v
				*(*int32)(unsafe.Add(d, uint32(f))) = (x+int32(uint32(x)>>(uint(b)%32))&a+g)&-16711936 | int32(uint32(z+int32(uint32(z)>>(uint(b)%32))&a+g)>>(uint(b)%32))&a
				A = 4
				B = q + k
				if B != 0 {
					f = f + A
					q = B
					i = i + A
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn25241(m *base.Module, l0 int32) {
	a := m.M
	var u, v, d, aq, b, c, o, ar, p, as, G, H, q, w, at, I int32
	var j, k, h, au, x, f, y, J, z, A, K, B, L, N, r, O int32
	var P, Q, R, S, T, U, V, C, s, av, W, aw, D, l, ax, ay int32
	var az, X, Y, Z, aa, ab, aA, aB, ac, e, g, ad, ae, t, E, aC int32
	var af, n, aD, ag, aE, aF, aG, ah, ai, aj, ak, al, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ int32
	var i, aR, aS, aT, aU, aV, aW, aX, F, am, an, ao, ap int64
	var aY, aZ, a0 float32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u != 0 {
		goto e
	}
	v = 0
	d = Fn83(m, 132)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 1092616192
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 4575657221408423936
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 1065353216
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 4575657222473777152
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = i
	Fn25406(m, d+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = v
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = 4575657222503137280
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = 12884901888
	b = d
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ar + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = as + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	aR = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*float32)(unsafe.Add(a, uint32(c)+64))
	*(*float32)(unsafe.Add(a, uint32(b)+64)) = aY
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if H == G {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if q < 1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < q {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	X = H
	Y = q
	Z = at
	aa = 0
j:
	ab = Y << 2
	if ab == 0 {
		goto k
	}
	base.MemoryCopy(m, Z+aa<<2, X, ab)
k:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA + aB
c:
	ac = 80
	e = b + ac
	g = c + ac
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if ae == ad {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t < 1 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if E < t {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = ae
	ai = t
	aj = aC
	ak = 0
m:
	al = ai << 4
	if al == 0 {
		goto n
	}
	base.MemoryCopy(m, aj+ak<<4, ah, al)
n:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aH + aI
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	aZ = *(*float32)(unsafe.Add(a, uint32(c)+116))
	*(*float32)(unsafe.Add(a, uint32(b)+116)) = aZ
	a0 = *(*float32)(unsafe.Add(a, uint32(c)+120))
	*(*float32)(unsafe.Add(a, uint32(b)+120)) = a0
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	return
e:
	aq = *(*int32)(unsafe.Add(a, uint32(u)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aq
	b = u
	goto f
i:
	if w != 0 {
		goto o
	}
	I = 8
p:
	j = I
q:
	if j < q {
		j = j << 1
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	h = j << 2
	if h != 0 {
		goto r
	}
	Fn88(m, k)
	a = m.M
	l = 0
a:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+72))
	az = *(*int32)(unsafe.Add(a, uint32(c)+68))
	X = az
	Y = ay
	Z = l
	aa = ax
	goto j
o:
	I = w
	goto p
r:
	if k == 0 {
		au = Fn83(m, h)
		a = m.M
		l = au
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(k+-8)))
	x = base.I32_wrap_i64(F)
	f = int32(1) << (uint(x) % 32)
	y = int32(int64(f) + int64(h))
	J = y + 4
	if uint32(J) < uint32(y) {
		goto s
	}
	z = J
t:
	if uint32(f) < uint32(z) {
		goto u
	}
	A = f
v:
	K = k - f
	B = base.I32_wrap_i64(int64(uint64(F) >> 5))
	L = int32(int64(f) + int64(B))
	N = L + 4
	if uint32(f) < uint32(N) {
		goto w
	}
	r = f
x:
	if 32768 < uint32(r) {
		goto y
	}
	O = base.I32_clz(A + -1)
	if O == 0 {
		goto b
	}
	am = 1
	P = 32
	an = 65535
	if base.I32_wrap_i64(am<<(uint(base.I64_extend_i32_u(P-base.I32_clz(r+-1))&an)%64)) != base.I32_wrap_i64(am<<(uint(base.I64_extend_i32_u(P-O)&an)%64)) {
		goto b
	}
z:
	D = int32(int64(K) + int64(f))
A:
	*(*int64)(unsafe.Add(a, uint32(D+-8))) = F&31 | base.I64_extend_i32_u(h)<<5
	l = D
	goto a
s:
	z = -1
	goto t
u:
	A = z
	goto v
b:
	U = Fn84(m, y, x)
	a = m.M
	if U == 0 {
		goto B
	}
	V = int32(int64(U) + int64(f))
	if uint32(h) < uint32(B) {
		goto C
	}
	C = B
D:
	if C == 0 {
		goto E
	}
	s = 0
F:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k+s))))
	*(*uint8)(unsafe.Add(a, uint32(V+s))) = uint8(av)
	W = s + 1
	if uint32(W) < uint32(C) {
		s = W
		goto F
	}
E:
	Fn86(m, K, L, x)
	a = m.M
	D = V
	goto A
y:
	ao = 1
	Q = 32
	R = 65539
	S = 16
	T = -1
	ap = 65535
	if base.I32_wrap_i64(ao<<(uint(base.I64_extend_i32_u(Q-base.I32_clz(int32(uint32(r+R)>>(uint(S)%32))+T))&ap)%64)) == base.I32_wrap_i64(ao<<(uint(base.I64_extend_i32_u(Q-base.I32_clz(int32(uint32(A+R)>>(uint(S)%32))+T))&ap)%64)) {
		goto z
	}
	goto b
w:
	r = N
	goto x
B:
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[228])) = 48
	l = aw
	goto a
C:
	C = h
	goto D
l:
	if E != 0 {
		goto G
	}
	af = 8
H:
	n = af
I:
	if n < t {
		n = n << 1
		goto I
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = Fn89(m, aD, n<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = aG
	ai = aF
	aj = ag
	ak = aE
	goto m
G:
	af = E
	goto H
}
func Fn25312(m *base.Module, l0 int32, l1 float32, l2 int32, l3 int32, l4 int32, l5 int32) float32 {
	a := m.M
	var ak, b, j, k, al, am, an, E, r, F, ao, ap, G, aq, e, ar int32
	var as, d, c, at, H, au, av, s, g, I, J, aw, ax, K, t, l int32
	var L, u, v, ay, N, O, n, w, az, P, Q, aA, aB, R, aC, aD int32
	var S, h, aE, aF, T, U, aG, aH, V, i, aI, aJ, W, X, f, aK int32
	var aL, aM, aN, aO, aP, aQ, o, aR, aS, Y int32
	var x, p, Z, aT, q, aa, aU, aV, y, z, A, B, C, aW, ab, ac float32
	var ad, aX, ae, af, ag, D, ah, ai float32
	var aY, aZ, aj int64
	ak = m.G0
	b = ak - 48
	m.G0 = b
	j = b + 32
	if l3 != -1 {
		e = l3
		goto a
	}
	k = 0
	switch l4 {
	case 0, 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
		e = k
	}
a:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j))) = l2
	ar = *(*int32)(unsafe.Add(a, uint32(b)+44))
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ar < as {
		goto i
	}
	Y = 0
	ai = float32(0)
j:
	if l5 == 0 {
		goto c
	}
	if Y != 0 {
		goto c
	}
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l5))) = aj
c:
	m.G0 = b + 48
	return ai
f:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ap == 0 {
		e = k
		goto a
	}
	G = 1
	aq = Fn25635(m, l2+G)
	a = m.M
	e = aq + G
	goto a
g:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if an == 0 {
		e = k
		goto a
	}
	E = 0
	r = l2 + 2
k:
	F = E + 1
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if ao != 0 {
		E = F
		r = r + 2
		goto k
	}
	e = F
	goto a
h:
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if al == 0 {
		e = k
		goto a
	}
	am = Fn44(m, l2+4)
	a = m.M
	e = am + 1
	goto a
i:
	d = 0
	x = float32(0)
l:
	c = b + 32
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch at {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	default:
		S = 0
	}
q:
	h = S
b:
	if l5 != 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(aE+aF)+18)))
	U = 8
	aG = Fn25304(m, l0, h)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	o = d
	D = base.F32_mul(base.F32_div(l1, base.F32_convert_i32_u((T<<(uint(U)%32)|int32(uint32(T)>>(uint(U)%32)))&65535)), base.F32_convert_i32_s(aH))
d:
	ah = base.F32_add(x, D)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aR < aS {
		d = o
		x = ah
		goto l
	}
	Y = base.B2i32(o != 0)
	ai = ah
	goto j
p:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R + 1
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+R<<2)))
	S = aD
	goto q
o:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P + Q
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA+P<<(uint(Q)%32)))))
	h = aB
	goto b
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s+g))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[229]))))
	aw = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[230])))
	if 192 <= uint32(I) {
		goto s
	}
	n = g
	w = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s+n))))
	h = w - aw + az
	goto b
m:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H + 1
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(H+au))))
	h = av
	goto b
s:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = ax + -1
	if K < g {
		goto t
	}
	t = K
u:
	l = g
	L = J
	u = 0
v:
	if t != l {
		goto w
	}
	n = t
	w = u
	goto e
t:
	t = g
	goto u
x:
	n = v
	w = N
	goto e
w:
	v = l + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s+l))))
	N = (u + ay) << 6
	O = L + -1
	if O&255 != 0 {
		l = v
		L = O
		u = N
		goto v
	}
	goto x
r:
	V = b + 28
	i = b + 12
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(aI+aJ)+18)))
	X = 8
	p = base.F32_div(l1, base.F32_convert_i32_u((W<<(uint(X)%32)|int32(uint32(W)>>(uint(X)%32)))&65535))
	f = Fn25304(m, l0, h)
	a = m.M
	if V == 0 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*float32)(unsafe.Add(a, uint32(V))) = base.F32_mul(p, base.F32_convert_i32_s(aK))
y:
	if i == 0 {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*float32)(unsafe.Add(a, uint32(i))) = base.F32_mul(p, base.F32_convert_i32_s(aL))
	Z = base.F32_neg(p)
	aM = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*float32)(unsafe.Add(a, uint32(i)+4)) = base.F32_mul(Z, base.F32_convert_i32_s(aM))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*float32)(unsafe.Add(a, uint32(i)+8)) = base.F32_mul(p, base.F32_convert_i32_s(aN-aO))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*float32)(unsafe.Add(a, uint32(i)+12)) = base.F32_mul(Z, base.F32_convert_i32_s(aP-aQ))
z:
	aT = *(*float32)(unsafe.Add(a, uint32(b)+12))
	q = base.F32_add(x, aT)
	*(*float32)(unsafe.Add(a, uint32(b)+12)) = q
	aa = *(*float32)(unsafe.Add(a, uint32(b)+28))
	if d == 0 {
		aY = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aY
		aZ = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l5))) = aZ
		o = l5
		D = aa
		goto d
	}
	aU = *(*float32)(unsafe.Add(a, uint32(b)+20))
	aV = *(*float32)(unsafe.Add(a, uint32(b)+24))
	y = *(*float32)(unsafe.Add(a, uint32(d)+4))
	z = *(*float32)(unsafe.Add(a, uint32(b)+16))
	if base.F32_lt(y, z) != 0 {
		goto A
	}
	A = z
B:
	*(*float32)(unsafe.Add(a, uint32(d)+4)) = A
	B = *(*float32)(unsafe.Add(a, uint32(d)))
	if base.F32_lt(B, q) != 0 {
		goto C
	}
	C = q
D:
	*(*float32)(unsafe.Add(a, uint32(d))) = C
	aW = *(*float32)(unsafe.Add(a, uint32(d)+12))
	ab = base.F32_add(y, aW)
	ac = base.F32_add(z, aV)
	if base.F32_gt(ab, ac) != 0 {
		goto E
	}
	ad = ac
F:
	*(*float32)(unsafe.Add(a, uint32(d)+12)) = base.F32_sub(ad, A)
	aX = *(*float32)(unsafe.Add(a, uint32(d)+8))
	ae = base.F32_add(B, aX)
	af = base.F32_add(q, aU)
	if base.F32_gt(ae, af) != 0 {
		goto G
	}
	ag = af
H:
	*(*float32)(unsafe.Add(a, uint32(d)+8)) = base.F32_sub(ag, C)
	o = d
	D = aa
	goto d
A:
	A = y
	goto B
C:
	C = B
	goto D
E:
	ad = ab
	goto F
G:
	ag = ae
	goto H
}
