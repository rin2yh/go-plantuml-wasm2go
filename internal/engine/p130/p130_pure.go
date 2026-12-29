package p130

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p129"
	"math"
	"unsafe"
)

func Fn259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, d, r, s, f, c, t, i, u, v, w, x, y int32
	var z, A, B, e, C, D, E, F, j, G, g, h, H, I, k, l int32
	var J, K, L, N, O, P, Q, R, S, T int32
	var n int64
	_, _ = o, J
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 729822317772804
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	d = Fn22911(m, 82646704)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169926
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn3419(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169928
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = Fn260(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169929
	if c == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169930
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+108))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169931
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+104))
	e = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169933
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if 4294967293 < uint32(F+-7617) {
		g = e
		goto e
	}
	j = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	g = j
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169935
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	H = Fn1714(m, h, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169937
	if d == l {
		goto b
	}
	J = Fn3413(m, d, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169930
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+108))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto d
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return d
a:
	return 0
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
}
func Fn336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, b, s, k, t, f, u, l, g, d, e, v, w, x, c int32
	var y, n, o, p, z, A, h, B, i, C, D, E, j, F, G, H int32
	var I int32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104147
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if k&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = k | 1
	Fn253(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104149
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if f == u {
		goto b
	}
	g = f
	d = l
	e = l2
d:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+100))
	c = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, g, l1, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104150
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n < 0 {
		goto e
	}
	if n == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104155
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if d == 0 {
		goto b
	}
	p = Fn257(m, d, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104149
	if h != 0 {
		g = h
		d = p
		e = A + e
		goto d
	}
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104151
	j = Fn22911(m, 82587408)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104152
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn1605(m, j, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104153
	Fn22925(m, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104156
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	i = Fn22911(m, 82503560)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104157
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn294(m, i, e-l2, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return i
}
func Fn476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, q, g, r, s, t, u, d, h, v int32
	var i, c, w, e, x, y, z, A, B, C, D, E, F, G, H, f int32
	var I, J int32
	_, _ = j, t
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 121317
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121318
	Fn25004(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121319
	Fn25004(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121320
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if l0 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == r {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121321
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = Fn24794(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	d = l1
h:
	if d != l0 {
		goto i
	}
	f = 0
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return f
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121322
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w + -1
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	if l1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121323
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = base.I32_div_s(l0-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	f = c
	goto c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = v
	goto d
i:
	h = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if h != 0 {
		d = h
		goto h
	}
	i = d
	goto d
k:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = base.I32_div_s(l0-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = H + 1
	f = l1
	goto c
}
func Fn554(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, d, r, s, t, u, v, g, w, h, x int32
	var y, z, A, B, i, C, j, e, D, k, f, E, F, G, H, I int32
	var J, K, L, N, c, O, P int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 112506
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112507
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112508
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch r {
	case 0:
		goto e
	case 1:
		goto f
	case 2, 3:
		goto g
	default:
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 112514
	f = Fn1696(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112516
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn1794(m, f, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = k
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112517
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(J+H<<3)+16))
	if uint32(K+-5331) < 2 {
		c = l0
		goto c
	}
	L = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = L
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112512
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(A+y<<3)+16))
	if uint32(B+-5335) < 2 {
		j = l0
		goto h
	}
	i = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112513
	e = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c = D
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112510
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(u+s<<3)+16))
	if uint32(v+-5333) < 2 {
		h = l0
		goto i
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
i:
	x = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c = x
	goto c
}
func Fn735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, s, t, f, u, c, v, w, x, j, y int32
	var g, z, d, A, B, C, D, h, E, F, G, i, H, I, J, K int32
	var L, k, N, O, l, e, P, Q int32
	_, _ = n, C
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 119584
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119585
	s = Fn25510(m, 83713752)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = Fn22907(m, s, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l1 == 0 {
		e = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119586
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn515(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		e = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119587
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = Fn24760(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		e = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119588
	j = Fn24757(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119589
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	g = Fn2052(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119590
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 82569200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119591
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119592
	C = Fn1626(m, d, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119593
	h = Fn1573(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119595
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto d
	}
	F = Fn1709(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119596
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn24753(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = base.I32_div_s(f-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32((f+15)&-4))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119597
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if l3 < g {
		goto e
	}
	k = l3
f:
	N = Fn24785(m, c, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto g
	}
	l = k
h:
	e = l
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return e
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = g
	goto f
g:
	l = l2
	goto h
}
func Fn774(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, c, e, u, v, w, d, k, f, x, y int32
	var z, A, B, C, g, j, h, D, l, E, F, G, n, H, I, J int32
	var K, L, N, O, i, P, Q int32
	var o int64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 513566419451908
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if s&1 != 0 {
		goto f
	}
	Fn25031(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119575
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == e {
		i = 0
		goto c
	}
	if c == 0 {
		d = c
		goto d
	}
	if e == 0 {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119576
	u = Fn24728(m, c, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		i = 0
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = w
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119578
	if d == 0 {
		goto b
	}
	k = 0
	f = Fn24729(m, d, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119579
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		g = k
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-5333) < 2 {
		g = f
		goto e
	}
	B = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = B
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119581
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	h = Fn24731(m, j, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = base.I32_div_s(l0-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119583
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if h == l {
		goto b
	}
	H = Fn24728(m, h, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < 0 {
		i = g
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	O = base.I32_div_s(l0-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	i = g
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return i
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
func Fn777(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, t, b, u, o, p, v, c, g, w, q, d, h, x, y, r int32
	var i, z, j, e, A, B, C, D, E, F, k, G, H, l, I, s int32
	var J, n, K, L int32
	f = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146568
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	if l0 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146569
	o = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	p = Fn24860(m, o)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if p == 0 {
		n = f
		goto c
	}
	c = p
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146570
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = Fn24916(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146571
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	q = g
	d = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146573
	h = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	x = Fn24729(m, h, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if x == r {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146574
	i = Fn24916(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146575
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146577
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	e = Fn24729(m, j, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146579
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto i
	}
	k = 0
d:
	G = Fn24809(m, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146570
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	l = Fn24916(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146571
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l != 0 {
		q = l
		d = d + 1
		goto g
	}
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
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return n
a:
	return 0
j:
	n = 0
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146580
	s = Fn24906(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if s != 0 {
		c = s
		goto f
	}
	goto j
e:
	n = 1
	goto c
i:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if uint32(D+-5335) < 2 {
		k = e
		goto d
	}
	E = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = E
	goto d
	goto e
}
func Fn905(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, b, l, n, o, e, p, f, g, c, q, r, s, t, u int32
	var v, w, x, y, h, d, z, A, B, C, D, E, F, G, H, I int32
	var J int32
	var i int64
	var K float64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 514708880752644
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if n&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119841
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119842
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	K = Fn688(m, l1, e, float64(14), float64(1))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119843
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if l2 == f {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l2)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119844
	g = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 83713752)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119845
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn24747(m, c, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119846
	t = Fn741(m, l1, g, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = base.I32_div_s(l2-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119847
	h = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	d = Fn22911(m, 83713752)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119848
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn24747(m, d, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119849
	C = Fn741(m, l1, h, d)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[7]))
		G = *(*int32)(unsafe.Add(a, _consts[8]))
		H = base.I32_div_s(l2-G, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
		*(*int32)(unsafe.Add(a, uint32(l2)+28)) = C
		I = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn1004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, j, y, k, z, f, A, l, B, n, C, d, i int32
	var D, E, o, F, c, p, G, q, r, H, s, I, e, g, J, K int32
	var L, N, t, u, O, h, P int32
	_ = L
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 141742
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	if j&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = j | 1
	Fn994(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141743
	k = Fn626(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	f = k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141744
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1154(m, f, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141745
	l = Fn627(m, l0, l1, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		f = l
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141746
	n = Fn626(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n == 0 {
		h = 0
		goto b
	}
	d = n
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141747
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	D = Fn1155(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		c = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141748
	o = i + 1
	Fn1156(m, l0, l1, d, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = o
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141749
	p = Fn627(m, l0, l1, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p != 0 {
		d = p
		i = c
		goto f
	}
	if c < 2 {
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141750
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	r = Fn998(m, l0, l1, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141751
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	s = Fn626(m, l0, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if s == 0 {
		h = c
		goto b
	}
	e = s
	g = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141752
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	J = Fn1155(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != g {
		t = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141753
	L = Fn1001(m, l0, l1, r, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = g + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141754
	u = Fn627(m, l0, l1, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u != 0 {
		e = u
		g = t
		goto h
	}
	h = c
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return h
a:
	return 0
}
func Fn1038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, p, b, q, c, r, g, s, t, u, v, w, h, i, k, l int32
	var n, o, x, d, y, z int32
	var A, B, e, C, D, f float64
	j = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 116730
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if l0 == j {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 116731
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = Fn1538(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 116732
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 116733
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	g = Fn1538(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 116734
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	t = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if t&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 116735
	if g == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if v == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 116736
	if c == 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if w != 0 {
		goto g
	}
	d = -1
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return d
a:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 116739
	if c == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	d = base.B2i32(x != 0)
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 116737
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 116738
	A = *(*float64)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(i)+16))
	e = base.F64_sub(A, B)
	if base.F64_lt(base.F64_abs(e), float64(2.147483648e+09)) != 0 {
		goto h
	}
	if base.F64_ne(e, e) != 0 {
		goto d
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto i
	}
	k = -2147483648
j:
	d = k
	goto b
d:
	C = *(*float64)(unsafe.Add(a, uint32(h)+24))
	D = *(*float64)(unsafe.Add(a, uint32(i)+24))
	f = base.F64_sub(C, D)
	if base.F64_lt(base.F64_abs(f), float64(2.147483648e+09)) == 0 {
		goto k
	}
	d = base.I32_trunc_sat_f64_s(f)
	goto b
h:
	l = base.I32_trunc_sat_f64_s(e)
	if l != 0 {
		d = l
		goto b
	}
	goto d
i:
	k = 2147483647
	goto j
k:
	if base.F64_gt(f, float64(0)) != 0 {
		goto l
	}
	n = -2147483648
m:
	if base.F64_ne(f, f) != 0 {
		goto n
	}
	o = n
o:
	d = o
	goto b
l:
	n = 2147483647
	goto m
n:
	o = 0
	goto o
}
func Fn1123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, r, s, j, t, u, v, w, f, x, y, g, z, A int32
	var h, B, i, k, d, C, D, E, F, G, H, c, I, J, l, e int32
	var K, L, N, n, O, P, o, Q, R int32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 138566
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	t = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if t&j != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138567
	v = Fn24908(m, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138568
	f = Fn24891(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138569
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 138570
	g = Fn24916(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138571
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if A != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 138572
	h = Fn24916(m, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138573
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138575
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	k = 0
	d = Fn24729(m, i, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138576
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		c = k
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if uint32(F+-5335) < 2 {
		c = d
		goto d
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = G
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138577
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	I = Fn24970(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		n = c
		goto f
	}
	l = c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138578
	e = Fn24959(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138577
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	L = Fn24970(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		l = e
		goto g
	}
	n = e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138579
	O = Fn650(m, l0, l1, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		o = 1
		goto h
	}
c:
	o = 0
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return o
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
func Fn1215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32) float64 {
	a := m.M
	var o, p, b, q, r, s, t, u, v, e, w, c, x, y, i, z int32
	var A, f, B, C, D, E, F, G, H, I, J, K int32
	var j, d, g, k, l, h, n float64
	_, _ = o, t
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 115304
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	r = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if r&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115305
	t = Fn1214(m, b, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115306
	if l5 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115307
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	v = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if v <= 5 {
		goto d
	}
	e = (l5 + 15) & -4
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if w == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115308
	c = Fn22911(m, 82542712)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115309
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1189(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115310
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn1212(m, i, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115311
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn1211(m, l3, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115312
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	if base.F64_gt(j, l4) != 0 {
		goto f
	}
	d = float64(0)
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if B == 0 {
		h = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115313
	Fn1213(m, f, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115314
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn1211(m, l3, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if base.F64_gt(g, d) != 0 {
		goto i
	}
	k = d
j:
	if base.F64_gt(g, l4) != 0 {
		goto k
	}
	l = d
l:
	h = l
h:
	if base.F64_gt(h, float64(0)) != 0 {
		n = h
		goto m
	}
e:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = base.I32_div_s(l5-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l2
	n = l4
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return n
a:
	return float64(0)
d:
	Fn22930(m)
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
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = j
	goto g
i:
	k = g
	goto j
k:
	l = k
	goto l
}
func Fn1474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, t, u, c, h, v, w, x, y, z, A int32
	var f, B, i, C, d, D, E, F, g, G, H, I, j, k, J, l int32
	var K, L, N, e, O, P int32
	var n int64
	_, _ = o, H
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = Fn25522(m, 82544760)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l1 != r {
		goto e
	}
	e = l0
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return e
d:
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
	t = Fn25522(m, 82562368)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l1 != t {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(h+v<<3)+16))
	if uint32(w+-5421) < 4294967294 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120648
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(h+x<<3)+16))
	if 4294967293 < uint32(y+-5421) {
		e = c
		goto b
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		e = z
		goto b
	}
a:
	return 0
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120649
	f = Fn1696(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120650
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	i = Fn1583(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120651
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120652
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120653
	F = *(*int32)(unsafe.Add(a, _consts[15]))
	g = Fn1572(m, d, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120655
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto d
	}
	H = Fn1572(m, g, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120656
	k = Fn1573(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120658
	if f == l {
		goto d
	}
	Fn1794(m, f, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 120659
	L = Fn25017(m, l0, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = L
	goto b
}
func Fn2005(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, n, d, o, p, q, r, s int32
	var e, t, u int32
	_ = f
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 6828998000642
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 2074469203968
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	c = Fn25522(m, j+i<<3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1591
	if c == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1592
	d = Fn1947(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1594
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = Fn25522(m, 82586384)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == p {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1595
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	r = Fn1947(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 48
	return e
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
func Fn2170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, w, b, l, d, x, y, z, c, n, o, f, A, p, q, r int32
	var e, h, B, g, i, j, C, D, E, F, s, t, G, u, H, I int32
	var k int32
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 584115552258
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if d == v {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137
	if l1 == x {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138
	z = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if c == z {
		goto a
	}
	n = -1
	o = 0
	if o < l2 {
		goto f
	}
	f = o
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = y - A
	if p < f {
		k = n
		goto b
	}
	q = 13
	r = -2
	e = f
	h = (d+q)&r + f<<1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B < 1 {
		goto d
	}
	g = 0
	i = h
	j = (c + q) & r
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if e < 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C <= e+g {
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E <= g {
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if D&65535 != F {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	s = 2
	t = g + 1
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G <= t {
		goto d
	}
	g = t
	i = i + s
	j = j + s
	goto i
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 48
	return k
d:
	k = e
	goto b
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
a:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = l2
	goto g
j:
	u = e + 1
	if u <= p {
		e = u
		h = h + 2
		goto h
	}
	k = n
	goto b
e:
	return 0
}
func Fn2514(m *base.Module, l0 int32) {
	a := m.M
	var h, l, b, n, o, p, i, q, r, s, d, c, t, j, e, u int32
	var v, w, k, x, y, z, A, f, B, C, D, g, E, F, G int32
	h = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3186
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l0 == h {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3187
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	o = Fn1708(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3189
	i = Fn1702(m, l0, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 4294967285 < uint32(i+-58) {
		goto f
	}
	if uint32(i&-33+-91) < 4294967270 {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3190
	r = Fn1709(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 2 {
		goto c
	}
	d = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3191
	c = Fn1702(m, l0, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = c + -43
	if 15 < uint32(j) {
		goto i
	}
	if int32(1)<<(uint(j)%32)&32781 != 0 {
		goto b
	}
i:
	if c == 95 {
		goto b
	}
	if 4294967285 < uint32(c+-58) {
		goto b
	}
	if 4294967269 < uint32(c&-33+-91) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3193
	e = Fn22911(m, 82602448)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3194
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn2515(m, e, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3195
	Fn22925(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3196
	g = Fn22911(m, 82602448)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3197
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn2515(m, g, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3198
	Fn22925(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3199
	f = Fn22911(m, 82602448)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3200
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn2515(m, f, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3201
	Fn22925(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3190
	k = d + 1
	x = Fn1709(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k < x {
		d = k
		goto h
	}
	goto c
	goto c
}
func Fn2929(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, e, f, d, g, c, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, h, i, D, E, F, G, j, k, H int32
	var I, J, K, L, N, O int32
	_, _, _, _, _, _, _, _, _, _ = r, t, v, x, z, B, D, F, H, J
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 54918
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+14)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = d >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54919
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54920
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1571(m, c, 10)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 999 < d^g-g {
		goto c
	}
	if -1 < d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54921
	r = Fn1626(m, c, d+-10000)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54922
	t = Fn2227(m, c, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54927
	if e < 10 {
		goto e
	}
	h = 3400
f:
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	D = Fn1723(m, c, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54928
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	F = Fn1626(m, c, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54929
	if f < 10 {
		goto g
	}
	j = 3400
h:
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	H = Fn1723(m, c, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54930
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	J = Fn1626(m, c, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54931
	L = Fn1573(m, c)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = O
		m.G0 = b + 32
		return L
	}
a:
	return 0
c:
	if d < 10000 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54925
	z = Fn1586(m, c, 43)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54926
	B = Fn1626(m, c, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54923
	v = Fn1626(m, c, d+10000)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54924
	x = Fn2227(m, c, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
e:
	h = 3444
	goto f
g:
	j = 3444
	goto h
}
func Fn2956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, d, f, g, r, h, s, t, i, u, v int32
	var w, x, y, j, z, A, B, C, D, e, k, E, F, c, G, H int32
	var I, J, K, L int64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l1 == l {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = p + q<<3
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = f & -2
	if g == 3960 {
		goto e
	}
	if 4294967293 < uint32(f+-3965) {
		goto f
	}
	if g == 3852 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52991
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	if h&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = h | 1
	Fn2850(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52994
	t = 0
	i = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if l0 == t {
		goto c
	}
	I = int64(*(*int8)(unsafe.Add(a, uint32(l1)+9)))
	J = int64(*(*int8)(unsafe.Add(a, uint32(l1)+8)))
	K = int64(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	L = int64(*(*int32)(unsafe.Add(a, uint32(l1)+12)))
	u = Fn2957(m, l0, i, I*60000000000+J*3600000000000+K*1000000000+L)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 52990
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 52997
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if B&-2 == 3960 {
		e = l1
		goto i
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52998
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	E = Fn2941(m, l0, e, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = E
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52996
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	z = Fn2941(m, l0, j, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 52995
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w&-2 == 3852 {
		c = l1
		goto b
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = x
		goto b
	}
a:
	return 0
}
func Fn3203(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	a := m.M
	var p, q, b, r, s, t, g, h, u, i, j, v, k, w, x, e int32
	var c, d, y, l, z, A, f, B, n, C, D, E int32
	var o, F, G int64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 55754
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	o = l2 >> 63
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = t
e:
	c = *(*int32)(unsafe.Add(a, _consts[19]))
	if l2 < base.I64_extend_i32_s(e) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55761
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55762
	if d < 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y <= d {
		goto a
	}
	l = (c+15)&-4 + d<<2
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if l2 < base.I64_extend_i32_s(z+e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55765
	if f < 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B <= f {
		goto a
	}
	n = (c+15)&-4 + f<<2
i:
	F = int64(*(*int32)(unsafe.Add(a, uint32(n))))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	G = base.I64_rem_s(l2^o-o, F)
	return G
a:
	Fn22930(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55755
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55756
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn3092(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55757
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 55758
	j = Fn2879(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55760
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	w = Fn2891(m, j, k)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		e = w
		goto e
	}
c:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55764
	if c == 0 {
		goto b
	}
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55763
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < A {
		n = l
		goto i
	}
	goto a
	goto a
}
func Fn3436(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, c, r, s, t, u, v, w, x, g, h, y, z int32
	var A, B, C, i, e, D, j, d, E, k, F, G, H, l, f, I int32
	var n, J, K, L, N, O, P int32
	_, _, _, _, _, _ = o, u, y, B, G, J
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 192939
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192940
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192941
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	u = Fn1723(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192942
	w = Fn3414(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192943
	if w != 0 {
		goto c
	}
	g = 70216
d:
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	y = Fn1723(m, c, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192944
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	A = *(*int32)(unsafe.Add(a, _consts[21]))
	B = Fn1723(m, c, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192945
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = Fn1572(m, c, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192947
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if e == 0 {
		goto b
	}
	d = Fn1572(m, e, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192948
	if d == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192949
	F = *(*int32)(unsafe.Add(a, _consts[22]))
	G = Fn1723(m, d, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192950
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	f = Fn1572(m, d, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192952
	if f == n {
		goto b
	}
	J = Fn1586(m, f, 93)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192953
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	L = Fn1573(m, c)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = O
		m.G0 = b + 32
		return L
	}
a:
	return 0
c:
	g = 70212
	goto d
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
}
func Fn3539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, h, p, q, r, f, s, t, u, v, d, w, x int32
	var y, z, A, B, C, D, E, g, F, G, H, c, i, I, e, J int32
	var K, L, j, N, O, P, Q, R, S, T, U, k, V, W int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2791
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	h = 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<(uint(h)%32))+104))
	f = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2793
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+224))
	d = m.T0[v].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2794
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2795
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+108))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto e
	}
	k = 0
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
	return k
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2801
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+140))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = T
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2796
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+104))
	g = m.T0[E].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2798
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	c = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if base.B2i32(uint32(c+-1497) < 6794)&base.B2i32(uint32(c+-1509) < 4294967294)&(base.B2i32(uint32(c+-3969) < 4294964840)&base.B2i32(uint32(c+-4347) < 4294966920))&base.B2i32(uint32(c+-6365) < 4294965282)&(base.B2i32(uint32(c+-7025) < 4294966638)&base.B2i32(uint32(c+-8289) < 4294966034)) != 0 {
		e = g
		goto g
	}
	i = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	e = i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2799
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+116))
	j = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2800
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	O = Fn3990(m, l1, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn3885(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, E, F, b, w, x, c, G, H, e, y, f, g, h, i, j int32
	var k, l, n, o, p, z, A, B, I, J, q, K, d, L, N, O int32
	var r, P, s, Q, R, t, S, T, U, C, V, W, u, X, Y, Z int32
	var aa, ab int32
	var D int64
	_, _ = E, T
	v = l1
	E = 0
	F = m.G0
	b = F - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if x|l2 == l2 {
		goto c
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16726
	c = Fn22911(m, 82663448)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16729
	H = *(*int32)(unsafe.Add(a, _consts[23]))
	e = x & (l2 ^ -1)
	if e != 0 {
		goto d
	}
	B = 32
e:
	I = Fn1702(m, H, B)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = Fn1744(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16730
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	d = Fn22911(m, 82569200)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16731
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16732
	O = *(*int32)(unsafe.Add(a, _consts[24]))
	r = Fn1572(m, d, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16734
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		goto b
	}
	s = Fn1572(m, r, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16736
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[25]))
	t = Fn1572(m, s, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16738
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if t == 0 {
		goto b
	}
	T = Fn1586(m, t, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16739
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	C = Fn1573(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16740
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	Fn1605(m, c, C)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	u = 0
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	Z = base.I32_div_s(c-Y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16741
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	Fn22925(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return
a:
	return
d:
	y = 16
	f = e << (uint(y) % 32)
	if f != 0 {
		goto f
	}
	g = 0
g:
	if f != 0 {
		goto h
	}
	h = e
i:
	i = h << 8
	if i != 0 {
		goto j
	}
	j = g
k:
	if i != 0 {
		goto l
	}
	k = h
m:
	l = k << 4
	if l != 0 {
		goto n
	}
	n = j
o:
	if l != 0 {
		goto p
	}
	o = k
q:
	p = o << 2
	if p != 0 {
		goto r
	}
	z = n
s:
	if p != 0 {
		goto t
	}
	A = o
u:
	B = 31 - (z | base.B2i32(A&2147483644 != 0))
	goto e
f:
	g = y
	goto g
h:
	h = f
	goto i
j:
	j = g | 8
	goto k
l:
	k = i
	goto m
n:
	n = j | 4
	goto o
p:
	o = l
	goto q
r:
	z = n | 2
	goto s
t:
	A = p
	goto u
}
func Fn3994(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, e, f, l, g, n, o, p, q, r, s, t, h int32
	var c, u, v, i, w, x, y, z int32
	var A int64
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 15254
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15255
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = *(*int32)(unsafe.Add(a, _consts[26]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = f | 1
	Fn3995(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	g = 0
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15256
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15257
	t = m.G0
	h = 16
	c = t - h
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 3264175144960
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	A = Fn25633(m)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = c + h
	i = m.T0[s].(func(*base.Module, int32, int64) int32)(m, l1, A)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x - i
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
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
a:
	return
}
func Fn3995(m *base.Module) {
	a := m.M
	var f, g, b, h, c, i, d, j, k, e, l, n, o, p int32
	_ = o
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 15127
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82668472)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15128
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83521544)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15129
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = *(*int32)(unsafe.Add(a, _consts[27]))
	e = 0
	Fn23014(m, d, k, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15130
	Fn3994(m, c, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = 0
		*(*int32)(unsafe.Add(a, _consts[28])) = c
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn4401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, p, c, q, r, d, s, f, t, u, v, w, g int32
	var x, h, y, z, k, i, A, B, e, C, D, E, F, G, H, I int32
	var j, J, K int32
	_ = l
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34553011896322
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 15972983373824
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	p = *(*int32)(unsafe.Add(a, _consts[29]))
	c = Fn4162(m, l2, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8046
	d = Fn3988(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8047
	f = Fn4398(m, l0, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8048
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8049
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+104))
	g = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8050
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn4398(m, l0, l1, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8052
	z = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 34703335751681
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if i == z {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	B = base.I32_rem_s(d&2147483647, A)
	e = Fn4400(m, l0, l1, B, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8054
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = base.I32_div_s(e-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	j = g
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8056
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = I
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8055
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = H
	goto c
}
func Fn4820(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, j, v, k, w, l, d, e, x, y, f, z, A, B int32
	var C, n, o, p, q, D, E, F, G, h, H, r, g, I, J, K int32
	var L, N, O, P, i, Q, s, R, S, c, T, U int32
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if l1 == t {
		c = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = w << 3
	d = k + l
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 4294967293 < uint32(e+-1023) {
		goto d
	}
	if 4294967293 < uint32(e+-1021) {
		goto e
	}
	if uint32(e+-1027) < 4294967292 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9283
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(x+-1027) < 4294967292 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9285
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	n = l1
	o = y
	p = k
	q = l
h:
	D = *(*int32)(unsafe.Add(a, uint32(p+q)+104))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, n, o&65535)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = E
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return c
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9290
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 4294967293 < uint32(P+-1023) {
		s = l1
		goto i
	}
	i = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9291
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto c
	}
	s = i
i:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(s)+28)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	c = base.B2i32(R == S)
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9286
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 4294967293 < uint32(G+-1021) {
		r = l1
		goto j
	}
	h = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9287
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto c
	}
	r = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9289
	g = *(*int32)(unsafe.Add(a, uint32(r)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+104))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, g, I)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
f:
	c = base.B2i32(uint32(e+-1055) < 4294967294)
	goto b
g:
	f = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9285
	if f == 0 {
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	n = f
	o = A
	p = C
	q = B << 3
	goto h
a:
	return 0
}
func Fn4966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, b, u, h, c, i, d, v, w, x, y, z, A, B, e int32
	var C, D, E, n, F, j, o, k, p, f, G, H, I, q, J, g int32
	var K, L, N, O, P, r, l, Q, R int32
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39359080300546
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == s {
		goto a
	}
	c = l1
	i = h
	d = 1
d:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+192))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9165
	if l3 == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if y+c <= A {
		goto e
	}
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+46)) = uint8(B)
f:
	o = -1
	if d+o < 0 {
		l = o
		goto c
	}
	k = c
	p = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9169
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+116))
	q = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, k, l2, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if -1 < q {
		l = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9171
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+200))
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, k, l1, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	r = p + -1
	if 0 < r {
		k = O
		p = r
		goto g
	}
	l = -1
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return l
a:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9167
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+120))
	n = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, c, l2, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if n < 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9164
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j != 0 {
		c = n + c
		i = j
		d = d + 1
		goto d
	}
	goto a
	goto a
}
func Fn5259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, k, b, l, g, c, n, o, p, q, r, s, d, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, i, I, J, K int32
	var L, N, O, e, P, Q, j, R, S, T, U, V, f, W, X int32
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 167881681666052
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l0 == h {
		goto b
	}
	g = -1
	c = Fn4711(m, l0, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 39089
	o = Fn1709(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39090
	if l3 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if q < o+l1 {
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39091
	r = Fn1709(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 1 {
		goto d
	}
	d = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39099
	t = Fn1702(m, c, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn1919(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn1917(m, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39100
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39103
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+104))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l2, l1+d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn1919(m, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn1917(m, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if x != G {
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39091
	i = d + 1
	I = Fn1709(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if i < I {
		d = i
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39093
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	L = Fn1709(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn4898(m, l3, K, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39094
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	P = Fn1709(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39096
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if e == j {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+116))
	U = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, P+l1, l2, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = U
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 32
	return f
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
	return 0
}
func Fn5285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, q, r, f, g, s, t, u int32
	var v, w, x, y, c, z, A, B, C, D, E, F, d, G, H, I int32
	var J, K, e, L, N int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 38960
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l3 == h {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+45)))
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38961
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38962
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
e:
	if f <= l1 {
		goto f
	}
	g = -1
	if f-l1 != 1 {
		e = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38963
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38964
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+104))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 10 {
		e = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38965
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn4898(m, l3, x, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38967
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+116))
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1+1, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return e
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
d:
	r = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	f = r
	goto e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38968
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn4898(m, l3, E, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38970
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+116))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l1, l2, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = J
	goto c
}
func Fn5290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, n, o, p, q, f, r, s, t, u int32
	var v, w, x, c, y, z, A, B, C, D, E, d, F, G, H, I int32
	var J, e, K, L int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 38975
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l3 == g {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+45)))
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38976
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38977
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+100))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
e:
	if f-l1 < 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38978
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38979
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+104))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 10 {
		e = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38980
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn4898(m, l3, w, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38982
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+116))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1+1, l2, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return e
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
	q = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	f = q
	goto e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38983
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn4898(m, l3, D, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38985
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+116))
	I = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l1, l2, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = I
	goto c
}
func Fn5519(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, d, o, p, g, e, q, r, s, c, t, i, u int32
	var v, w, x, y, z, A, B, f, C, j, D, E, F, G, H, h int32
	var I, J, K, L, N, O, P, Q, R, S int32
	_, _ = k, I
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96774
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	d = Fn22911(m, 82646704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96775
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96776
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96778
	e = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+224))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96779
	if c == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96780
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+108))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96781
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+104))
	f = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96782
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	j = 0
	if f == j {
		h = j
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if uint32(F+-4975) < 2 {
		h = f
		goto c
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96784
	if d == 0 {
		goto b
	}
	I = Fn3413(m, d, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96780
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+108))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto e
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return d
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
func Fn5799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, k, v, w, e, x int32
	var y, f, g, z, A, h, i, B, C, d, D, E, F, G, H, I int32
	var J, K, j, L, N int32
	_ = p
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104796
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = Fn4163(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104797
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	r = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if r&1 != 0 {
		goto f
	}
	Fn5900(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	t = *(*int32)(unsafe.Add(a, _consts[31]))
	if c != t {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, _consts[34]))
	i = u
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, _consts[35]))
	if B != C {
		goto d
	}
	if l1 != i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104804
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+112))
	m.T0[F].(func(*base.Module, int32))(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	K = base.I32_div_s(l0-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
h:
	j = 1
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return j
a:
	return 0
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
g:
	if l1 == c {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104798
	k = *(*int32)(unsafe.Add(a, _consts[32]))
	if k&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = k | 1
	Fn5504(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104800
	w = 0
	e = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == w {
		goto b
	}
	x = Fn3590(m, e, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		j = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104802
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == f {
		goto b
	}
	z = Fn3590(m, g, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[34]))
	if z != 0 {
		i = h
		goto c
	}
	if l1 != h {
		j = f
		goto e
	}
	i = h
	goto c
}
func Fn6913(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, c, v, w, x, i, e, d, j, k, y, l, z int32
	var n, o, A, f, B, p, g, q, C, D, E, F, r, h, G, H int32
	var I, J int32
	_, _, _ = s, D, F
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 193591
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193592
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn1584(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193593
	x = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 831552913145857
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == x {
		goto b
	}
	d = 0
	j = i
	k = e
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if y+-1 <= d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193594
	l = Fn6919(m, l0, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193595
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	n = d + 1
	o = Fn6919(m, l0, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193596
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	f = Fn21053(m, l, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193597
	if f == p {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	q = Fn1706(m, g, 0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193600
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	D = Fn1723(m, c, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193593
	F = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 831552913145857
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h != 0 {
		d = n
		j = r
		k = h
		goto c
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
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193601
	H = Fn1573(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 48
	return H
}
func Fn7406(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var o, p, b, q, h, r, d, s, t, u, c, v, e, w, f, x int32
	var g, y, i, z, A int32
	var k, l, j, B, C, D, n float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209923
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	h = Fn7407(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209925
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+228))
	c = m.T0[u].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209926
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if h == 0 {
		goto b
	}
	k = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209927
	if c == 0 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(c)+8))
	j = base.F64_mul(l, float64(0.5))
	if base.F64_lt(l2, base.F64_sub(k, j)) != 0 {
		goto d
	}
	if base.F64_gt(l2, base.F64_add(k, j)) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209928
	e = Fn22911(m, 83039216)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209929
	B = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_mul(B, float64(-0.5))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = j
	i = e
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return i
a:
	return 0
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209932
	g = Fn22911(m, 83039216)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209933
	D = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	n = float64(-0.5)
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_mul(D, n)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_mul(l, n)
	i = g
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209930
	f = Fn22911(m, 83039216)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209931
	C = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_neg(C)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = float64(0)
	i = f
	goto c
}
func Fn7519(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, s, t, u, f, v, d, w, e, x, h, g, i int32
	var y, j, k, c, z, A, B, C, D, E, F, G, H, I int32
	var l int64
	var J, n, K, o float64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 904309659140100
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if l1 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210552
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+184))
	f = m.T0[u].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210553
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	d = Fn7520(m, l0, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210554
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn7521(m, l0, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210555
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if d == 0 {
		goto b
	}
	J = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210556
	n = *(*float64)(unsafe.Add(a, uint32(d)+16))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if e == h {
		goto b
	}
	K = *(*float64)(unsafe.Add(a, uint32(e)+16))
	o = *(*float64)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210558
	if g == 0 {
		goto b
	}
	i = Fn6602(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210559
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	c = Fn6906(m, i, k, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210560
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210561
	Fn6907(m, c, J, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210562
	Fn6907(m, c, o, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210563
	Fn6907(m, c, o, K)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210564
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+120))
	m.T0[F].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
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
a:
	return
}
func Fn7995(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, b, n, c, o, p, q, r, s, t, d, u, v, g, w int32
	var x, y, z, A, B, e, C, D, E, F, h, f, G, i, j, H int32
	var I, J, K, L, N, O, P int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181081
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 82646704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181082
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn3419(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181083
	d = Fn22911(m, 82646704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181084
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	z = *(*int32)(unsafe.Add(a, _consts[36]))
	A = *(*int32)(unsafe.Add(a, _consts[37]))
	B = base.B2i32(l2 == z) | base.B2i32(l2 == A)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181085
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181086
	e = Fn17649(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181087
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	D = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if D&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181089
	F = 0
	h = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if e == F {
		goto b
	}
	f = Fn17680(m, e, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181091
	j = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if f == i {
		goto b
	}
	H = Fn17976(m, f, j)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[7]))
		L = *(*int32)(unsafe.Add(a, _consts[8]))
		N = base.I32_div_s(l0-L, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(J)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = H
		O = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = O
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn8887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, r, s, h, t, u, v, w, i, j, x, k, y, c int32
	var z, A, B, d, C, e, D, l, E, f, F, g, G, n, H, I int32
	var J, K, L, N, O int32
	var o int64
	_ = I
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 202752521142276
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if l2 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47208
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	s = *(*int32)(unsafe.Add(a, _consts[40]))
	h = Fn15667(m, l2, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47209
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	u = *(*int32)(unsafe.Add(a, _consts[41]))
	v = Fn1736(m, u, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47210
	if v != 0 {
		goto c
	}
	i = 36280
d:
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	x = *(*int32)(unsafe.Add(a, _consts[42]))
	k = Fn15667(m, l2, x, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47211
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47212
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47213
	B = *(*int32)(unsafe.Add(a, _consts[43]))
	d = Fn1572(m, c, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47215
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47217
	if e == l {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[44]))
	f = Fn1572(m, e, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47219
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47221
	if g == n {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[45]))
	I = Fn1572(m, g, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 47222
	K = Fn1573(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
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
c:
	i = 36276
	goto d
}
func Fn9457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var j, k, b, l, e, n, f, g, o, p, c, q, r, s, d, t int32
	var u, v, w, x, y, z, A, h, B, C, D, E, F, G int32
	var i int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 751039456215044
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = e | 1
	Fn9477(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174866
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	if l3 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 174867
	f = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174868
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	g = *(*int32)(unsafe.Add(a, uint32(l4)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if l5 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174869
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	o = Fn17974(m, l5, f, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174871
	d = Fn22911(m, 82646704)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174872
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn3419(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174873
	z = Fn12484(m, l2)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		h = 0
		B = *(*int32)(unsafe.Add(a, _consts[7]))
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		D = base.I32_div_s(l0-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(h)
		*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(h)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l4
		E = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(E)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z
		F = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 32
		return
	}
a:
	return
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
func Fn9464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, r, c, s, t, u, i, v, w, x, d, e, y int32
	var j, z, A, B, C, f, g, D, k, E, h, F, l, G, H, I int32
	var n, J, K int32
	_, _ = B, H
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 110082
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	if l1 == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110083
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	r = *(*int32)(unsafe.Add(a, _consts[47]))
	c = Fn2171(m, l1, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110084
	t = Fn9462(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	n = 0
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return n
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
	n = 1
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110092
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn1706(m, l1, 0, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110094
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	k = Fn2179(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110095
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	h = Fn1703(m, l1, c+2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110097
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	l = Fn2179(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110099
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if f == 0 {
		goto b
	}
	H = Fn4068(m, f, k, l)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto c
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110085
	i = Fn9462(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110086
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	w = Fn2171(m, l1, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110087
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn1706(m, l1, 0, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110089
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	j = Fn2179(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110091
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if d == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[48]))
	B = Fn4068(m, d, j, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9540(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, p, b, q, i, r, s, j, c, t, u, v, w, x, y, z int32
	var A, B, C, e, D, E, F, d, k, G, f, l, H, I, J, K int32
	var n, L, o, N, O, P, Q, R, S, T, g, U, V int32
	h = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 764276545421314
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == h {
		goto b
	}
	r = Fn17695(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		g = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177949
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	c = Fn12495(m, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177950
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177951
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+108))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		g = u
		goto d
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177952
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+104))
	e = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177953
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	d = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if base.B2i32(uint32(d+-1) < 7076)&base.B2i32(uint32(d+-841) < 4294966458)&(base.B2i32(uint32(d+-964) < 4294967179)&base.B2i32(uint32(d+-3637) < 4294964629))&base.B2i32(uint32(d+-3983) < 4294966952)&(base.B2i32(uint32(d+-6483) < 4294964798)&base.B2i32(uint32(d+-7075) < 4294966706)) != 0 {
		f = e
		goto g
	}
	k = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	f = k
g:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(l+H<<3)+16))
	if uint32(I+-7077) < 4294967294 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177955
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(l+J<<3)+16))
	if 4294967293 < uint32(K+-7077) {
		o = f
		goto h
	}
	n = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = n
h:
	N = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if N == 0 {
		goto c
	}
	g = 1
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return g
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
	return 0
e:
	g = O
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177951
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+108))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto f
	}
	goto e
	goto e
}
func Fn9581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, g, w, x, h, d, y, z, A, i, B, j, n int32
	var e, C, o, D, E, F, k, G, H, I, J, K, L, N int32
	var p int64
	var O, c, P, f, q, r, l, s, Q float64
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 803012855463940
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	g = Fn22911(m, 83101624)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186967
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	O = Fn9582(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186969
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	d = Fn11937(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186970
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186971
	z = Fn11938(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
	s = float64(0)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186980
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Q = Fn9583(m, l0, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn13485(m, g, base.F64_add(O, s), Q)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = L
		m.G0 = b + 32
		return g
	}
a:
	return 0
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
	c = float64(0)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186972
	i = Fn11939(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186973
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if i == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186975
	if j == 0 {
		goto b
	}
	P = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	e = Fn9570(m, j, n, P)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186977
	if e == o {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+152))
	k = m.T0[F].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186978
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(k)+8))
	if base.F64_ne(c, c) != 0 {
		r = c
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
	l = f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186971
	H = Fn11938(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		c = l
		goto g
	}
	s = l
	goto f
d:
	l = r
	goto h
c:
	if base.F64_ge(c, f) != 0 {
		goto i
	}
	q = f
j:
	r = q
	goto d
i:
	q = c
	goto j
}
func Fn10208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, f, n, o, p, g, q, r, s, c, t, u, v int32
	var w, x, y, z, d, e, A, B, C, h, D, E, F, G, H, I int32
	var J, K, L, i, N, O, P, Q, R, S, T int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62894
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = *(*int32)(unsafe.Add(a, _consts[49]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = f | 1
	Fn10209(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62895
	o = Fn25522(m, 82948928)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = Fn1569(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62896
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	r = Fn25510(m, 83183456)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = Fn22907(m, r, 3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62897
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	u = Fn15630(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62898
	e = Fn22911(m, 83202184)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62899
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	B = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn15622(m, e, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62900
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	G = Fn15631(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62901
	i = Fn15228(m, g, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62902
	Fn9042(m, l0, i)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = 0
		Q = *(*int32)(unsafe.Add(a, _consts[7]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(l0-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
		T = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = T
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10464(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, q, r, s, g, t, e, u, c, v, f, w, x int32
	var y, h, z, A, i, B, C, D, d, E, j, k, F, G, H, I int32
	var J, K int32
	var l int64
	var L, N float64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 767051094294532
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l1 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 178594
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+184))
	g = m.T0[s].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 178595
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	e = Fn13616(m, l0, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 178596
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn22911(m, 83039216)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 178597
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 178598
	L = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+184))
	h = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 178600
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if f == 0 {
		goto b
	}
	N = Fn13894(m, f, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 178601
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_sub(L, N)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = float64(0)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 178602
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+192))
	d = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 178604
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if d == j {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+120))
	m.T0[H].(func(*base.Module, int32, int32))(m, d, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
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
}
func Fn10681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, f, q, r, s, g, t, u, v, h, d, w, x int32
	var y, z, j, A, k, B, i, e, C, l, D, E, F, G, H, c int32
	var I, J, K, L int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106227
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106228
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = Fn2923(m, l1, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if -1 < q {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	c = s
b:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	K = *(*int32)(unsafe.Add(a, _consts[51]))
	m.G0 = b + 32
	return base.B2i32(c != I) & base.B2i32(c == K)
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106229
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106230
	t = Fn2923(m, l1, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 1 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[51]))
	c = v
	goto b
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106232
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto c
	}
	d = Fn3383(m, h, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106233
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if z&-2 == 708 {
		c = d
		goto b
	}
	j = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j != 0 {
		c = j
		goto b
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106235
	if l1 == 0 {
		goto c
	}
	k = Fn2895(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106237
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto c
	}
	e = Fn3826(m, i, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106238
	if e == l {
		c = 0
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if F&-2 == 708 {
		c = e
		goto b
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = G
	goto b
}
func Fn10776(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, p, b, q, f, g, h, d, r, s, t, u, c, v, w, x int32
	var y, z, A, k, B, C, D, e, E, l, F, G, H, I, J, i int32
	var K, L, n, N, O, P, Q, R, o, S, T int32
	_ = K
	j = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 419077138939906
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == j {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97575
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97577
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	d = Fn3829(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97579
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+224))
	c = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 97580
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97581
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+108))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto d
	}
	o = 7
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return o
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
d:
	k = 7
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97582
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+104))
	e = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97583
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	l = 0
	if e == l {
		i = l
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if H&-2 == 708 {
		i = e
		goto c
	}
	I = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = I
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 97581
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[51]))
	n = k - base.B2i32(i == L)
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+108))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		k = n
		goto f
	}
	o = n
	goto e
}
func Fn10923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, o, b, p, q, r, s, t, u, c, v, f, w, x, g, y int32
	var h, z, i, A, j, B, k, C, d, D, E, l, F, G, H, I int32
	var J, K int32
	var n int64
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 323106094710788
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l1 == e {
		c = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if s&-2 == 1458 {
		c = l1
		goto c
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75230
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75231
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	v = *(*int32)(unsafe.Add(a, _consts[52]))
	f = Fn15667(m, l3, v, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75232
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	x = *(*int32)(unsafe.Add(a, _consts[53]))
	g = Fn15667(m, l3, x, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75233
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn10755(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75234
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75235
	i = Fn10765(m, c, h, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75236
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = Fn10755(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75237
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = Fn10765(m, c, j, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75238
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	d = Fn10758(m, c, i, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75239
	E = *(*int32)(unsafe.Add(a, _consts[54]))
	l = Fn15667(m, l3, E, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75241
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if d == 0 {
		goto b
	}
	Fn9681(m, d, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 75242
	H = Fn8460(m)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 32
		return H
	}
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
func Fn11394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, n, b, o, p, f, q, r, d, s, g, t, u, v, e, k int32
	var h, w, x, y, i, c, z, l, A, B, C, D, E, F, G, H int32
	j = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 546431509200900
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if l2 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127227
	p = *(*int32)(unsafe.Add(a, _consts[55]))
	f = Fn390(m, l2, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127228
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	r = *(*int32)(unsafe.Add(a, _consts[56]))
	d = Fn390(m, l2, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		e = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127229
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127230
	g = Fn10764(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127232
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	u = Fn12367(m, g, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
c:
	k = 0
	if d == k {
		i = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127234
	if l1 == 0 {
		goto b
	}
	h = Fn10764(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127236
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	x = Fn12367(m, h, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = x
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127237
	c = Fn22911(m, 82999752)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	l = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127239
	E = Fn10689(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn11398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, n, b, o, p, f, q, r, d, s, g, t, u, v, e, k int32
	var h, w, x, y, i, c, z, l, A, B, C, D, E, F, G, H int32
	j = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 551761563615236
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if l2 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128468
	p = *(*int32)(unsafe.Add(a, _consts[55]))
	f = Fn390(m, l2, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128469
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	r = *(*int32)(unsafe.Add(a, _consts[56]))
	d = Fn390(m, l2, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		e = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128470
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128471
	g = Fn10764(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128473
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	u = Fn12367(m, g, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
c:
	k = 0
	if d == k {
		i = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128475
	if l1 == 0 {
		goto b
	}
	h = Fn10764(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128477
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	x = Fn12367(m, h, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = x
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128478
	c = Fn22911(m, 82999752)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	l = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128480
	E = Fn10689(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn11406(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, f, v, w, c, x, i, j, d, k, g, e, l int32
	var y, z, n, A, B, C, h, D, o, E, F, p, G, H, I, J int32
	var q, K, L, N, O, P int32
	var r int64
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 545207443521540
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if l0 == s {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126942
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = Fn25510(m, 82509136)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = Fn22907(m, v, f<<1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f < 1 {
		goto d
	}
	i = 15
	j = -4
	d = 0
	k = f
	g = (l0 + i) & j
	e = (c + i) & j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126943
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	l = Fn415(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126944
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if d == -2147483648 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z <= d {
		goto b
	}
	n = 0
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126945
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	h = Fn22911(m, 82509392)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126946
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126947
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	Fn413(m, h, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126948
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F <= d+1 {
		goto b
	}
	p = 4
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(e+p))) = h
	q = k + -1
	if q != 0 {
		d = d + 2
		k = q
		g = g + p
		e = e + 8
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 126949
	K = Fn409(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return K
b:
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
func Fn11497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, d, r, f, g, s, t, u, e, v int32
	var h, c, w, x, y, i, z, A, B, C, D, E, F, G int32
	var j int64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 551615534727172
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if l3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128434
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
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-5889) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128434
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	f = l3
e:
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 128435
	if l2 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128437
	goto b
d:
	d = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128434
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	f = d
	goto e
a:
	return 0
f:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if base.B2i32(uint32(u+-7049) < 2) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128437
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	h = l2
h:
	c = Fn10682(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128438
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128439
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	x = Fn10685(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128440
	i = Fn10686(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128441
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128442
	Fn10780(m, l1, i, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128439
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	B = Fn10685(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto j
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 128443
	D = Fn8460(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return D
g:
	e = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128437
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	h = e
	goto h
}
func Fn11883(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, f, n, c, o, p, q, d, r, s, t, u, v int32
	var w, x, g, y, e, z, A, B, C, D, E, F, i, h, G, H int32
	var I int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44489
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l1 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44491
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	Fn11884(m, f, 91)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44492
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c = Fn11882(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44493
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44494
	p = Fn11885(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44495
	d = Fn11886(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44497
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+108))
	m.T0[u].(func(*base.Module, int32, int32))(m, d, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44498
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	w = Fn11885(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44500
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	Fn11884(m, g, 44)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44501
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn11886(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44503
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+108))
	m.T0[C].(func(*base.Module, int32, int32))(m, e, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44498
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	E = Fn11885(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44505
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == i {
		goto b
	}
	Fn11884(m, h, 93)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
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
a:
	return
}
func Fn11982(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, b, k, d, l, n, o, p, e, q, r, s, t, c, u int32
	var v, w, x, y, g, z, A, B, C, D, h, E, F, G, f, H int32
	var I, J, K, L, N, O int32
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13165
	d = Fn22911(m, 82572704)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13166
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	n = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn1605(m, d, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13167
	Fn22925(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13158
	c = Fn22911(m, 83036576)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13159
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13160
	C = Fn22907(m, 82491784, 128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13162
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	f = Fn22911(m, 83036832)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13163
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+108))
	m.T0[K].(func(*base.Module, int32, int32))(m, l0, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13164
	Fn11887(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13168
	e = Fn22911(m, 82572704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13169
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	r = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn1605(m, e, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13170
	Fn22925(m, e)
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
func Fn12027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, c, V, W int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132310
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132311
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+208))
	j = m.T0[i].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132312
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+160))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132313
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+204))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132314
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+132))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132315
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+100))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, _consts[59]))
	c = G
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132317
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+144))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		c = T
		goto b
	}
a:
	return 0
e:
	P = *(*int32)(unsafe.Add(a, _consts[60]))
	c = P
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132316
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+68))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
g:
	I = *(*int32)(unsafe.Add(a, _consts[61]))
	c = I
	goto b
h:
	H = *(*int32)(unsafe.Add(a, _consts[62]))
	c = H
	goto b
}
func Fn12448(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64) {
	a := m.M
	var g, h, b, i, c, d, j, k, l, n, e, o, f, p, q, r int32
	var s, t, u, v, w int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if base.F64_gt(l2, l4) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176475
	if base.F64_le(l2, l4) == 0 {
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176479
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176480
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 83039216)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176481
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176483
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+192))
	e = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176484
	f = Fn22911(m, 83119296)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176485
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = base.F64_sub(l4, l2)
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_sub(l3, l1)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176487
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+120))
	m.T0[s].(func(*base.Module, int32, int32))(m, e, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176488
	Fn12448(m, l0, l3, l4, l1, l2)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto d
	}
a:
	return
}
func Fn12534(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, c, s, t, g, u, v, h, d, w, x, y, e int32
	var z, A, B, C, j, D, f, i, E, F, G, H, k, l, n, I int32
	var J, K, L, N, O int32
	var o int64
	_, _, _ = p, u, I
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 762622983012356
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	c = Fn22911(m, 82646704)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177563
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn3419(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177565
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if c == 0 {
		goto b
	}
	u = Fn3413(m, c, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177567
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	d = Fn3477(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177568
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177569
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(x < y) == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177570
	e = Fn3478(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177572
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if 4294967293 < uint32(C+-7067) {
		f = e
		goto g
	}
	j = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	f = j
g:
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, _consts[63]))
	if i == E {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if F == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177573
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if c == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, _consts[64]))
	if i == H {
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177575
	k = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	n = k
j:
	I = Fn3413(m, c, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177569
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if K < L {
		goto f
	}
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return c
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
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177575
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if c == 0 {
		goto b
	}
	n = l
	goto j
}
func Fn12997(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, o, p, q, g, r, s, t, u, v, e, f, h int32
	var w, x, y, z, A, c, i, B, C, D, d, E, j, F, G, H int32
	var I, J, K int32
	var L float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 == k {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(uint32(q+-7403) < 2) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175201
	if l0 == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 175202
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-7403) < 2 {
		e = l1
		goto d
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	e = u
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175203
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175204
	L = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn12062(m, L)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175205
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+104))
	m.T0[z].(func(*base.Module, int32, int32, int32, int32))(m, l0, g, e, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175206
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175208
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if c == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+192))
	d = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175210
	if d == j {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+120))
	m.T0[H].(func(*base.Module, int32, int32))(m, d, l1)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto e
	}
b:
	return
}
func Fn13100(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var an, ao, b, ap, s, aq, F, ar, as, d, at, e, au, av, aw, ax int32
	var ay, G, az, aA, aB, aC int32
	var aD, aE, l, n, H, I, aF, aG, g, t, h, u, J, v, w, x float64
	var o, p, y, K, L, f, i, z, j, A, N, B, C, D, q, r float64
	var E, O, P, k, Q, R, S, aH, T, U, c, V, W, X, Y, Z float64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am float64
	an = 0
	ao = m.G0
	b = ao - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137428
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	if l1 == an {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137429
	aD = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	aE = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	l = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	H = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	I = *(*float64)(unsafe.Add(a, uint32(l1)+64))
	aF = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	aG = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	g = base.F64_sub(H, l)
	t = base.F64_sub(aF, l)
	h = base.F64_sub(I, n)
	u = base.F64_sub(aG, n)
	if base.F64_le(base.F64_add(base.F64_mul(g, t), base.F64_mul(h, u)), float64(0)) == 0 {
		goto i
	}
	o = t
	p = u
	y = float64(0)
d:
	K = float64(0)
	L = base.F64_sub(base.F64_add(base.F64_mul(p, p), base.F64_mul(o, o)), y)
	if base.F64_lt(L, K) != 0 {
		goto j
	}
	f = L
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137430
	i = base.F64_sub(H, l)
	z = base.F64_sub(aE, l)
	j = base.F64_sub(I, n)
	A = base.F64_sub(aD, n)
	if base.F64_le(base.F64_add(base.F64_mul(i, z), base.F64_mul(j, A)), float64(0)) == 0 {
		goto l
	}
	q = z
	r = A
	E = float64(0)
e:
	O = float64(0)
	P = base.F64_sub(base.F64_add(base.F64_mul(r, r), base.F64_mul(q, q)), E)
	if base.F64_lt(P, O) != 0 {
		goto m
	}
	k = P
n:
	if base.F64_ne(f, f) != 0 {
		R = f
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), f), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto b
	}
	S = k
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137431
	s = Fn13573(m, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137432
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	F = Fn13574(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137434
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	if s == 0 {
		goto c
	}
	aH = Fn13602(m, s, F)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if base.F64_gt(base.F64_sqrt(S), float64(0.1)) == 0 {
		goto g
	}
	if base.F64_gt(aH, float64(20)) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137435
	d = Fn13572(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137436
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn13572(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137437
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	T = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	U = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	c = float64(0.5)
	V = base.F64_mul(base.F64_add(T, U), c)
	W = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	X = base.F64_mul(base.F64_add(U, W), c)
	Y = base.F64_mul(base.F64_add(V, X), c)
	Z = *(*float64)(unsafe.Add(a, uint32(l1)+64))
	aa = base.F64_mul(base.F64_add(W, Z), c)
	ab = base.F64_mul(base.F64_add(X, aa), c)
	ac = base.F64_mul(base.F64_add(Y, ab), c)
	ad = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	af = base.F64_mul(base.F64_add(ad, ae), c)
	ag = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	ah = base.F64_mul(base.F64_add(ae, ag), c)
	ai = base.F64_mul(base.F64_add(af, ah), c)
	aj = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	ak = base.F64_mul(base.F64_add(ag, aj), c)
	al = base.F64_mul(base.F64_add(ah, ak), c)
	am = base.F64_mul(base.F64_add(ai, al), c)
	if d == 0 {
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = ac
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = am
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = Y
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ai
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = V
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = af
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = T
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ad
p:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	if e == av {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = Z
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = aj
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = aa
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = ak
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = ab
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = al
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = ac
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = am
q:
	*(*int32)(unsafe.Add(a, _consts[0])) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137438
	Fn13100(m, l0, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137439
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn13100(m, l0, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
h:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aB
	m.G0 = b + 32
	return
c:
	Fn22909(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	J = float64(0)
	v = base.F64_sub(g, t)
	w = base.F64_sub(h, u)
	x = base.F64_add(base.F64_mul(g, v), base.F64_mul(h, w))
	if base.F64_le(x, J) != 0 {
		o = v
		p = w
		y = J
		goto d
	}
	o = v
	p = w
	y = base.F64_div(base.F64_mul(x, x), base.F64_add(base.F64_mul(g, g), base.F64_mul(h, h)))
	goto d
j:
	f = K
	goto k
l:
	N = float64(0)
	B = base.F64_sub(i, z)
	C = base.F64_sub(j, A)
	D = base.F64_add(base.F64_mul(i, B), base.F64_mul(j, C))
	if base.F64_le(D, N) != 0 {
		q = B
		r = C
		E = N
		goto e
	}
	q = B
	r = C
	E = base.F64_div(base.F64_mul(D, D), base.F64_add(base.F64_mul(i, i), base.F64_mul(j, j)))
	goto e
m:
	k = O
	goto n
f:
	S = R
	goto o
b:
	if base.F64_ge(f, k) != 0 {
		goto r
	}
	Q = k
s:
	R = Q
	goto f
r:
	Q = f
	goto s
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137440
	G = Fn13574(m, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137441
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	Fn13096(m, l0, G)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn13772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var A, B, c, C, h, e, D, E, F, g, G, r, H, a, s, d int32
	var t, u, v, i, j, k, w, x, I, J, f, y, K, L, l, N int32
	var O, P, Q, n, R, o, S, T, U, z, V, W, p, X, Y int32
	var q, Z float64
	A = 0
	B = m.G0
	c = B - 32
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = 205557134786563
	C = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = c + 4
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = C
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = h
	if h == A {
		goto b
	}
	e = Fn3477(m, h)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 47861
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 47862
	E = *(*int32)(unsafe.Add(b, uint32(e)+8))
	F = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if base.B2i32(E < F) == 0 {
		p = 0
		goto c
	}
	q = float64(0)
e:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 47863
	g = Fn3478(m, e)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 47865
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = g
	if g == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, _consts[1]))
	H = *(*int32)(unsafe.Add(b, uint32(g)))
	a = *(*int32)(unsafe.Add(b, uint32(r+H<<3)+16))
	s = -28
	d = -2
	t = -4
	u = -42
	v = -12
	i = -14
	j = -22
	k = -10
	w = -20
	if base.B2i32(uint32(a+-1415) < 6894)&base.B2i32(uint32(a+-1432) < 4294967291)&(base.B2i32(uint32(a+-1462) < uint32(s))&base.B2i32(uint32(a+-1839) < 4294966921))&(base.B2i32(uint32(a+-1843) < uint32(d))&base.B2i32(uint32(a+-2051) < uint32(d)))&(base.B2i32(uint32(a+-2183) < 4294967166)&base.B2i32(uint32(a+-3705) < 4294965776))&(base.B2i32(uint32(a+-3769) < 4294967234)&base.B2i32(uint32(a+-4049) < 4294967018))&(base.B2i32(uint32(a+-4371) < 4294966976)&base.B2i32(uint32(a+-4381) < uint32(t)))&(base.B2i32(uint32(a+-4719) < 4294966960)&base.B2i32(uint32(a+-4865) < 4294967152))&(base.B2i32(uint32(a+-4875) < 4294967288)&base.B2i32(uint32(a+-5019) < 4294967154))&(base.B2i32(uint32(a+-5109) < 4294967208)&base.B2i32(uint32(a+-5607) < 4294966800))&(base.B2i32(uint32(a+-5703) < 4294967202)&base.B2i32(uint32(a+-5711) < uint32(d)))&base.B2i32(uint32(a&-9+-5717) < uint32(d))&(base.B2i32(uint32(a+-5771) < uint32(u))&base.B2i32(uint32(a+-6061) < 4294967090))&(base.B2i32(uint32(a+-6529) < 4294966832)&base.B2i32(uint32(a+-6763) < 4294967064))&(base.B2i32(uint32(a+-6819) < 4294967246)&base.B2i32(uint32(a+-6835) < uint32(v)))&(base.B2i32(uint32(a+-6857) < 4294967278)&base.B2i32(uint32(a+-6873) < uint32(i)))&(base.B2i32(uint32(a+-6901) < uint32(j))&base.B2i32(uint32(a+-6915) < uint32(k)))&(base.B2i32(uint32(a+-6925) < uint32(d))&base.B2i32(uint32(a+-6955) < uint32(s)))&(base.B2i32(uint32(a+-7069) < 4294967226)&base.B2i32(uint32(a+-7073) < uint32(d)))&(base.B2i32(uint32(a+-7191) < 4294967180)&base.B2i32(uint32(a+-7203) < uint32(k)))&(base.B2i32(uint32(a+-7221) < 4294967280)&base.B2i32(uint32(a+-7247) < 4294967272))&(base.B2i32(uint32(a+-7341) < 4294967204)&base.B2i32(uint32(a+-7363) < uint32(w)))&(base.B2i32(uint32(a+-7377) < uint32(v))&base.B2i32(uint32(a+-7391) < uint32(t)))&(base.B2i32(uint32(a+-7431) < 4294967258)&base.B2i32(uint32(a+-7447) < uint32(k)))&(base.B2i32(uint32(a+-7455) < 4294967290)&base.B2i32(uint32(a+-7483) < uint32(j)))&(base.B2i32(uint32(a+-7641) < 4294967140)&base.B2i32(uint32(a+-7707) < uint32(u)))&(base.B2i32(uint32(a+-7717) < uint32(d))&base.B2i32(uint32(a+-7741) < uint32(j)))&(base.B2i32(uint32(a+-7797) < uint32(w))&base.B2i32(uint32(a+-7813) < uint32(i)))&(base.B2i32(uint32(a+-7817) < uint32(d))&base.B2i32(uint32(a+-7833) < uint32(i)))&base.B2i32(uint32(a+-8307) < 4294966824) != 0 {
		f = g
		y = r
		goto f
	}
	x = Fn25607(m)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, _consts[1]))
	f = x
	y = J
f:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 47866
	K = *(*int32)(unsafe.Add(b, uint32(f)))
	L = *(*int32)(unsafe.Add(b, uint32(y+K<<3)+152))
	l = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, l2)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 47867
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l
	O = *(*int32)(unsafe.Add(b, _consts[1]))
	P = *(*int32)(unsafe.Add(b, uint32(f)))
	Q = *(*int32)(unsafe.Add(b, uint32(O+P<<3)+160))
	n = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, f, l1, l2)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if n == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 47868
	o = Fn12062(m, q)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 47870
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = o
	if o == 0 {
		goto b
	}
	T = Fn12190(m, o, n)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = T
c:
	X = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, _consts[0])) = X
	m.G0 = c + 32
	return p
b:
	Fn22909(m)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	p = 0
	goto c
g:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 47871
	z = 0
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = z
	if l == z {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 47862
	Z = *(*float64)(unsafe.Add(b, uint32(l)+16))
	V = *(*int32)(unsafe.Add(b, uint32(e)+8))
	W = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if V < W {
		q = base.F64_add(q, Z)
		goto e
	}
	goto d
	goto d
}
func Fn14016(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, c, q, i, r, e, j, s, t, u, d, v, w int32
	var f, x, y, z, A, g, B, C, D, E, F, h, G, k, H, I int32
	var l, J, K, L, N, O int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 162130
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	c = Fn22911(m, 83125128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162131
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = *(*int32)(unsafe.Add(a, _consts[65]))
	if i&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = i | 1
	Fn13990(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	j = *(*int32)(unsafe.Add(a, _consts[66]))
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162132
	d = Fn14001(m, c, l1, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162133
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162134
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w <= 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((d+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162136
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f != 0 {
		goto e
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
a:
	return
e:
	z = *(*int32)(unsafe.Add(a, _consts[67]))
	A = *(*int32)(unsafe.Add(a, _consts[68]))
	g = Fn2175(m, f, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = base.I32_div_s(l0-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 162137
	h = Fn22911(m, 83126656)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	l = 2048
	J = base.I32_div_s(h-I, l)
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	N = base.I32_div_s(l0-L, l)
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return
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
}
func Fn14386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, k, b, l, n, o, p, f, q, r, s, t, c, u, d, v int32
	var g, w, x, y, h, z, A, B, C, D, E, F, G int32
	var i int64
	var H, I, J, j, K float64
	e = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 247076583636997
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57528
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+184))
	f = m.T0[p].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57529
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57530
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+152))
	c = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l2, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57531
	d = Fn22911(m, 83039216)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57532
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57533
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	if c == 0 {
		goto b
	}
	H = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	I = *(*float64)(unsafe.Add(a, uint32(c)+8))
	J = *(*float64)(unsafe.Add(a, uint32(c)+16))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57534
	j = float64(0.5)
	K = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_sub(K, base.F64_mul(J, j))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_sub(H, base.F64_mul(I, j))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57535
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+192))
	h = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57536
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+148))
	m.T0[D].(func(*base.Module, int32, int32))(m, l2, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 48
	return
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
	return
}
func Fn14609(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, e, r, h, s, t, u, v, w, x, c, y, z int32
	var f, A, i, B, j, C, D, E, F, d, G, H, g, I, k, l int32
	var J, K, L, N int32
	var n int64
	_, _, _ = o, s, G
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 207708913401860
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	e = Fn22911(m, 83155408)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 48362
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 180693569110016
	u = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn14610(m, e, h, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 48363
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	y = Fn1708(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 48364
	f = Fn1953(m, c, 92, 47)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 48366
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto d
	}
	i = Fn1729(m, f, 47)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i < 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 48367
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	C = Fn1706(m, c, j, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 48368
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	G = Fn4163(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 48369
	g = Fn22911(m, 83155408)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 48370
	l = Fn14611(m, e, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 48371
	Fn14610(m, g, k, l)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = L
		m.G0 = b + 48
		return g
	}
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = *(*int32)(unsafe.Add(a, _consts[29]))
	d = F
	goto c
e:
	E = *(*int32)(unsafe.Add(a, _consts[29]))
	d = E
	goto c
}
func Fn14883(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var r, A, c, B, g, C, D, e, h, i, s, t, E, F, G, u int32
	var H, I, j, J, K, k, f, L, l, N, O, a, v, d, w, x int32
	var y, n, o, p, z, P, Q, q, R, S int32
	_ = J
	r = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = r
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 696089644630020
	B = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = c
	*(*int32)(unsafe.Add(b, uint32(c))) = B
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	if g == r {
		goto b
	}
	C = Fn3917(m, g, l1)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = 162072
	if l1 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if h != 0 {
		goto e
	}
	j = 0
f:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 162078
	if e == 0 {
		goto b
	}
	J = Fn3462(m, e, l1, j)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 162080
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = k
	if k == 0 {
		goto b
	}
	f = Fn3383(m, k, l1)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 162081
	if f == l {
		q = l
		goto c
	}
	N = *(*int32)(unsafe.Add(b, _consts[1]))
	O = *(*int32)(unsafe.Add(b, uint32(f)))
	a = *(*int32)(unsafe.Add(b, uint32(N+O<<3)+16))
	v = -28
	d = -2
	w = -4
	x = -42
	y = -12
	n = -14
	o = -22
	p = -10
	z = -20
	if base.B2i32(uint32(a+-1415) < 6894)&base.B2i32(uint32(a+-1432) < 4294967291)&(base.B2i32(uint32(a+-1462) < uint32(v))&base.B2i32(uint32(a+-1839) < 4294966921))&(base.B2i32(uint32(a+-1843) < uint32(d))&base.B2i32(uint32(a+-2051) < uint32(d)))&(base.B2i32(uint32(a+-2183) < 4294967166)&base.B2i32(uint32(a+-3705) < 4294965776))&(base.B2i32(uint32(a+-3769) < 4294967234)&base.B2i32(uint32(a+-4049) < 4294967018))&(base.B2i32(uint32(a+-4371) < 4294966976)&base.B2i32(uint32(a+-4381) < uint32(w)))&(base.B2i32(uint32(a+-4719) < 4294966960)&base.B2i32(uint32(a+-4865) < 4294967152))&(base.B2i32(uint32(a+-4875) < 4294967288)&base.B2i32(uint32(a+-5019) < 4294967154))&(base.B2i32(uint32(a+-5109) < 4294967208)&base.B2i32(uint32(a+-5607) < 4294966800))&(base.B2i32(uint32(a+-5703) < 4294967202)&base.B2i32(uint32(a+-5711) < uint32(d)))&base.B2i32(uint32(a&-9+-5717) < uint32(d))&(base.B2i32(uint32(a+-5771) < uint32(x))&base.B2i32(uint32(a+-6061) < 4294967090))&(base.B2i32(uint32(a+-6529) < 4294966832)&base.B2i32(uint32(a+-6763) < 4294967064))&(base.B2i32(uint32(a+-6819) < 4294967246)&base.B2i32(uint32(a+-6835) < uint32(y)))&(base.B2i32(uint32(a+-6857) < 4294967278)&base.B2i32(uint32(a+-6873) < uint32(n)))&(base.B2i32(uint32(a+-6901) < uint32(o))&base.B2i32(uint32(a+-6915) < uint32(p)))&(base.B2i32(uint32(a+-6925) < uint32(d))&base.B2i32(uint32(a+-6955) < uint32(v)))&(base.B2i32(uint32(a+-7069) < 4294967226)&base.B2i32(uint32(a+-7073) < uint32(d)))&(base.B2i32(uint32(a+-7191) < 4294967180)&base.B2i32(uint32(a+-7203) < uint32(p)))&(base.B2i32(uint32(a+-7221) < 4294967280)&base.B2i32(uint32(a+-7247) < 4294967272))&(base.B2i32(uint32(a+-7341) < 4294967204)&base.B2i32(uint32(a+-7363) < uint32(z)))&(base.B2i32(uint32(a+-7377) < uint32(y))&base.B2i32(uint32(a+-7391) < uint32(w)))&(base.B2i32(uint32(a+-7431) < 4294967258)&base.B2i32(uint32(a+-7447) < uint32(p)))&(base.B2i32(uint32(a+-7455) < 4294967290)&base.B2i32(uint32(a+-7483) < uint32(o)))&(base.B2i32(uint32(a+-7641) < 4294967140)&base.B2i32(uint32(a+-7707) < uint32(x)))&(base.B2i32(uint32(a+-7717) < uint32(d))&base.B2i32(uint32(a+-7741) < uint32(o)))&(base.B2i32(uint32(a+-7797) < uint32(z))&base.B2i32(uint32(a+-7813) < uint32(n)))&(base.B2i32(uint32(a+-7817) < uint32(d))&base.B2i32(uint32(a+-7833) < uint32(n)))&base.B2i32(uint32(a+-8307) < 4294966824) != 0 {
		q = f
		goto c
	}
	P = Fn25607(m)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = P
c:
	R = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, _consts[0])) = R
	m.G0 = c + 32
	return q
b:
	Fn22909(m)
	b = m.M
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
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 162073
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 162074
	s = *(*int32)(unsafe.Add(b, uint32(i)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = s
	t = Fn12457(m, s, h)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = t
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 162075
	F = int32(*(*uint8)(unsafe.Add(b, _consts[69])))
	if F&1 != 0 {
		goto g
	}
	Fn18259(m)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 162076
	u = *(*int32)(unsafe.Add(b, _consts[70]))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = u
	H = Fn14877(m, l0, t, u)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = H
	goto f
}
func Fn15458(m *base.Module) {
	a := m.M
	var p, q, b, r, i, s, d, t, e, u, j, v, w, k, l, x int32
	var y, z, n, f, A, c, B, o, C, D, E, F, g, G, H, I int32
	var J, K int32
	var h int64
	_, _ = p, J
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 112893215375366
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	i = *(*int32)(unsafe.Add(a, _consts[71]))
	if i&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = i | 1
	Fn15458(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26286
	d = Fn5114(m, 37)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26287
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn5127(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26288
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn5133(m, d, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26289
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	w = *(*int32)(unsafe.Add(a, _consts[72]))
	k = -1
	l = Fn5102(m, w, 0, j, 1, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26290
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	y = *(*int32)(unsafe.Add(a, _consts[73]))
	z = *(*int32)(unsafe.Add(a, _consts[74]))
	n = 0
	f = Fn5117(m, y, z, 1, 2, n, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26291
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	c = Fn5126(m, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26292
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	o = Fn5133(m, f, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26293
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	Fn5103(m, d, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 26294
	Fn5103(m, f, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	F = *(*int32)(unsafe.Add(a, _consts[75]))
	g = Fn5116(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26296
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn5103(m, c, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26297
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn5103(m, g, e)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = 0
		*(*int32)(unsafe.Add(a, _consts[76])) = l
		K = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = K
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn15720(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, j, b, k, e, l, n, o, p, c, q, r, s, t, u, v int32
	var h, w, x, y, d, z, A, B, C, D, E, i, F, G, f, H int32
	var I, J int32
	_, _, _ = s, u, B
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 682362929152002
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l0 == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158876
	e = Fn21045(m, l0, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	switch e + -92 {
	case 0:
		goto d
	case 1:
		goto b
	case 2:
		goto e
	default:
	}
	if e != 36 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158888
	Fn21047(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158889
	d = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158890
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158891
	B = Fn1586(m, d, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158892
	D = Fn1573(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = D
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return i
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158885
	f = Fn22911(m, 82587408)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158886
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1610(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158887
	Fn22925(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158877
	Fn21047(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158878
	o = Fn21045(m, l0, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158879
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158880
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158881
	s = Fn1586(m, c, 92)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158882
	u = Fn1586(m, c, o)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158883
	h = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158884
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn21047(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		i = h
		goto f
	}
a:
	return 0
}
func Fn15887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, p, b, q, h, r, e, s, t, i, u, v, j, w, x, y int32
	var c, z, A, B, C, k, D, l, E, F, G, f, d, H, n, I int32
	var J, K, L, N, g, O, P, Q, R, S, T int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 160336
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	h = Fn12900(m, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160337
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	e = Fn12484(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160339
	t = 0
	i = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if e == t {
		goto b
	}
	u = Fn12499(m, e, h, i, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160340
	if l1 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160341
	c = Fn3652(m, l1, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160344
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-1) < 2 {
		l = c
		goto d
	}
	k = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	l = k
d:
	E = *(*int32)(unsafe.Add(a, _consts[78]))
	F = Fn1714(m, l, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(base.B2i32(F == f))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160345
	d = Fn3652(m, l1, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160346
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	n = 0
	if d == n {
		g = n
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if uint32(K+-1) < 2 {
		g = d
		goto c
	}
	L = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
c:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	R = base.I32_div_s(l0-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return
a:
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
}
func Fn16069(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, b, l, d, n, o, p, q, c, r, s, t, u, v, w int32
	var x, y, z, e, A, B, C, D, g, E, f, F, G, h, H, I int32
	var J, K, L, N, O, P, Q, R, S int32
	var i int64
	_, _ = j, I
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 525880090689540
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	d = Fn16034(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122443
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+224))
	c = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 122444
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122445
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+108))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122446
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+104))
	e = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122448
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if uint32(D+-4977) < 2 {
		f = e
		goto e
	}
	g = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	f = g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122449
	F = Fn5576(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122450
	h = Fn5542(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122452
	if l2 == 0 {
		goto b
	}
	I = Fn3482(m, l2, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 122453
	Fn16069(m, l0, f, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 122445
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+108))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto d
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return
a:
	return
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
func Fn16212(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, b, i, u, f, v, w, j, g, k, x, c, y, z, A int32
	var l, B, C, d, n, o, D, e, E, F, G, H, p, I, h, J int32
	var K, L, N, O, P, q, Q int32
	var r int64
	_, _ = v, N
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 780481457029124
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if l1 == s {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if u == 0 {
		q = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181722
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	v = Fn3413(m, f, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181723
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	k = Fn22911(m, 83230840)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181725
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if g == 0 {
		goto b
	}
	c = Fn4161(m, g, j, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181726
	if c != 0 {
		goto e
	}
	d = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181727
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	o = Fn22911(m, 83231096)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181729
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if d == 0 {
		goto b
	}
	e = Fn4161(m, d, n, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181732
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if uint32(H+-862) < 26 {
		h = e
		goto f
	}
	p = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	h = p
f:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+184))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, h, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	q = P
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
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
a:
	return
e:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if base.B2i32(uint32(l+-809) < 3091)&base.B2i32(uint32(l+-3896) < 4294964241) != 0 {
		d = c
		goto c
	}
	B = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
	goto c
}
func Fn16273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, e, f, t, u, d, g, v, w, l, c, x, h int32
	var y, i, z, A, B, C, j, D, n, o, E, p, F, G, k, H int32
	var I int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 769812758265859
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == q {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179242
	l = e
f:
	c = Fn5906(m, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 179243
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179244
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	h = Fn18269(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179245
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179247
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	A = *(*int32)(unsafe.Add(a, _consts[79]))
	if base.B2i32(z == A) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179248
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	B = Fn9658(m, c, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	k = B
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return k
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179237
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	t = Fn12311(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179238
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179240
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto a
	}
	v = Fn12311(m, g)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		k = v
		goto d
	}
b:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179242
	if d == 0 {
		goto a
	}
	l = d
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179250
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	D = 0
	n = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if j == D {
		goto a
	}
	o = Fn17713(m, j, n, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179252
	if c == p {
		goto a
	}
	F = Fn9658(m, c, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	k = F
	goto d
}
func Fn16329(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, i, q, r, c, s, t, u, v, w, x, y, z int32
	var A, B, C, d, D, E, F, G, j, H, e, f, k, I, J, K int32
	var L, h, N, l, O, P, Q, g, R, S int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 22278
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	i = *(*int32)(unsafe.Add(a, _consts[81]))
	if i&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = i | 1
	Fn16340(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22279
	r = *(*int32)(unsafe.Add(a, _consts[82]))
	c = Fn16330(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22280
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22281
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+112))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		g = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22282
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+100))
	d = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22284
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if 4294967293 < uint32(G+-2195) {
		e = d
		goto e
	}
	j = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	e = j
e:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22285
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22286
	k = 0
	I = Fn1733(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		g = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22287
	K = Fn1725(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		g = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22288
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	h = Fn16341(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22289
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	l = Fn16341(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22291
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if h == 0 {
		goto b
	}
	P = Fn2640(m, h, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return g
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
func Fn16454(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, s, b, t, e, f, l, u, g, v, c, w, h, x, d, y int32
	var n, z, i, A, j, B, o, p, q, C, r, D, E, F int32
	var G, H float64
	k = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 630909220945924
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == k {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 146896
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	l = Fn16446(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146898
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if f == 0 {
		goto b
	}
	g = Fn16999(m, f, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146899
	c = Fn16453(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146900
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	h = Fn17338(m, g, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146901
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	d = Fn16446(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146902
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146903
	n = Fn17030(m, d, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146904
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	i = Fn22911(m, 83271280)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146905
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = Fn15554(m, n, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146906
	if c == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146908
	G = *(*float64)(unsafe.Add(a, uint32(c)+16))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if j == p {
		goto b
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)+32))
	q = Fn15501(m, j, base.F64_add(base.F64_add(H, float64(20)), G))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146910
	if h == r {
		goto b
	}
	Fn15506(m, h, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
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
}
func Fn16633(m *base.Module) int32 {
	a := m.M
	var i, j, b, k, f, l, n, o, g, p, q, r, c, s, t, u int32
	var v, w, x, y, d, e, z, A, B, C, h, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 59545
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = *(*int32)(unsafe.Add(a, _consts[83]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = f | 1
	Fn16632(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59546
	n = Fn25522(m, 83249112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = Fn1569(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59547
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	q = Fn25510(m, 83183456)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn22907(m, q, 4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59548
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	t = Fn15630(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59549
	e = Fn22911(m, 83202184)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59550
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	A = *(*int32)(unsafe.Add(a, _consts[84]))
	B = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn15624(m, e, 0, A, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59551
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	G = Fn15626(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59552
	N = Fn15631(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	S = base.I32_div_s(c-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59553
	T = Fn15228(m, g, c)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = V
		m.G0 = b + 32
		return T
	}
a:
	return 0
}
func Fn16834(m *base.Module) int32 {
	a := m.M
	var l, n, b, o, d, p, e, q, r, s, c, t, f, u, v, w int32
	var i, x, y, z, g, A, B, C, D, E, F, h, G, H, I, J int32
	var j, K, L, N, O, P, Q int32
	var k int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 255958576005124
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	d = Fn22911(m, 83202440)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59596
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = Fn22911(m, 83201928)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59597
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	r = Fn25510(m, 83183456)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = Fn22907(m, r, 3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59598
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = Fn22911(m, 83202184)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59599
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	v = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn15622(m, f, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(i)
	g = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59600
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	A = Fn15629(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59601
	h = Fn22911(m, 83202184)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59602
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	H = *(*int32)(unsafe.Add(a, _consts[87]))
	I = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn15624(m, h, 1, H, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	N = base.I32_div_s(c-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59603
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn15239(m, e, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59604
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn15628(m, d, e)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn16890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, q, r, s int32
	var t, u, v, w, x, y, z, A, e, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R int32
	_, _, _, _, _, _, _, _ = f, l, t, v, y, D, F, L
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 61724
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61725
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61726
	k = *(*int32)(unsafe.Add(a, _consts[89]))
	l = Fn1723(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61727
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61728
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	o = *(*int32)(unsafe.Add(a, _consts[90]))
	d = Fn15667(m, l2, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61729
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = Fn1708(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61730
	s = *(*int32)(unsafe.Add(a, _consts[91]))
	t = Fn1723(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61731
	v = Fn1723(m, c, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61732
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	x = *(*int32)(unsafe.Add(a, _consts[92]))
	y = Fn1723(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61733
	A = *(*int32)(unsafe.Add(a, _consts[93]))
	e = Fn15667(m, l2, A, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61734
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	C = *(*int32)(unsafe.Add(a, _consts[94]))
	D = Fn1723(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61735
	F = Fn1723(m, c, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61736
	H = *(*int32)(unsafe.Add(a, _consts[95]))
	I = Fn15667(m, l2, H, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 61737
	K = *(*int32)(unsafe.Add(a, _consts[96]))
	L = Fn1723(m, c, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 61738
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
c:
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
func Fn16896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 float64, l9 int32, l10 int32) {
	a := m.M
	var k, l, n, o, b, p, c, q, i, r, s, t, u, v, f, w int32
	var x, y, z, d, A, B, C, D, E, F, g, G, H, I, J, e int32
	var K, j, L, N, O, P, Q, h, R, S, T, U, V int32
	k = l7
	l = l9
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104494
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	c = Fn4163(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104495
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = 0
	if c == i {
		f = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if t&-2 == 528 {
		f = c
		goto b
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
b:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = base.I32_div_s(l0-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104496
	d = Fn4163(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104497
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		g = n
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if 4294967293 < uint32(D+-5099) {
		g = d
		goto c
	}
	E = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
c:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(l0-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104498
	e = Fn4163(m, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104499
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = 0
	if e == j {
		h = j
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+16))
	if 4294967293 < uint32(O+-5099) {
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
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	U = base.I32_div_s(l0-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l10
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
	return
a:
	return
}
func Fn17033(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, f, o, g, p, q, r, s, t, u, v, e int32
	var w, x, y, z, A, B, h, C, D, d, E, i, F, G, H, j int32
	var I, J, K, L, N, O, P, Q, R, S int32
	var T float64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148493
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = Fn17008(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148495
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	g = Fn16958(m, f, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148496
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	T = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148497
	q = Fn17010(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148498
	s = Fn17028(m, l0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148500
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	w = Fn17010(m, l0, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148501
	y = Fn17027(m, l0, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148503
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	C = Fn25510(m, 83196568)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = Fn22907(m, C, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = base.I32_div_s(d-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(i)
	j = (d + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148505
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if e == i {
		goto b
	}
	I = Fn15501(m, e, T)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	O = base.I32_div_s(d-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148506
	P = Fn15556(m, d)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = R
		m.G0 = b + 32
		return P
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148499
	u = Fn17027(m, l0, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148502
	A = Fn17028(m, l0, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = A
	goto f
}
func Fn17036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, l, b, n, o, g, p, q, h, r, s, t, u, v, w, x int32
	var d, y, c, z, e, A, B, C, f, D, E, i, F, G, H, I int32
	var J, K int32
	var j, L int64
	var N float64
	k = 0
	j = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 641423300886533
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l1 == k {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	h = 2048
	r = base.I32_div_s(l0-q, h)
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 4621819117588971520
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = base.I32_div_s(l0-t, h)
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149346
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+144))
	d = m.T0[x].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149347
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn22911(m, 83262824)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149348
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	N = Fn17037(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149351
	if e == 0 {
		goto b
	}
	B = Fn15495(m, e, N)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(d)+16))
	f = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	i = 2048
	F = base.I32_div_s(c-E, i)
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = base.I32_div_s(l0-H, i)
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 48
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
}
func Fn17057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var k, l, b, n, o, g, p, q, h, r, s, t, u, v, w, x int32
	var d, y, c, z, e, A, B, C, f, D, E, i, F, G, H, I int32
	var J, K int32
	var j, L int64
	var N float64
	k = 0
	j = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 639726788804613
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l1 == k {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	h = 2048
	r = base.I32_div_s(l0-q, h)
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = base.I32_div_s(l0-t, h)
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148951
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+144))
	d = m.T0[x].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148952
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn22911(m, 83262824)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148953
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148954
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	N = Fn17058(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148956
	if e == 0 {
		goto b
	}
	B = Fn15495(m, e, N)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(d)+16))
	f = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	i = 2048
	F = base.I32_div_s(c-E, i)
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = base.I32_div_s(l0-H, i)
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 48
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
}
func Fn17077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var k, l, b, n, o, g, p, q, h, r, s, t, u, v, w, x int32
	var d, y, c, z, e, A, B, C, f, D, E, i, F, G, H, I int32
	var J, K int32
	var j, L int64
	var N float64
	k = 0
	j = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 640770465857541
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l1 == k {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	h = 2048
	r = base.I32_div_s(l0-q, h)
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = base.I32_div_s(l0-t, h)
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149194
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+144))
	d = m.T0[x].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149195
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn22911(m, 83262824)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149196
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149197
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	N = Fn17078(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149199
	if e == 0 {
		goto b
	}
	B = Fn15495(m, e, N)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(d)+16))
	f = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	i = 2048
	F = base.I32_div_s(c-E, i)
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = base.I32_div_s(l0-H, i)
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 48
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
}
func Fn17109(m *base.Module, l0 int32) {
	a := m.M
	var r, s, b, t, u, v, w, x, j, d, y, k, e, f, z, l int32
	var g, A, B, n, C, D, o, h, E, p, i, F, q, G, H, c int32
	var I, J, K int32
	var L float64
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 148613
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = Fn16927(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148614
	w = Fn17107(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148615
	j = 148624
	d = Fn17110(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148617
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = Fn16975(m, e, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148618
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	g = Fn17111(m, d, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148619
	L = Fn17108(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148621
	if g == 0 {
		goto b
	}
	n = Fn15501(m, g, L)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148623
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if f == 0 {
		goto b
	}
	Fn15496(m, f, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = j
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn17114(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148625
	o = 148630
	h = Fn17112(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h == 0 {
		c = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148626
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	i = Fn16975(m, h, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148627
	q = Fn17113(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148629
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if i == 0 {
		goto b
	}
	Fn15496(m, i, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = o
	goto c
}
func Fn17139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var k, l, b, n, o, g, p, q, h, r, s, t, u, v, w, x int32
	var d, y, c, z, e, A, B, C, f, D, E, i, F, G, H, I int32
	var J, K int32
	var j, L int64
	var N float64
	k = 0
	j = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 639172738023429
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l1 == k {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	h = 2048
	r = base.I32_div_s(l0-q, h)
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = base.I32_div_s(l0-t, h)
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148822
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+144))
	d = m.T0[x].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148823
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn22911(m, 83262824)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148824
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	N = Fn17140(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148827
	if e == 0 {
		goto b
	}
	B = Fn15495(m, e, N)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(d)+16))
	f = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	i = 2048
	F = base.I32_div_s(c-E, i)
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = base.I32_div_s(l0-H, i)
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 48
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
}
func Fn17161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var k, l, b, n, o, g, p, q, h, r, s, t, u, v, w, x int32
	var d, y, c, z, e, A, B, C, f, D, E, i, F, G, H, I int32
	var J, K int32
	var j, L int64
	var N float64
	k = 0
	j = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 640220710043653
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l1 == k {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	h = 2048
	r = base.I32_div_s(l0-q, h)
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = base.I32_div_s(l0-t, h)
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149066
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+144))
	d = m.T0[x].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149067
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn22911(m, 83262824)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149068
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149069
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	N = Fn17162(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149071
	if e == 0 {
		goto b
	}
	B = Fn15495(m, e, N)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(d)+16))
	f = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	i = 2048
	F = base.I32_div_s(c-E, i)
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = base.I32_div_s(l0-H, i)
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 48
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
}
func Fn17274(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, c, u, v, g, d, w, x, y, e, z, l, A int32
	var n, B, h, C, D, E, o, p, q, F, i, G, H, I, J, K int32
	var f, L, N, j, O, P, Q, k, R, S int32
	_, _ = r, H
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 150838
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	c = Fn22911(m, 82646704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150839
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn3419(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150841
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	d = Fn3477(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150842
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150843
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(x < y) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150844
	e = Fn3478(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150847
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	n = A << 3
	B = *(*int32)(unsafe.Add(a, uint32(l+n)+16))
	if 4294967247 < uint32(B+-6457) {
		o = e
		p = l
		q = n
		goto f
	}
	h = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	o = h
	p = E
	q = D << 3
f:
	F = *(*int32)(unsafe.Add(a, uint32(p+q)+128))
	i = m.T0[F].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150849
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if c == 0 {
		goto b
	}
	H = Fn3413(m, c, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150843
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J < K {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150851
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == f {
		goto b
	}
	L = Fn3474(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		k = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150852
	j = Fn15559(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if j == 0 {
		k = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150854
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	P = Fn15545(m, j, float64(-2))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = P
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return k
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
func Fn17275(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, c, u, v, g, d, w, x, y, e, z, l, A int32
	var n, B, h, C, D, E, o, p, q, F, i, G, H, I, J, K int32
	var f, L, N, j, O, P, Q, k, R, S int32
	_, _ = r, H
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 150855
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	c = Fn22911(m, 82646704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150856
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn3419(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150858
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	d = Fn3477(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150859
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150860
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(x < y) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150861
	e = Fn3478(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150864
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	n = A << 3
	B = *(*int32)(unsafe.Add(a, uint32(l+n)+16))
	if 4294967247 < uint32(B+-6457) {
		o = e
		p = l
		q = n
		goto f
	}
	h = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	o = h
	p = E
	q = D << 3
f:
	F = *(*int32)(unsafe.Add(a, uint32(p+q)+136))
	i = m.T0[F].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150866
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if c == 0 {
		goto b
	}
	H = Fn3413(m, c, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150860
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J < K {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150868
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == f {
		goto b
	}
	L = Fn3474(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		k = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150869
	j = Fn15557(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if j == 0 {
		k = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150871
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	P = Fn15527(m, j, float64(2))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = P
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return k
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
func Fn17281(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, e, o, p, g, c, q, h, r, s, t, u, v int32
	var w, x, y, f, z, A, B, d, i, C, j, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S int32
	_, _, _ = k, E, G
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 150963
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	e = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150964
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn1584(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150966
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	c = Fn12495(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150967
	if c == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150968
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+108))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150969
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+104))
	f = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150970
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if base.B2i32(uint32(d+-1) < 7076)&base.B2i32(uint32(d+-841) < 4294966458)&(base.B2i32(uint32(d+-964) < 4294967179)&base.B2i32(uint32(d+-3637) < 4294964629))&base.B2i32(uint32(d+-3983) < 4294966952)&(base.B2i32(uint32(d+-6483) < 4294964798)&base.B2i32(uint32(d+-7075) < 4294966706)) != 0 {
		j = f
		goto f
	}
	i = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	j = i
f:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D < 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150971
	E = Fn1586(m, e, 32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150972
	G = Fn1849(m, e, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150968
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+108))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150973
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	P = Fn1573(m, e)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = R
		m.G0 = b + 32
		return P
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
func Fn17383(m *base.Module, l0 int32) {
	a := m.M
	var k, s, b, t, l, d, e, u, f, v, w, g, x, h, y, z int32
	var n, c, i, A, B, o, j, C, p, D, E, F, G int32
	var H, I, q, J, K, r float64
	k = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 643459115384835
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149819
	e = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	H = Fn15477(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 149820
	f = Fn17384(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149822
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	I = Fn15477(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	q = base.F64_sub(H, I)
	if base.F64_gt(q, float64(0)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149824
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	Fn17117(m, g, q)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149825
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149826
	y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	z = *(*int32)(unsafe.Add(a, _consts[97]))
	if y == z {
		goto d
	}
	n = 12
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = Fn17385(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149828
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	J = Fn15477(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149829
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if c == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149830
	j = Fn17030(m, c, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149832
	if j == p {
		goto b
	}
	K = Fn15477(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = base.F64_sub(J, K)
	if base.F64_gt(r, float64(0)) == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149833
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn17118(m, c, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return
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
	return
d:
	n = 16
	goto e
}
func Fn17880(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, b, o, c, d, p, q, r, f, s, t, u, g, e, v int32
	var w, x, y, z, h, A, i, B, C, D, E, F, G int32
	var j int64
	var H, I, J, K, k, L float64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 761390327398404
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if l2 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177276
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l0 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 177277
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177278
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+184))
	f = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177279
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	H = Fn17503(m, l0, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177280
	I = Fn17505(m, l0, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177281
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if c == g {
		goto b
	}
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177282
	K = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	e = Fn22911(m, 83039216)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177284
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	k = float64(0.5)
	L = Fn17506(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_add(base.F64_mul(base.F64_sub(K, I), k), L)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_mul(base.F64_sub(J, H), k)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177285
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+192))
	h = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l1, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177287
	if d == i {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+148))
	m.T0[D].(func(*base.Module, int32, int32))(m, d, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return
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
	return
}
func Fn18274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, f, c, q, r, s, t, e, u, g, v, h, i int32
	var w, x, y, d, z, A, B, j, k, l, C, D, E, F, G, H int32
	var I, J, K, L int32
	_ = A
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 200300094816258
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	f = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = Fn17681(m, l0, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 46638
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+100))
	e = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 46639
	g = Fn12395(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 46640
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if l1 == 0 {
		goto b
	}
	h = 46641
	i = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+192))
	d = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 46644
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	j = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 199947907497986
	l = Fn18267(m, l0, k, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 46646
	if d == D {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+192))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, l)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = K
		m.G0 = b + 48
		return I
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 46642
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if l1 == 0 {
		goto b
	}
	h = 46643
	i = e
	goto d
}
func Fn18467(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, c, K int32
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, _consts[101]))
	if l0 == g {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	if l0 == h {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[105]))
	if l0 == i {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[106]))
	if l0 == j {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, _consts[107]))
	if l0 == k {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, _consts[108]))
	if l0 == l {
		goto h
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[109]))
	if l0 != o {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132825
	p = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if p&1 != 0 {
		goto i
	}
	Fn10057(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
i:
	r = *(*int32)(unsafe.Add(a, _consts[110]))
	c = r
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 16
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132831
	H = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if H&1 != 0 {
		goto j
	}
	Fn10057(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
j:
	J = *(*int32)(unsafe.Add(a, _consts[103]))
	c = J
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132830
	E = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if E&1 != 0 {
		goto k
	}
	Fn10057(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
k:
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	c = G
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132829
	B = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if B&1 != 0 {
		goto l
	}
	Fn10057(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
l:
	D = *(*int32)(unsafe.Add(a, _consts[112]))
	c = D
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132828
	y = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if y&1 != 0 {
		goto m
	}
	Fn10057(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
m:
	A = *(*int32)(unsafe.Add(a, _consts[113]))
	c = A
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132827
	v = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if v&1 != 0 {
		goto n
	}
	Fn10057(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
n:
	x = *(*int32)(unsafe.Add(a, _consts[114]))
	c = x
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132826
	s = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if s&1 != 0 {
		goto o
	}
	Fn10057(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
o:
	u = *(*int32)(unsafe.Add(a, _consts[115]))
	c = u
	goto a
b:
	return 0
}
func Fn18494(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, u, b, v, e, w, x, y, j, z, A, B, C, f, D, E int32
	var F, k, G, l, d, H, n, I, o, J, p, h, K, L, N, O int32
	var P, q, c, Q, g, r, s, t float64
	i = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 193893
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l1 == i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193894
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+184))
	j = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193896
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+152))
	f = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = E + F<<3
	G = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if G&-2 != 4858 {
		goto c
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193897
	if f == l {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_gt(P, float64(0)) == 0 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(f)+16))
	if base.F64_gt(q, float64(0)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193898
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193899
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H <= 0 {
		goto e
	}
	n = (d + 19) & -8
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193901
	I = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if I&-2 == 4858 {
		p = l1
		goto g
	}
	o = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if o == 0 {
		goto a
	}
	p = o
g:
	h = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193902
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(h)+16))
	g = base.F64_add(q, Q)
	if base.F64_ne(c, c) != 0 {
		s = c
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto d
	}
	t = g
h:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 193903
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K <= 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(n))) = t
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return
e:
	Fn22930(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	t = s
	goto h
d:
	if base.F64_ge(c, g) != 0 {
		goto i
	}
	r = g
j:
	s = r
	goto f
i:
	r = c
	goto j
}
func Fn18652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, s, t, u, v, e, w, f, c, x, d int32
	var y, z, A, k, B, l, C, D, E, F, G, H, I, J, K, L int32
	var N int32
	var g, h, O, P, i, j float64
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	g = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	h = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if l1 == n {
		i = g
		j = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if base.B2i32(uint32(s+-3847) < 2) == 0 {
		i = g
		j = h
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185972
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if base.B2i32(uint32(v+-3847) < 2) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185973
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	f = l1
e:
	O = *(*float64)(unsafe.Add(a, uint32(f)+16))
	P = *(*float64)(unsafe.Add(a, uint32(f)+8))
	i = base.F64_add(g, O)
	j = base.F64_add(h, P)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185974
	c = Fn22911(m, 83323040)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185977
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+192))
	k = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185978
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 798464485097472
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = j
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	K = base.I32_div_s(c-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 48
	return c
c:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185973
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto c
	}
	f = e
	goto e
a:
	return 0
}
func Fn19041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, d, y, e, z, A, B, f, C, D, i, E, F int32
	var o, g, G, p, H, I, J, K, L, N, j, O, P, Q, R int32
	var q int64
	var c, S, h, r, s, k, t, l, n, T, u float64
	_ = v
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 739275540791300
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	d = Fn19042(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172128
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+152))
	f = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172129
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172130
	if d == 0 {
		goto b
	}
	S = *(*float64)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	h = base.F64_add(S, base.F64_convert_i32_s(D<<1))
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
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	k = h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172131
	i = Fn19039(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172133
	F = 0
	o = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if i == F {
		goto b
	}
	g = Fn17681(m, i, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172135
	if g == p {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+132))
	t = m.T0[J].(func(*base.Module, int32) float64)(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(f)+16))
	if base.F64_ne(l, float64(0)) != 0 {
		n = l
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if L == 0 {
		n = l
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = base.F64_convert_i32_s(N)
e:
	T = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 172136
	j = Fn22911(m, 83101624)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172137
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if base.F64_lt(k, t) != 0 {
		goto g
	}
	u = k
h:
	Fn13485(m, j, u, base.F64_add(n, T))
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 32
		return j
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
d:
	k = s
	goto f
c:
	if base.F64_ge(c, h) != 0 {
		goto i
	}
	r = h
j:
	s = r
	goto d
i:
	r = c
	goto j
g:
	u = t
	goto h
}
func Fn19494(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, q, b, l, d, e, f, g, h, i, r, s, t, n, j, u int32
	var c, v, w, x, y, k, z, A, B, C, o, D, E, F, G int32
	_, _ = x, B
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 12657
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l1 == p {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		n = l
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12658
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12659
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12660
	g = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12661
	h = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12663
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	r = Fn3917(m, i, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = t
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 12664
	j = Fn22911(m, 83355544)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12665
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12666
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12667
	x = Fn1586(m, c, 39)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12668
	k = Fn1572(m, c, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12670
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[117]))
	B = Fn1572(m, k, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12671
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn1573(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12672
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn19355(m, j, o, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12673
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, j)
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
}
func Fn19685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, b, y, f, z, A, g, d, B, o, h, C, D, c, E int32
	var p, q, e, i, j, k, F, G, r, s, H, t, I, J, K, L int32
	var N, u, v, l, O, P, Q int32
	var n int64
	w = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 49722836385798
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	f = Fn19682(m, l0, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		l = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11579
	A = 0
	g = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == A {
		goto b
	}
	d = Fn5063(m, g, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11580
	if d == o {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11581
	C = Fn25510(m, 83347544)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = Fn22907(m, C, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h < 1 {
		l = c
		goto c
	}
	p = 15
	q = -4
	e = 0
	i = (c + p) & q
	j = (d + p) & q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11582
	k = Fn22911(m, 83347544)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11583
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G <= e {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11584
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11585
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	Fn19194(m, k, r, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11586
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I <= e {
		goto d
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	N = base.I32_div_s(c-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	u = 4
	v = e + 1
	if h != v {
		e = v
		i = i + u
		j = j + u
		goto e
	}
	l = c
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 48
	return l
d:
	Fn22930(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	return 0
}
func Fn20017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, l, b, n, o, p, q, r, c, s, t, u, v, i, w, j int32
	var k, x, y, e, d, z, f, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, g, O, P, Q int32
	_ = L
	h = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13988
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l4 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13989
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+100))
	c = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l4, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13992
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-1777) {
		j = c
		goto c
	}
	i = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
c:
	k = Fn19924(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13994
	y = 0
	e = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == y {
		goto b
	}
	d = Fn12281(m, e, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13997
	f = Fn22911(m, 83355544)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13998
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	B = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn19355(m, f, B, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13999
	Fn22925(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13995
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+128))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13996
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	g = Fn22911(m, 83387520)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	P = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = base.B2i32(J != P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 48
	return g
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
func Fn20024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, l, b, n, o, p, q, r, c, s, t, u, v, i, w, j int32
	var k, x, y, e, d, z, f, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, g, O, P, Q int32
	_ = L
	h = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14004
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l4 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14005
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+100))
	c = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l4, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14008
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-1777) {
		j = c
		goto c
	}
	i = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
c:
	k = Fn19924(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14010
	y = 0
	e = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == y {
		goto b
	}
	d = Fn12281(m, e, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14013
	f = Fn22911(m, 83355544)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14014
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	B = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn19355(m, f, B, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14015
	Fn22925(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14011
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+128))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14012
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	g = Fn22911(m, 83387520)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	P = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = base.B2i32(J == P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 48
	return g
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
func Fn20120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, c, r, s, t, u, v, w, g, x int32
	var y, z, d, A, B, C, D, h, E, i, F, G, j, H, I, J int32
	var K, L, k, N, O, e, P, Q, R int32
	f = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14442
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l4 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14443
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+224))
	c = m.T0[q].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14444
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14445
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+108))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		k = 1
		goto c
	}
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14446
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+104))
	d = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14449
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if 4294967293 < uint32(D+-1777) {
		i = d
		goto e
	}
	h = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	i = h
e:
	F = Fn20092(m, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14445
	j = F + g
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+108))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		g = j
		goto d
	}
	k = base.B2i32(j != 1)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14450
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	e = Fn22911(m, 83387520)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 48
	return e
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
func Fn20134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, c, r, s, t, u, v, w, x, g int32
	var y, z, A, d, B, C, D, E, h, F, i, G, H, j, I, J int32
	var K, L, N, k, O, P, e, Q, R, S int32
	f = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14469
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l4 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14470
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+224))
	c = m.T0[q].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14471
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14472
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+108))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		k = s
		goto c
	}
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14473
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	d = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14476
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if 4294967293 < uint32(E+-1777) {
		i = d
		goto e
	}
	h = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	i = h
e:
	G = Fn20092(m, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14472
	j = G + g
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+108))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		g = j
		goto d
	}
	k = base.B2i32(j == 1)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14477
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	e = Fn22911(m, 83387520)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 48
	return e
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
func Fn20205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, n, b, o, p, q, r, s, c, t, u, v, w, i, x, j int32
	var k, y, z, f, d, A, B, C, D, E, e, F, G, H, I, l int32
	var J, K, L, N, g, O, P, Q, R, S int32
	h = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14625
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l4 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14626
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	c = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l4, p)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14629
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-1777) {
		j = c
		goto c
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
	j = i
c:
	k = Fn19924(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14631
	z = 0
	f = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == z {
		goto b
	}
	d = Fn12281(m, f, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14632
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+116))
	e = m.T0[E].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14634
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+144))
	l = m.T0[I].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14635
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	K = Fn19912(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return K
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14636
	g = Fn22911(m, 83355544)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14637
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	P = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn19355(m, g, P, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14638
	Fn22925(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, n, b, o, p, q, r, s, c, t, u, v, w, i, x, j int32
	var k, y, z, f, d, A, B, C, D, E, e, F, G, H, I, l int32
	var J, K, L, N, g, O, P, Q, R, S int32
	h = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14643
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l4 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14644
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	c = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l4, p)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14647
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-1777) {
		j = c
		goto c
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
	j = i
c:
	k = Fn19924(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14649
	z = 0
	f = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == z {
		goto b
	}
	d = Fn12281(m, f, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14650
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+140))
	e = m.T0[E].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14652
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+144))
	l = m.T0[I].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14653
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	K = Fn19912(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return K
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14654
	g = Fn22911(m, 83355544)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14655
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	P = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn19355(m, g, P, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14656
	Fn22925(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, s, e, t, u, v, f, w, g, x int32
	var h, y, c, z, A, d, B, C, D, E, F, i, G, H, j, I int32
	var J int32
	var k int64
	_, _ = C, E
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 223492918214660
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if l1 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52038
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	r = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52040
	e = Fn22911(m, 83387520)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u * v
	j = e
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return j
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52042
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	f = Fn22911(m, 83387520)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52043
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn19924(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52045
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if l2 == 0 {
		goto b
	}
	h = Fn19924(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52046
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52047
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52048
	d = Fn1572(m, c, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52049
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52050
	C = Fn1586(m, d, 42)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52051
	E = Fn1572(m, d, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 52052
	i = Fn1573(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52053
	Fn19913(m, f, i)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		j = f
		goto d
	}
a:
	return 0
}
func Fn20359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, s, e, t, u, v, w, f, x, g int32
	var y, h, z, c, A, B, d, C, D, E, F, G, i, H, I, j int32
	var J, K int32
	var k int64
	_, _ = D, F
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 223570227625988
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if l1 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52056
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	r = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52058
	e = Fn22911(m, 83387520)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	w = base.I32_div_s(v, u)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	j = e
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return j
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52060
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	f = Fn22911(m, 83387520)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52061
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn19924(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52063
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if l2 == 0 {
		goto b
	}
	h = Fn19924(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52064
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52065
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52066
	d = Fn1572(m, c, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52067
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52068
	D = Fn1586(m, d, 47)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52069
	F = Fn1572(m, d, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 52070
	i = Fn1573(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52071
	Fn19913(m, f, i)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		j = f
		goto d
	}
a:
	return 0
}
func Fn20628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, f, s, g, h, t, i, u, c, v, d, j, l int32
	var w, e, x, n, y, z, A, k, B, C, D, E int32
	var F, G, H, I, o float64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 531064116215811
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == p {
		goto b
	}
	F = Fn20584(m, f, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 123649
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 123651
	h = *(*int32)(unsafe.Add(a, uint32(g)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	G = Fn20601(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 123652
	i = Fn22911(m, 83101624)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 123653
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 123654
	H = Fn20589(m, c, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 123655
	d = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 123657
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	l = Fn20575(m, j, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 123658
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	e = Fn20629(m, d, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 123660
	if e == n {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+152))
	k = m.T0[A].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 123661
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 123662
	I = *(*float64)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	o = float64(5)
	Fn13485(m, i, base.F64_add(base.F64_add(base.F64_add(F, G), o), o), base.F64_add(H, I))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return i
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
func Fn21026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, d, r, s, t, u, v, c, w, j, x, g, y int32
	var k, e, z, A, B, C, D, E, f, h, F, l, G, H, I, i int32
	var J, K, L, N, O, n, P, Q int32
	_ = H
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 192491844272131
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == o {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+116))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		n = l0
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44819
	c = Fn22911(m, 82646704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44820
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn3617(m, c, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44821
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44822
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = y + -1
	e = Fn3618(m, c, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44823
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		f = g
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-1403) < 2 {
		f = e
		goto c
	}
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44824
	h = Fn22911(m, 83347544)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44825
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44826
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	Fn19194(m, h, l1, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44827
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	H = Fn3621(m, c, k, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44828
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn22911(m, 83434128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	O = base.I32_div_s(i-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	n = i
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return n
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
a:
	return 0
}
func Fn21383(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, u, v, c, w, x, e, y, j, g, d, h, i int32
	var f, z, A, k, B, C, l, D, E, F, G, n, o, p, H, I int32
	var J, K, q, L, N int32
	_, _, _, _ = B, D, F, H
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 28231
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if l0 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28232
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	u = Fn1708(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		q = l0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28233
	c = Fn22911(m, 82569200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28234
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28235
	e = Fn2190(m, l0, 10, -1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28236
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j < 1 {
		goto e
	}
	g = 0
	d = g
	h = g
	i = g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28237
	f = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+h<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28238
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28239
	z = Fn1708(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto g
	}
	if i == 0 {
		goto h
	}
	if d == 0 {
		goto i
	}
h:
	if d < 1 {
		goto c
	}
	k = d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28241
	B = Fn1586(m, c, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = k + -1
	if l != 0 {
		k = l
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28242
	F = Fn1723(m, c, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	o = 1
k:
	p = h + 1
	if p != j {
		d = n
		h = p
		i = o
		goto f
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 28243
	H = Fn1586(m, c, 10)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28244
	J = Fn1573(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = J
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return q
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
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28240
	D = Fn1586(m, c, 32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
g:
	n = d + 1
	o = i
	goto k
}
func Fn21416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, n, c, h, e, o, b, p, d, q, r, s, t, i, u, v int32
	var w, x, y, z, A, B, C, D, E, F, j, k, G int32
	var H, I, f, l int64
	var J, K, L, N, O float32
	g = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if o != 0 {
		j = g
		k = h
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 93400
	b = Fn22911(m, 83453640)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 93401
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	if l1 == 0 {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1082130432
	l = -4647714812233515008
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	i = 2048
	u = base.I32_div_s(b-t, i)
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(w)
	J = *(*float32)(unsafe.Add(a, uint32(l1)+40))
	*(*float32)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*float32)(unsafe.Add(a, uint32(l1)+44))
	*(*float32)(unsafe.Add(a, uint32(b)+44)) = K
	L = *(*float32)(unsafe.Add(a, uint32(l1)+48))
	*(*float32)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*float32)(unsafe.Add(a, uint32(l1)+52))
	*(*float32)(unsafe.Add(a, uint32(b)+52)) = N
	O = *(*float32)(unsafe.Add(a, uint32(l1)+56))
	*(*float32)(unsafe.Add(a, uint32(b)+56)) = O
	x = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = base.I32_div_s(l0-D, i)
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = 1
	k = F
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = c + 32
	return j
d:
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
func Fn21431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, x, b, k, l, n, y, z, e, o, c, d, f, A, B, p int32
	var C, q, D, E, F, r, G, s, g, H, I, J, K, L, t, u int32
	var h, v, w, N, i, O int32
	var P int64
	j = 0
	x = m.G0
	b = x - 208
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
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	o = b + 8
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	c = y
	d = b + 184
e:
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 91125
	f = Fn22911(m, 83452560)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 91127
	if l1 != 0 {
		goto h
	}
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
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
	L = int32(m.ExcTag)
	P = int64(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	return 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(F)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if c != 1 {
		goto k
	}
	G = 0
	s = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = G
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 91130
	g = Fn22911(m, 83451528)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 91131
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	Fn21399(m, g, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 91132
	Fn22925(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 91128
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = p
	Fn21430(m, f, 6, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 91129
	q = Fn21406(m, l0, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
	m.G0 = b + 208
	return q
k:
	Fn95(m, r, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	t = int32(P)
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	v = b + 8
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if w == 0 {
		goto c
	}
	if v == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if N == v {
		goto l
	}
	i = 0
m:
	if i != 0 {
		goto n
	}
	Fn95(m, h, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = i
	l = u
	n = d
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i = w
	goto m
}
func Fn21432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, x, b, k, l, n, y, z, e, o, c, d, f, A, B, p int32
	var C, q, D, E, F, r, G, s, g, H, I, J, K, L, t, u int32
	var h, v, w, N, i, O int32
	var P int64
	j = 0
	x = m.G0
	b = x - 208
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
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	o = b + 8
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	c = y
	d = b + 184
e:
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 91133
	f = Fn22911(m, 83452560)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 91135
	if l1 != 0 {
		goto h
	}
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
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
	L = int32(m.ExcTag)
	P = int64(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	return 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(F)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if c != 1 {
		goto k
	}
	G = 0
	s = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = G
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 91138
	g = Fn22911(m, 83451528)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 91139
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	Fn21399(m, g, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 91140
	Fn22925(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 91136
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = p
	Fn21430(m, f, 8, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 91137
	q = Fn21406(m, l0, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
	m.G0 = b + 208
	return q
k:
	Fn95(m, r, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	t = int32(P)
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	v = b + 8
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if w == 0 {
		goto c
	}
	if v == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if N == v {
		goto l
	}
	i = 0
m:
	if i != 0 {
		goto n
	}
	Fn95(m, h, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = i
	l = u
	n = d
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i = w
	goto m
}
func Fn21858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, i, p, q, e, c, r, f, s, d, t, u, v int32
	var g, w, h, x, y, z, A, j, B, C, D, E, F, G, H, I int32
	var k, J, K, L, N int32
	_, _ = l, z
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199556
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	i = *(*int32)(unsafe.Add(a, _consts[122]))
	if i&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = i | 1
	Fn21856(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199558
	q = 0
	e = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == q {
		goto b
	}
	c = Fn3383(m, e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199559
	f = Fn22911(m, 83509352)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199560
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	d = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199561
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199562
	v = *(*int32)(unsafe.Add(a, _consts[124]))
	g = Fn1572(m, d, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199564
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199566
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[125]))
	z = Fn1572(m, h, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199567
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn1573(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199568
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1605(m, f, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199569
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, f)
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
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199571
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if 4294967293 < uint32(G+-8203) {
		k = c
		goto e
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = H
e:
	J = Fn21868(m, l0, k, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return J
}
func Fn21999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, u, b, v, d, w, e, x, f, y, z, c, A, B, C, n int32
	var g, o, D, E, h, F, i, p, G, H, I, q, r, s, J, j int32
	var K, t, L, N, k, O, P int32
	l = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 862291994083332
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == l {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[126]))
	e = Fn22738(m, d, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 200770
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	f = Fn22739(m, e, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		k = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 200771
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	z = *(*int32)(unsafe.Add(a, _consts[127]))
	c = Fn22738(m, f, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 200772
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 200773
	B = Fn22784(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 1 {
		k = l1
		goto c
	}
	n = l1
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 200774
	o = Fn22739(m, c, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 200775
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	E = *(*int32)(unsafe.Add(a, _consts[128]))
	h = Fn22000(m, E, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 200776
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	p = Fn1944(m, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 200777
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	q = p
	r = 200778
f:
	s = Fn22732(m, q, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	j = Fn22002(m, l0, n, s, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 200773
	t = g + 1
	L = Fn22784(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t < L {
		n = j
		g = t
		goto d
	}
	k = j
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return k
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
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 200779
	H = Fn25522(m, 83477776)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = H
	r = 200780
	goto f
}
func Fn22278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, l, b, n, g, o, p, f, e, q, r, s, t, u, j, v int32
	var w, x, y, z, A, c, d, B, C, D, E int32
	var h, F, G float32
	var k int64
	_ = r
	i = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 207921
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207923
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = Fn22004(m, g, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 207924
	e = Fn22911(m, 83490600)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207925
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 898807806033920
	Fn21921(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = k
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	c = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207928
	d = Fn22911(m, 83490336)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207929
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn22238(m, d, c, base.F32_mul(h, float32(3)), h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207930
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207931
	if d != 0 {
		F = *(*float32)(unsafe.Add(a, uint32(c)+28))
		*(*float32)(unsafe.Add(a, uint32(d)+28)) = F
		D = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		G = *(*float32)(unsafe.Add(a, uint32(c)+24))
		*(*float32)(unsafe.Add(a, uint32(d)+24)) = base.F32_add(base.F32_mul(h, float32(5)), G)
		m.G0 = b + 48
		return d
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
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207926
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	j = Fn22235(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207927
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+100))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, f, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	goto d
}
func Fn22405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, g, t, c, u, d, v, w, h, i, x, j, e int32
	var y, z, k, A, l, n, B, f, C, o, D, E, F, G int32
	var p int64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 850948985454596
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	g = *(*int32)(unsafe.Add(a, _consts[129]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = g | 1
	Fn22516(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198128
	c = Fn22911(m, 83499616)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198129
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198130
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198131
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w <= 2 {
		goto b
	}
	h = (l1 + 15) & -4
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198132
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn22521(m, d, l0, i, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198133
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	e = Fn22911(m, 83494752)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198134
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z <= 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198135
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn22521(m, e, l0, k, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198136
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	n = 1
	Fn22552(m, c, j, l, 5, float32(2.5), n, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 198137
	f = Fn22911(m, 83498336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198138
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	o = 3
	Fn22541(m, f, o, o, c)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return f
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
func Fn22408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, g, t, c, u, d, v, w, h, i, x, j, e int32
	var y, z, k, A, l, n, B, f, C, o, D, E, F, G int32
	var p int64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 851000525062148
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	g = *(*int32)(unsafe.Add(a, _consts[129]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = g | 1
	Fn22516(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198140
	c = Fn22911(m, 83499616)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198141
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198142
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198143
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w <= 2 {
		goto b
	}
	h = (l1 + 15) & -4
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198144
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn22521(m, d, l0, i, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198145
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	e = Fn22911(m, 83494752)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198146
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z <= 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198147
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn22521(m, e, l0, k, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198148
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Fn22552(m, c, j, l, 5, float32(0.5), 1, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 198149
	f = Fn22911(m, 83498336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198150
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	o = 3
	Fn22541(m, f, o, o, c)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return f
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
func Fn22489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, j, k, t, u, c, g, l, n, v, w, x, y int32
	var z, A, h, o, B, C, D, E, F, G, H, I, J, d, e, f int32
	var K, L, N, i, p, O, P, Q, R, S, T int32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 199117
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = *(*int32)(unsafe.Add(a, _consts[129]))
	if k&j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = k | 1
	Fn22516(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199118
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199119
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u <= 1 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199120
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199121
	g = 16
	l = 2
	n = 199128
	v = *(*int32)(unsafe.Add(a, _consts[130]))
	w = Fn1952(m, c, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		d = n
		e = g
		f = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199122
	y = *(*int32)(unsafe.Add(a, _consts[131]))
	z = Fn1952(m, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		d = n
		e = g
		f = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199123
	h = 1
	o = 199125
	B = *(*int32)(unsafe.Add(a, _consts[132]))
	C = Fn1952(m, c, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = o
		e = g
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199124
	E = *(*int32)(unsafe.Add(a, _consts[133]))
	F = Fn1952(m, c, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		d = o
		e = g
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199126
	H = *(*int32)(unsafe.Add(a, _consts[134]))
	I = Fn1952(m, c, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto f
	}
	d = 199127
	e = 8
	f = h
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	K = Fn1703(m, c, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = K
	p = e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199129
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	O = Fn2050(m, i, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 199130
	if l0 != 0 {
		goto h
	}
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
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199131
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	R = Fn22561(m, l0, O&65535, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return R
f:
	i = c
	p = 10
	goto g
e:
	Fn22930(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, f, n, c, o, d, p, e, q, r, g, s, h int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var i int64
	_ = j
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 855411456475140
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	f = *(*int32)(unsafe.Add(a, _consts[129]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = f | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199167
	c = Fn22911(m, 83502176)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199168
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83496800)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199169
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn22911(m, 83494752)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199170
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199171
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r <= 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199172
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn22520(m, e, l0, g)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199173
		h = *(*int32)(unsafe.Add(a, uint32(e)+20))
		t = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
		u = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 886180602183680
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4294967296
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[7]))
		x = *(*int32)(unsafe.Add(a, _consts[8]))
		y = base.I32_div_s(d-x, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
		z = *(*int32)(unsafe.Add(a, uint32(b)+32))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		*(*int64)(unsafe.Add(a, uint32(b)+12)) = 199174
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[7]))
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		D = base.I32_div_s(c-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
		E = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 48
		return c
	}
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn22609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, t, b, u, f, v, w, x, c, y, h, i, z, A, B, C int32
	var D, E, j, F, G, l, H, I int32
	var n, J, K, L, N, O, P, Q, R, S, T float32
	var d, e, o, p, q, g, r, s float64
	k = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 894379694751746
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == k {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+100))
	c = m.T0[x].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i != -1 {
		goto g
	}
	if h != -1 {
		goto h
	}
	l = c
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return l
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 208247
	j = Fn22911(m, 83503736)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208248
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn22610(m, j, c, r, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = j
	goto i
c:
	r = g
	s = g
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208245
	R = *(*float32)(unsafe.Add(a, uint32(l0)+36))
	S = Fn22243(m, h, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208246
	if c == 0 {
		goto b
	}
	T = *(*float32)(unsafe.Add(a, uint32(c)+24))
	g = base.F64_promote_f32(base.F32_div(base.F32_mul(R, S), T))
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = *(*float32)(unsafe.Add(a, uint32(l0)+32))
	if h == -1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208240
	J = Fn22243(m, i, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208241
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208242
	K = *(*float32)(unsafe.Add(a, uint32(c)+20))
	d = base.F64_promote_f32(base.F32_div(base.F32_mul(n, J), K))
	L = *(*float32)(unsafe.Add(a, uint32(l0)+36))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	N = Fn22243(m, A, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	O = *(*float32)(unsafe.Add(a, uint32(c)+24))
	e = base.F64_promote_f32(base.F32_div(base.F32_mul(L, N), O))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if C == 0 {
		r = d
		s = e
		goto e
	}
	if base.F64_ne(d, d) != 0 {
		p = d
		goto f
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	q = e
k:
	g = q
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208243
	P = Fn22243(m, i, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208244
	if c == 0 {
		goto b
	}
	Q = *(*float32)(unsafe.Add(a, uint32(c)+20))
	g = base.F64_promote_f32(base.F32_div(base.F32_mul(n, P), Q))
	goto c
f:
	q = p
	goto k
d:
	if base.F64_le(d, e) != 0 {
		goto l
	}
	o = e
m:
	p = o
	goto f
l:
	o = d
	goto m
}
func Fn22815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, f, n, e, o, p, g, h, q, c, r, s int32
	var d, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F float32
	_, _ = i, u
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 208432
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = *(*int32)(unsafe.Add(a, _consts[135]))
	f = Fn22523(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208434
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	e = Fn22729(m, f, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208435
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	D = Fn22243(m, 1, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208436
	if e == 0 {
		goto b
	}
	*(*float32)(unsafe.Add(a, uint32(e)+32)) = base.F32_mul(D, float32(-0.07))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208438
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	h = Fn22615(m, g, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208439
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 83472760)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208440
	E = *(*float32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn21865(m, c, h, E, 2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208441
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn22911(m, 83490600)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto b
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	F = *(*float32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 898807806033920
	Fn21921(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*float32)(unsafe.Add(a, uint32(d)+20)) = base.F32_neg(F)
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208444
	Fn21864(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208445
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn21864(m, c, e)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 48
		return c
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
func Fn23670(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, e, g, h, o, p, q, r, s, t, d, u, v int32
	var w, x, c, y, z, A, B, C, D, E, F, G, i, H, f, I int32
	var J, K, L, N, O, P, Q int32
	var R, j, S int64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36424
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if e == g {
		goto b
	}
	o = Fn4008(m, e, l1, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	j = int64(*(*int32)(unsafe.Add(a, uint32(l1)+16)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R + j
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j<<6 + S
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 36426
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(s+q<<3)+136))
	d = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36428
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+224))
	c = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 36429
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36430
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+108))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36431
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	i = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36433
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	Fn3599(m, f, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 36430
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+108))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto d
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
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
a:
	return
}
func Fn23703(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, h, r, s, c, e, t, u, i, f, v, j, d int32
	var w, x, y, g, z, A, B, k, C, l, D, E, F, G, H int32
	var n int64
	_, _ = o, A
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 106742822207492
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	h = *(*int32)(unsafe.Add(a, _consts[137]))
	if h&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = h | 1
	Fn23722(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24854
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l0 == s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24855
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24856
	if e < 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t <= e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+e<<2)))
	i = u + -1
	if uint32(i) < 12 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24857
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn22911(m, 83700952)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24858
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = Fn22911(m, 82569200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24859
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24860
	y = *(*int32)(unsafe.Add(a, _consts[139]))
	g = Fn1572(m, d, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24862
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	A = Fn1572(m, g, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24863
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	k = Fn1573(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24864
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = 0
	Fn24404(m, f, k, l, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24865
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, f)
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
c:
	Fn22930(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return i
}
func Fn23818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, p, b, q, e, r, s, t, i, j, u, c, v, d, w, f int32
	var x, y, k, l, g, n, z, o, A, B, C, D, E, F int32
	var G, H, I int64
	h = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37299
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37300
	r = *(*int32)(unsafe.Add(a, _consts[140]))
	Fn23755(m, r, l2, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37301
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37302
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t <= 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37303
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = Fn23737(m, e, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37304
	c = Fn23741(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37305
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn24676(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37306
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = Fn22907(m, 82492808, 3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37307
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37308
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y <= 0 {
		goto c
	}
	k = 19
	l = -8
	g = (f + k) & l
	n = (d + k) & l
	G = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37309
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z <= 1 {
		goto c
	}
	H = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37310
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if c == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37311
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A <= 6 {
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32((c+19)&-8)+48))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = I + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37312
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	B = Fn23751(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return B
c:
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
a:
	return 0
}
func Fn23994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, y, b, n, z, A, B, C, D, e, E, F, o, h, G, i int32
	var j, p, q, r, H, s, I, J, K, L, N, O, t, P, Q, R int32
	var S, T, U, u, V, W, X, Y, Z, aa, c, ab, ac, ad, d, ae int32
	var v, af, ag, ah int32
	var ai int64
	var aj, k, ak, w, f, g, l float64
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	n = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34778
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int32)(unsafe.Add(a, _consts[141]))
	Fn23967(m, A, l2, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34779
	C = Fn25510(m, 82575928)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = Fn22907(m, C, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	F = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = F - 16
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	if o < 1 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = (e + 15) & -4
	j = G
	p = o
d:
	q = 4
	r = j + q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	s = p + -1
	if s != 0 {
		i = i + q
		j = r
		p = s
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34780
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	I = *(*int32)(unsafe.Add(a, _consts[141]))
	Fn23995(m, l3, I, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34781
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	if l3 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34782
	K = *(*int32)(unsafe.Add(a, _consts[142]))
	L = Fn3917(m, l3, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto f
	}
	k = float64(1e-09)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34786
	R = *(*int32)(unsafe.Add(a, _consts[143]))
	S = Fn3917(m, l3, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto h
	}
	w = float64(0)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34792
	f = Fn23956(m, l2, 0, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34793
	g = Fn23956(m, l2, 1, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	aa = m.G0
	c = aa - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if base.F64_eq(f, g) != 0 {
		d = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 32332
	ac = Fn1843(m, f)
	a = m.M
	if ac != 0 {
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 32333
	ad = Fn1843(m, g)
	a = m.M
	if ad != 0 {
		d = 0
		goto b
	}
	l = base.F64_abs(base.F64_sub(g, f))
	if base.F64_le(l, base.F64_abs(base.F64_mul(g, k))) != 0 {
		d = 1
		goto b
	}
	d = base.F64_le(l, w) | base.F64_le(l, base.F64_abs(base.F64_mul(f, k)))
b:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ae
	m.G0 = c + 16
	if d != 0 {
		goto j
	}
	v = 89435048
k:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	m.G0 = b + 32
	return af
a:
	return 0
e:
	Fn22909(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34784
	O = *(*int32)(unsafe.Add(a, _consts[142]))
	t = Fn4067(m, l3, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34785
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	aj = Fn24358(m, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = aj
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34788
	U = *(*int32)(unsafe.Add(a, _consts[143]))
	u = Fn4067(m, l3, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34789
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	ak = Fn24358(m, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = ak
	goto i
j:
	v = 89435044
	goto k
}
func Fn24405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, d, Q, R, c, S, T, U int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 26814
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26815
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = Fn1732(m, l1, 95)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h < 0 {
		d = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26816
	j = *(*int32)(unsafe.Add(a, _consts[144]))
	k = Fn1952(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26817
	n = *(*int32)(unsafe.Add(a, _consts[144]))
	o = Fn2169(m, l1, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26818
	q = *(*int32)(unsafe.Add(a, _consts[145]))
	r = Fn2174(m, l1, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26819
	t = *(*int32)(unsafe.Add(a, _consts[146]))
	u = Fn2174(m, l1, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26820
	w = *(*int32)(unsafe.Add(a, _consts[147]))
	x = Fn2174(m, l1, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26821
	z = *(*int32)(unsafe.Add(a, _consts[148]))
	A = Fn2174(m, l1, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26822
	C = *(*int32)(unsafe.Add(a, _consts[149]))
	D = Fn2174(m, l1, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26823
	F = *(*int32)(unsafe.Add(a, _consts[150]))
	G = Fn2174(m, l1, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26824
	I = *(*int32)(unsafe.Add(a, _consts[151]))
	J = Fn2174(m, l1, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26825
	L = *(*int32)(unsafe.Add(a, _consts[144]))
	N = *(*int32)(unsafe.Add(a, _consts[29]))
	O = Fn2175(m, l1, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = O
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return d
c:
	Fn22909(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 26826
	R = *(*int32)(unsafe.Add(a, _consts[152]))
	c = Fn24397(m, l0, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26828
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	Fn22925(m, c)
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
func Fn24457(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, s, t, u, v, w, g, h, x, c, y int32
	var z, A, d, B, e, C, i, D, E, j, F, f, G, k, H, I int32
	var J, K, L, N, O int32
	var l int64
	_ = D
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l0 == n {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if s&-2 == 738 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(v+-2153) < 2 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30773
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	g = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	h = Fn24180(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30774
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30775
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30776
	A = *(*int32)(unsafe.Add(a, _consts[154]))
	d = Fn1572(m, c, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30778
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30780
	if e == i {
		goto b
	}
	D = Fn1586(m, e, 39)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30781
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	j = Fn1573(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30782
	f = Fn24163(m, g, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30784
	if f == k {
		goto b
	}
	Fn22925(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
c:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30786
	I = Fn24357(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn2054(m, I^-1)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return K
	}
a:
	return 0
}
func Fn24571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, i, o, p, f, g, e, q, r, s, t, u, v int32
	var c, h, w, j, d, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K int64
	_, _ = k, D
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40076
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	i = 1
	o = *(*int32)(unsafe.Add(a, _consts[155]))
	Fn24093(m, l2, i, i, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40077
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40078
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f <= 0 {
		goto c
	}
	g = (l2 + 15) & -4
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40079
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto f
	}
	c = 0
	h = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40080
	if h <= 1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w == c {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40081
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40082
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	d = Fn24168(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40083
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40084
	if l1 == 0 {
		goto b
	}
	I = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40085
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	Fn23673(m, l1, I)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40086
	J = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	Fn23942(m, J<<7)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40087
	K = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	Fn23669(m, l1, K<<7)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40089
	if c == 0 {
		goto b
	}
	Fn24452(m, c, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	F = *(*int32)(unsafe.Add(a, _consts[156]))
	m.G0 = b + 32
	return F
a:
	return 0
c:
	Fn22930(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
f:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-2657) {
		c = e
		h = f
		goto d
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = t
	h = v
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40091
	if c == 0 {
		goto b
	}
	Fn24453(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn24577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, s, t, h, i, c, u, v, j, e, w int32
	var x, k, y, d, l, z, A, B, C, D, f, E, F, n, G, H int32
	var I, J int32
	var K int64
	_ = o
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 40106
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = 1
	r = *(*int32)(unsafe.Add(a, _consts[157]))
	Fn24093(m, l2, g, g, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40107
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40108
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t <= 1 {
		goto c
	}
	h = (l2 + 15) & -4
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40109
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	c = Fn24545(m, l1, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 40110
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40111
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	v = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 35013
	if e == v {
		goto b
	}
	w = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40112
	if l1 == w {
		goto b
	}
	K = int64(*(*int32)(unsafe.Add(a, uint32(e)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40113
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn23673(m, l1, K)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 40114
	k = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y <= k {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40116
	if d == l {
		f = k
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if 4294967293 < uint32(B+-2657) {
		f = d
		goto d
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
d:
	E = Fn24464(m, c, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 40117
	if E != 0 {
		goto e
	}
	n = 89435048
f:
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 48
	return G
a:
	return 0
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
e:
	n = 89435044
	goto f
}
func Fn25366(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aB, b, y, g, h, z, A, B, C, D, E, aC, F, j, G, H int32
	var I, aD, J, e, K, aE, k, L, N, O, P, i, Q, aF, aG, R int32
	var f, aH, aI, S, l, T, n, aJ, o, aK, c, U, V, W, X, Y int32
	var p, Z, aa, ab, ac, ad, ae, aL, aM, af, aN, aO, ag, d, q, ah int32
	var aP, r, ai, aj, ak, al, am, an, s, aQ, t, ao, ap, aq, ar, as int32
	var aR, aS, at, au, aT, aU, av, aw, u, aV, aW, ax, ay, v, az, aX int32
	var aY, aZ, a0, a1, w, a2, aA, x, a3 int32
	var a4, a5, a6 int64
	aB = m.G0
	b = aB - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = h - g
	A = -11796479
	if A < z {
		goto b
	}
	B = A
c:
	C = g + B
	D = base.B2i32(C != h)
	E = 23592960
	aC = base.I32_div_u_s(C-(h+D), E)
	F = h + (aC+D)*E
	j = F - g
	G = 11796480
	if j < G {
		goto d
	}
	H = G
e:
	I = F - (g + H) + 23592959
	aD = base.I32_rem_u_s(I, int32(23592960))
	J = aD - I + j
	if J == 11796480 {
		goto f
	}
	e = J
g:
	K = e >> 31
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 0
	L = k
	N = k
	O = k
h:
	P = O + 4
	i = L + 1
	Q = N + 5898240
	if Q < e^K-K {
		L = i
		N = Q
		O = P
		goto h
	}
	aF = base.I32_div_s(e, P)
	aG = m.G0
	R = 16
	f = aG - R
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 14408027
	Fn25326(m, f+8, aF)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = Fn25324(m, aH, aI)
	a = m.M
	m.G0 = f + R
	l = b + 24
	T = l1*-11796480 + aE + 5898240
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	Fn25332(m, l, T)
	a = m.M
	n = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = n - aJ
	aK = base.I32_div_s(S, int32(3))
	c = S + aK
	U = 31
	V = c >> (uint(U) % 32)
	W = o >> (uint(U) % 32)
	X = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(c^V-V)*base.I64_extend_i32_s(o^W-W)+32768) >> 16))
	if c^o < n {
		goto i
	}
	Y = X
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = 0
	aa = 31
	ab = c >> (uint(aa) % 32)
	ac = p >> (uint(aa) % 32)
	ad = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(c^ab-ab)*base.I64_extend_i32_s(p^ac-ac)+32768) >> 16))
	if c^p < Z {
		goto k
	}
	ae = ad
l:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = aL + aM
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af + ae
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = aN + aO
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag + Y
	d = l0 + l1*28 + 64
	if i < 1 {
		x = 0
		goto a
	}
	q = e
	ah = 1
m:
	aP = base.I32_div_s(q, i)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Fn25332(m, b, aP+T)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = 0
	aj = 31
	ak = c >> (uint(aj) % 32)
	al = r >> (uint(aj) % 32)
	am = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(c^ak-ak)*base.I64_extend_i32_s(r^al-al)+32768) >> 16))
	if c^r < ai {
		goto n
	}
	an = am
o:
	s = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	t = s - aQ
	ao = 31
	ap = c >> (uint(ao) % 32)
	aq = t >> (uint(ao) % 32)
	ar = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(c^ap-ap)*base.I64_extend_i32_s(t^aq-aq)+32768) >> 16))
	if c^t < s {
		goto p
	}
	as = ar
q:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = aR + aS
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	au = at + as
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = aT + aU
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = av + an
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	u = Fn25358(m, d, 3)
	a = m.M
	if u != 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = 3
	v = aW + ax<<(uint(ay)%32)
	a4 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	*(*int64)(unsafe.Add(a, uint32(v))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b+8)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = a6
	az = aV + ax
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(az)+2)) = uint8(aX)
	aY = 514
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + ay
r:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(a0)
	if u != 0 {
		x = u
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1<<(uint(w)%32) - aw
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2<<(uint(w)%32) - au
	aA = ah + w
	if aA <= i {
		q = q + e
		ah = aA
		goto m
	}
	x = 0
a:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(a3)
	m.G0 = b + 32
	return x
b:
	B = z
	goto c
d:
	H = j
	goto e
f:
	e = l1*23592960 + -11796480
	goto g
i:
	Y = n - X
	goto j
k:
	ae = Z - ad
	goto l
n:
	an = ai - am
	goto o
p:
	as = s - ar
	goto q
}
func Fn25457(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, c, d, x, e, y, z, A, f, g, h, B, C, D, E int32
	var F, i, j, k, G, H, I, l, n, J, K, o, L, N, p, q int32
	var r, O, P, Q, s, R, S, T, U, V, W, X, Y, t, Z, u int32
	var b int32
	var aa int64
	_ = v
	v = Fn25430(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	d = Fn25430(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 1 < uint32(d) {
		b = c
		goto b
	}
	e = Fn25430(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 1 {
		goto d
	}
	if e&247 != 1 {
		b = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	n = A
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = n + 4
g:
	J = Fn25430(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = J + -8
	if 24 < uint32(o) {
		b = c
		goto b
	}
	if int32(1)<<(uint(o)%32)&16843137 == 0 {
		b = c
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	s = N
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = s + 4
c:
	R = Fn25430(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn25430(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if R|T == 0 {
		b = c
		goto b
	}
	V = Fn25430(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn25430(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if V|X == 0 {
		b = c
		goto b
	}
	t = Fn25430(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if d != 1 {
		goto j
	}
	b = base.B2i32((t+-8)&247 == 0)
b:
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+180))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = aa
	return b
a:
	return 0
d:
	if e&246 != 2 {
		b = c
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E != 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	l = F
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = l + 9
	goto c
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	h = f - g
	if 3 < h {
		n = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = f
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.T0[C].(func(*base.Module, int32, int32))(m, B, 4-h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	k = i - j
	if 8 < k {
		l = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = i
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.T0[H].(func(*base.Module, int32, int32))(m, G, 9-k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	r = p - q
	if 3 < r {
		s = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = p
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.T0[P].(func(*base.Module, int32, int32))(m, O, 4-r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
j:
	u = t + -8
	if 24 < uint32(u) {
		b = c
		goto b
	}
	if int32(1)<<(uint(u)%32)&16843137 == 0 {
		b = c
		goto b
	}
	b = 1
	goto b
}
func Fn25657(m *base.Module, l0 float64, l1 float64) float64 {
	var c, k, a, q, l, r, n, s, f, b, t, d, u, v int64
	var w, o, x, g, h, i, j, y, p, e int32
	var z, A float64
	c = base.I64_reinterpret_f64(l1)
	k = c << 1
	if k == 0 {
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	w = 2047
	o = base.I32_wrap_i64(int64(uint64(a)>>52)) & w
	if o != w {
		goto d
	}
a:
	z = base.F64_mul(l0, l1)
	return base.F64_div(z, z)
d:
	q = a << 1
	if uint64(k) < uint64(q) {
		goto e
	}
	if q == k {
		goto f
	}
	A = l0
g:
	return A
e:
	x = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if o == 0 {
		goto h
	}
	r = a&4503599627370495 | 4503599627370496
	h = o
i:
	if x != 0 {
		goto j
	}
	n = c << 12
	i = 0
k:
	if n < 0 {
		goto l
	}
	n = n << 1
	i = i + -1
	goto k
f:
	A = base.F64_mul(l0, float64(0))
	goto g
h:
	l = a << 12
	g = 0
m:
	if !(l < 0) {
		l = l << 1
		g = g + -1
		goto m
	}
	r = a << (uint(base.I64_extend_i32_u(1-g)) % 64)
	h = g
	goto i
b:
	if h < j {
		goto n
	}
	y = j
o:
	f = r
	p = h
p:
	b = f - s
	if p <= j {
		goto q
	}
	if -1 < b {
		goto r
	}
	v = f
s:
	f = v << 1
	p = p + -1
	goto p
l:
	s = c << (uint(base.I64_extend_i32_u(1-i)) % 64)
	j = i
	goto b
j:
	s = c&4503599627370495 | 4503599627370496
	j = x
	goto b
n:
	y = h
	goto o
c:
	d = t
	e = y
t:
	if 4503599627370495 < uint64(d) {
		goto u
	}
	d = d << 1
	e = e + -1
	goto t
v:
	if b != 0 {
		t = b
		goto c
	}
	return base.F64_mul(l0, float64(0))
r:
	if b != 0 {
		v = b
		goto s
	}
	return base.F64_mul(l0, float64(0))
q:
	if -1 < b {
		goto v
	}
	t = f
	goto c
u:
	if 0 < e {
		goto w
	}
	u = int64(uint64(d) >> (uint(base.I64_extend_i32_u(1-e)) % 64))
x:
	return base.F64_reinterpret_i64(u | a&int64(-9223372036854775807-1))
w:
	u = d + -4503599627370496 | base.I64_extend_i32_u(e)<<52
	goto x
}
