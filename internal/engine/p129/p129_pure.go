package p129

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p128"
	"math"
	"unsafe"
)

func Fn547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, h, s, i, t, d, u, v, w, x, y int32
	var z, c, j, A, f, B, C, D, g, k, E, F, e, G, H, I int32
	var J int32
	var l int64
	_, _ = n, G
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 478996227686404
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if q&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111526
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	h = Fn554(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111527
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn555(m, l1, l2, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111528
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111529
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	d = Fn25037(m, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111530
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto f
	}
	c = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111531
	j = Fn556(m, l0, h, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111532
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if c == 0 {
		goto b
	}
	f = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111533
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111534
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 3 < uint32(k) {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	Fn557(m, b, l1, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = c
c:
	if l4 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111538
	G = Fn555(m, l1, l2, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return e
a:
	return 0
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
f:
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-5346) < 12 {
		c = d
		goto d
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
	goto d
}
func Fn557(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, b, l, n, o, c, d, f, p, q, g, r, s, t, u int32
	var h, v, w, x, y, z, A, B, C, D, E, F, e, G, i, H int32
	var I, J int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 111518
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if n&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111519
	if l1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d == c {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111520
	if l2 == 0 {
		goto a
	}
	f = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	g = 2048
	r = base.I32_div_s(l2-q, g)
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = d
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.I32_div_s(c-t, g)
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111523
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if G != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111524
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn656(m, l1, l2, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return
b:
	return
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111522
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if l2 == 0 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = base.I32_div_s(l2-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = l2
	goto c
f:
	h = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = base.I32_div_s(c-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111521
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if l2 == h {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = base.I32_div_s(l2-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = c
	goto c
}
func Fn650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, k, b, l, n, o, g, p, q, r, c, s, t, u, v, w int32
	var x, h, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, i, d, j, Q, R, S, e, T, U int32
	_, _, _, _, _ = B, E, H, K, O
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 112518
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if n&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112519
	g = Fn543(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112520
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	q = Fn543(m, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != q {
		e = f
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 112521
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112522
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	c = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	switch s {
	case 0:
		goto f
	case 1:
		j = c
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112529
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(v+-5335) < 2 {
		h = l2
		goto g
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
g:
	y = Fn559(m, l0, l1, h, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = base.B2i32(y != 0)
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return e
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 112531
	Q = *(*int32)(unsafe.Add(a, uint32(j)+28))
	R = Fn552(m, l0, l1, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = base.B2i32(R != 0)
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112523
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = Fn24794(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112524
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = Fn24794(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112525
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = Fn24794(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112526
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = Fn24794(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112527
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	O = Fn24794(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112530
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == i {
		goto b
	}
	j = d
	goto d
}
func Fn671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, s, c, t, u, h, d, k, v, w, x int32
	var y, z, e, f, A, B, C, g, D, i, E, F, G, H, I, j int32
	var J, K int32
	var l int64
	_ = x
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 475513009209349
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	q = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	r = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if r&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110715
	c = Fn22911(m, 82555920)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110716
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	Fn1367(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110717
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110718
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110719
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	k = 0
	v = Fn444(m, l0, h, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110720
	x = Fn444(m, l0, h, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110721
	Fn24797(m, c, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110722
	e = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110724
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+108))
	g = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, l0, e, c, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110725
	if g == i {
		j = i
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if uint32(G+-5331) < 2 {
		j = g
		goto d
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = H
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 48
	return j
a:
	return 0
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
}
func Fn740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, o, i, p, q, d, r, s, e, t, u, v, w int32
	var x, f, y, z, A, B, C, g, D, E, F, j, G, H, h, I int32
	var J, K, L, N, O, P, Q, R, S, T, c, U int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119693
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	o = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	p = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if p&i != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119694
	d = 0
	r = Fn24758(m, l0, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119695
	e = Fn22911(m, 83713752)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119696
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn24747(m, e, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119697
	w = Fn896(m, l0, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119698
	f = Fn22911(m, 83713752)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119699
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn24747(m, f, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119700
	B = Fn896(m, l0, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		c = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119701
	g = Fn22911(m, 83713752)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119702
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	E = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn24747(m, g, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119703
	j = 1
	G = Fn896(m, l0, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		c = j
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119704
	h = Fn22911(m, 83713752)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119705
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn24747(m, h, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119706
	L = Fn896(m, l0, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		c = j
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119708
	O = Fn24758(m, l0, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn1924(m, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		c = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119709
	S = Fn24782(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = base.B2i32(S != 0)
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return c
a:
	return 0
c:
	c = l1
	goto b
}
func Fn902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, n, o, p, q, r, c, s, t, u int32
	var v, w, x, d, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, e, f, P int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 119624
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if j&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	if l0 == l1 {
		e = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119625
	l = Fn24876(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119626
	Fn24877(m, l0, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119627
	Fn24879(m, l0, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = l0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119629
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	s = Fn24876(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119630
	Fn24877(m, l1, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119631
	Fn24879(m, l1, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = l1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119633
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	y = Fn24873(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119634
	A = Fn24873(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if y <= A {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119635
	Fn24877(m, c, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119636
	D = Fn24878(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119637
	F = Fn24878(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 119638
	Fn24879(m, d, F+D)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = d
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return f
a:
	return 0
b:
	f = e
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119628
	q = Fn901(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119632
	w = Fn901(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119639
	Fn24877(m, d, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119640
	J = Fn24878(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119641
	L = Fn24878(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119642
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn24879(m, c, L+J)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = c
	goto b
}
func Fn923(m *base.Module, l0 int32) {
	a := m.M
	var n, o, b, p, q, r, s, t, u, v, f, w, k, c, g, d int32
	var x, y, z, A, l, B, h, e, C, D, E, F, G, H, I, i int32
	var j, J, K, L, N int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 147526
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if q&1 != 0 {
		goto f
	}
	Fn25031(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147527
	s = Fn24901(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147528
	Fn24902(m, l0, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147529
	Fn24911(m, l0, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147530
	f = Fn24916(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147531
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto c
	}
	k = f
	c = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147533
	g = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto c
	}
	d = Fn24729(m, g, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147534
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-5335) < 2 {
		h = d
		goto h
	}
	l = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	h = l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147535
	e = Fn537(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147536
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	D = Fn24910(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 147537
	F = Fn24901(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		i = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147538
	Fn923(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147530
	j = Fn24916(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147531
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j != 0 {
		k = j
		c = i + 1
		goto g
	}
c:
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
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 147540
	Fn24911(m, l0, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147539
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn914(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = c + -1
	goto e
}
func Fn953(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, s, t, u, c, v, h, f, d, w, i, e, x int32
	var y, j, z, k, A, B, C, D, l, E, n, F, G, o, H, I int32
	var J, g, K, L, N int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146699
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if s&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if u != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146700
	c = Fn24860(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = base.B2i32(c == 0)
	if c == 0 {
		e = h
		goto b
	}
	if c == l1 {
		e = h
		goto b
	}
	f = c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146701
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	d = Fn24906(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = base.B2i32(d == 0)
	if d == 0 {
		e = i
		goto b
	}
	if d != l1 {
		f = d
		goto f
	}
	e = i
b:
	if e != 0 {
		goto g
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146705
	x = Fn24906(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146706
	j = Fn24906(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146707
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = Fn24919(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146708
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn24920(m, j, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146709
	C = Fn24919(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146710
	l = Fn24919(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146711
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = Fn24906(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146712
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn24907(m, l, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146702
	g = Fn22911(m, 82582192)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146703
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1610(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146704
	Fn22925(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146713
	o = Fn24906(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146714
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn24861(m, l0, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1149(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, g, h, p, q, r, s, t, i, u, v, w, x int32
	var y, z, j, A, B, C, D, E, F, d, e, G, c, H, I, J int32
	var K, L, N, f, O, k, P, Q, R, S int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 141114
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	if h&g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = h | 1
	Fn994(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141115
	q = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if q&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141116
	s = Fn24853(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141117
	i = Fn24843(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141118
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	v = Fn24810(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 141119
	Fn24854(m, l0, v+s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141120
	y = Fn24849(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141121
	j = Fn24843(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141122
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	B = Fn24810(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 141123
	Fn24850(m, l0, B+y)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141124
	E = Fn24857(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 1 {
		goto e
	}
	d = 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141125
	e = Fn24821(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141127
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto g
	}
	c = Fn24729(m, e, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141129
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto h
	}
	f = 0
b:
	Fn1149(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141124
	k = d + 1
	P = Fn24857(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if k <= P {
		d = k
		goto f
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return
a:
	return
g:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if uint32(K+-5331) < 2 {
		f = c
		goto b
	}
	L = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
	goto b
}
func Fn1717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, b, l, d, v, w, x, c, y, n, f, o, p, e, h int32
	var z, g, i, j, A, B, C, D, q, r, E, s, F, G, k int32
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 622770257922
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if d == t {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146
	if l1 == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148
	x = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if c == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = w - y
	if l2 < n {
		goto f
	}
	f = n
g:
	if 0 <= f {
		goto h
	}
	k = -1
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 48
	return k
c:
	k = e
	goto b
d:
	Fn22930(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	o = 13
	p = -2
	e = f
	h = (d+o)&p + f<<1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z < 1 {
		goto c
	}
	g = 0
	i = h
	j = (c + o) & p
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A <= e+g {
		goto d
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= g {
		goto d
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if B&65535 != D {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	q = 2
	r = g + 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E <= r {
		goto c
	}
	g = r
	i = i + q
	j = j + q
	goto j
f:
	f = l2
	goto g
k:
	s = -1
	if 0 < e {
		e = e + s
		h = h + -2
		goto i
	}
	k = s
	goto b
e:
	return 0
}
func Fn2169(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, j, k, l, x, d, y, z, c, A, n, o, e, B int32
	var p, q, r, f, h, i, C, D, E, F, s, t, u, G, H, I int32
	var g int32
	_ = v
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = 1
	if l0 == l1 {
		g = k
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 105
	if l1 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106
	x = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if d == x {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107
	z = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if c == z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	e = n - o
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B <= e {
		g = k
		goto a
	}
	p = 13
	q = -2
	r = 1
	f = 0
	h = (c+p)&q + (n<<(uint(r)%32) - o<<(uint(r)%32))
	i = (d + p) & q
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if e < 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= e+f {
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E <= f {
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if D&65535 != F {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	s = 2
	t = 1
	u = f + t
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e+u < G {
		f = u
		h = h + s
		i = i + s
		goto f
	}
	g = t
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 48
	return g
d:
	g = 0
	goto a
c:
	Fn22930(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn2492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, u, b, v, h, w, x, i, y, j, z, k, c, d, e, l int32
	var n, o, A, B, C, p, q, r, f, D, E, F, g, G, H, I int32
	var J, s, K, L int32
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	if l3|l2 < t {
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4002
	if l1 == h {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w < l3+l2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x-i < l3 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4004
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = y + i<<1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if z == 0 {
		goto f
	}
	if l3 < 1 {
		goto b
	}
	k = 1
	c = l2
	d = j
	e = (l1+13)&-2 + l2<<(uint(k)%32)
	l = l3 + k
g:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4006
	o = 8
	A = (n<<(uint(o)%32) | int32(uint32(n&65280)>>(uint(o)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4005
	if c < 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c < B {
		goto i
	}
h:
	Fn22930(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L + l3
	m.G0 = b + 32
	return l0
f:
	s = l3 << 1
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, (l1+15)&-4+l2<<1, j, s)
	goto b
d:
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4010
	g = Fn22911(m, 82571680)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4011
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1610(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4012
	Fn22925(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4007
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn22911(m, 82599528)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4008
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1610(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4009
	Fn22925(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(A)
	p = 1
	q = 2
	r = l + -1
	if uint32(p) < uint32(r) {
		c = c + p
		d = d + q
		e = e + q
		l = r
		goto g
	}
	goto b
a:
	return 0
}
func Fn2573(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32) {
	a := m.M
	var i, j, b, e, k, c, l, n, f, g, o, p, q, h, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, d, S, T, U, V int32
	var W float32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 17243
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = Fn22907(m, 82491528, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 63
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(n)
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[17]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == f {
		goto b
	}
	W = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	if base.F32_gt(W, base.F32_convert_i32_s(h)) != 0 {
		goto b
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17244
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+72))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = base.I32_div_s(l0-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = l3
	*(*float32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 17245
	E = Fn22907(m, 82491784, 512)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = base.I32_div_s(l0-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17246
	K = Fn22907(m, 82491528, 512)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[2]))
		P = *(*int32)(unsafe.Add(a, _consts[3]))
		Q = base.I32_div_s(l0-P, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = K
		R = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = R
		m.G0 = b + 32
		return
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17247
	d = Fn22911(m, 82573472)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17248
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	T = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn1605(m, d, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17249
	Fn22925(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2679(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, r, b, s, c, f, t, u, v, d, h, w, x, y, z, i int32
	var j, A, B, k, e, C, D, E, l, F, G, H, I, J, n, o int32
	var K, L, N, O, p, q, P, Q, R, S, T int32
	_, _, _, _, _, _, _, _, _ = x, z, A, D, G, I, K, N, Q
	g = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160477
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160478
	c = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160480
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[19]))
	u = Fn1952(m, f, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160482
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160483
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	w = *(*int32)(unsafe.Add(a, _consts[19]))
	x = Fn1723(m, l2, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = base.B2i32(d < -59999)
	if d < -59999 {
		goto d
	}
	i = 160485
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if d < -59999 {
		goto f
	}
	j = 43
g:
	A = Fn1586(m, l2, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160486
	k = base.I32_div_s(d, int32(60000))
	if d < -59999 {
		goto h
	}
	e = k
i:
	C = base.I32_div_u_s(e, int32(600))
	D = Fn1626(m, l2, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160487
	l = base.I32_div_u_s(e, int32(60))
	F = base.I32_rem_u_s(l, int32(10))
	G = Fn1626(m, l2, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160488
	I = Fn1586(m, l2, 58)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160489
	n = e - l*60
	o = base.I32_div_u_s(n&255, int32(10))
	K = Fn1626(m, l2, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160490
	N = Fn1626(m, l2, (n-o*10)&255)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160491
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	q = Fn4276(m, c, 0, 1, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160492
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160493
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	Q = Fn1723(m, l2, q)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto j
	}
a:
	return
d:
	i = 160484
	goto e
f:
	j = 45
	goto g
h:
	e = 0 - k
	goto i
}
func Fn2758(m *base.Module) {
	a := m.M
	var w, x, b, y, c, z, i, A, j, k, d, l, n, o, p, e int32
	var B, q, C, r, f, D, g, h, s, t, u, E, v, F int32
	var G int64
	_ = w
	w = 0
	x = m.G0
	b = x - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 91925185036288
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = y
	c = Fn22907(m, 82492808, 19)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+192))) = 1000000000000000000
	*(*int64)(unsafe.Add(a, uint32(b+184))) = 100000000000000000
	*(*int64)(unsafe.Add(a, uint32(b+176))) = 10000000000000000
	*(*int64)(unsafe.Add(a, uint32(b+168))) = 1000000000000000
	*(*int64)(unsafe.Add(a, uint32(b+160))) = 100000000000000
	*(*int64)(unsafe.Add(a, uint32(b+152))) = 10000000000000
	*(*int64)(unsafe.Add(a, uint32(b+144))) = 1000000000000
	*(*int64)(unsafe.Add(a, uint32(b+136))) = 100000000000
	*(*int64)(unsafe.Add(a, uint32(b+128))) = 10000000000
	*(*int64)(unsafe.Add(a, uint32(b+120))) = 1000000000
	*(*int64)(unsafe.Add(a, uint32(b+112))) = 100000000
	*(*int64)(unsafe.Add(a, uint32(b+104))) = 10000000
	*(*int64)(unsafe.Add(a, uint32(b+96))) = 1000000
	*(*int64)(unsafe.Add(a, uint32(b+88))) = 100000
	i = b + 48
	*(*int64)(unsafe.Add(a, uint32(b+80))) = 10000
	*(*int64)(unsafe.Add(a, uint32(b+72))) = 1000
	*(*int64)(unsafe.Add(a, uint32(b+64))) = 100
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 10
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
	A = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(A-16)+12)) = i
	if j < 1 {
		goto b
	}
	k = i
	d = (c + 19) & -8
	l = j
c:
	n = (k + 7) & -8
	G = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d))) = G
	o = 8
	p = l + -1
	if p != 0 {
		k = n + o
		d = d + o
		l = p
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, _consts[20])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 21404
	e = Fn22907(m, 82492552, 10)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 4294967296100000000
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 42949672961000000
	q = 16
	*(*int64)(unsafe.Add(a, uint32(b+q))) = 429496729610000
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296100
	*(*int64)(unsafe.Add(a, uint32(b))) = 42949672961
	C = m.G0
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = C - q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	if r < 1 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = (e + 15) & -4
	h = D
	s = r
e:
	t = 4
	u = h + t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	v = s + -1
	if v != 0 {
		g = g + t
		h = u
		s = v
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, _consts[21])) = e
	F = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 224
	return
a:
	return
}
func Fn2963(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64, l6 int32) int32 {
	a := m.M
	var B, C, b, D, c, E, F, G, f, h, H, I, J, K, L, i int32
	var N, O int32
	var P, Q, R, S, j, k, l, n, o, p, q, r, s, t, d, u int64
	var v, e, w, g, x, y, z, A int64
	B = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3|l2|l4|l5 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53005
	if c == 0 {
		goto b
	}
	P = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	Q = int64(*(*int8)(unsafe.Add(a, uint32(c)+10)))
	R = int64(*(*int8)(unsafe.Add(a, uint32(c)+9)))
	S = int64(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 53006
	j = 60000000000
	k = 3600000000000
	l = 1000000000
	n = P + (R*j + S*k + Q*l)
	o = 1440
	p = base.I64_div_s(l3, o)
	q = 24
	r = base.I64_div_s(l2, q)
	s = 86400
	t = base.I64_div_s(l4, s)
	d = 86400000000000
	u = base.I64_div_s(l5, d)
	v = base.I64_extend_i32_s(l6)
	e = n + ((l3-p*o)*j+(l2-r*q)*k+(l4-t*s)*l+(l5-u*d))*v
	w = base.I64_div_s(e, d)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53007
	g = 86400000000000
	x = 0
	y = base.I64_rem_s(e, g)
	if y != x {
		goto d
	}
	z = x
e:
	A = (g^e)>>63&z + y
	if A != n {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = E
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53009
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53010
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = Fn2906(m, l1, w-base.I64_extend_i32_u(base.B2i32(d^e < 0)&base.B2i32(w*d != e))+(p+r+t+u)*v)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53011
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	I = Fn2941(m, l0, h, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = I
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return i
b:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53012
	K = Fn2941(m, l0, l1, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = K
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53008
	F = Fn2964(m, A)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = F
	goto g
d:
	z = g
	goto e
a:
	return 0
}
func Fn3433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, n, o, p, q, r, s, t, u, d int32
	var v, c, w, x, y, z, A, B, e, C, D, E, F, G, f, H int32
	var I, J, K int32
	_, _, _, _ = g, k, o, r
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 192901
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, _consts[22]))
	k = Fn4162(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192902
	n = *(*int32)(unsafe.Add(a, _consts[23]))
	o = Fn4162(m, l1, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192903
	q = *(*int32)(unsafe.Add(a, _consts[24]))
	r = Fn4162(m, l2, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192904
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192905
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	t = Fn3042(m, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192906
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192907
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192911
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 82646448)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[2]))
		z = *(*int32)(unsafe.Add(a, _consts[3]))
		A = base.I32_div_s(c-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
		B = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return c
	}
a:
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 192908
	f = Fn22911(m, 82573472)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192909
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	I = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn1605(m, f, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192910
	Fn22925(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192913
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	e = Fn22911(m, 82573472)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192914
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	D = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn1605(m, e, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192915
	Fn22925(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, g, A, c, B, C, D, d, h, E, F, G, H, I, i, J int32
	var K, e, L, f, N, O, P, Q int32
	_ = t
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l1 < j {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3355
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(p+n<<3)+116))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3357
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	if l2 == 0 {
		goto c
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 14667313315840
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+116))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	if y == g {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3359
	c = Fn3477(m, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3360
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3361
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D <= C {
		e = 1
		goto d
	}
	d = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3362
	h = Fn3478(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3363
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+96))
	m.T0[H].(func(*base.Module, int32, int32, int32))(m, l0, d, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3361
	i = 1
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if J < K {
		d = d + i
		goto e
	}
	e = i
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 48
	return e
c:
	Fn22909(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3364
	f = Fn22911(m, 82571680)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3365
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1610(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3366
	Fn22925(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn3827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, f, p, q, r, s, t, d, c, u, h, i, e int32
	var v, j, w, x, k, y, z, A, B, C, D, E, F, g, G, H int32
	var I, J int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 49777
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l1 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49778
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	f = Fn1944(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49780
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	r = Fn1947(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != t {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49784
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49785
	if c < 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u <= c {
		goto c
	}
	h = (d+15)&-4 + c<<2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49786
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49787
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v <= c {
		goto c
	}
	j = e + c
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if w != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49788
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x <= c {
		goto c
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(j+12))) = uint8(k)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y + k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49789
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(z <= c) {
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(d-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
		*(*int32)(unsafe.Add(a, uint32(h))) = l2
		E = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return i
	}
c:
	Fn22930(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 49781
	g = Fn22911(m, 82584184)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49782
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn1610(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49783
	Fn22925(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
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
	return 0
}
func Fn3886(m *base.Module, l0 int32) {
	a := m.M
	var o, p, b, i, c, j, k, l, q, d, r, e, s, t, n, u int32
	var v, w, f, x, y, z, g, A, B, C, D, h, E, F, G, H int32
	var I int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	j = 24
	if c&j == j {
		goto c
	}
	k = 33
	if c&k == k {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if -1 < l {
		goto e
	}
	if c&1 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if -1 < q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16706
	d = Fn22911(m, 82676576)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16708
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = Fn1706(m, e, s, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16709
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn4170(m, d, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16710
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, d)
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
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16703
	h = Fn22911(m, 82671552)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16704
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4047(m, h, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16705
	Fn22925(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16700
	g = Fn22911(m, 82671552)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16701
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	B = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4047(m, g, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16702
	Fn22925(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16711
	f = Fn22911(m, 82671808)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16712
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn4050(m, f, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16713
	Fn22925(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return
a:
	return
}
func Fn4008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, H, b, I, d, J, g, K, h, i, u, v, j, w, L, k int32
	var l, x, y, n, o, e, N, O, p, P, z, A, Q, R, B, S int32
	var T, C, U, D, V, W, q, E, X, Y, F, Z, G, r, aa, c int32
	var ab, s, f, ac, ad, ae, af, ag, ah int32
	_, _ = K, L
	t = 0
	H = m.G0
	b = H - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	if l1 == t {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12972
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 55821689946113
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if -1 < d {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	g = d<<2 + J
	if g != 0 {
		goto h
	}
g:
	if d != 0 {
		o = d
		goto b
	}
	K = 0
	h = *(*int32)(unsafe.Add(a, _consts[29]))
	i = h & 2147483647
	if i != 0 {
		goto i
	}
	u = h | 2
j:
	*(*int32)(unsafe.Add(a, _consts[29])) = u
	v = 1
	if uint32(v) < uint32(i) {
		goto k
	}
	j = v
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j
	e = j
m:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12973
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == N {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12974
	z = (P + -1) & e
	A = Fn4005(m, l0, l1, z, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if A != 0 {
		s = A
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = R + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12975
	B = Fn4009(m, l0, l1, z, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = T + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if C <= U {
		c = B
		goto d
	}
	G = 12976
	r = B
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	Fn4010(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = r
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12980
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		f = c
		goto e
	}
n:
	Fn22909(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = base.I32_div_s(f-af, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ah
	m.G0 = b + 48
	return ac
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12980
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	f = s
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12977
	D = Fn4006(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if D != 0 {
		s = D
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = W + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12978
	q = 0
	E = Fn4009(m, l0, q, q, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = Y + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if F <= Z {
		c = E
		goto d
	}
	G = 12979
	r = E
	goto o
b:
	e = o
	goto m
h:
	w = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if w != 0 {
		o = w
		goto b
	}
	L = 0
	k = *(*int32)(unsafe.Add(a, _consts[29]))
	l = k & 2147483647
	if l != 0 {
		goto p
	}
	x = k | 2
q:
	*(*int32)(unsafe.Add(a, _consts[29])) = x
	y = 1
	if uint32(y) < uint32(l) {
		goto r
	}
	n = y
s:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	o = n
	goto b
i:
	u = h + 1
	goto j
k:
	j = i
	goto l
p:
	x = k + 1
	goto q
r:
	n = l
	goto s
a:
	return 0
}
func Fn4284(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, l, b, n, o, p, h, q, r, s, t, u, v, w, x, i int32
	var y, f, z, e, A, B, C, j, D, E, F, G, H, I, c, g int32
	var J, K, k, L, N, O, P, Q, R, S, T, U int32
	d = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	h = 2048
	q = base.I32_div_s(l0-p, h)
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	r = *(*int32)(unsafe.Add(a, _consts[30]))
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.I32_div_s(l0-t, h)
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33695
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33696
	v = Fn25510(m, 82674088)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = Fn22907(m, v, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33697
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	f = Fn3918(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33699
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	e = Fn3416(m, f, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33700
	B = Fn25510(m, 82674088)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	if e == j {
		c = j
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = Fn25509(m, B, D+E<<3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		c = e
		goto c
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33701
	g = Fn22911(m, 82681888)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33702
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn3634(m, c, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33703
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if c == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33704
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = Fn4285(m, l0, c, 0, L+-1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = base.I32_div_s(l0-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = N
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn4386(m *base.Module, l0 int32) {
	a := m.M
	var t, u, b, v, i, n, d, w, x, y, o, z, e, A, c, p int32
	var q, r, f, j, g, B, s, h, C, k, D, E, F, G, H, I int32
	var J, K, L, N, l, O, P int32
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 552328499298307
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == t {
		goto b
	}
	n = i
f:
	d = Fn25603(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128600
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-6367) {
		e = d
		goto g
	}
	o = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	e = o
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128601
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128602
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = base.I32_rem_s(A&2147483647, p)
	if p <= -1 {
		goto d
	}
	r = (c+15)&-4 + q<<2
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	if f == 0 {
		goto e
	}
	if e != f {
		goto h
	}
	s = f
	h = 0
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C + 1
	k = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if h != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128605
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= q {
		goto d
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(r))) = k
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N + -1
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128599
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l != 0 {
		n = l
		goto f
	}
b:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22930(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
a:
	return
h:
	j = f
l:
	g = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if g == 0 {
		goto e
	}
	if e == g {
		s = g
		h = j
		goto i
	}
	j = g
	goto l
j:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = base.I32_div_s(h-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = k
	goto k
}
func Fn4679(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, l, n, c, o, p, q, r, s, e, t, d, u, v int32
	var w, x, y, f, z, A, B, C, D, E, F, G, H, I, J, h int32
	var K, i, g, L, N, O, P, Q, R, S, T int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == j {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4066
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+140))
	e = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4067
	if d == 0 {
		goto c
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(u)
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4069
	f = e
f:
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+100))
	m.T0[B].(func(*base.Module, int32))(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return
c:
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if base.B2i32(uint32(F+-985) < 4) == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4071
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if uint32(J+-984) < 32 {
		i = c
		goto g
	}
	h = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if h == 0 {
		goto c
	}
	i = h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4072
	g = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = base.I32_div_s(l0-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	goto a
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4069
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto c
	}
	f = d
	goto f
}
func Fn5453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, w, b, l, n, d, x, y, o, p, q, e, c, f, z int32
	var A, B, C, D, E, F, r, G, g, H, I, J, K, s, t, h int32
	var u, v, L, i, N, O, P int32
	var Q int64
	j = l2
	k = 0
	w = m.G0
	b = w - 208
	m.G0 = b
	l = -1
	n = k
	d = k
d:
	if l == 1 {
		e = n
		c = d
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4294967295
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = y
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = o
	if 10 < uint32(l1+o) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b + 16
	p = b + 16
	q = b + 12
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	e = 0
	c = b + 188
e:
	if e != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 169400
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	f = Fn22911(m, 82495744)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 169401
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	Fn165(m, f, l1, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = base.I32_div_s(l0-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
i:
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(j)
	P = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 208
	return
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto j
b:
	goto k
a:
	K = int32(m.ExcTag)
	Q = int64(m.ExcVals[0])
	m.ExcPending = 0
	if K == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 169402
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	g = Fn22911(m, 82573472)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 169403
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn1610(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 169404
	Fn22925(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(F)+164))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if e == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	Fn95(m, r, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
l:
	s = int32(Q)
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(s+4)))
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	u = b + 12
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if v == 0 {
		goto c
	}
	if u == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if L == u {
		goto n
	}
	i = 0
o:
	if i != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)+204))
		l = i
		n = t
		d = N
		goto d
	}
	Fn95(m, h, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	i = v
	goto o
}
func Fn5574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, i, c, t, u, v, f, g, w, x, y, z, n int32
	var A, d, j, B, C, D, k, E, F, G, h, H, I, l, J, o int32
	var K, L, N, O, e, P, Q, p, R, S int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 415104294191107
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == q {
		goto b
	}
	c = Fn3477(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96650
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96651
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(u < v) == 0 {
		p = 0
		goto d
	}
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96652
	g = Fn3478(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96654
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-6633) < 2 {
		d = g
		goto f
	}
	n = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	d = n
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96656
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[31]))
	C = Fn1952(m, j, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		e = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96658
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[32]))
	F = Fn2169(m, k, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		e = f
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96659
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96661
	H = Fn1709(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = Fn1706(m, h, 2, H+-2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96663
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	o = Fn2179(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96664
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	L = Fn9508(m, d, l1, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		e = f
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	e = base.B2i32(O == 0)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96651
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if P < Q {
		f = e
		goto e
	}
	p = e
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return p
b:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn5647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, y, z, j, e, A, k, c, l, B, d int32
	var f, n, g, C, o, D, p, h, E, q, r, i, F, G, s, H int32
	var I int32
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 12207
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if l1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12208
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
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
d:
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-1533) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12208
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = l1
	l = j
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12209
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == d {
		o = d
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 12230
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = C
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12210
	D = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p == D {
		q = d
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 12230
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = E
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	if o != q {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12212
	if i == 0 {
		goto a
	}
	F = Fn1714(m, i, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		s = 1
		goto i
	}
c:
	s = 0
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 48
	return s
e:
	e = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12208
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if e == 0 {
		goto a
	}
	c = e
	l = k
	goto f
b:
	return 0
}
func Fn5975(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, k, g, l, n, o, c, p, e, q, r, s, t, u int32
	var v, w, d, x, y, z, A, B, C, f, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, h, R, S, T int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 68825
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	g = *(*int32)(unsafe.Add(a, _consts[33]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = g | 1
	Fn5978(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 68826
	n = Fn25510(m, 82509136)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = Fn22907(m, n, 4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 68827
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = Fn22911(m, 82509392)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 68828
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	r = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn413(m, e, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 68829
	x = Fn416(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 68830
	f = Fn22911(m, 82509392)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 68831
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	E = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn413(m, f, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 68832
	K = Fn414(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = base.I32_div_s(c-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 68833
	h = Fn409(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 68834
	Fn9097(m, l0, h)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		T = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = T
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, p, e, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, f, D, E, F, G, d, H int32
	var I, J, K, L, N, O, P, Q, R int32
	_, _, _, _, _, _, _, _ = g, n, r, u, A, E, J, L
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 68059
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68060
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68061
	l = *(*int32)(unsafe.Add(a, _consts[36]))
	n = Fn1723(m, c, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68062
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68063
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	p = *(*int32)(unsafe.Add(a, _consts[37]))
	e = Fn15667(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68064
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	r = Fn1723(m, c, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68065
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = *(*int32)(unsafe.Add(a, _consts[38]))
	u = Fn1723(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68066
	w = *(*int32)(unsafe.Add(a, _consts[39]))
	x = Fn15667(m, l2, w, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68067
	z = *(*int32)(unsafe.Add(a, _consts[40]))
	A = Fn1723(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68068
	C = *(*int32)(unsafe.Add(a, _consts[39]))
	f = Fn15667(m, l2, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68069
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	E = Fn1723(m, c, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68070
	G = *(*int32)(unsafe.Add(a, _consts[41]))
	d = Fn15667(m, l2, G, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68071
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	I = *(*int32)(unsafe.Add(a, _consts[42]))
	J = Fn1723(m, c, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68072
	L = Fn1723(m, c, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 68073
	O = Fn1573(m, c)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 32
		return O
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, o, p, q, e, r, s, t, u int32
	var v, w, d, x, y, z, A, B, C, f, D, E, F, g, G, H int32
	var I, J, K, L, N, O, P, Q int32
	_, _, _, _, _, _, _ = h, o, s, v, A, E, K
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75038
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75039
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75040
	n = *(*int32)(unsafe.Add(a, _consts[43]))
	o = Fn1723(m, c, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75041
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75042
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	q = *(*int32)(unsafe.Add(a, _consts[44]))
	e = Fn15667(m, l2, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75043
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = Fn1723(m, c, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75044
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = *(*int32)(unsafe.Add(a, _consts[45]))
	v = Fn1723(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75045
	d = Fn18072(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75047
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75048
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	z = *(*int32)(unsafe.Add(a, _consts[46]))
	A = Fn1723(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75049
	C = *(*int32)(unsafe.Add(a, _consts[47]))
	f = Fn15667(m, l2, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75050
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	E = Fn1723(m, c, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75051
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	G = *(*int32)(unsafe.Add(a, _consts[48]))
	H = Fn15667(m, l2, G, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75052
	J = *(*int32)(unsafe.Add(a, _consts[49]))
	K = Fn1723(m, c, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75053
	N = Fn1573(m, c)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = P
		m.G0 = b + 32
		return N
	}
a:
	return 0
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
}
func Fn6848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, j, k, c, v, d, w, x, y, e, z, f, A, l int32
	var B, C, g, D, n, E, F, h, G, H, I, J, K, o, p, L int32
	var q, r, s, i, N, O, P, Q float64
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k != 0 {
		o = j
		p = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 204500
	c = Fn7257(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204501
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204503
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+24))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+228))
	e = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204504
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_lt(r, s) != 0 {
		goto d
	}
	i = q
e:
	N = *(*float64)(unsafe.Add(a, uint32(c)+40))
	if base.F64_eq(N, float64(2.2250738585072014e-308)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204506
	f = Fn22911(m, 82797704)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204507
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	l = Fn6847(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204508
	O = *(*float64)(unsafe.Add(a, uint32(c)+32))
	P = *(*float64)(unsafe.Add(a, uint32(c)+40))
	Fn6766(m, f, l, i, O, P)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = f
g:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = base.I32_div_s(l0-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = K
	p = h
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return p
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
d:
	i = base.F64_add(q, base.F64_mul(base.F64_sub(s, r), float64(0.5)))
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204509
	g = Fn22911(m, 82797704)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204510
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	n = Fn6847(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204511
	Q = *(*float64)(unsafe.Add(a, uint32(c)+32))
	Fn6762(m, g, n, i, Q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = g
	goto g
}
func Fn6967(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var l, q, b, r, e, s, t, u, c, v, w, x, y, z, A, B int32
	var C, D, E, f, F, G, H, I, J, K, i, g, L, N, O, P int32
	var j, Q, R, S, T, U, V, W, X int32
	var d, h, n, o, k, p float64
	l = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 438039419551746
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == l {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+224))
	c = m.T0[u].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 101990
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101991
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+108))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto f
	}
	p = float64(0)
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 32
	return p
b:
	Fn22909(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
f:
	d = float64(0)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101992
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+104))
	f = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101994
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		i = B
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if 4294967293 < uint32(I+-7203) {
		i = f
		goto d
	}
	J = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = J
d:
	g = Fn6968(m, l0, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101996
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+152))
	j = m.T0[P].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101997
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(j)+16))
	if base.F64_ne(d, d) != 0 {
		o = d
		goto e
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	k = h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 101991
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+108))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		d = k
		goto h
	}
	p = k
	goto g
e:
	k = o
	goto i
c:
	if base.F64_ge(d, h) != 0 {
		goto j
	}
	n = h
k:
	o = n
	goto e
j:
	n = d
	goto k
}
func Fn7068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, f, c, o, p, q, e, r, s, t, g, u, v int32
	var d, w, x, y, h, z, A, B, i, C, D, E, F, G, H, I int32
	var j, J float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 866402277785602
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == k {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201726
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201727
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(p < q) == 0 {
		goto c
	}
	j = float64(0)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201731
	e = Fn3478(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201732
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(g+-7665) < 168 {
		goto d
	}
	if uint32(g+-7835) < 4294965232 {
		goto d
	}
	if 1785 < uint32(g+-5855) {
		d = e
		goto h
	}
d:
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
h:
	if d == l1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201734
	if d != 0 {
		goto i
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 201736
	F = Fn12063(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return F
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 201728
	i = Fn22911(m, 82573472)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201729
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1610(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201730
	Fn22925(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto c
i:
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+228))
	h = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201735
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	J = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201727
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A < B {
		j = base.F64_add(j, J)
		goto f
	}
	goto j
g:
	if l1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201734
	goto b
}
func Fn7252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, r, b, s, d, e, t, f, g, u, h, v, i, j, w, o int32
	var p, x, c, y, k, l, z, A, B int32
	var C, q, D, E, F, G float64
	n = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 864701470736388
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == n {
		goto a
	}
	e = Fn6611(m, d, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201331
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto a
	}
	g = Fn6611(m, f, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn7256(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201334
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	j = Fn7257(m, i, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201335
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201336
	C = *(*float64)(unsafe.Add(a, uint32(h)+16))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if e == o {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 201337
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201338
	D = *(*float64)(unsafe.Add(a, uint32(g)+16))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if j == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201339
	E = *(*float64)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	F = Fn7258(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201340
	c = Fn22911(m, 83039216)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201342
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto a
	}
	l = Fn7257(m, k, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201343
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201344
		G = *(*float64)(unsafe.Add(a, uint32(l)+24))
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(q, base.F64_mul(base.F64_sub(base.F64_sub(base.F64_sub(C, q), D), E), float64(0.5)))
		*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_sub(F, G)
		A = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return c
	}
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
func Fn7563(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var o, u, b, v, h, d, w, x, y, e, z, A, B, C, p, D int32
	var q, f, E, F, G, H, i, I, J, K, L, N, j, k, O, P int32
	var Q int32
	var c, g, r, s, l, n, R, t float64
	o = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 881658001620994
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == o {
		goto a
	}
	d = Fn3477(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205279
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if x < y {
		goto e
	}
	n = float64(10)
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	N = *(*int32)(unsafe.Add(a, _consts[50]))
	if L != N {
		t = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205288
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto a
	}
	k = Fn6611(m, j, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205289
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(k)+16))
	t = base.F64_add(n, base.F64_mul(R, float64(0.5)))
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return base.F64_add(t, float64(10))
a:
	Fn22909(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
e:
	c = float64(10)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205280
	e = Fn3478(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205283
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-6769) < 2 {
		q = e
		goto i
	}
	p = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if p == 0 {
		goto a
	}
	q = p
i:
	f = Fn6220(m, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205285
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+152))
	i = m.T0[H].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205286
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(i)+16))
	if base.F64_ne(c, c) != 0 {
		s = c
		goto d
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
	l = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205279
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J < K {
		c = l
		goto h
	}
	n = l
	goto f
d:
	l = s
	goto j
c:
	if base.F64_ge(c, g) != 0 {
		goto k
	}
	r = g
l:
	s = r
	goto d
k:
	r = c
	goto l
}
func Fn7568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, l, b, n, o, p, q, f, r, s, t, u, v, d, w, x int32
	var y, z, c, A, B, C, D, E, F, G, H, I, J, K, e, L int32
	var N, O, g, P, Q, h, k, R, i, S, T int32
	var U float64
	j = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 205396
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l1 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205397
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+228))
	f = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205399
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	U = *(*float64)(unsafe.Add(a, uint32(f)+40))
	if base.F64_ne(U, float64(2.2250738585072014e-308)) != 0 {
		i = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205400
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(u+s<<3)+220))
	d = m.T0[v].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205402
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+224))
	c = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 205403
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205404
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+108))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		i = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205405
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+104))
	e = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205407
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		h = H
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if base.B2i32(uint32(g+-5771) < 2064)&base.B2i32(uint32(g+-7641) < 4294965510)&base.B2i32(uint32(g+-7833) < 4294967128) != 0 {
		h = e
		goto d
	}
	P = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = P
d:
	k = Fn7568(m, l0, h, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	i = k
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return i
b:
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn7629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, t, b, u, f, v, w, x, c, y, g, z, A, B, e, C int32
	var i, D, E, j, F, G, p, H, I int32
	var J, K, d, h, q, r, k, L, l, s, n, N, O float64
	o = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 866058680401922
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == o {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+152))
	c = m.T0[x].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201647
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+152))
	e = m.T0[B].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201648
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto b
	}
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201649
	if e == 0 {
		goto b
	}
	K = *(*float64)(unsafe.Add(a, uint32(e)+8))
	d = *(*float64)(unsafe.Add(a, uint32(c)+16))
	h = *(*float64)(unsafe.Add(a, uint32(e)+16))
	if base.F64_ne(d, d) != 0 {
		r = d
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	k = h
e:
	L = *(*float64)(unsafe.Add(a, uint32(e)+16))
	l = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = base.F64_add(K, base.F64_add(J, float64(5)))
	n = base.F64_mul(base.F64_sub(l, L), float64(0.5))
	if base.F64_gt(n, float64(0)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201650
	i = Fn22911(m, 82797704)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201651
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn6731(m, i, s, k, base.F64_mul(N, float64(0.5)), base.F64_neg(n), base.F64_sub(l, n))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = i
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return p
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
d:
	k = r
	goto e
c:
	if base.F64_ge(d, h) != 0 {
		goto h
	}
	q = h
i:
	r = q
	goto d
h:
	q = d
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201652
	j = Fn22911(m, 82797704)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201653
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn6731(m, j, s, k, base.F64_mul(O, float64(0.5)), float64(0), l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = j
	goto g
}
func Fn7780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, p, b, q, f, r, s, t, u, v, c, w, x, y, z, A int32
	var B, j, k, l, g, C, D, E, e, F, G, H, d, n, I, h int32
	var J, K, L, o, N, O, P, Q, R, S, T, U, V int32
	i = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 143078
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == i {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143079
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143080
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+224))
	c = m.T0[v].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 143081
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143082
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+108))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	j = s + l2
	k = 0
	if k < j {
		goto d
	}
	l = k
e:
	g = r + l3
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143083
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+104))
	e = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143086
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	d = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if base.B2i32(uint32(d+-1) < 7076)&base.B2i32(uint32(d+-841) < 4294966458)&(base.B2i32(uint32(d+-964) < 4294967179)&base.B2i32(uint32(d+-3637) < 4294964629))&base.B2i32(uint32(d+-3983) < 4294966952)&(base.B2i32(uint32(d+-6483) < 4294964798)&base.B2i32(uint32(d+-7075) < 4294966706)) != 0 {
		h = e
		goto g
	}
	n = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	h = n
g:
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+68))
	o = m.T0[L].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143088
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	Fn7764(m, f, o, l, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 143082
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+108))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		g = g + 1
		goto f
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	l = j
	goto e
}
func Fn7943(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, c, r, e, d, s, i, t, u, v, w, f, x int32
	var y, z, A, B, C, D, E, g, F, G, H, I, j, h, J, k int32
	var l, K, L, N, O, P, Q, R, S int32
	var n int64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 423840257671172
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	c = Fn22911(m, 82847008)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98684
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	d = Fn7944(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98685
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == i {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98686
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if e == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98687
	g = Fn17649(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98688
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	G = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if G&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98690
	I = 0
	j = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if g == I {
		goto b
	}
	h = Fn17680(m, g, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98692
	l = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if h == k {
		goto b
	}
	K = Fn17976(m, h, l)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[2]))
		P = *(*int32)(unsafe.Add(a, _consts[3]))
		Q = base.I32_div_s(c-P, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = K
		R = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = R
		m.G0 = b + 32
		return c
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8153(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, q, b, r, i, s, t, j, g, u, v, w, k, x, l, n int32
	var y, o, p, z, A, d, B, C, D, e, E, F, G, H, f, I int32
	var J, K, L, N, O, P, Q, c, R, S int32
	_, _, _ = F, J, N
	h = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if l0 == h {
		c = h
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 126670
	s = Fn1709(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 2 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126672
	j = 0
	g = Fn1702(m, l0, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g == 40 {
		goto c
	}
	if g == 123 {
		goto c
	}
	if g != 91 {
		c = j
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126674
	v = Fn1709(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = Fn1702(m, l0, v+-1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126676
	l = 0
	n = Fn1702(m, l0, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if n == 40 {
		goto e
	}
	o = 93
f:
	if n == 123 {
		goto g
	}
	p = o
h:
	if k == p {
		c = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126677
	z = Fn1702(m, l0, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126678
	d = Fn22911(m, 82569200)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126679
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126680
	D = *(*int32)(unsafe.Add(a, _consts[53]))
	e = Fn1572(m, d, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126682
	F = Fn1586(m, e, z)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126683
	H = *(*int32)(unsafe.Add(a, _consts[54]))
	f = Fn1572(m, e, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126684
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126685
	J = Fn1586(m, f, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126686
	L = *(*int32)(unsafe.Add(a, _consts[55]))
	N = Fn1572(m, f, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126687
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	P = Fn1573(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return c
d:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	o = 41
	goto f
g:
	p = 125
	goto h
}
func Fn8588(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, u, v, b, w, x, y, z, A, n, g, B, C, o, h, D int32
	var i, j, p, q, E, r, s, F, t, G, k, H, I, l, J, K int32
	var e, L, N, O, P, Q, f, d, R int32
	_ = u
	c = l0
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	if 13 < uint32(c) {
		goto d
	}
	if int32(1)<<(uint(c)%32)&9728 != 0 {
		goto e
	}
d:
	if 4 < uint32(c+-14) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190083
	x = Fn22907(m, 82491528, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
c:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(c)
	d = f
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return d
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190097
	P = Fn22907(m, 82491528, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = P
	goto c
f:
	if 94 < uint32(c+-32) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190084
	z = Fn22907(m, 82491528, 1)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = z
		goto c
	}
a:
	return 0
g:
	n = c & -128
	if n != 128 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190085
	g = Fn22907(m, 82491528, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = base.I32_extend8_s(c)
	*(*int32)(unsafe.Add(a, uint32(b))) = 11
	C = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = C - 16
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	if o < 1 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = g + 12
	j = D
	p = o
j:
	q = j + 4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(E)
	r = p + -1
	if r != 0 {
		i = i + 1
		j = q
		p = r
		goto j
	}
i:
	d = g
	goto b
h:
	if 2047 < uint32(c+-256) {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190086
	s = Fn22907(m, 82491528, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = 8
	G = c<<(uint(t)%32) | int32(uint32(c&65280)>>(uint(t)%32))
	*(*uint16)(unsafe.Add(a, uint32(s)+12)) = uint16(G)
	d = s
	goto b
k:
	if 32767 < uint32(c+-8192) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190089
	k = Fn22907(m, 82491528, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+13)) = uint8(c)
	I = int32(uint32(c)>>8) + 96
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(I)
	d = k
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if n != 57344 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190092
	l = Fn22907(m, 82491528, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+13)) = uint8(c)
	K = 11
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(K)
	d = l
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190094
	e = Fn22907(m, 82491528, 3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(c)
	N = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(N)
	O = 12
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(O)
	d = e
	goto b
}
func Fn8663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 59870
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59881
	if l4 != 0 {
	} else {
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return
}
func Fn9020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, r, b, s, f, t, c, u, o, v, w, x, y, i, g, d int32
	var z, e, A, p, B, C, j, D, k, E, F, G, q, l, H, I int32
	var h, J, K int32
	n = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 21998822490116
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if l0 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5123
	f = Fn21141(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5124
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5125
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = Fn21018(m, l1, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5126
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5127
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	v = Fn5631(m, o)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5128
	x = Fn21138(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		h = c
		goto c
	}
	i = c
	g = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5129
	d = Fn21141(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5131
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if i == 0 {
		goto b
	}
	e = Fn21018(m, i, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5132
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5133
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	B = Fn5631(m, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5134
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn19197(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5135
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5137
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[56]))
	F = Fn1714(m, k, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		l = g
		goto d
	}
	q = g + -1
	if q != 0 {
		l = q
		goto d
	}
	h = e
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return h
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
	return 0
g:
	h = e
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5128
	H = Fn21138(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		i = e
		g = l
		goto e
	}
	goto g
f:
	l = g + 1
	goto d
}
func Fn9269(m *base.Module) {
	a := m.M
	var q, r, b, s, t, u, d, v, h, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, i, e, N, f, g, j, k int32
	var l, O, n, P, Q, c, R, o, S, p, T, U, V, W, X int32
	_ = W
	q = 0
	r = m.G0
	b = r - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 61925
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = Fn25510(m, 82575928)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = Fn22907(m, t, 15)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 16
	w = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b+h))) = w
	x = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = x
	y = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = y
	z = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = z
	A = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = A
	B = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = B
	C = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = C
	D = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = D
	E = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	F = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = F
	G = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(b+56))) = G
	H = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	J = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	L = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = L - h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if i < 1 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (d + 15) & -4
	g = N
	j = i
c:
	k = 4
	l = g + k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	n = j + -1
	if n != 0 {
		f = f + k
		g = l
		j = n
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 61926
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	P = Fn3469(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = P
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 61927
	c = Fn22911(m, 82755664)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 61928
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	o = Fn22911(m, 82906520)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = 61929
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
		p = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(p)
		T = *(*int32)(unsafe.Add(a, _consts[2]))
		U = *(*int32)(unsafe.Add(a, _consts[3]))
		V = base.I32_div_s(c-U, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
		W = 0
		*(*int32)(unsafe.Add(a, _consts[73])) = c
		X = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, _consts[0])) = X
		m.G0 = b + 96
		return
	}
a:
	return
}
func Fn9521(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, q, b, r, s, t, u, v, w, e, x, y, z, A, B, f int32
	var g, c, h, C, i, l, D, j, n, o, E, F, p, G, H, I int32
	var k int64
	d = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 758396735193095
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l1 == d {
		e = d
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-4977) < 2 {
		e = l1
		goto c
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176579
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if l2 == 0 {
		f = d
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-4977) < 2 {
		f = l2
		goto d
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176580
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176581
	h = Fn22911(m, 82765360)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176582
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176584
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i == 0 {
		goto b
	}
	l = Fn17649(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176585
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176586
	n = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	o = Fn5938(m, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176587
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	Fn5904(m, h, 0, c, l, e, f, n, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 176588
	Fn5580(m, c, h)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 48
		return
	}
a:
	return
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
func Fn9522(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, q, b, r, s, t, u, v, w, e, x, y, z, A, B, f int32
	var g, c, h, C, i, l, D, j, n, o, E, F, p, G, H, I int32
	var k int64
	d = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 758443979833351
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l1 == d {
		e = d
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-4977) < 2 {
		e = l1
		goto c
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176590
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if l2 == 0 {
		f = d
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-4977) < 2 {
		f = l2
		goto d
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176591
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176592
	h = Fn22911(m, 82765360)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176593
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176595
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i == 0 {
		goto b
	}
	l = Fn17649(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176596
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176597
	n = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	o = Fn5938(m, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176598
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	Fn5904(m, h, 0, c, l, e, f, n, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 176599
	Fn5580(m, c, h)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 48
		return
	}
a:
	return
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
func Fn10216(m *base.Module) {
	a := m.M
	var n, o, b, p, q, r, c, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, g, K, h, d, L, e, f int32
	var i, j, k, N, l, O, P, Q int32
	_ = n
	n = 0
	o = m.G0
	b = o - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 65175
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	q = Fn25510(m, 82575928)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn22907(m, q, 17)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[74]))
	u = *(*int32)(unsafe.Add(a, _consts[75]))
	v = *(*int32)(unsafe.Add(a, _consts[76]))
	w = *(*int32)(unsafe.Add(a, _consts[77]))
	x = *(*int32)(unsafe.Add(a, _consts[78]))
	y = *(*int32)(unsafe.Add(a, _consts[79]))
	z = *(*int32)(unsafe.Add(a, _consts[80]))
	A = *(*int32)(unsafe.Add(a, _consts[81]))
	B = *(*int32)(unsafe.Add(a, _consts[82]))
	C = *(*int32)(unsafe.Add(a, _consts[83]))
	D = *(*int32)(unsafe.Add(a, _consts[84]))
	E = *(*int32)(unsafe.Add(a, _consts[85]))
	F = *(*int32)(unsafe.Add(a, _consts[86]))
	G = *(*int32)(unsafe.Add(a, _consts[87]))
	H = *(*int32)(unsafe.Add(a, _consts[88]))
	I = *(*int32)(unsafe.Add(a, _consts[89]))
	J = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b+64))) = J
	*(*int32)(unsafe.Add(a, uint32(b+60))) = I
	*(*int32)(unsafe.Add(a, uint32(b+56))) = H
	*(*int32)(unsafe.Add(a, uint32(b+52))) = G
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b+44))) = E
	*(*int32)(unsafe.Add(a, uint32(b+40))) = D
	*(*int32)(unsafe.Add(a, uint32(b+36))) = C
	*(*int32)(unsafe.Add(a, uint32(b+32))) = B
	*(*int32)(unsafe.Add(a, uint32(b+28))) = A
	*(*int32)(unsafe.Add(a, uint32(b+24))) = z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = y
	g = 16
	*(*int32)(unsafe.Add(a, uint32(b+g))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	K = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = K - g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if h < 1 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = L
	i = h
c:
	j = 4
	k = f + j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	l = i + -1
	if l != 0 {
		e = e + j
		f = k
		i = l
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 65176
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	O = Fn3469(m, c)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		*(*int32)(unsafe.Add(a, _consts[91])) = O
		Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 96
		return
	}
a:
	return
}
func Fn10310(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var v, w, b, x, g, d, y, n, z, o, A, h, B, C, D, p int32
	var q, r, E, F, i, j, e, G, f, H, s, I, J, t, K, L int32
	var c, u, N, O, P, Q, R, S, T, k, U, V int32
	var W, l, X, Y float64
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 701273670156289
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == v {
		goto b
	}
	d = Fn3618(m, g, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163281
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	o = z << 3
	A = *(*int32)(unsafe.Add(a, uint32(n+o)+16))
	if 4294967267 < uint32(A+-1926) {
		p = d
		q = n
		r = o
		goto c
	}
	h = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	p = h
	q = D
	r = C << 3
c:
	E = *(*int32)(unsafe.Add(a, uint32(q+r)+136))
	W = m.T0[E].(func(*base.Module, int32, int32) float64)(m, p, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163282
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	j = i
	e = 1
	l = W
d:
	G = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if G <= e {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163283
	f = Fn3618(m, j, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163285
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(s+I<<3)+16))
	if 4294967267 < uint32(J+-1926) {
		c = f
		u = s
		goto f
	}
	t = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	c = t
	u = L
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163286
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(u+N<<3)+132))
	X = m.T0[O].(func(*base.Module, int32, int32) float64)(m, c, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163287
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+136))
	Y = m.T0[S].(func(*base.Module, int32, int32) float64)(m, c, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163282
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k != 0 {
		j = k
		e = e + 1
		l = base.F64_add(base.F64_add(Y, base.F64_add(l, X)), float64(10))
		goto d
	}
b:
	Fn22909(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
	return l
a:
	return float64(0)
}
func Fn10323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, i, f, g, j, k, u, l, v, w, n, c, x, h int32
	var y, d, z, e, A, o, B, C, D, p, q, E int32
	var F, r float64
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f == s {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162928
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162929
	j = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = Fn12457(m, j, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 162930
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	v = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if v&1 != 0 {
		goto d
	}
	Fn18259(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162931
	n = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	c = Fn7005(m, k, l, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162932
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162933
	h = Fn7008(m, c, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162934
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	F = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162935
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = Fn22911(m, 83102656)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162936
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	r = base.F64_mul(F, float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = float64(0)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162937
	e = Fn22911(m, 83102656)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162938
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = float64(-20)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162939
	o = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	Fn7006(m, c, o, d, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	p = c
	q = C
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return p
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
	D = *(*int32)(unsafe.Add(a, _consts[92]))
	p = D
	q = i
	goto e
a:
	return 0
}
func Fn10786(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, g, i, c, o, d, e, f, p, q, r, j, h int32
	var s, t, u int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 124325
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l0 == k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124326
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124327
	i = 89368760
	c = Fn1741(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if 3382 < c {
		goto e
	}
	if c != 3201 {
		goto f
	}
	d = 89368740
	e = 89319164
	f = 124328
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = Fn1714(m, g, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto g
	}
	j = 89368760
h:
	h = j
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	m.G0 = b + 32
	return t
d:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = 89368752
	e = 89332620
	f = 124333
	goto a
j:
	d = 89368744
	e = 89319180
	f = 124331
	goto a
k:
	d = 89368736
	e = 89330912
	f = 124329
	goto a
e:
	if 3650 < c {
		goto l
	}
	if c == 3383 {
		goto j
	}
	if c != 3428 {
		h = i
		goto c
	}
	d = 89368748
	e = 89319188
	f = 124332
	goto a
b:
	return 0
f:
	if c == 3246 {
		goto k
	}
	if c != 3276 {
		h = i
		goto c
	}
	d = 89368764
	e = 89319148
	f = 124330
	goto a
l:
	if c == 3651 {
		goto i
	}
	if c != 3886 {
		h = i
		goto c
	}
	d = 89368756
	e = 89319152
	f = 124334
	goto a
g:
	j = d
	goto h
}
func Fn10788(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, g, i, c, o, d, e, f, p, q, r, j, h int32
	var s, t, u int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 124345
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l0 == k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124346
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124347
	i = 89368820
	c = Fn1741(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if 3382 < c {
		goto e
	}
	if c != 3201 {
		goto f
	}
	d = 89368800
	e = 89319164
	f = 124348
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = Fn1714(m, g, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto g
	}
	j = 89368820
h:
	h = j
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	m.G0 = b + 32
	return t
d:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = 89368812
	e = 89332620
	f = 124353
	goto a
j:
	d = 89368804
	e = 89319180
	f = 124351
	goto a
k:
	d = 89368796
	e = 89330912
	f = 124349
	goto a
e:
	if 3650 < c {
		goto l
	}
	if c == 3383 {
		goto j
	}
	if c != 3428 {
		h = i
		goto c
	}
	d = 89368808
	e = 89319188
	f = 124352
	goto a
b:
	return 0
f:
	if c == 3246 {
		goto k
	}
	if c != 3276 {
		h = i
		goto c
	}
	d = 89368796
	e = 89319148
	f = 124350
	goto a
l:
	if c == 3651 {
		goto i
	}
	if c != 3886 {
		h = i
		goto c
	}
	d = 89368816
	e = 89319152
	f = 124354
	goto a
g:
	j = d
	goto h
}
func Fn10789(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, g, i, c, o, d, e, f, p, q, r, j, h int32
	var s, t, u int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 124355
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l0 == k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124356
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124357
	i = 89368848
	c = Fn1741(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if 3382 < c {
		goto e
	}
	if c != 3201 {
		goto f
	}
	d = 89368828
	e = 89319164
	f = 124358
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = Fn1714(m, g, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto g
	}
	j = 89368848
h:
	h = j
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	m.G0 = b + 32
	return t
d:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = 89368840
	e = 89332620
	f = 124363
	goto a
j:
	d = 89368832
	e = 89319180
	f = 124361
	goto a
k:
	d = 89368824
	e = 89330912
	f = 124359
	goto a
e:
	if 3650 < c {
		goto l
	}
	if c == 3383 {
		goto j
	}
	if c != 3428 {
		h = i
		goto c
	}
	d = 89368836
	e = 89319188
	f = 124362
	goto a
b:
	return 0
f:
	if c == 3246 {
		goto k
	}
	if c != 3276 {
		h = i
		goto c
	}
	d = 89368852
	e = 89319148
	f = 124360
	goto a
l:
	if c == 3651 {
		goto i
	}
	if c != 3886 {
		h = i
		goto c
	}
	d = 89368844
	e = 89319152
	f = 124364
	goto a
g:
	j = d
	goto h
}
func Fn11115(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, e, u, h, v, w, i, x, j, f, y, z, k int32
	var c, A, l, B, C, D, n, E, g, F, G, o, d, H, p, I int32
	var J, K, q, L, N, O, P, Q, R int32
	_ = r
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 690776770084867
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 690772475117568
	u = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	h = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if u&1 != 0 {
		i = h
		goto c
	}
	Fn18312(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = w
c:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160836
	j = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if e == x {
		goto b
	}
	f = Fn17680(m, e, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160838
	z = 0
	k = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if f == z {
		goto b
	}
	c = Fn17681(m, f, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160840
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if c == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+100))
	n = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160841
	g = Fn11116(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160843
	G = 0
	o = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if g == G {
		goto b
	}
	d = Fn17681(m, g, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160845
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if d == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+100))
	q = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160846
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = Fn12397(m, n, q, N)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 48
		return O
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11117(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, e, u, h, v, w, i, x, j, f, y, z, k int32
	var c, A, l, B, C, D, n, E, g, F, G, o, d, H, p, I int32
	var J, K, q, L, N, O, P, Q, R int32
	_ = r
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 690832604659715
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 690772475117568
	u = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	h = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if u&1 != 0 {
		i = h
		goto c
	}
	Fn18312(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = w
c:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160849
	j = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if e == x {
		goto b
	}
	f = Fn17680(m, e, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160851
	z = 0
	k = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if f == z {
		goto b
	}
	c = Fn17681(m, f, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160853
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if c == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+100))
	n = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160854
	g = Fn11116(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160856
	G = 0
	o = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if g == G {
		goto b
	}
	d = Fn17681(m, g, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160858
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if d == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+100))
	q = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160859
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = Fn12397(m, n, q, N)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 48
		return O
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11167(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var q, r, b, s, c, t, u, v, w, g, x, h, d, y, z, A int32
	var B, i, e, C, D, E, F, j, f, G, H, I, J, K, L int32
	var N, O, P, k, l, n, o, p float64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 160728
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	c = Fn11164(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160730
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+152))
	g = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160732
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+100))
	N = m.T0[A].(func(*base.Module, int32, int32) float64)(m, d, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160734
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+100))
	O = m.T0[E].(func(*base.Module, int32, int32) float64)(m, e, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160736
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+104))
	P = m.T0[I].(func(*base.Module, int32, int32) float64)(m, f, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160737
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if g == 0 {
		goto b
	}
	k = base.F64_add(base.F64_add(O, P), float64(-6))
	l = *(*float64)(unsafe.Add(a, uint32(g)+8))
	if base.F64_gt(base.F64_sub(k, base.F64_add(N, float64(6))), l) != 0 {
		p = float64(0)
		goto c
	}
	n = base.F64_add(base.F64_add(k, float64(6)), l)
	if base.F64_gt(n, l2) != 0 {
		goto d
	}
	o = float64(0)
e:
	p = o
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return p
a:
	return float64(0)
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
d:
	o = base.F64_sub(n, l2)
	goto e
}
func Fn11598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, j, b, k, l, n, o, p, q, c, r, s, f, t, d, u int32
	var v, w, e, x, y, z, A, B, h, C, D, E, F, G, H, I int32
	var J, K, L, N, O int32
	var i int64
	g = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 549742928986117
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l2 == g {
		c = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-6021) < 8 {
		c = l2
		goto b
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 127998
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 127999
	r = Fn25510(m, 82999752)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = Fn22907(m, r, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128000
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	d = Fn22911(m, 82999752)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128001
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	v = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if v&1 != 0 {
		goto d
	}
	Fn12398(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	e = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, _consts[100]))
	z = *(*int32)(unsafe.Add(a, _consts[101]))
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	h = 2048
	C = base.I32_div_s(d-B, h)
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = base.I32_div_s(f-E, h)
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32((f+15)&-4))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128004
	if c == e {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+116))
	m.T0[I].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 128005
	K = Fn8460(m)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 48
		return K
	}
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11647(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, q, d, r, f, s, g, h, t, u, v int32
	var w, x, y, z, A, B, e, C, i, j, D, E, F, G, H, I int32
	var J, K, L int32
	var k int64
	_, _, _ = l, A, J
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 368761597067268
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	c = Fn22911(m, 82646704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85860
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn3419(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85861
	d = Fn22911(m, 83021416)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85862
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = *(*int32)(unsafe.Add(a, _consts[102]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = f | 1
	Fn11452(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85863
	g = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn22911(m, 83003376)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = base.I32_div_s(d-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85864
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn11836(m, d, g, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85865
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	if c != 0 {
		goto c
	}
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85866
	A = Fn3413(m, c, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85867
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn22911(m, 83021672)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85868
	i = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = Fn11354(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = base.I32_div_s(e-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85869
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn11836(m, e, i, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85870
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	J = Fn3413(m, c, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return c
}
func Fn11831(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var l, q, b, r, d, s, t, f, g, e, u, v, c, h, w, x int32
	var n, y, i, z, j, o, A, B, C int32
	var p int64
	var k, D, E float64
	l = 0
	q = m.G0
	b = q - 64
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 674348520177669
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if l1 == l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157010
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	s = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 456134116769793
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 8
	if d == s {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157011
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == t {
		goto a
	}
	e = g
	k = float64(0)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157012
	u = Fn2926(m, e, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157014
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto a
	}
	w = Fn10681(m, h, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157016
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if c == n {
		goto a
	}
	D = Fn11109(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157017
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	i = Fn2906(m, e, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157011
	if i != 0 {
		e = i
		k = base.F64_add(k, D)
		goto c
	}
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
d:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157018
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157020
	if c == j {
		goto a
	}
	E = Fn11111(m, c, o)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 64
		return base.F64_add(k, E)
	}
b:
	return float64(0)
}
func Fn12446(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var j, s, b, t, g, d, u, v, w, c, x, y, z, A, B, C int32
	var D, E, F, e, G, k, H, I, l, J, K, f, n, L, N, O int32
	var P, Q, R int32
	var h, o, p, S, q, i, r float64
	j = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 757915698855938
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == j {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176468
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+224))
	c = m.T0[w].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176469
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176470
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+108))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	r = float64(0)
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return base.F64_sub(l1, r)
b:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
c:
	h = float64(0)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176471
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+104))
	e = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176473
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(k+H<<3)+16))
	if 4294967293 < uint32(I+-7613) {
		f = e
		n = k
		goto f
	}
	l = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	f = l
	n = K
f:
	o = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_gt(o, l1) != 0 {
		i = h
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(f)+16))
	if base.F64_gt(l1, p) != 0 {
		goto h
	}
	q = base.F64_sub(l1, o)
i:
	i = base.F64_add(h, q)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176470
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(n+L<<3)+108))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		h = i
		goto e
	}
	r = i
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176474
	S = *(*float64)(unsafe.Add(a, uint32(f)+8))
	q = base.F64_sub(p, S)
	goto i
}
func Fn12677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, q, b, r, e, s, f, t, u, v, w, n, x, o, g, y int32
	var h, z, A, B, c, C, D, k, l, i, E, p, F, G, H, I int32
	var J, d, K, L int32
	j = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 790935407427586
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == j {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if s <= l1 {
		d = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184155
	f = Fn3618(m, e, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184157
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-7429) {
		o = f
		goto f
	}
	n = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = n
f:
	g = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184158
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if y <= l2 {
		d = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184159
	h = Fn3618(m, g, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184160
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h != 0 {
		goto g
	}
	k = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184162
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	i = Fn3383(m, l, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184163
	if i == p {
		d = 0
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if 4294967293 < uint32(H+-6497) {
		d = i
		goto d
	}
	I = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = I
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return d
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
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(c+-2042) < 4721 {
		goto c
	}
	if uint32(c+-6765) < 456 {
		goto c
	}
	if uint32(c+-7223) < 4294961929 {
		goto c
	}
	if c&8190 == 1858 {
		goto c
	}
	if uint32(c+-1894) < 38 {
		goto c
	}
	if 105 < uint32(c+-1934) {
		k = h
		goto e
	}
c:
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = C
	goto e
}
func Fn12883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, k, b, l, e, c, n, h, f, o, p, q, i, r, s, t int32
	var u, v, w, j, x, y, z, d, A, B, C, D, E, F, G int32
	var H, I, J, K, L int64
	_ = y
	g = 0
	k = m.G0
	b = k - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 11
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	base.MemoryFill(m, b+24, g, int32(40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25540
	if e == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25541
	c = Fn22911(m, 82662792)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25542
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25544
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+72))
	i = m.T0[q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25545
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	w = *(*int32)(unsafe.Add(a, _consts[105]))
	if l1 != w {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25546
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25547
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn3643(m, j, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 25549
c:
	y = Fn3897(m, c, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25550
	d = Fn22911(m, 83097176)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	I = *(*int64)(unsafe.Add(a, uint32(l0)+44))
	J = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	L = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = base.I32_div_s(d-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = H
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 64
	return d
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25549
	if c == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn13215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, q, b, r, f, c, s, g, h, d, e, i, j, k, t, l int32
	var n, u, v, w, x int32
	var o int64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 463439856140292
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107909
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	c = Fn13209(m, b, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107910
	if l3 == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 1 {
		goto c
	}
	d = (l3 + 15) & -4
	e = 0
	i = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107911
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107912
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if i <= e+1 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107913
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107914
	Fn13211(m, c, j, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107910
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	l = e + 2
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < n {
		d = d + 8
		e = l
		i = n
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 107915
	if l1 != 0 {
		goto f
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107916
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn13214(m, l1, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return
e:
	Fn22930(m)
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
func Fn13304(m *base.Module) {
	a := m.M
	var p, q, b, r, i, s, t, d, u, e, v, j, w, x, k, l int32
	var y, z, A, n, f, B, c, C, o, D, E, F, G, g, H, I int32
	var J, K, L int32
	var h int64
	_, _ = p, K
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 752284996730886
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	i = *(*int32)(unsafe.Add(a, _consts[106]))
	if i&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = i | 1
	Fn13304(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175156
	t = *(*int32)(unsafe.Add(a, _consts[107]))
	d = Fn5116(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175157
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn5127(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175158
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn5133(m, d, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175159
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	x = *(*int32)(unsafe.Add(a, _consts[108]))
	k = -1
	l = Fn5102(m, x, 0, j, 1, k, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175160
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	z = *(*int32)(unsafe.Add(a, _consts[109]))
	A = *(*int32)(unsafe.Add(a, _consts[110]))
	n = 0
	f = Fn5117(m, z, A, 1, 2, n, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175161
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	c = Fn5126(m, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175162
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	o = Fn5133(m, f, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175163
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	Fn5103(m, d, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 175164
	Fn5103(m, f, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175165
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	g = Fn5116(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175166
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn5103(m, c, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175167
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn5103(m, g, e)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = 0
		*(*int32)(unsafe.Add(a, _consts[112])) = l
		L = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = L
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn13723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, o, p, q, g, r, c, s, f, t, u, v, w int32
	var x, y, d, z, e, A, B, C, h, D, i, E, F, G, H, I int32
	var J int32
	var j, K, L, N float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47777
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47778
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+184))
	g = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47779
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn13722(m, l0, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47780
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_gt(j, float64(0)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47781
	f = Fn22911(m, 83113704)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47782
	K = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn13724(m, f, j, K)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47783
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+120))
	m.T0[x].(func(*base.Module, int32, int32))(m, l1, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47784
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn22911(m, 83039216)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47785
	L = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	N = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = N
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47786
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+192))
	h = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47788
	if e == i {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+148))
	m.T0[G].(func(*base.Module, int32, int32))(m, e, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return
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
	return
}
func Fn14088(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, p, c, h, q, r, s, t, d, u, g, v, i int32
	var w, x, y, z, e, A, j, B, C, D, E, f, F, k, G, H int32
	var I, J, K, L int32
	var N, O, P, Q float64
	var R float32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 210149
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	Fn14062(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210150
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	N = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	O = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	P = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	Q = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	h = Fn14084(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210152
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+192))
	d = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210153
	g = Fn12394(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210155
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	i = Fn12321(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210157
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+192))
	e = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210158
	R = *(*float32)(unsafe.Add(a, uint32(l0)+76))
	j = Fn12180(m, base.F64_mul(base.F64_sqrt(base.F64_abs(base.F64_sub(base.F64_mul(O, N), base.F64_mul(Q, P)))), base.F64_promote_f32(R)))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210160
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+192))
	f = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210162
	if f == k {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+120))
	m.T0[I].(func(*base.Module, int32, int32))(m, f, l1)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = K
		m.G0 = b + 32
		return
	}
a:
	return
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
}
func Fn14186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, b, B, C, g, D, h, E, i, F, j, G, k, H, l int32
	var I, n, J, K, L, o, N, O, p, P, Q, q, R, S int32
	var c, e, r, s, t, T, U, d, f, u, v, w, x, y float64
	_ = z
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 102541
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	Fn14185(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102543
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	c = Fn14113(m, g, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102545
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	e = Fn14113(m, h, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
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
	if base.F64_ne(e, float64(0)) != 0 {
		goto c
	}
	t = e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102547
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	T = Fn14116(m, i, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102549
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	U = Fn14116(m, j, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102551
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	d = Fn14113(m, k, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102553
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	f = Fn14113(m, l, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if base.F64_ne(d, d) != 0 {
		v = d
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto d
	}
	w = f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102554
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	x = base.F64_add(T, U)
	y = base.F64_add(t, w)
	J = *(*int32)(unsafe.Add(a, uint32(n)+44))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	L = *(*int32)(unsafe.Add(a, _consts[113]))
	if J != L {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102555
	o = Fn22911(m, 83101624)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102556
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	Fn13485(m, o, y, x)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = o
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return q
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = s
	goto g
c:
	if base.F64_ge(c, e) != 0 {
		goto k
	}
	r = e
l:
	s = r
	goto e
k:
	r = c
	goto l
f:
	w = v
	goto h
d:
	if base.F64_ge(d, f) != 0 {
		goto m
	}
	u = f
n:
	v = u
	goto f
m:
	u = d
	goto n
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102557
	p = Fn22911(m, 83101624)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102558
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	Fn13485(m, p, x, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = p
	goto j
}
func Fn14283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, q, b, r, g, s, c, t, u, h, e, i, j, v, k, f int32
	var w, l, n, x, y, z, A, d, B, o, C, D, E, F, G, H int32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 101313
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	g = *(*int32)(unsafe.Add(a, _consts[114]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = g | 1
	Fn14275(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101314
	c = Fn22911(m, 83119808)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101315
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn13868(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101316
	if l3 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 1 {
		goto e
	}
	e = (l3 + 15) & -4
	i = h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101317
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101318
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn13874(m, c, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = i + -1
	if k != 0 {
		e = e + 4
		i = k
		goto f
	}
e:
	if l2 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101319
	f = Fn12395(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101321
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f != 0 {
		l = f
		goto c
	}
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
	return
c:
	n = Fn12321(m, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101324
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101325
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+192))
	d = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101327
	if d == o {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+120))
	m.T0[E].(func(*base.Module, int32, int32))(m, d, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101322
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101323
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	l = l1
	goto c
}
func Fn14346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, s, b, t, g, i, d, u, v, j, w, c, x, k, y, z int32
	var A, e, B, l, C, D, n, E, F, G, f, H, I int32
	var J, K, L, o, p, N, q, O, P float64
	var r int64
	h = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 108868
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if l0 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108869
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d == i {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 108870
	u = Fn14373(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		f = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108871
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108872
	J = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	K = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	L = *(*float64)(unsafe.Add(a, uint32(d)+112))
	o = float64(0.5)
	p = base.F64_mul(base.F64_sub(K, L), o)
	N = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	q = base.F64_mul(base.F64_sub(N, J), o)
	j = Fn14374(m, d, p, q)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108873
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	c = Fn22911(m, 83148528)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	O = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	P = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = P
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = O
	k = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108875
	e = Fn14375(m, c, j, p, q, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108876
	if e == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108877
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if C != 0 {
		goto d
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(e)+8)))
	if l2 == D {
		f = e
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108878
	n = Fn3704(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108879
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	F = Fn14262(m, l2, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = F
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return f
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
func Fn14459(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, e, s, t, j, u, v, k, l, d, w, x, f int32
	var y, g, z, n, A, B, C, D, E, o, c, F, G, H, I, h int32
	var J, K, L, N, O, i, P, Q int32
	_, _, _, _ = p, A, H, K
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, _consts[115]))
	if e == s {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[116]))
	if e == t {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114606
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	v = *(*int32)(unsafe.Add(a, _consts[117]))
	if e == v {
		goto f
	}
	k = 2896
g:
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	d = Fn22911(m, 82569200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114607
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114608
	f = Fn1572(m, d, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114610
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114612
	if g == n {
		goto b
	}
	A = Fn1586(m, g, 62)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 114613
	C = Fn1573(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = C
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return i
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114614
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	c = Fn22911(m, 82569200)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114615
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114616
	H = Fn1586(m, c, 39)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114617
	h = Fn1572(m, c, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114619
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	K = Fn1586(m, h, 39)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 114620
	N = Fn1573(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = N
	goto c
e:
	E = *(*int32)(unsafe.Add(a, _consts[119]))
	i = E
	goto c
f:
	k = 54664
	goto g
a:
	return 0
}
func Fn14571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, i, r, s, d, t, j, u, c, v, w, x, e int32
	var y, f, z, A, g, B, C, D, k, E, l, F, h, G, n, H int32
	var I, J, K, L int32
	_, _ = o, C
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 175277615349763
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	i = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	r = Fn14558(m, l0, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40811
	d = Fn14555(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40813
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	j = Fn14556(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40814
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40815
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40816
	x = *(*int32)(unsafe.Add(a, _consts[121]))
	e = Fn1572(m, c, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40818
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40820
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[122]))
	g = Fn1572(m, f, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40822
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	C = Fn1572(m, g, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40823
	k = Fn1573(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40824
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = Fn14555(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40825
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	h = Fn14557(m, k, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40827
	if h == n {
		goto b
	}
	Fn22925(m, h)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40828
	I = Fn14559(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return I
}
func Fn15018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, y, b, k, l, n, z, A, e, o, c, d, B, C, p, D int32
	var f, E, g, F, G, H, q, I, r, s, J, K, L, t, u, v int32
	var h, w, x, N, i, O int32
	var P int64
	j = 0
	y = m.G0
	b = y - 208
	m.G0 = b
	k = -1
	l = j
	n = j
d:
	if k == 1 {
		c = l
		d = n
		goto e
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	e = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	o = b + 4
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	c = z
	d = b + 180
e:
	if c != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 64070
	if l1 != 0 {
		goto h
	}
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	L = int32(m.ExcTag)
	P = int64(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
		goto j
	}
	m.ExcPending = 1
k:
	return 0
l:
	Fn95(m, r, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 208
	return s
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(I)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if c != 1 {
		goto l
	}
	s = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 64071
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l1
	C = *(*int32)(unsafe.Add(a, _consts[123]))
	p = Fn15668(m, l1, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 64072
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = p
	f = Fn22911(m, 83032928)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 64073
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 64074
	g = Fn22911(m, 83033184)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 64075
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	Fn11857(m, g, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 64076
	Fn11858(m, g, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 64077
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
	s = q
	goto b
j:
	t = int32(P)
	m.G0 = b
	u = 4
	v = *(*int32)(unsafe.Add(a, uint32(t+u)))
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	w = b + u
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if x == 0 {
		goto c
	}
	if w == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if N == w {
		goto m
	}
	i = 0
n:
	if i != 0 {
		goto o
	}
	Fn95(m, h, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	k = i
	l = v
	n = d
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	i = x
	goto n
}
func Fn15065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, c, f, k, d, t, u, v, w, x, y, g, z int32
	var l, A, h, e, B, n, C, D, E, F, G, i, H, o, I, j int32
	var J, K, L, N, O, P, Q, R int32
	var p float64
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 429187491954691
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == q {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99930
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	k = 0
	d = Fn3618(m, f, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99932
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		g = k
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-1) < 2 {
		g = d
		goto c
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
c:
	z = *(*int32)(unsafe.Add(a, _consts[124]))
	l = Fn15059(m, b, g, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99934
	if h == 0 {
		goto b
	}
	e = Fn3618(m, h, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99936
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = 0
	if e == n {
		i = n
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if uint32(E+-1) < 2 {
		i = e
		goto d
	}
	F = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = F
d:
	H = *(*int32)(unsafe.Add(a, _consts[125]))
	o = Fn15059(m, b, i, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99937
	j = Fn22911(m, 83101624)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99938
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	K = Fn2052(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99939
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	N = Fn2052(m, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 99940
	Fn13485(m, j, base.F64_mul(p, base.F64_convert_i32_s(K)), base.F64_mul(p, base.F64_convert_i32_s(N)))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return j
b:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn15424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) int32 {
	a := m.M
	var r, s, b, t, i, u, c, v, w, x, y, e, j, z, A, f int32
	var k, d, B, C, D, g, E, h, F, l, G, H, n, I, o, p int32
	var J, K, L, N, O int32
	var q int64
	_ = G
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 544649097773061
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	i = Fn13439(m, 10)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126812
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	c = Fn12900(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l1 != 0 {
		f = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126813
	w = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if w&1 != 0 {
		goto d
	}
	Fn12398(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126815
	y = 0
	e = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	j = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if e == y {
		goto b
	}
	z = Fn12363(m, e, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126816
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	d = Fn22911(m, 82569200)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126817
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Fn1584(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126818
	D = *(*int32)(unsafe.Add(a, _consts[126]))
	g = Fn1572(m, d, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126820
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126822
	if h == l {
		goto b
	}
	G = Fn1586(m, h, 41)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126823
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	n = Fn1573(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126825
	if c == o {
		goto b
	}
	p = Fn12916(m, c, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126826
	K = Fn12844(m, n, p)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 48
		return K
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15564(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, h, p, q, r, s, d, t, g, u, v, w, e int32
	var x, y, z, i, A, B, c, C, j, D, k, E, F, G, H, I int32
	var J, f, K, L int32
	_, _, _ = l, E, I
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 80863
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	h = *(*int32)(unsafe.Add(a, _consts[127]))
	if h&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = h | 1
	Fn15563(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80864
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80865
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	q = *(*int32)(unsafe.Add(a, _consts[128]))
	r = Fn1952(m, l0, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80866
	d = Fn22911(m, 83199816)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80867
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = Fn22911(m, 83200072)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80868
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn15565(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80869
	e = Fn15566(m, d, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if y != 0 {
		f = 0
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80870
	A = Fn1709(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if z != A {
		f = i
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 80871
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80872
	c = Fn22911(m, 82648584)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80873
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn3470(m, c, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80875
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if c == 0 {
		goto c
	}
	E = Fn3482(m, c, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if G == 0 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80877
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	H = *(*int32)(unsafe.Add(a, _consts[129]))
	I = Fn3472(m, c, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = c
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return f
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
}
func Fn16058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, e, p, q, r, s, t, u, f, v, w, i, x int32
	var y, z, c, A, B, C, d, D, j, E, F, G, H, I, g, h int32
	var k, J, K, L, N, O, P, Q int32
	_, _ = l, K
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181165
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	e = Fn22911(m, 82646704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181166
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn3419(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181167
	f = Fn22911(m, 82669240)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181168
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn4001(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = base.I32_div_s(l0-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181170
	if l1 == i {
		goto b
	}
	c = Fn3477(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181171
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181172
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(B < C) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181173
	d = Fn3478(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181174
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = 0
	if d == j {
		g = j
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if uint32(G+-7109) < 2 {
		g = d
		goto c
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = H
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181175
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	k = Fn16081(m, g, float64(2))
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181177
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if h == 0 {
		goto b
	}
	K = Fn3413(m, h, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181172
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if N < O {
		goto e
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return
a:
	return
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
}
func Fn16078(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, u, b, v, w, x, y, o, z, f, A, p, B, C, D, E int32
	var e, F, g, G, H, I, J, K, L, j, N, O, P int32
	var c, Q, h, q, r, k, d, R, i, s, t, l float64
	n = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 168312
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	if l1 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168313
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+184))
	o = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168314
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	f = Fn16077(m, l0, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168315
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	c = float64(0)
	Q = *(*float64)(unsafe.Add(a, uint32(f)+24))
	h = base.F64_neg(Q)
	if base.F64_ne(c, c) != 0 {
		r = c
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
	k = h
g:
	d = float64(0)
	R = *(*float64)(unsafe.Add(a, uint32(f)+32))
	i = base.F64_neg(R)
	if base.F64_ne(d, d) != 0 {
		t = d
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto d
	}
	l = i
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168316
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	p = Fn16076(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168317
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+192))
	e = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l1, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto i
	}
	if base.F64_eq(l, float64(0)) != 0 {
		j = e
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168318
	g = Fn22911(m, 83039216)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168319
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = l
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168321
	if e == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+192))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = K
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168322
	Fn16079(m, l0, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	k = r
	goto g
c:
	if base.F64_ge(c, h) != 0 {
		goto k
	}
	q = h
l:
	r = q
	goto e
k:
	q = c
	goto l
f:
	l = t
	goto h
d:
	if base.F64_ge(d, i) != 0 {
		goto m
	}
	s = i
n:
	t = s
	goto f
m:
	s = d
	goto n
}
func Fn16353(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, j, p, c, q, d, r, f, s, t, u, v, w int32
	var g, k, x, y, z, A, e, B, C, D, E, F, G, h, H, I int32
	var J, K, L, i, N, O, P, Q int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 28931
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	j = *(*int32)(unsafe.Add(a, _consts[130]))
	if j&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = j | 1
	Fn16352(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	if l0 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28932
	c = Fn22911(m, 83235784)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn4163(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28934
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = 0
	if d == f {
		g = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-2545) < 2 {
		g = d
		goto b
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = v
b:
	k = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28935
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	A = *(*int32)(unsafe.Add(a, _consts[132]))
	e = Fn4163(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28936
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		h = f
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if uint32(E+-1) < 2 {
		h = e
		goto c
	}
	F = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = F
c:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = base.I32_div_s(c-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return c
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28937
	i = Fn22911(m, 82596568)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28938
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	O = *(*int32)(unsafe.Add(a, _consts[131]))
	Fn1605(m, i, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28939
	Fn22925(m, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16370(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, i, w, x, j, y, d, z, A, e, B, C, k int32
	var f, D, g, E, l, F, G, n, o, c, H, I, J, p, h, K int32
	var L, N, q, r, O, P int32
	var s int64
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 205973746614276
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	i = *(*int32)(unsafe.Add(a, _consts[133]))
	if i&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = i | 1
	Fn16368(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47958
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47959
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	x = *(*int32)(unsafe.Add(a, _consts[134]))
	j = Fn2171(m, l0, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j < 1 {
		r = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47960
	d = Fn1706(m, l0, 0, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	A = 0
	e = *(*int32)(unsafe.Add(a, _consts[135]))
	if e == A {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47967
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	p = e
f:
	h = Fn5061(m, p, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47969
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	L = Fn5022(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto g
	}
	q = 0
h:
	r = q
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return r
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47961
	B = *(*int32)(unsafe.Add(a, _consts[136]))
	C = *(*int32)(unsafe.Add(a, _consts[137]))
	k = 0
	f = Fn5117(m, B, C, 1, 2, k, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47962
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn5127(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47963
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	l = Fn5133(m, f, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47964
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	G = *(*int32)(unsafe.Add(a, _consts[138]))
	n = 0
	o = -1
	c = Fn5102(m, G, n, l, n, o, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47965
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn5103(m, f, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, _consts[135])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47967
	if c == J {
		goto b
	}
	p = c
	goto f
g:
	q = d
	goto h
}
func Fn16604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, s, b, t, u, v, w, x, i, y, z, A, d, c, B, e int32
	var j, k, l, C, n, D, E, o, F, p, f, G, H, I, g, J int32
	var K, L, N int32
	var h, q int64
	_, _ = r, G
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 247664994156550
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	u = Fn16601(m, l0, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57665
	w = Fn12477(m, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = l4
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57666
	i = Fn5530(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57667
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	z = Fn12457(m, i, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57668
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83241808)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57670
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if e == 0 {
		goto b
	}
	l = Fn17649(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57671
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	n = Fn16602(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57672
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	Fn16577(m, c, l1, l2, l3, d, k, j, l5, l, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = b + 32
	q = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = q
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 57673
	Fn16603(m, l0, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57675
	p = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	G = Fn3462(m, f, c, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 48
	return c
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57676
	g = Fn22911(m, 82573472)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57677
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1610(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57678
	Fn22925(m, g)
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
func Fn16707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, p, d, q, r, s, t int32
	var u, v, w, e, x, y, z, A, B, C, D, f, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R int32
	_, _, _, _, _, _, _, _, _ = g, n, s, u, z, B, G, I, L
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62415
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62416
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62417
	l = *(*int32)(unsafe.Add(a, _consts[139]))
	n = Fn1723(m, c, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62418
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62419
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	p = *(*int32)(unsafe.Add(a, _consts[140]))
	d = Fn15667(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62420
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = *(*int32)(unsafe.Add(a, _consts[141]))
	s = Fn1723(m, c, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62421
	u = Fn1723(m, c, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62422
	w = *(*int32)(unsafe.Add(a, _consts[142]))
	e = Fn15667(m, l2, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62423
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	y = *(*int32)(unsafe.Add(a, _consts[143]))
	z = Fn1723(m, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62424
	B = Fn1723(m, c, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62425
	D = *(*int32)(unsafe.Add(a, _consts[144]))
	f = Fn15667(m, l2, D, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62426
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	F = *(*int32)(unsafe.Add(a, _consts[145]))
	G = Fn1723(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62427
	I = Fn1723(m, c, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62428
	K = *(*int32)(unsafe.Add(a, _consts[146]))
	L = Fn1723(m, c, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62429
	O = Fn1573(m, c)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 32
		return O
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, p, d, q, r, s, t int32
	var u, v, w, x, y, z, e, A, B, C, D, E, F, G, f, H int32
	var I, J, K, L, N, O, P, Q, R int32
	_, _, _, _, _, _, _, _, _ = g, n, s, u, x, C, E, J, L
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 61389
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61390
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61391
	l = *(*int32)(unsafe.Add(a, _consts[147]))
	n = Fn1723(m, c, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61392
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61393
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	p = *(*int32)(unsafe.Add(a, _consts[37]))
	d = Fn15668(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61394
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = *(*int32)(unsafe.Add(a, _consts[148]))
	s = Fn1723(m, c, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61395
	u = Fn1723(m, c, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61396
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	w = *(*int32)(unsafe.Add(a, _consts[146]))
	x = Fn1723(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61397
	z = *(*int32)(unsafe.Add(a, _consts[149]))
	e = Fn15667(m, l2, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61398
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	B = *(*int32)(unsafe.Add(a, _consts[42]))
	C = Fn1723(m, c, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61399
	E = Fn1723(m, c, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61400
	G = *(*int32)(unsafe.Add(a, _consts[39]))
	f = Fn15667(m, l2, G, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61401
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	I = *(*int32)(unsafe.Add(a, _consts[40]))
	J = Fn1723(m, c, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61402
	L = Fn1723(m, c, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 61403
	O = Fn1573(m, c)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 32
		return O
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17070(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, b, u, d, v, w, x, y, j, z, f, A, k, e, B int32
	var g, h, C, D, l, n, o, p, i, E, F, q, r, G, H, I int32
	var J int32
	var c float64
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 640121925795843
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == s {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+100))
	m.T0[x].(func(*base.Module, int32, int32))(m, d, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 149041
	j = Fn17067(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149042
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149043
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	f = Fn7887(m, l1, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149045
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	k = 2
	e = Fn7860(m, f, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149047
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = Fn16991(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149049
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	c = Fn15477(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(c), float64(2.147483648e+09)) == 0 {
		goto c
	}
	o = base.I32_trunc_sat_f64_s(c)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149050
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if e == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149051
	i = Fn7838(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149052
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149053
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	r = Fn7812(m, l1, o+(F^-1), q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149054
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	Fn7844(m, e, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return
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
	return
c:
	if base.F64_gt(c, float64(0)) != 0 {
		goto e
	}
	l = -2147483648
f:
	if base.F64_ne(c, c) != 0 {
		goto g
	}
	n = l
h:
	o = n
	goto d
e:
	l = 2147483647
	goto f
g:
	n = 0
	goto h
}
func Fn17414(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, q, b, r, f, c, s, t, g, u, v, d, w, h, x, k int32
	var y, z, A, i, B, e, C, D, E, l, F, n, G, o, p, H int32
	var I, J, K, L int32
	j = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 649072637640708
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if l0 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151126
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = Fn16483(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151128
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t <= 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32((c+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151129
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	u = Fn25510(m, 82583304)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = Fn22907(m, u, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151130
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+16))
	k = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = base.I32_div_s(d-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151131
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	i = Fn12483(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151133
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+176))
	l = m.T0[E].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151135
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if g == 0 {
		goto b
	}
	n = Fn17976(m, g, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151137
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if i != 0 {
		goto d
	}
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
d:
	J = Fn12499(m, i, n, p, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return J
c:
	Fn22930(m)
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
func Fn17956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 float64, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var k, l, n, b, o, p, q, r, f, g, s, t, u, e, v, h int32
	var d, w, i, x, y, z, A, B, c, C, D, E, j, F, G, H int32
	var I, J, K, L int32
	var N, O float64
	_ = l
	k = l6
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185989
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	if p&1 != 0 {
		goto c
	}
	Fn12095(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185990
	r = 0
	f = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l1 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185991
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	g = Fn17957(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185992
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn17501(m, l0, l1, l2, f, g, l4, l3, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185993
	N = Fn17492(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185995
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	v = 0
	h = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if e == v {
		goto b
	}
	d = Fn17681(m, e, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185997
	if d == i {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+116))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+48)) = base.F64_convert_i32_s(A)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185998
	c = Fn17489(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185999
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	D = Fn17493(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = base.I32_div_s(l0-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l8
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = D
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(l0)+64)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186000
	if c == j {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = I
	O = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = O
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = K
	m.G0 = b + 32
	return
a:
	return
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
}
func Fn18009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, h, c, q, i, r, f, s, t, u, j, v, w, d int32
	var e, x, y, z, A, B, C, k, D, E, F, G, H, g, I, J int32
	var K, L, N, O, P, l, n, Q int32
	_ = G
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l2 != 0 {
		goto c
	}
	l = h
	n = l0
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return n
e:
	Fn22909(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 46469
	c = Fn22911(m, 82661232)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46470
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn3812(m, c, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46471
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn3826(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46472
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		d = o
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(j+-6899) < 4294964960 {
		goto f
	}
	if 2327 < uint32(j+-4565) {
		d = f
		goto b
	}
f:
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46473
	e = Fn22911(m, 83309704)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46475
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+108))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = base.I32_div_s(e-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46476
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	G = Fn3827(m, c, l1, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46477
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn22911(m, 83283184)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		K = 0
		L = *(*int32)(unsafe.Add(a, _consts[2]))
		N = *(*int32)(unsafe.Add(a, _consts[3]))
		O = base.I32_div_s(g-N, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		P = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = P
		n = g
		goto d
	}
a:
	return 0
}
func Fn18433(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, b, q, h, i, r, s, t, u, c, v, j, w, x, y int32
	var d, z, e, A, f, B, C, D, E, g, F, k, G, H, I, J int32
	var K, L int32
	var l, N, n float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 797923319218179
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == o {
		goto b
	}
	i = Fn12321(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185782
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185783
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+192))
	c = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185785
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+192))
	d = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185786
	l = float64(16)
	e = Fn13622(m, l, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185787
	if e == 0 {
		goto b
	}
	N = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185788
	f = Fn22911(m, 83039216)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185789
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	n = float64(1)
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = n
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185791
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+192))
	g = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185793
	if g == k {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+120))
	m.T0[I].(func(*base.Module, int32, int32))(m, g, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return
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
	return
}
func Fn18442(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, u, b, v, c, d, e, w, x, f, y, z, A, B, C, g int32
	var h, i, D, o, E, j, p, F, k, G, q, l, r, s, H, t int32
	var I, J, K, L int32
	n = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 610306262827012
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 142100
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	w = Fn5813(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 142102
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	y = Fn5813(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 142105
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	i = Fn17776(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 142107
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if d == 0 {
		goto b
	}
	o = Fn9364(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 142109
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	p = Fn5548(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 142110
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	k = Fn18443(m, o, g, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 142111
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 142113
	r = *(*int32)(unsafe.Add(a, uint32(l)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if k == 0 {
		goto b
	}
	s = Fn18001(m, k, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 142115
	if i == t {
		goto b
	}
	I = Fn17680(m, i, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return I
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
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 142103
	A = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if A&1 != 0 {
		goto e
	}
	Fn10057(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	C = *(*int32)(unsafe.Add(a, _consts[155]))
	g = C
	goto d
a:
	return 0
}
func Fn18443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, p, q, r, s, d, t, u, v, w int32
	var x, e, y, z, A, B, C, f, g, D, E, F, G, h, H, I int32
	var J, K, L, N, c, O, P int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 141914
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if l&1 != 0 {
		goto d
	}
	Fn18259(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, _consts[156]))
	if l0 == o {
		goto e
	}
	if l1 != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[158]))
	if l2 != p {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141915
	q = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if q&1 != 0 {
		goto h
	}
	Fn18312(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141917
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == s {
		goto b
	}
	t = Fn18232(m, d, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return c
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141927
	K = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if K&1 != 0 {
		goto i
	}
	Fn18312(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	N = *(*int32)(unsafe.Add(a, _consts[157]))
	c = N
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141921
	A = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if A&1 != 0 {
		goto j
	}
	Fn18312(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141923
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == C {
		goto b
	}
	g = Fn18232(m, f, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141924
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+100))
	h = m.T0[G].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141926
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if g == 0 {
		goto b
	}
	I = Fn18317(m, g, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = I
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141918
	v = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if v&1 != 0 {
		goto k
	}
	Fn18312(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141920
	x = 0
	e = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == x {
		goto b
	}
	y = Fn18232(m, e, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
	goto c
}
func Fn18469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 float64) int32 {
	a := m.M
	var r, s, b, t, f, u, v, w, g, x, j, h, y, k, l, z int32
	var c, n, o, d, e, p, A, B, C, D, E, F, i, G, H, I int32
	var J int32
	var q int64
	var K, L, N, O float64
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 771642414333957
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	f = Fn22911(m, 83042152)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179663
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn12081(m, f, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179664
	g = Fn12082(m, f, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179666
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if g == 0 {
		goto b
	}
	h = Fn12084(m, g, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179668
	if h == k {
		goto b
	}
	l = Fn12087(m, h, l4, l7)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179670
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if c == 0 {
		goto b
	}
	K = *(*float64)(unsafe.Add(a, uint32(c)+24))
	L = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179672
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == 0 {
		goto b
	}
	N = *(*float64)(unsafe.Add(a, uint32(e)+32))
	O = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179674
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	if d == p {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+112))
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32, float64, float64, int32, int32) int32)(m, d, o, l5, n, base.F64_sub(K, L), base.F64_sub(N, O), l, l6)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 48
		return D
	}
a:
	return 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179675
	i = Fn22911(m, 82591976)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179676
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn1610(m, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179677
	Fn22925(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18580(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, q, b, r, s, h, t, u, v, d, e, w, i, x, c, y int32
	var f, j, k, z, l, A, B, n, g, C, D, E, F, G, H, I int32
	var J, K int32
	var o int64
	var L float64
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 734757235195909
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	Fn18404(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	h = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171076
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == h {
		goto b
	}
	e = Fn17649(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171077
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	i = Fn18581(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171079
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if e == 0 {
		goto b
	}
	c = Fn17680(m, e, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171080
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171081
	j = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171082
	k = Fn17976(m, c, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171083
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	l = Fn18016(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171084
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	L = Fn17892(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 171085
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171087
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g == 0 {
		goto b
	}
	C = Fn12499(m, g, k, l, n)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[2]))
		G = *(*int32)(unsafe.Add(a, _consts[3]))
		H = base.I32_div_s(l0-G, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
		I = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = J
		m.G0 = b + 48
		return
	}
a:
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
}
func Fn19178(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, e, g, q, r, s, t, c, u, h, v, w, x int32
	var d, y, z, A, B, C, D, E, i, F, j, G, H, I, J, K int32
	var k, l, f, L, N, O int32
	var P float64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185569
	g = Fn12321(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 185570
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185571
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+192))
	c = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185573
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if c == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+192))
	d = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185574
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+184))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185575
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	i = Fn19179(m, l0, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185576
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = Fn13826(m, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185578
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if d == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+120))
	m.T0[J].(func(*base.Module, int32, int32))(m, d, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185580
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	P = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn19145(m, f, l1, P, l, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn19700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, p, q, r, s, t, h, u, v, d, w int32
	var x, y, e, z, A, B, C, c, D, E, F, G, H, I, J, K int32
	var L, N, O, i, P, Q, j, f, R, S int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l2 < 1 {
		goto c
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 29266
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29268
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	o = Fn1702(m, l1, l2+-1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn19293(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29269
	s = Fn19697(m, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29271
	u = Fn1702(m, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 36 {
		f = h
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29273
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+188))
	e = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29275
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+100))
	c = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, e, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29276
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29277
	E = Fn1709(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto e
	}
	f = 0
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return f
b:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29278
	G = Fn1709(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29279
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29280
	I = Fn1709(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if G+l2 == I {
		f = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29282
	K = Fn1709(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn1702(m, l1, K+l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29283
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	P = Fn19293(m, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto f
	}
	j = c
g:
	f = j
	goto d
f:
	j = i
	goto g
}
func Fn20584(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var k, r, b, s, i, e, t, u, v, w, c, x, y, z, A, B int32
	var C, D, E, F, f, G, H, I, J, l, K, n, g, L, N, O int32
	var P, Q, R, S, T, U, V, W, X int32
	var d, h, o, p, j, q float64
	k = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 423230372315138
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == k {
		goto b
	}
	e = Fn4076(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98543
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+224))
	c = m.T0[w].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 98544
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98545
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+108))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	q = float64(0)
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 32
	return q
b:
	Fn22909(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
e:
	d = float64(0)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98546
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+104))
	f = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98549
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if 4294967275 < uint32(J+-5011) {
		n = f
		goto h
	}
	l = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	n = l
h:
	g = Fn20506(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98551
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+136))
	h = m.T0[P].(func(*base.Module, int32, int32) float64)(m, g, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if base.F64_ne(d, d) != 0 {
		p = d
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	j = h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 98545
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+108))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		d = j
		goto g
	}
	q = j
	goto f
d:
	j = p
	goto i
c:
	if base.F64_ge(d, h) != 0 {
		goto j
	}
	o = h
k:
	p = o
	goto d
j:
	o = d
	goto k
}
func Fn20806(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, u, c, v, w, x, y, z, A, B, k int32
	var C, D, E, d, F, G, H, I, l, J, f, g, K, L, h, n int32
	var i, o, N, e, O, P, Q, R, S, j, T, U int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44789
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l0 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44790
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+224))
	c = m.T0[u].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44791
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44792
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+108))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		j = w
		goto c
	}
	k = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44793
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+104))
	d = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44795
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if uint32(I+-1403) < 2 {
		f = d
		goto f
	}
	l = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	f = l
f:
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	K = Fn1709(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		e = k
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44799
	if h == n {
		goto b
	}
	i = 0
	o = Fn1702(m, h, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o == 32 {
		e = i
		goto d
	}
	if o != 9 {
		goto g
	}
	e = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44792
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+108))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		k = e
		goto e
	}
	j = e ^ 1
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return j
b:
	Fn22909(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	j = 0
	goto c
}
func Fn20865(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var l, s, b, t, e, u, v, w, c, x, y, z, A, B, C, D int32
	var E, F, f, G, H, I, J, n, K, h, L, i, N, j, O, P int32
	var Q, R, S, T, U, V int32
	var d, W, g, o, p, q, k, r float64
	l = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 756747467751426
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == l {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+224))
	c = m.T0[w].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176195
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176196
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+108))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	r = float64(0)
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return r
b:
	Fn22909(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
e:
	d = float64(0)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176197
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+104))
	f = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176199
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if 4294967293 < uint32(J+-5109) {
		h = f
		goto h
	}
	n = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	h = n
h:
	L = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if L != l2 {
		k = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176200
	i = Fn20683(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176202
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	j = Fn13616(m, i, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176203
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	W = *(*float64)(unsafe.Add(a, uint32(j)+16))
	g = base.F64_add(W, float64(10))
	if base.F64_ne(d, d) != 0 {
		p = d
		goto d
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
	q = g
j:
	k = q
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176196
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+108))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		d = k
		goto g
	}
	r = k
	goto f
d:
	q = p
	goto j
c:
	if base.F64_ge(d, g) != 0 {
		goto k
	}
	o = g
l:
	p = o
	goto d
k:
	o = d
	goto l
}
func Fn20866(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, u, b, v, e, l, c, w, f, n, x, y, z, o, A, B int32
	var p, g, d, C, h, q, D, E, F, r, G, i, H, I, s, j int32
	var t, J, K, L, N, O int32
	k = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 756794712391683
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	l = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if e == k {
		goto b
	}
	c = Fn17681(m, e, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176206
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176208
	n = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if c == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+100))
	o = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176210
	B = 0
	p = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == B {
		goto b
	}
	d = Fn17681(m, g, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176211
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176213
	q = *(*int32)(unsafe.Add(a, uint32(h)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if d == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+100))
	r = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176214
	i = Fn22911(m, 83042152)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176215
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn12081(m, i, r, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176217
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == s {
		goto b
	}
	t = Fn18269(m, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176218
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	K = Fn12084(m, i, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return K
b:
	Fn22909(m)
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
}
func Fn21171(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, b, u, v, d, j, w, e, x, f, y, k, z, A, l int32
	var n, c, B, C, D, o, g, E, F, G, p, q, h, H, I, J int32
	var K, i, L, N, O, P int32
	var r int64
	_, _ = s, L
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if l2 != 0 {
		i = l1
		goto c
	}
	v = 0
	d = *(*int32)(unsafe.Add(a, _consts[161]))
	if d == v {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41914
	q = d
e:
	h = Fn5061(m, q, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41916
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[129]))
	J = Fn5020(m, h, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = J
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41918
	if l0 == 0 {
		goto b
	}
	L = Fn3413(m, l0, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = b + 16
	r = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41906
	w = *(*int32)(unsafe.Add(a, _consts[162]))
	e = Fn5116(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41907
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	f = Fn5127(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41908
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = Fn5133(m, e, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41909
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	A = *(*int32)(unsafe.Add(a, _consts[163]))
	l = 0
	n = -1
	c = Fn5102(m, A, l, k, l, n, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41910
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	C = *(*int32)(unsafe.Add(a, _consts[164]))
	D = *(*int32)(unsafe.Add(a, _consts[165]))
	o = 0
	g = Fn5117(m, C, D, 1, 4, o, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41911
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn5103(m, e, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 41912
	Fn5103(m, g, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, _consts[161])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41914
	if c == p {
		goto b
	}
	q = c
	goto e
a:
	return
}
func Fn21419(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, h, i, q, d, r, s, t, u, v, w, c, x int32
	var e, j, y, z, k, A, B, C, D, f, E, F, g, G, H, I int32
	var J, K, L, N, O, P int32
	var l int64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 93990
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = *(*int32)(unsafe.Add(a, _consts[166]))
	if i&h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = i | 1
	Fn21585(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93991
	d = Fn22911(m, 83456744)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93992
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn21512(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 93993
	c = Fn22911(m, 83460344)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4812096201845374976
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	e = 0
	j = *(*int32)(unsafe.Add(a, _consts[167]))
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	k = 2048
	A = base.I32_div_s(c-z, k)
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = base.I32_div_s(l0-C, k)
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 93995
	f = Fn22911(m, 82646704)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93996
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn3419(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = base.I32_div_s(l0-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 1095216660735
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	if l1 == g {
		goto c
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = base.I32_div_s(l0-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return
a:
	return
}
func Fn21608(m *base.Module, l0 int32) {
	a := m.M
	var l, p, b, q, f, r, n, s, t, u, v, c, w, d, x, y int32
	var g, h, e, z, A, B, C, D, E, i, F, j, G, H, I, k int32
	var J, K, o, L, N, O, P int32
	_, _ = u, G
	l = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 405603826532354
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == l {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[168]))
	n = Fn21519(m, f, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94439
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = Fn21517(m, n, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94440
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = w + -1
	if d < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94441
	x = Fn3618(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94443
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if g == 0 {
		goto b
	}
	e = Fn3618(m, g, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94445
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94446
	if e != 0 {
		goto f
	}
	i = 0
c:
	Fn21609(m, h, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94448
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	G = Fn3624(m, j, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 94449
	k = Fn22911(m, 83454928)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94450
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	K = *(*int32)(unsafe.Add(a, _consts[169]))
	o = Fn21408(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94451
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	Fn1605(m, k, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94452
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if 4294967293 < uint32(C+-4643) {
		i = e
		goto c
	}
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = D
	goto c
}
func Fn21782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, r, b, s, d, c, t, j, u, v, k, w, x, y, z, A int32
	var l, B, n, C, o, f, e, g, p, D, h, q, E, F, G int32
	i = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 391713902297092
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91204
	c = Fn22911(m, 83461992)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91205
	j = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	u = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	if u&1 != 0 {
		goto c
	}
	Fn21637(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91206
	k = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn21635(m, c, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91207
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	l = *(*int32)(unsafe.Add(a, _consts[172]))
	if l&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = l | 1
	Fn21704(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91209
	n = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	Fn21410(m, c, n, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91210
	f = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91211
	e = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91212
	p = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	Fn21410(m, c, p, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91213
	q = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	Fn21410(m, c, q, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return c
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
func Fn21867(m *base.Module, l0 int32) float32 {
	a := m.M
	var n, o, b, p, i, j, q, c, r, e, s, t, u, v, w, f int32
	var x, y, z, A, B, h, C, g, D, E, F, G, k, H, I, d int32
	var J, K, L, N int32
	var O, l float32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 199703
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = *(*int32)(unsafe.Add(a, _consts[176]))
	if j&i != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[176])) = j | 1
	Fn21856(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	if l0 < 2 {
		l = float32(1)
		goto d
	}
	if uint32(l0) < 4 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if 5 < uint32(l0) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199705
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[179]))
	e = Fn3383(m, c, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199708
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(v+-737) < 22 {
		d = e
		goto c
	}
e:
	k = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto c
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
	return float32(0)
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return l
c:
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+112))
	O = m.T0[L].(func(*base.Module, int32) float32)(m, d)
	a = m.M
	l = O
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199715
	B = 0
	h = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == B {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[178]))
	g = Fn3383(m, h, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199718
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if uint32(G+-737) < 22 {
		d = g
		goto c
	}
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199710
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[180]))
	f = Fn3383(m, c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199713
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if base.B2i32(uint32(A+-737) < 22) == 0 {
		goto e
	}
	d = f
	goto c
}
func Fn22471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, c, s, t, h, u, v, d, w, x, y int32
	var e, z, A, i, B, C, j, D, E, F, f, G, k, H, I int32
	var l int64
	var n float32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 853719239360516
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = *(*int32)(unsafe.Add(a, _consts[181]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = g | 1
	Fn22516(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198773
	c = Fn22911(m, 83493472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198774
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	t = *(*int32)(unsafe.Add(a, _consts[182]))
	h = Fn22523(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198775
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22288(m, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198776
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = Fn22911(m, 83490080)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198777
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	n = float32(0)
	Fn22236(m, d, 0, float32(-0.095), n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198778
	Fn22522(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198779
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = Fn22911(m, 83499616)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198780
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	A = *(*int32)(unsafe.Add(a, _consts[183]))
	i = Fn22523(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198781
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	C = *(*int32)(unsafe.Add(a, _consts[183]))
	j = Fn22523(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198782
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn22552(m, e, i, j, 5, float32(5.2), 0, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198783
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22522(m, c, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198784
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn22911(m, 83498336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198785
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = 3
	Fn22541(m, f, k, k, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return f
	}
a:
	return 0
}
func Fn22473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, c, s, t, h, u, v, d, w, x, y int32
	var e, z, A, i, B, C, j, D, E, F, f, G, k, H, I int32
	var l int64
	var n float32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 853843793412100
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = *(*int32)(unsafe.Add(a, _consts[181]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = g | 1
	Fn22516(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198802
	c = Fn22911(m, 83493472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198803
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	t = *(*int32)(unsafe.Add(a, _consts[184]))
	h = Fn22523(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198804
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22288(m, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198805
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = Fn22911(m, 83490080)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198806
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	n = float32(0)
	Fn22236(m, d, 0, float32(-0.095), n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198807
	Fn22522(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198808
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = Fn22911(m, 83499616)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198809
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	A = *(*int32)(unsafe.Add(a, _consts[183]))
	i = Fn22523(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198810
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	C = *(*int32)(unsafe.Add(a, _consts[183]))
	j = Fn22523(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198811
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn22552(m, e, i, j, 5, float32(5.2), 0, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198812
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22522(m, c, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198813
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn22911(m, 83498336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198814
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = 3
	Fn22541(m, f, k, k, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return f
	}
a:
	return 0
}
func Fn22475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, c, s, t, h, u, v, d, w, x, y int32
	var e, z, A, i, B, C, j, D, E, F, f, G, k, H, I int32
	var l int64
	var n float32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 853968347463684
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = *(*int32)(unsafe.Add(a, _consts[181]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = g | 1
	Fn22516(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198831
	c = Fn22911(m, 83493472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198832
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	t = *(*int32)(unsafe.Add(a, _consts[185]))
	h = Fn22523(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198833
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22288(m, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198834
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = Fn22911(m, 83490080)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198835
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	n = float32(0)
	Fn22236(m, d, 0, float32(-0.095), n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198836
	Fn22522(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198837
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = Fn22911(m, 83499616)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198838
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	A = *(*int32)(unsafe.Add(a, _consts[183]))
	i = Fn22523(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198839
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	C = *(*int32)(unsafe.Add(a, _consts[183]))
	j = Fn22523(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198840
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn22552(m, e, i, j, 5, float32(5.2), 0, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198841
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22522(m, c, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198842
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn22911(m, 83498336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198843
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = 3
	Fn22541(m, f, k, k, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return f
	}
a:
	return 0
}
func Fn22478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, c, s, t, h, u, v, d, w, x, y int32
	var e, z, A, i, B, C, j, D, E, F, f, G, k, H, I int32
	var l int64
	var n float32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 854092901515268
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = *(*int32)(unsafe.Add(a, _consts[181]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = g | 1
	Fn22516(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198860
	c = Fn22911(m, 83493472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198861
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	t = *(*int32)(unsafe.Add(a, _consts[186]))
	h = Fn22523(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198862
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22288(m, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198863
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = Fn22911(m, 83490080)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198864
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	n = float32(0)
	Fn22236(m, d, 0, float32(-0.095), n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198865
	Fn22522(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198866
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = Fn22911(m, 83499616)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198867
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	A = *(*int32)(unsafe.Add(a, _consts[183]))
	i = Fn22523(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198868
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	C = *(*int32)(unsafe.Add(a, _consts[183]))
	j = Fn22523(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198869
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn22552(m, e, i, j, 5, float32(5.2), 0, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198870
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22522(m, c, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198871
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn22911(m, 83498336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198872
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = 3
	Fn22541(m, f, k, k, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return f
	}
a:
	return 0
}
func Fn22480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, c, s, d, t, u, h, v, w, i, x int32
	var y, z, e, A, B, C, D, j, E, F, f, G, k, H, I int32
	var l int64
	var n float32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 854217455566852
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = *(*int32)(unsafe.Add(a, _consts[181]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = g | 1
	Fn22516(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198889
	c = Fn22911(m, 83493472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198890
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	d = Fn22911(m, 83499616)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198891
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	u = *(*int32)(unsafe.Add(a, _consts[183]))
	h = Fn22523(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198892
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	w = *(*int32)(unsafe.Add(a, _consts[183]))
	i = Fn22523(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn22552(m, d, h, i, 5, float32(5.2), 0, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198894
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22288(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198895
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = Fn22911(m, 83490080)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198896
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	n = float32(0)
	Fn22236(m, e, 0, float32(-0.32), n, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198897
	Fn22522(m, c, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198898
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	D = *(*int32)(unsafe.Add(a, _consts[182]))
	j = Fn22523(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198899
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn22522(m, c, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198900
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn22911(m, 83498336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198901
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = 3
	Fn22541(m, f, k, k, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return f
	}
a:
	return 0
}
func Fn22481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, g, q, d, r, s, h, t, u, i, v, w, c int32
	var x, y, z, e, A, B, C, D, j, E, F, f, G, k, H, I int32
	var l float32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198902
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	g = *(*int32)(unsafe.Add(a, _consts[181]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = g | 1
	Fn22516(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198903
	d = Fn22911(m, 83499616)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198904
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	s = *(*int32)(unsafe.Add(a, _consts[183]))
	h = Fn22523(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198905
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	u = *(*int32)(unsafe.Add(a, _consts[183]))
	i = Fn22523(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198906
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn22552(m, d, h, i, 5, float32(5.2), 0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198907
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c = Fn22911(m, 83493472)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198908
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn22288(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198909
	Fn22522(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198910
	e = Fn22911(m, 83490080)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198911
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	l = float32(0)
	Fn22236(m, e, 0, float32(-0.32), l, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198912
	Fn22522(m, c, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198913
	D = *(*int32)(unsafe.Add(a, _consts[182]))
	j = Fn22523(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198914
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn22522(m, c, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198915
	f = Fn22911(m, 83498336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198916
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = 3
	Fn22541(m, f, k, k, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return f
	}
a:
	return 0
}
func Fn22482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, c, s, d, t, u, h, v, w, i, x int32
	var y, z, e, A, B, C, D, j, E, F, f, G, k, H, I int32
	var l int64
	var n float32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 854342009618436
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = *(*int32)(unsafe.Add(a, _consts[181]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = g | 1
	Fn22516(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198918
	c = Fn22911(m, 83493472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198919
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	d = Fn22911(m, 83499616)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198920
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	u = *(*int32)(unsafe.Add(a, _consts[183]))
	h = Fn22523(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198921
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	w = *(*int32)(unsafe.Add(a, _consts[183]))
	i = Fn22523(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198922
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn22552(m, d, h, i, 5, float32(5.2), 0, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198923
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22288(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198924
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = Fn22911(m, 83490080)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198925
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	n = float32(0)
	Fn22236(m, e, 0, float32(-0.32), n, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198926
	Fn22522(m, c, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198927
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	D = *(*int32)(unsafe.Add(a, _consts[186]))
	j = Fn22523(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198928
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn22522(m, c, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198929
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn22911(m, 83498336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198930
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = 3
	Fn22541(m, f, k, k, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return f
	}
a:
	return 0
}
func Fn22483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, g, q, d, r, s, h, t, u, i, v, w, c int32
	var x, y, z, e, A, B, C, D, j, E, F, f, G, k, H, I int32
	var l float32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198931
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	g = *(*int32)(unsafe.Add(a, _consts[181]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = g | 1
	Fn22516(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198932
	d = Fn22911(m, 83499616)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198933
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	s = *(*int32)(unsafe.Add(a, _consts[183]))
	h = Fn22523(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198934
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	u = *(*int32)(unsafe.Add(a, _consts[183]))
	i = Fn22523(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198935
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn22552(m, d, h, i, 5, float32(5.2), 0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198936
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c = Fn22911(m, 83493472)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198937
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn22288(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198938
	Fn22522(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198939
	e = Fn22911(m, 83490080)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198940
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	l = float32(0)
	Fn22236(m, e, 0, float32(-0.32), l, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198941
	Fn22522(m, c, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198942
	D = *(*int32)(unsafe.Add(a, _consts[186]))
	j = Fn22523(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198943
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn22522(m, c, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198944
	f = Fn22911(m, 83498336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198945
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = 3
	Fn22541(m, f, k, k, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return f
	}
a:
	return 0
}
func Fn22484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, c, s, d, t, u, h, v, w, i, x int32
	var y, z, e, A, B, C, D, j, E, F, f, G, k, H, I int32
	var l int64
	var n float32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 854509513342980
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = *(*int32)(unsafe.Add(a, _consts[181]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = g | 1
	Fn22516(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198957
	c = Fn22911(m, 83493472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198958
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	d = Fn22911(m, 83499616)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198959
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	u = *(*int32)(unsafe.Add(a, _consts[183]))
	h = Fn22523(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198960
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	w = *(*int32)(unsafe.Add(a, _consts[183]))
	i = Fn22523(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198961
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn22552(m, d, h, i, 5, float32(5.2), 0, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198962
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22288(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198963
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = Fn22911(m, 83490080)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198964
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	n = float32(0)
	Fn22236(m, e, 0, float32(-0.32), n, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198965
	Fn22522(m, c, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198966
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	D = *(*int32)(unsafe.Add(a, _consts[184]))
	j = Fn22523(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198967
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn22522(m, c, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198968
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn22911(m, 83498336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198969
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = 3
	Fn22541(m, f, k, k, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return f
	}
a:
	return 0
}
func Fn22485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, g, q, d, r, s, h, t, u, i, v, w, c int32
	var x, y, z, e, A, B, C, D, j, E, F, f, G, k, H, I int32
	var l float32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198970
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	g = *(*int32)(unsafe.Add(a, _consts[181]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = g | 1
	Fn22516(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198971
	d = Fn22911(m, 83499616)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198972
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	s = *(*int32)(unsafe.Add(a, _consts[183]))
	h = Fn22523(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198973
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	u = *(*int32)(unsafe.Add(a, _consts[183]))
	i = Fn22523(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198974
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn22552(m, d, h, i, 5, float32(5.2), 0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198975
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c = Fn22911(m, 83493472)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198976
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn22288(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198977
	Fn22522(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198978
	e = Fn22911(m, 83490080)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198979
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	l = float32(0)
	Fn22236(m, e, 0, float32(-0.32), l, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198980
	Fn22522(m, c, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198981
	D = *(*int32)(unsafe.Add(a, _consts[184]))
	j = Fn22523(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198982
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn22522(m, c, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198983
	f = Fn22911(m, 83498336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198984
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = 3
	Fn22541(m, f, k, k, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return f
	}
a:
	return 0
}
func Fn22486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, c, s, d, t, u, h, v, w, i, x int32
	var y, z, e, A, B, C, D, j, E, F, f, G, k, H, I int32
	var l int64
	var n float32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 854634067394564
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = *(*int32)(unsafe.Add(a, _consts[181]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = g | 1
	Fn22516(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198986
	c = Fn22911(m, 83493472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198987
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	d = Fn22911(m, 83499616)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198988
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	u = *(*int32)(unsafe.Add(a, _consts[183]))
	h = Fn22523(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198989
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	w = *(*int32)(unsafe.Add(a, _consts[183]))
	i = Fn22523(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198990
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn22552(m, d, h, i, 5, float32(5.2), 0, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198991
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22288(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198992
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = Fn22911(m, 83490080)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198993
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	n = float32(0)
	Fn22236(m, e, 0, float32(-0.32), n, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198994
	Fn22522(m, c, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198995
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	D = *(*int32)(unsafe.Add(a, _consts[185]))
	j = Fn22523(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198996
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn22522(m, c, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198997
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn22911(m, 83498336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198998
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = 3
	Fn22541(m, f, k, k, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return f
	}
a:
	return 0
}
func Fn22487(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, g, q, d, r, s, h, t, u, i, v, w, c int32
	var x, y, z, e, A, B, C, D, j, E, F, f, G, k, H, I int32
	var l float32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198999
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	g = *(*int32)(unsafe.Add(a, _consts[181]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = g | 1
	Fn22516(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199000
	d = Fn22911(m, 83499616)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199001
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	s = *(*int32)(unsafe.Add(a, _consts[183]))
	h = Fn22523(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199002
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	u = *(*int32)(unsafe.Add(a, _consts[183]))
	i = Fn22523(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199003
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn22552(m, d, h, i, 5, float32(5.2), 0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199004
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c = Fn22911(m, 83493472)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199005
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn22288(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199006
	Fn22522(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199007
	e = Fn22911(m, 83490080)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199008
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	l = float32(0)
	Fn22236(m, e, 0, float32(-0.32), l, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199009
	Fn22522(m, c, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199010
	D = *(*int32)(unsafe.Add(a, _consts[185]))
	j = Fn22523(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199011
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn22522(m, c, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199012
	f = Fn22911(m, 83498336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199013
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = 3
	Fn22541(m, f, k, k, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return f
	}
a:
	return 0
}
func Fn22488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, s, h, c, t, u, e, v, w, i, j int32
	var k, l, x, y, z, f, A, B, C, D, E, F int32
	var d, G, n float32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 199105
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	g = *(*int32)(unsafe.Add(a, _consts[181]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = g | 1
	Fn22516(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199106
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199107
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s <= 1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199108
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22518(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199109
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199110
	e = Fn22911(m, 83490080)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199111
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= 0 {
		goto b
	}
	i = (c + 15) & -4
	d = *(*float32)(unsafe.Add(a, uint32(i)))
	if base.F32_lt(base.F32_abs(d), float32(2.1474836e+09)) == 0 {
		goto f
	}
	l = base.I32_trunc_sat_f32_s(d)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199112
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x <= 1 {
		goto b
	}
	G = *(*float32)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 199113
	n = float32(0)
	Fn22236(m, e, l, G, n, n)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return e
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 199114
	f = Fn22911(m, 83492960)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199115
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	B = *(*int32)(unsafe.Add(a, _consts[187]))
	Fn1605(m, f, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199116
	Fn22925(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if base.F32_gt(d, float32(0)) != 0 {
		goto h
	}
	j = -2147483648
i:
	if base.F32_ne(d, d) != 0 {
		goto j
	}
	k = j
k:
	l = k
	goto g
h:
	j = 2147483647
	goto i
j:
	k = 0
	goto k
}
func Fn22982(m *base.Module, l0 int32, l1 int32, l2 int32) float32 {
	a := m.M
	var P, Q, b, R, c, S, d, T, U, V, f, W, v, X, e, w int32
	var j, k, l, n, o, p, q, r, s, t, x, y, g, z, A, B int32
	var C, u, Y, D, h, E, F, G, H, I, J, K, L, Z, aa, ab int32
	var ac int64
	var N, O, i float32
	P = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	if l0 == P {
		goto b
	}
	c = l1 + 50
	if c < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128588
	S = 0
	d = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == S {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if T <= c {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128589
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U <= c {
		goto d
	}
	ac = int64(*(*uint32)(unsafe.Add(a, uint32((d+15)&-4+c<<2))))
	V = 0
	f = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128591
	if f == V {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128592
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if W <= c {
		goto d
	}
	v = 2
	X = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+c<<(uint(v)%32))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 128593
	e = base.I32_wrap_i64(int64(uint64(ac*base.I64_extend_i32_u(l0)) >> 32))
	if e != 0 {
		goto g
	}
	g = 32
h:
	z = v - g
	if -1 < z {
		goto i
	}
	A = e << (uint(g+30) % 32)
j:
	B = X - g
	C = B + 1
	if 254 < C {
		goto k
	}
	u = A + 32
	Y = base.B2i32(1073741823 < uint32(u))
	D = int32(uint32(u) >> (uint(Y) % 32))
	if 1073741823 < uint32(u) {
		goto l
	}
	h = C
m:
	if h <= 0 {
		goto n
	}
	H = D
	I = h
o:
	J = int32(uint32(H)>>6)&8388607 | I<<23
	if l2 != 0 {
		goto p
	}
	K = J
q:
	i = base.F32_reinterpret_i32(K)
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	m.G0 = b + 32
	return i
d:
	Fn22930(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if l2 != 0 {
		goto r
	}
	L = 0
s:
	i = base.F32_reinterpret_i32(L)
	goto a
f:
	if l2 != 0 {
		goto t
	}
	O = math.Float32frombits(uint32(0x7f800000))
u:
	i = O
	goto a
i:
	A = int32(uint32(e) >> (uint(z) % 32))
	goto j
g:
	w = 16
	j = int32(uint32(e) >> (uint(w) % 32))
	if j != 0 {
		goto v
	}
	k = 0
w:
	if j != 0 {
		goto x
	}
	l = e
y:
	n = int32(uint32(l) >> 8)
	if n != 0 {
		goto z
	}
	o = k
A:
	if n != 0 {
		goto B
	}
	p = l
C:
	q = int32(uint32(p) >> 4)
	if q != 0 {
		goto D
	}
	r = o
E:
	if q != 0 {
		goto F
	}
	s = p
G:
	t = int32(uint32(s) >> 2)
	if t != 0 {
		goto H
	}
	x = r
I:
	if t != 0 {
		goto J
	}
	y = s
K:
	g = 31 - (x | base.B2i32(1 < uint32(y)))
	goto h
v:
	k = w
	goto w
x:
	l = j
	goto y
z:
	o = k | 8
	goto A
B:
	p = n
	goto C
D:
	r = o | 4
	goto E
F:
	s = q
	goto G
H:
	x = r | 2
	goto I
J:
	y = t
	goto K
k:
	if l2 != 0 {
		goto L
	}
	N = math.Float32frombits(uint32(0x7f800000))
M:
	i = N
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128594
	E = 1 - h
	F = 32
	if E < F {
		goto N
	}
	G = F
O:
	H = int32(uint32(D) >> (uint(G) % 32))
	I = 0
	goto o
l:
	h = B + 2
	goto m
N:
	G = E
	goto O
p:
	K = J | -2147483648
	goto q
L:
	N = math.Float32frombits(uint32(0xff800000))
	goto M
t:
	O = math.Float32frombits(uint32(0xff800000))
	goto u
r:
	L = -2147483648
	goto s
e:
	return float32(0)
}
func Fn23723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, e, f, j, k, c, d, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 25243
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[190]))
	if f&e != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[190])) = f | 1
	Fn23722(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25244
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25245
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25246
	if d < 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= d {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	switch n + -1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25255
	Fn23682(m, l0, 26, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return
a:
	return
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25256
	Fn23682(m, l0, 24, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25254
	Fn23682(m, l0, 26, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25253
	Fn23682(m, l0, 25, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25252
	Fn23682(m, l0, 25, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25251
	Fn23682(m, l0, 24, 5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25250
	Fn23682(m, l0, 24, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25249
	Fn23682(m, l0, 24, 3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25248
	Fn23682(m, l0, 24, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25247
	Fn23682(m, l0, 24, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, b, p, e, h, q, i, c, r, s, t, d, u, v, w int32
	var x, y, z, j, A, f, B, k, C, l, D, E, F, G, H, I int32
	var n int64
	_, _ = v, y
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37532
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37533
	if l2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37534
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	i = *(*int32)(unsafe.Add(a, _consts[192]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37535
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37536
	t = *(*int32)(unsafe.Add(a, _consts[193]))
	d = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37537
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37538
	v = Fn1626(m, d, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37539
	x = *(*int32)(unsafe.Add(a, _consts[194]))
	y = Fn1572(m, d, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37540
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37541
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	f = Fn24163(m, i, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37543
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
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37544
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	l = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37545
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	n = Fn23742(m, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37546
	Fn23759(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37547
	F = Fn23761(m, e, n*86400+-62135683200, 0)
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
}
func Fn24277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, i, t, u, f, v, c, d, w, x, y int32
	var z, j, e, k, g, A, B, C, D, E, h, l, F, G, H, I int32
	var J, K, n, L, N, O, P, Q, R int32
	_, _ = o, F
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39253
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	r = int32(*(*uint8)(unsafe.Add(a, _consts[195])))
	if r&1 != 0 {
		goto c
	}
	Fn24110(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39254
	i = 0
	t = *(*int32)(unsafe.Add(a, _consts[196]))
	Fn24093(m, l2, i, i, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39255
	f = Fn24092(m, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39256
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39257
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 82569200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39258
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39259
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39260
	y = Fn1709(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 1 {
		goto d
	}
	j = 0
	e = j
	k = j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39261
	g = Fn24221(m, c, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39262
	B = Fn24105(m, c, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = B
	l = 39263
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	F = Fn1723(m, d, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39266
	H = Fn24103(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39267
	J = Fn24222(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39260
	n = J + e
	L = Fn1709(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if n < L {
		e = n
		k = H
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39268
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	O = Fn1573(m, d)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 32
		return O
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39264
	D = Fn24106(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = D
	l = 39265
	goto g
}
func Fn24290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, g, s, t, f, u, c, v, w, x, y int32
	var h, z, d, A, B, C, i, D, E, F, G, e, j, H, I, J int32
	var K, L, N, O, k, P, Q, R, S, l, T, U int32
	_, _ = n, I
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39269
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = int32(*(*uint8)(unsafe.Add(a, _consts[195])))
	if q&1 != 0 {
		goto c
	}
	Fn24110(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39270
	g = 0
	s = *(*int32)(unsafe.Add(a, _consts[197]))
	Fn24093(m, l2, g, g, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39271
	f = Fn24092(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39272
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39273
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39274
	v = Fn1708(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		l = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39276
	x = Fn24221(m, c, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = Fn24222(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39277
	d = Fn22911(m, 82569200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39279
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	B = Fn24221(m, c, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = Fn24106(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39280
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn1721(m, d, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39281
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	F = Fn1709(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= h {
		goto e
	}
	e = h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39282
	j = Fn24105(m, c, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39283
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	I = Fn1723(m, d, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39285
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	K = Fn24221(m, c, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn24222(m, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39281
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = N + e
	P = Fn1709(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if k < P {
		e = k
		goto f
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39286
	R = Fn1573(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = R
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return l
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, b, n, f, o, p, q, r, s, t, c, u, d, v, w int32
	var x, g, y, h, z, A, e, B, C, D, E, i, F, G, H, j int32
	var I, J, K, L, N int32
	_, _, _ = C, G, J
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 113717849096195
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == k {
		goto b
	}
	o = Fn3474(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26478
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 49 < u {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26479
	d = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26480
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26481
	x = *(*int32)(unsafe.Add(a, _consts[198]))
	g = Fn1572(m, d, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26483
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26485
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[199]))
	e = Fn1572(m, h, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26486
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26487
	C = Fn1626(m, e, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26488
	E = *(*int32)(unsafe.Add(a, _consts[200]))
	i = Fn1572(m, e, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26490
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	G = Fn1572(m, i, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26491
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn1573(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26492
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	J = Fn3413(m, c, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return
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
a:
	return
}
func Fn24551(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, e, q, f, r, s, c, t, u, v, w, x, y int32
	var g, z, A, j, B, h, C, D, d, E, F, G, H, I, k, J int32
	var l, K, i, L, N, O int32
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 164359808483329
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	q = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 35013
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if f == q {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38270
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+108))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		k = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38271
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if z == A {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38272
	j = *(*int32)(unsafe.Add(a, _consts[201]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	B = *(*int32)(unsafe.Add(a, _consts[202]))
	h = Fn24163(m, j, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38274
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	Fn22925(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38277
	l = *(*int32)(unsafe.Add(a, _consts[201]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	K = *(*int32)(unsafe.Add(a, _consts[202]))
	i = Fn24163(m, l, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38279
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto a
	}
	Fn22925(m, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 48
	return k
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38276
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	k = H
	goto c
}
func Fn24648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, i, b, j, c, k, l, n, o, p, q, d, r, s, t, u int32
	var v, w, e, x, y, z, A, B, C, f, D, E, F, G, H, I int32
	var g, J, K, L, N, O, P, Q int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 28617
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn22911(m, 82673568)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28618
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4057(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 28619
	d = Fn22911(m, 82646704)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28620
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 28621
	e = Fn22911(m, 82674944)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28622
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn4116(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(l0-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 28623
	f = Fn22911(m, 82673568)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28624
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn4057(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = base.I32_div_s(l0-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 28625
	g = Fn22911(m, 82646704)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28626
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn3419(m, g)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[2]))
		O = *(*int32)(unsafe.Add(a, _consts[3]))
		P = base.I32_div_s(l0-O, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
		Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn25603(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		d = 0
		e = *(*int32)(unsafe.Add(a, _consts[2]))
		f = *(*int32)(unsafe.Add(a, _consts[3]))
		g = base.I32_div_s(l0-f, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(e+g))) = uint8(d)
		h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		}
	}
	return b
}
