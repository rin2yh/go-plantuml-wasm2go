package p124

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p123"
	"math"
	"unsafe"
)

func Fn115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, I, b, i, j, k, l, J, n, g, c, o, K, p, h, q int32
	var L, r, d, s, N, t, u, O, P int32
	var Q, v, w, R, e, S, x, y, T, z, U, V, A, B, W, X int64
	var Y, Z, aa, ab, C, ac, f, ad, D, E, F, G, ae, af int64
	_ = H
	H = 0
	I = m.G0
	b = I - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if l3 == j {
		goto f
	}
	k = 5552
	l = base.I32_rem_s(l3, k)
	if l3 < k {
		r = l2
		goto b
	}
	J = base.I32_div_u_s(l3, int32(5552))
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	n = l2
	g = J
	v = Q
g:
	if l1 == 0 {
		goto h
	}
	c = n
	o = 5553
	w = v
i:
	if c < 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c < K {
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151902
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
c:
	Fn22930(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151903
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return
b:
	if 0 < l {
		goto n
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	E = aa
	F = Z
o:
	G = 65521
	ae = base.I64_rem_s(F, G)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = base.I64_rem_s(E, G)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	goto e
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151901
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151905
	if l1 == 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151906
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l2 < 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L <= l2 {
		goto c
	}
	V = int64(*(*uint8)(unsafe.Add(a, uint32(l1+12+l2))))
	A = U + V
	B = 65521
	W = base.I64_rem_s(A, B)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	Y = base.I64_rem_s(X+A, B)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	goto e
p:
	y = 65521
	T = base.I64_rem_s(x, y)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	z = base.I64_rem_s(e, y)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	if base.B2i32(g < 2) == 0 {
		n = h
		g = g + -1
		v = z
		goto g
	}
	r = h
	goto b
k:
	R = int64(*(*uint8)(unsafe.Add(a, uint32(l1+c+12))))
	e = w + R
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	S = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	x = S + e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x
	p = 1
	h = c + p
	q = o + -1
	if uint32(p) < uint32(q) {
		c = h
		o = q
		w = e
		goto i
	}
	goto p
n:
	if l1 == 0 {
		goto m
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	d = r
	s = l + 1
	C = ab
q:
	if d < 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d < N {
		goto s
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151904
	goto l
t:
	E = f
	F = D
	goto o
s:
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(l1+d+12))))
	f = C + ac
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	D = ad + f
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D
	t = 1
	u = s + -1
	if uint32(t) < uint32(u) {
		d = d + t
		s = u
		C = f
		goto q
	}
	goto t
d:
	return
}
func Fn196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, b, v, w, g, x, y, z, A, B, C, j, k, c, l int32
	var D, n, h, E, o, d, F, p, e, G, H, I, J, q, f, K int32
	var r, L, N, i, O, P, Q int32
	var R, S, T, s int64
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 152015
	g = Fn22911(m, 82575016)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152016
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1658(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = base.I32_div_s(l0-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g
c:
	R = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if R < 1 {
		r = l1
		goto d
	}
	j = l1
e:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152017
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == k {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l + -1
	S = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = S + 1
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152022
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	Fn1662(m, h, n, D, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152023
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == o {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	e = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152025
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+108))
	m.T0[I].(func(*base.Module, int32, int32, int32, int32))(m, e, p, F, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152026
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == q {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K + 1
	T = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	s = T + -1
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = s
	if 0 < s {
		j = l2
		goto e
	}
	r = l2
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return r
a:
	return 0
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 152018
	i = Fn22911(m, 82496872)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152019
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn198(m, i, l0, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152020
	Fn22925(m, i)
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
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, u, v, w, x, y, z, c, A, B, C int32
	var D, E, F, d, G, H, I, J, K, L, e, N, O, P, Q, R int32
	var S, f, g, h, k, l, i, j, T, U, n, o, V int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110863
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if s&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110864
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110865
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+100))
	y = Fn25522(m, 82554536)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110866
	if c == 0 {
		d = u
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if D&-2 == 5366 {
		d = c
		goto c
	}
	E = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110867
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110868
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+100))
	K = Fn25522(m, 82554536)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l2, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110869
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		f = G
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+16))
	if Q&-2 == 5366 {
		f = e
		goto d
	}
	R = Fn25607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = R
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110870
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110871
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110872
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110873
	if f == k {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110874
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110875
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	n = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.G0 = b + 32
	if l == n {
		goto f
	}
	o = (l-n)>>31 | 1
g:
	return o
a:
	return 0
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
f:
	o = T
	goto g
}
func Fn631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, u, v, w, x, y, z, c, A, B, C int32
	var D, E, F, d, G, H, I, J, K, L, e, N, O, P, Q, R int32
	var S, f, g, h, k, l, i, j, T, U, n, o, V int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110876
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if s&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110877
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110878
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+100))
	y = Fn25522(m, 82554536)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110879
	if c == 0 {
		d = u
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if D&-2 == 5366 {
		d = c
		goto c
	}
	E = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110880
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110881
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+100))
	K = Fn25522(m, 82554536)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l2, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110882
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		f = G
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+16))
	if Q&-2 == 5366 {
		f = e
		goto d
	}
	R = Fn25607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = R
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110883
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110884
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110885
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110886
	if f == k {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110887
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110888
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	n = *(*int32)(unsafe.Add(a, uint32(j)+24))
	m.G0 = b + 32
	if l == n {
		goto f
	}
	o = (l-n)>>31 | 1
g:
	return o
a:
	return 0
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
f:
	o = T
	goto g
}
func Fn715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, h, n, o, c, p, q, r, d, s, t, u int32
	var e, v, w, x, f, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, g int32
	var Z, aa, ab int32
	_, _, _, _, _, _, _, _ = i, E, H, K, O, R, U, X
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112535
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	n = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if n&h != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112536
	c = Fn22911(m, 83713752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112537
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn24747(m, c, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112538
	d = Fn514(m, l0, l1, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112539
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	t = Fn24758(m, d, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112540
	e = Fn22911(m, 83713752)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112541
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn24747(m, e, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112542
	f = Fn514(m, l0, l1, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112543
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = Fn24758(m, f, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
e:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return B
a:
	return 0
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112544
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = Fn24794(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112545
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = Fn24794(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112546
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = Fn24794(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112547
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	O = Fn24794(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112548
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	R = Fn24794(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112549
	T = *(*int32)(unsafe.Add(a, _consts[12]))
	U = Fn24794(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112550
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	X = Fn24794(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112551
	g = Fn22911(m, 82591976)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112552
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1610(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112553
	Fn22925(m, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, c, af, ag, ah, ai int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g, l, p, s, v, y, B, E, H, K, O, R, U, X, aa, ad
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151791
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151792
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = Fn1247(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151793
	i = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151794
	k = *(*int32)(unsafe.Add(a, _consts[14]))
	l = Fn24794(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151795
	o = *(*int32)(unsafe.Add(a, _consts[15]))
	p = Fn24794(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151796
	r = *(*int32)(unsafe.Add(a, _consts[16]))
	s = Fn24794(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151797
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	v = Fn24794(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151798
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	y = Fn24794(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151799
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	B = Fn24794(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151800
	D = *(*int32)(unsafe.Add(a, _consts[20]))
	E = Fn24794(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151801
	G = *(*int32)(unsafe.Add(a, _consts[21]))
	H = Fn24794(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151802
	J = *(*int32)(unsafe.Add(a, _consts[22]))
	K = Fn24794(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151803
	N = *(*int32)(unsafe.Add(a, _consts[23]))
	O = Fn24794(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151804
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	R = Fn24794(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151805
	T = *(*int32)(unsafe.Add(a, _consts[24]))
	U = Fn24794(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151806
	W = *(*int32)(unsafe.Add(a, _consts[25]))
	X = Fn24794(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151807
	Z = *(*int32)(unsafe.Add(a, _consts[26]))
	aa = Fn24794(m, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151808
	ac = *(*int32)(unsafe.Add(a, _consts[13]))
	ad = Fn24794(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151809
	c = Fn22911(m, 82591976)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151810
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151811
	Fn22925(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn973(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, c, ak, al, am int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d, h, k, o, r, u, x, A, D, G, J, N, Q, T, W, Z
	_, _, _ = ac, af, ai
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119259
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[27]))
	h = Fn24794(m, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119260
	j = *(*int32)(unsafe.Add(a, _consts[28]))
	k = Fn24794(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119261
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	o = Fn24794(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119262
	q = *(*int32)(unsafe.Add(a, _consts[29]))
	r = Fn24794(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119263
	t = *(*int32)(unsafe.Add(a, _consts[30]))
	u = Fn24794(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119264
	w = *(*int32)(unsafe.Add(a, _consts[31]))
	x = Fn24794(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119265
	z = *(*int32)(unsafe.Add(a, _consts[32]))
	A = Fn24794(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119266
	C = *(*int32)(unsafe.Add(a, _consts[33]))
	D = Fn24794(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119267
	F = *(*int32)(unsafe.Add(a, _consts[34]))
	G = Fn24794(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119268
	I = *(*int32)(unsafe.Add(a, _consts[35]))
	J = Fn24794(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119269
	L = *(*int32)(unsafe.Add(a, _consts[36]))
	N = Fn24794(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119270
	P = *(*int32)(unsafe.Add(a, _consts[37]))
	Q = Fn24794(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119271
	S = *(*int32)(unsafe.Add(a, _consts[38]))
	T = Fn24794(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119272
	V = *(*int32)(unsafe.Add(a, _consts[39]))
	W = Fn24794(m, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119273
	Y = *(*int32)(unsafe.Add(a, _consts[40]))
	Z = Fn24794(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119274
	ab = *(*int32)(unsafe.Add(a, _consts[37]))
	ac = Fn24794(m, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119275
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	af = Fn24794(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119276
	ah = *(*int32)(unsafe.Add(a, _consts[13]))
	ai = Fn24794(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119277
	c = Fn22911(m, 82591976)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119278
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119279
	Fn22925(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn1058(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, u, v, e, w, o, f, g, p, d, x, y, z int32
	var q, A, B, h, c, C, D, E, i, F, G, j, H, I, k, J int32
	var l, K, n, L, N, O int32
	var P, Q float64
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 118691
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	u = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if u&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118692
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	e = Fn24916(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118693
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	o = e
	f = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118695
	g = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	p = 0
	d = Fn24729(m, g, p)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118697
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		h = p
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if base.B2i32(uint32(q+-5119) < 378)&base.B2i32(uint32(q+-5327) < 4294967220) != 0 {
		h = d
		goto d
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = A
d:
	c = Fn537(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118698
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	D = Fn24908(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118699
	i = Fn24916(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118700
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if G != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118701
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn24891(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118702
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if I != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118703
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = Fn24882(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118704
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118705
	P = *(*float64)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = Fn24882(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118706
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l)+16))
	if base.F64_ne(P, Q) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118692
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = Fn24916(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118693
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n != 0 {
		o = n
		f = f + 1
		goto f
	}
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
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return f
}
func Fn1065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, n, y, z, A, h, B, C, i, D, c, E, F int32
	var G, H, o, I, p, d, j, J, e, K, L, N, O, P, q, Q int32
	var r, s, k, f, R, S, T, U, t, V, l, W, X, u, g, Y int32
	var Z int32
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 117761
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	n = Fn536(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 117762
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	z = Fn24810(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 117763
	h = z + -1
	B = Fn24853(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h < B {
		g = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 117764
	i = Fn24864(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 117766
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	c = Fn24721(m, i, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 117768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if H&-2 == 5442 {
		p = c
		goto e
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 117769
	d = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = Fn24864(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 117771
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	e = Fn24721(m, j, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 117773
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if P&-2 == 5442 {
		r = e
		goto f
	}
	q = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	r = q
f:
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s < 1 {
		g = L
		goto c
	}
	k = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 117774
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 117775
	f = Fn24729(m, d, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 117776
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+16))
	if uint32(U+-5333) < 2 {
		l = f
		goto h
	}
	t = Fn25607(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	l = t
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 117777
	W = Fn24874(m, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == l1 {
		g = l
		goto c
	}
d:
	u = k + 1
	if s != u {
		k = u
		goto g
	}
	g = 0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
	return g
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, h, u, v, w, x, y, c, z, A, B, i, C int32
	var j, e, D, k, E, l, n, F, o, d, G, H, I, p, J, f int32
	var q, K, L, N, g, O, P, Q, R, S int32
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 141003
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	h = *(*int32)(unsafe.Add(a, _consts[41]))
	if h&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = h | 1
	Fn994(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141004
	v = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if v&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141005
	x = Fn24857(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141006
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141008
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if uint32(B+-5347) < 2 {
		j = c
		goto e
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
e:
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141009
	e = Fn24857(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141010
	k = Fn24821(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141011
	l = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = Fn24727(m, e+1, k, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141013
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == o {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if uint32(I+-5347) < 2 {
		f = d
		goto f
	}
	p = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	f = p
f:
	q = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = base.I32_div_s(f-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 141014
	g = Fn24821(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141016
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	Fn24730(m, g, e, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 141017
	Fn738(m, l0, l2)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = R
		m.G0 = b + 32
		return e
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
func Fn2177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, v, b, w, f, x, y, z, g, n, A, o, c, h, B, p int32
	var i, d, q, r, j, C, e, D, E, F, G, H, s, k, t, l int32
	var I, J, K int32
	u = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 1120986464258
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if f == u {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 262
	if l1 == x {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 263
	z = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if g == z {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	n = -1
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = y - A
	if o < l2 {
		l = n
		goto c
	}
	c = l2
	h = l2 << 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 264
	B = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if i == B {
		goto a
	}
	d = 0
	q = p
	r = i
	j = h
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	C = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if d < C {
		goto g
	}
	l = c
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 48
	return l
d:
	Fn22930(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
h:
	l = n
	goto c
i:
	t = c + 1
	if t <= o {
		c = t
		h = h + 2
		goto e
	}
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 265
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 266
	if c < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D <= c+d {
		goto d
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32((e+13)&-2+j))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 267
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	F = Fn1702(m, l1, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if E != F {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 264
	H = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k == H {
		goto a
	}
	d = d + 1
	q = s
	r = k
	j = j + 2
	goto f
b:
	return 0
}
func Fn2335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, i, j, e, f, k, l, n, c, o, g, u, h int32
	var v, p, w, x, y, q, z, A, B, C, D, E, F, G, H, I int32
	var J, K, d, L, N int32
	var O, P, Q, R, S int64
	_ = x
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 21580
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if l1 == r {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = i - j
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if O != -1 {
		goto g
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k != 0 {
		c = k
		goto c
	}
	l = 0
	P = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if P == -1 {
		c = l
		goto c
	}
	if 0 <= e {
		goto e
	}
	c = l
c:
	if i != j {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21584
	if c < f {
		goto i
	}
	o = c
j:
	if o+1 < 64 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21585
	g = Fn22911(m, 82593744)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21586
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn2336(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21587
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	p = Fn2336(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21589
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if h == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 145311628525568
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	q = Fn2337(m, h, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21590
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn2331(m, g, q, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = g
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 48
	return d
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
l:
	c = 0
	goto c
e:
	d = l0
	goto b
g:
	if !(1 <= e) {
		d = l1
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n != 0 {
		c = n
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if Q == -1 {
		goto l
	}
	goto e
h:
	if 0 < e {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21592
	H = Fn2338(m, l1, l0, 0-e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = H
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 21591
	R = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	S = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = Fn2333(m, R+S, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
	goto b
i:
	o = f
	goto j
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21593
	J = Fn2338(m, l0, l1, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = J
	goto b
}
func Fn2355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, b, z, g, h, A, i, B, C, d, e, D, E, j, f int32
	var F, G, H, I, k, l, n, o, p, q, r, s, t, u, v, w int32
	var c, J, K, L int32
	_ = x
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 21960
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = *(*int32)(unsafe.Add(a, _consts[43]))
	if h&g != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = h | 1
	Fn2302(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21961
	i = *(*int32)(unsafe.Add(a, _consts[44]))
	if i&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = i | 1
	Fn2364(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21962
	C = 0
	d = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l2 == C {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21963
	if d == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21964
	if e < 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D <= e {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+e<<2)))
	switch E + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		c = 0
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return c
a:
	return 0
e:
	Fn22930(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	w = 31
	c = l1>>(uint(w)%32) | int32(uint32(0-l1)>>(uint(w)%32))
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 21977
	v = l1 >> 31
	if l1^v-v+l0 < 6 {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21978
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 21975
	u = l1 >> 31
	if l1^u-u < 6 {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21976
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 21973
	t = l1 >> 31
	if l1^t-t < 5 {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21974
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 21972
	p = 31
	q = l1>>(uint(p)%32) | int32(uint32(0-l1)>>(uint(p)%32))
	r = 0
	if q < r {
		goto o
	}
	s = r
p:
	c = s
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 21970
	k = 31
	l = l1>>(uint(k)%32) | int32(uint32(0-l1)>>(uint(k)%32))
	n = 0
	if n < l {
		goto q
	}
	o = n
r:
	c = o
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 21968
	goto c
h:
	j = 0
	if l1 == j {
		c = j
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 21965
	f = Fn22911(m, 82581424)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21966
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	G = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn1605(m, f, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21967
	Fn22925(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	o = l
	goto r
o:
	s = q
	goto p
}
func Fn2519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, b, w, x, y, z, A, l, i, B, n, o, c, d, p int32
	var C, q, D, j, r, e, f, g, E, F, G, H, h, I, J, K int32
	var L, s, t, N, O, P, Q, k, R, S, T int32
	_ = u
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3214
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if l1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3215
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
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
e:
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-857) < 4294967286 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3215
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	o = l1
	c = l
g:
	d = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3216
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if c == 0 {
		goto b
	}
	if c == d {
		k = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3217
	p = Fn1709(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3218
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3220
	q = Fn1709(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p < q {
		goto h
	}
	j = q
i:
	if j < 1 {
		goto j
	}
	r = 0
	e = r
	f = r
k:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3223
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3224
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E <= f {
		goto d
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32((g+13)&-2+e))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	G = Fn1917(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3226
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3227
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if I <= f {
		goto d
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32((h+13)&-2+e))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3228
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	K = Fn1917(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = G - K
	if s != 0 {
		k = s
		goto c
	}
	t = f + 1
	if j != t {
		e = e + 2
		f = t
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3221
	N = Fn1709(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3222
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	P = Fn1709(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = N - P
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return k
f:
	i = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3215
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if i == 0 {
		goto b
	}
	o = i
	c = n
	goto g
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	j = p
	goto i
}
func Fn2722(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, b, w, h, x, y, z, A, n, B, C, D, d, i, j int32
	var o, p, q, e, E, f, g, c, F, r, G, H, I, J, K, s int32
	var t, k, L, N, l, O, P, Q, R, S, T int32
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == u {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106601
	l = h
e:
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+72))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return R
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 106592
	x = Fn25510(m, 82575928)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn22907(m, x, 8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = base.I32_div_s(l0-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106593
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == n {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, _consts[47]))
	if o != 0 {
		q = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106594
	p = 83594916
	*(*int32)(unsafe.Add(a, _consts[47])) = p
	q = p
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106595
	e = Fn23071(m, q, j, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 1
	g = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106596
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106597
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if F <= f+-1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+g)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106598
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106599
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G <= f {
		goto c
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = base.I32_div_s(c-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	s = 4
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4+g+s))) = r
	t = g + s
	if t != 28 {
		f = f + 1
		g = t
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106601
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k != 0 {
		l = k
		goto e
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
a:
	return 0
c:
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
func Fn2723(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, b, w, h, x, y, z, A, n, B, C, D, d, i, j int32
	var o, p, q, e, E, f, g, c, F, r, G, H, I, J, K, s int32
	var t, k, L, N, l, O, P, Q, R, S, T int32
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == u {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106591
	l = h
e:
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+72))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return R
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 106582
	x = Fn25510(m, 82575928)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn22907(m, x, 8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = base.I32_div_s(l0-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106583
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == n {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, _consts[48]))
	if o != 0 {
		q = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106584
	p = 83595072
	*(*int32)(unsafe.Add(a, _consts[48])) = p
	q = p
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106585
	e = Fn23071(m, q, j, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 1
	g = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106586
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106587
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if F <= f+-1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+g)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106588
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106589
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G <= f {
		goto c
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = base.I32_div_s(c-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	s = 4
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4+g+s))) = r
	t = g + s
	if t != 28 {
		f = f + 1
		g = t
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106591
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k != 0 {
		l = k
		goto e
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
a:
	return 0
c:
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
func Fn2899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, b, w, x, y, z, e, A, B, f, C, D, g, d, E int32
	var h, F, i, j, k, l, n, G, o, H, I, p, q, r, s, J int32
	var t, K, L, N, O, P, c, Q, R int32
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if l1 == u {
		goto e
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = y + z<<3
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	if A&-2 == 3960 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54722
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	f = *(*int32)(unsafe.Add(a, _consts[49]))
	if f&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = f | 1
	Fn2850(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54723
	D = 0
	g = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if l0 == D {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54724
	d = Fn2891(m, l0, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < h {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != F {
		goto d
	}
	c = l0
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return c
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
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 54721
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54729
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if N&-2 == 3960 {
		c = l1
		goto b
	}
	O = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		c = O
		goto b
	}
a:
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54725
	j = 0
	k = d - i
	if k < j {
		goto i
	}
	l = 7
j:
	n = *(*int32)(unsafe.Add(a, _consts[51]))
	if n&1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = n | 1
	Fn2849(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54726
	o = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	H = Fn2900(m, l0, base.I64_extend_i32_s(l-k), o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54727
	p = 0
	q = i - d
	if q < p {
		goto l
	}
	r = 7
m:
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	if s&1 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = s | 1
	Fn2849(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54728
	t = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	K = Fn2901(m, l0, base.I64_extend_i32_s(r-q), t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
	goto b
i:
	l = j
	goto j
l:
	r = p
	goto m
}
func Fn3198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, c, k, u, v, w, x, y, z, g, A, d, l int32
	var n, B, C, D, o, p, E, h, F, i, G, e, H, I, J, f int32
	var K, L, N, O, j, P, Q, R, q, S, T, U, V int32
	_, _, _ = C, L, Q
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 55285
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if l2 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55287
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+128))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		h = u
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	d = A - k
	if g < d {
		goto d
	}
	l = 1
	if g-d < l {
		h = l
		goto c
	}
	n = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55300
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	C = Fn1844(m, l2, k, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 1
	p = n + o
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p < E-d {
		n = p
		goto e
	}
	h = o
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return h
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 55288
	i = Fn22911(m, 82620576)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55289
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	e = Fn22911(m, 82569200)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55290
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55291
	J = *(*int32)(unsafe.Add(a, _consts[53]))
	f = Fn1572(m, e, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55292
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55293
	L = Fn1626(m, f, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55294
	O = *(*int32)(unsafe.Add(a, _consts[54]))
	j = Fn1572(m, f, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	Q = Fn1626(m, j, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55297
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = Fn1573(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55298
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	Fn1605(m, i, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55299
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, i)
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
}
func Fn3317(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var l, r, b, s, t, u, v, w, x, c, y, n, z, f, A, B int32
	var g, C, o, p, e, D, h, E, F, i, G, q, H, j, I, J int32
	var d, K, k, L, N, O, P, Q int32
	l = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56129
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	if l1 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56130
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+136))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56131
	c = Fn2879(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56132
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = *(*int32)(unsafe.Add(a, _consts[55]))
	if n&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = n | 1
	Fn3285(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56134
	f = Fn2895(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56135
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56136
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn2894(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = base.I32_rem_s(g-B+2, int32(7))
	if o < 0 {
		goto f
	}
	p = -3
g:
	e = p + o
	if g <= e {
		goto h
	}
	D = base.I32_div_s(g+(e^-1), int32(7))
	h = D + 1
	if e == -3 {
		d = h
		goto c
	}
	if h != 53 {
		d = h
		goto c
	}
	if e != -2 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56137
	E = Fn2889(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		d = 53
		goto c
	}
i:
	d = 1
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return base.I64_extend_i32_s(d)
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56143
	k = Fn22911(m, 82644576)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56144
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	N = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn1605(m, k, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56145
	Fn22925(m, k)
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
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56138
	i = Fn2907(m, c, 180)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56140
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	q = Fn2904(m, i, -1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56141
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	j = Fn3294(m, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56142
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+32))
	d = J
	goto c
f:
	p = 4
	goto g
}
func Fn3454(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, l, v, w, x, d, y, z, e, A, B, f, g int32
	var C, h, D, i, E, F, n, o, G, p, H, I, j, J, k, K int32
	var q, r, L, N, O, c, P int32
	_ = s
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if l0 == l1 {
		goto d
	}
	l = 0
	if l1 == l {
		c = l
		goto c
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = w + x<<3
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	switch y&-2 + -4082 {
	case 0:
		goto e
	default:
		c = v
	case 2:
		goto f
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 48
	return c
d:
	c = 1
	goto c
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 81523
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J&-2 != 4082 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81524
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	q = l1
h:
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81526
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if j == 0 {
		goto b
	}
	L = Fn3042(m, j, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = L
	goto c
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 81516
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z&-2 != 4084 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	f = l1
	g = b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81518
	C = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 830453401518081
	h = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h == C {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if D != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81519
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	E = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if E&1 != 0 {
		goto l
	}
	Fn2865(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81520
	n = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	o = Fn3421(m, f, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81522
	if i == p {
		goto b
	}
	H = Fn3042(m, i, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto d
	}
k:
	c = 0
	goto c
i:
	e = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81517
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e
	g = B
	goto j
a:
	return 0
g:
	k = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81524
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if k == 0 {
		goto b
	}
	q = k
	goto h
}
func Fn3665(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, b, z, c, e, A, B, d, C, k, l, D, n, h, i int32
	var f, E, o, g, F, p, G, q, r, s, H, t, I, u, v, w int32
	var J, j, K, L, N, O, P int32
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	if l1 < x {
		goto e
	}
	if l2 < l1 {
		goto e
	}
	if l1 == l2 {
		goto d
	}
	c = base.I32_div_s(l2, int32(32))
	e = int32(uint32(l1) >> 5)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l2 <= A {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4351
	Fn3664(m, l0, c+1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if e == c {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4352
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4353
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C <= e {
		goto c
	}
	k = e << 2
	l = (d+15)&-4 + k
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = int32(int64(D) | int64(int32(-1)<<(uint(l1)%32)))
	n = e + 1
	if c <= n {
		goto h
	}
	h = n
	i = k + 4
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4355
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4356
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E <= h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32((f+15)&-4+i))) = -1
	o = h + 1
	if c != o {
		h = o
		i = i + 4
		goto i
	}
h:
	if l2&31 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4357
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4358
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if F <= c {
		goto c
	}
	p = (g+15)&-4 + c<<2
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	q = 0
	r = base.I32_rem_s(l2, int32(32))
	if r != 0 {
		goto j
	}
	s = q
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = G | s
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return
c:
	Fn22930(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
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
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4364
	j = Fn22911(m, 82571680)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4365
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn1610(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4366
	Fn22925(m, j)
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4360
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4361
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H <= e {
		goto c
	}
	t = (d+15)&-4 + e<<2
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 0
	v = l2 - c<<5
	if v != 0 {
		goto l
	}
	w = u
m:
	*(*int32)(unsafe.Add(a, uint32(t))) = I | w&(int32(-1)<<(uint(l1)%32))
	goto d
j:
	s = int32(base.Ui32(int32(-1)) >> (uint(q-r) % 32))
	goto k
l:
	w = int32(base.Ui32(int32(-1)) >> (uint(u-v) % 32))
	goto m
}
func Fn3914(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, l, n, o, p, q, r, f, s, t, u, v, w int32
	var e, x, y, z, A, c, B, C, D, E, F, G, H, I, J, d int32
	var K, L, N, O, g, P, Q, R, S, h, T, U, V, W, X, Y int32
	var Z, aa, ab, ac int32
	_ = U
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2742
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l1 == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2743
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+116))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = l + q
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f <= s {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2744
	Fn3915(m, l0, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2745
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+104))
	e = m.T0[w].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2747
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+224))
	c = m.T0[A].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2748
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2749
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+108))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2750
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+104))
	d = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2751
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2752
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+116))
	g = m.T0[O].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2753
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+140))
	h = m.T0[S].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2754
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	U = Fn3462(m, l0, g, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2749
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+108))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto e
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn4070(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, c, n, o, e, f, b, d, p, g, h, i, q, r, s int32
	var t, u, j, v, w int32
	k = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 15951508537344
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if l1 == k {
		Fn22909(m)
		a = m.M
		w = m.ExcPending
		if w != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		o = 0
		e = *(*int32)(unsafe.Add(a, _consts[1]))
		f = *(*int32)(unsafe.Add(a, _consts[2]))
		b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		d = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		if d == o {
			u = base.I32_div_s(l0-f, int32(2048))
			j = 0
			*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(j)
			*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
			if b == j {
				*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
			}
		} else {
			p = base.I32_div_s(d-f, int32(2048))
			g = 0
			*(*uint8)(unsafe.Add(a, uint32(e+p))) = uint8(g)
			*(*int32)(unsafe.Add(a, uint32(d)+24)) = b
			h = *(*int32)(unsafe.Add(a, _consts[1]))
			i = *(*int32)(unsafe.Add(a, _consts[2]))
			if b == g {
				s = base.I32_div_s(l0-i, int32(2048))
				t = 0
				*(*uint8)(unsafe.Add(a, uint32(h+s))) = uint8(t)
				*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
			} else {
				q = base.I32_div_s(b-i, int32(2048))
				r = 0
				*(*uint8)(unsafe.Add(a, uint32(h+q))) = uint8(r)
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
			}
		}
		v = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = c + 16
		return
	}
}
func Fn4087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, u, b, v, d, l, w, n, e, f, o, h, x, p, y, g int32
	var i, q, z, A, r, B, j, C, D, s, E, F, G, t, H, I int32
	var J, c, K, L int32
	k = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if l1 == k {
		c = k
		goto a
	}
	d = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l + w<<3
	e = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if uint32(e+-6367) < 658 {
		c = d
		goto a
	}
	if uint32(e+-7027) < 1262 {
		c = d
		goto a
	}
	if uint32(e+-4351) < 2014 {
		c = d
		goto a
	}
	if uint32(e+-8291) < 4294960502 {
		c = d
		goto a
	}
	if uint32(e+-1507) < 2 {
		c = d
		goto a
	}
	if uint32(e+-1513) < 2456 {
		c = d
		goto a
	}
	if uint32(e+-3971) < 376 {
		c = d
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 17082
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if uint32(f+-6367) < 658 {
		goto b
	}
	if uint32(f+-7027) < 1262 {
		goto b
	}
	if uint32(f+-4351) < 2014 {
		goto b
	}
	if uint32(f+-8291) < 4294960502 {
		goto b
	}
	if uint32(f+-1507) < 2 {
		goto b
	}
	if uint32(f+-1513) < 2456 {
		goto b
	}
	if uint32(f+-3971) < 376 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	g = l1
	i = o
	q = l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17084
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(q+z<<3)+116))
	r = m.T0[A].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17086
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if i == 0 {
		goto d
	}
	j = Fn3385(m, i, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17087
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17088
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+140))
	t = m.T0[G].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17089
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	I = Fn3990(m, s, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if I != 0 {
		c = 1
		goto a
	}
f:
	c = 0
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return c
d:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17083
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if h == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	g = h
	i = p
	q = y
	goto e
c:
	return 0
}
func Fn4136(m *base.Module, l0 int32) {
	a := m.M
	var s, t, b, u, d, c, v, w, x, f, g, y, z, A, B, n int32
	var h, C, D, E, F, G, e, o, i, H, p, I, J, K, L, N int32
	var O, j, P, q, Q, R, S, T, r, k, U, V, W, l, X, Y int32
	var Z, aa int32
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == s {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155469
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f != 0 {
		goto e
	}
	g = c
f:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = base.I32_div_s(g-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+A))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		goto g
	}
	h = c
h:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = base.I32_div_s(h-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+E))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = f
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F + -1
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != e {
		goto i
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == o {
		p = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	H = *(*int32)(unsafe.Add(a, uint32(i)+16))
	p = H
j:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = base.I32_div_s(l0-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N + -1
b:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155474
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k != r {
		U = 0
		V = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = V
		W = *(*int32)(unsafe.Add(a, uint32(k)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = W
		m.G0 = b + 32
		return
	}
d:
	Fn22909(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 155475
	l = Fn22911(m, 82587408)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155476
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	Fn1610(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155477
	Fn22925(m, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = f
	goto f
g:
	h = n
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != O {
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if e == j {
		q = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155473
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = P
k:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = base.I32_div_s(l0-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	goto b
a:
	return
}
func Fn4285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, b, j, k, g, A, e, c, B, C, D, E, F, G, h int32
	var H, I, J, K, L, N, l, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, f, ab, ac, ad, ae, d, af, n, ag, o, p, ah int32
	var q, i, ai, r, aj, s, t, u, ak, al, am, v, w, an, ao int32
	var x int64
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if l3 < l2 {
		v = j
		w = y
		goto d
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33705
	k = l3 + l2
	g = base.I32_div_s(k, int32(2))
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33706
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	if k < -1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A <= g {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4+g<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33707
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn22911(m, 82682144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33708
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33709
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+116))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33711
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+140))
	l = m.T0[N].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33713
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = base.I32_div_s(c-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33714
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	T = Fn4285(m, l0, l1, l2, g+-1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33715
	Z = Fn4285(m, l0, l1, g+1, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = base.I32_div_s(c-ac, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ab+ad))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 33716
	ae = m.G0
	d = ae - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if n == f {
		o = f
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+24))
	o = ag
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p == 0 {
		q = f
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+24))
	q = ah
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 86632
	i = 1
	ai = Fn1636(m, o, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai + i
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r == 0 {
		t = i
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)+28))
	s = aj + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	t = s
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ak + t
h:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[0])) = al
	m.G0 = d + 16
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	v = am
	w = c
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return w
c:
	Fn22930(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn4312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, l, b, n, o, p, c, q, r, e, s, t, d, u, v, f int32
	var i, g, w, x, y, j, z, A, B, C, k, D, E, F, G, H int32
	var I, J, K int32
	h = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 103379
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 == h {
		e = h
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(c+-6367) < 658 {
		goto a
	}
	if uint32(c+-7027) < 1262 {
		goto a
	}
	if uint32(c+-4351) < 2014 {
		goto a
	}
	if uint32(c+-8291) < 4294960502 {
		goto a
	}
	if uint32(c+-1507) < 2 {
		goto a
	}
	if uint32(c+-1513) < 2456 {
		goto a
	}
	if 375 < uint32(c+-3971) {
		e = l1
		goto e
	}
a:
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	e = q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103380
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if l2 == 0 {
		f = h
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(d+-6367) < 658 {
		goto b
	}
	if uint32(d+-7027) < 1262 {
		goto b
	}
	if uint32(d+-4351) < 2014 {
		goto b
	}
	if uint32(d+-8291) < 4294960502 {
		goto b
	}
	if uint32(d+-1507) < 2 {
		goto b
	}
	if uint32(d+-1513) < 2456 {
		goto b
	}
	if 375 < uint32(d+-3971) {
		f = l2
		goto f
	}
b:
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	f = u
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103381
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103383
	g = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if e == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+116))
	j = m.T0[y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103385
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if f == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+116))
	k = m.T0[C].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103387
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if g == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, g, j, k)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 32
		return H
	}
c:
	return 0
d:
	Fn22909(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4318(m *base.Module, l0 int32) {
	a := m.M
	var u, v, b, w, c, x, y, f, l, n, z, A, g, B, C, D int32
	var h, i, o, E, d, F, p, q, r, G, s, e, H, t, I, J int32
	var j, K, L, N, k, O, P, Q, R int32
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 776452777705475
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == u {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if x != y {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180783
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180784
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	z = Fn4302(m, c, l, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180785
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if h == g {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180787
	if i == 0 {
		goto b
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(l0)+36)))
	d = Fn4298(m, i, o, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180788
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180789
	r = 0
	Fn1608(m, d, r, p, r, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180790
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e != s {
		H = *(*int32)(unsafe.Add(a, uint32(e)+28))
		t = H + 1
		*(*int32)(unsafe.Add(a, uint32(e)+28)) = t
		I = 0
		J = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
		m.G0 = b + 32
		return
	}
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 180794
	k = Fn22911(m, 82650384)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180795
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	Fn1610(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180796
	Fn22925(m, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 180791
	j = Fn22911(m, 82587408)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180792
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn1610(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180793
	Fn22925(m, j)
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
func Fn4381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, A, b, k, l, n, h, o, p, q, B, C, D, E, r, s int32
	var d, c, g, e, F, G, H, I, J, K, t, L, u, N, O, P int32
	var Q, v, w, x, i, y, z, R, j, S, T, U, V int32
	var W int64
	_ = B
	f = 0
	A = m.G0
	b = A - 208
	m.G0 = b
	k = b + 188
	l = b + 192
	n = -1
	h = f
	o = f
	p = f
	q = f
d:
	if n == 1 {
		d = h
		c = o
		g = p
		e = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 101809
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	Fn1612(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 8
	r = b + 8
	s = b + 4
	if s == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	d = b + 180
	c = k
	g = 0
	e = l
e:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 101810
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = Fn4379(m, l0, F, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 101811
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn1614(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 208
	return G
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto h
b:
	goto i
a:
	Q = int32(m.ExcTag)
	W = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Q == 0 {
		goto j
	}
	m.ExcPending = 1
k:
	return 0
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(K)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if g != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	L = 0
	u = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = L
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = 101812
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn1614(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 101813
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn22925(m, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn95(m, t, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
j:
	v = int32(W)
	m.G0 = b
	w = 4
	x = *(*int32)(unsafe.Add(a, uint32(v+w)))
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	y = b + w
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if z == 0 {
		goto c
	}
	if y == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R == y {
		goto m
	}
	j = 0
n:
	if j != 0 {
		S = *(*int32)(unsafe.Add(a, uint32(b)+204))
		T = *(*int32)(unsafe.Add(a, uint32(b)+200))
		U = *(*int32)(unsafe.Add(a, uint32(b)+196))
		n = j
		h = U
		o = T
		p = x
		q = S
		goto d
	}
	Fn95(m, i, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	j = z
	goto n
}
func Fn4398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, L, b, f, y, s, c, N, g, O, z, A, B, t, h, i int32
	var d, j, P, Q, u, R, S, T, U, V, e, v, C, W, k, l int32
	var D, X, E, F, Y, w, Z, n, G, o, aa, x, H, p, ab, I int32
	var q, r, ac, ad int32
	var J int64
	K = 0
	L = m.G0
	b = L - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == K {
		goto j
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 8057
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	if s == y {
		goto b
	}
	c = s
k:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8058
	g = (N + -1) & l2
	if g < 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O <= g {
		goto a
	}
	z = (c+15)&-4 + g<<2
	A = c
	B = c
l:
	t = 0
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	if h == t {
		w = t
		goto f
	}
	i = A
	d = h
	j = B
m:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if P != 0 {
		k = i
		l = j
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if Q != l2 {
		k = i
		l = j
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l1 == u {
		v = i
		C = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8060
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+80))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l1, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if U == 0 {
		goto o
	}
	v = e
	C = e
n:
	if c != C {
		n = v
		goto g
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if W != 0 {
		E = v
		F = c
		goto h
	}
	w = d
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Z
	r = w
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 48
	return r
a:
	Fn22930(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8061
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8062
	aa = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aa < 1 {
		goto a
	}
	x = 0
	H = *(*int32)(unsafe.Add(a, uint32((o+15)&-4)))
	if H == x {
		q = f
		r = x
		goto e
	}
	p = H
p:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ab != 0 {
		goto q
	}
	q = f
	r = p
	goto e
g:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 8057
	if n == G {
		goto b
	}
	c = n
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8058
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < Y {
		A = E
		B = F
		goto l
	}
	goto a
r:
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if h == X {
		w = t
		goto f
	}
	E = k
	F = l
	goto h
c:
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if D != 0 {
		i = k
		d = D
		j = l
		goto m
	}
	goto r
o:
	if c != e {
		n = e
		goto g
	}
	k = e
	l = c
	goto c
d:
	return 0
i:
	q = f
	r = x
	goto e
q:
	I = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if I != 0 {
		p = I
		goto p
	}
	goto i
	goto i
}
func Fn4859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, b, i, q, r, s, t, c, u, v, w, x, j, y, f int32
	var z, d, k, A, B, l, C, g, D, E, F, G, H, I, J, K int32
	var L, h, n, e, N int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	if l3+-1 <= l1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38828
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38829
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+104))
	c = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38830
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+104))
	j = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l2, l1+1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38831
	if base.B2i32(c&64512 == 55296) == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38832
	if base.B2i32(j&64512 == 56320) == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38833
	f = Fn22907(m, 82491784, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = (f + 13) & -2
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(j)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(c)
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if k < 1 {
		goto f
	}
	if k == 1 {
		h = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38834
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c&65535&64512 == 55296 {
		goto g
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	h = A
d:
	n = h & 65535
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2
	e = n
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38840
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38841
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+104))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		e = J
		goto b
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38837
	g = Fn22911(m, 82571680)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38838
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1610(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38839
	Fn22925(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38835
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if base.B2i32(B&64512 == 56320) == 0 {
		h = l
		goto d
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38836
	n = l<<10&1047552 | C&1023 + 65536
	goto h
}
func Fn5432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, c, f, y, z, d, e, A, o, p, g, B, C int32
	var D, E, F, h, i, G, q, r, k, l, j, H, n, s, I, J int32
	var K, L, t, N, O int32
	var u int64
	_ = J
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 796381425958917
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = Fn22911(m, 82744928)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185423
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if c == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z == 0 {
		t = v
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185424
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	e = Fn22911(m, 82744672)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185425
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185426
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185427
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185429
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+100))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, g, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185430
	if h == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	q = G + -1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185431
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if i == r {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185432
	if k == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185433
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185435
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if n == 0 {
		goto a
	}
	s = Fn15189(m, n, H, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185437
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	if l == 0 {
		goto a
	}
	J = Fn5372(m, l, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if 0 < q {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = base.B2i32(0 < L)
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 48
	return t
b:
	return 0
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
}
func Fn5467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, p, b, q, r, j, c, s, t, u, v, e, k, w, x, l int32
	var f, y, z, A, B, C, n, d, D, E, F, g, G, H, I, h int32
	var J, K, L, i, N, O, P, Q int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if r != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191241
	if l1 == 0 {
		goto b
	}
	if l3|l2 < 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j < l2 {
		goto c
	}
	if j-l2 < l3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191243
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if s != t {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191245
	Fn5459(m, c, l1, l2, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = v
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191247
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if e == 0 {
		goto b
	}
	w = Fn5454(m, e, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191249
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+100))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32))(m, f, l, y, w)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191251
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == n {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+28))
	E = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if D != E {
		e = d
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191258
	i = Fn22911(m, 82571424)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191259
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1610(m, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191260
	Fn22925(m, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191255
	h = Fn22911(m, 82572448)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191256
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1610(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191257
	Fn22925(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191252
	g = Fn22911(m, 82571424)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191253
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1610(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191254
	Fn22925(m, g)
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
func Fn5756(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, g, q, r, s, t, u, e, c, v, d, w, x int32
	var y, z, h, A, B, C, f, D, i, E, F, j, G, H, I, J int32
	var K, L, N, O, P, k, Q, R int32
	var l int64
	_, _, _ = n, H, L
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 53236119633924
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = *(*int32)(unsafe.Add(a, _consts[60]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = g | 1
	Fn5513(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12396
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12397
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	r = *(*int32)(unsafe.Add(a, _consts[61]))
	s = Fn2171(m, l0, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		k = l0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12399
	u = 0
	e = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == u {
		goto b
	}
	c = Fn5061(m, e, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12400
	d = Fn22911(m, 82590736)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12401
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 12402
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12403
	y = Fn5018(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12404
	h = Fn5012(m, c, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12405
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	B = Fn2050(m, h, 16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 12406
	f = Fn22911(m, 82575928)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12407
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	i = Fn1925(m, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12408
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1720(m, f, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12409
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn5024(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12410
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	H = Fn5008(m, c, d, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 12403
	J = Fn5018(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12411
	L = Fn5016(m, c, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12412
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	O = Fn1573(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = O
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return k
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
func Fn5901(m *base.Module) {
	a := m.M
	var b int32
	b = 0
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
	*(*int32)(unsafe.Add(a, _consts[100])) = b
	*(*int32)(unsafe.Add(a, _consts[101])) = b
	*(*int32)(unsafe.Add(a, _consts[102])) = b
	*(*int32)(unsafe.Add(a, _consts[103])) = b
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	*(*int32)(unsafe.Add(a, _consts[105])) = b
	*(*int32)(unsafe.Add(a, _consts[106])) = b
	*(*int32)(unsafe.Add(a, _consts[107])) = b
	*(*int32)(unsafe.Add(a, _consts[108])) = b
	*(*int32)(unsafe.Add(a, _consts[109])) = b
	*(*int32)(unsafe.Add(a, _consts[110])) = b
	*(*int32)(unsafe.Add(a, _consts[111])) = b
	*(*int32)(unsafe.Add(a, _consts[112])) = b
	*(*int32)(unsafe.Add(a, _consts[113])) = b
	*(*int32)(unsafe.Add(a, _consts[114])) = b
	*(*int32)(unsafe.Add(a, _consts[115])) = b
	*(*int32)(unsafe.Add(a, _consts[116])) = b
	Fn25600(m, 82765072, 54)
	a = m.M
	return
}
func Fn6092(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, g, p, q, r, h, s, t, u, c, v, w, x int32
	var y, z, A, B, d, e, C, D, E, F, i, G, H, I, f, J int32
	var K, L, j, N, O, P, Q, R, S, T, U, V, k, W, X, Y int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 72054
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = *(*int32)(unsafe.Add(a, _consts[117]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = g | 1
	Fn6136(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72055
	q = Fn25522(m, 82775192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = Fn1569(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72056
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	t = Fn25510(m, 83183456)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, 4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72057
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = Fn15630(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72058
	e = Fn22911(m, 83202184)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72059
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	D = *(*int32)(unsafe.Add(a, _consts[118]))
	E = *(*int32)(unsafe.Add(a, _consts[119]))
	Fn15624(m, e, 1, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72060
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	f = Fn22911(m, 83202184)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72061
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	K = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn15622(m, f, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = base.I32_div_s(c-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72062
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Q = Fn15631(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = base.I32_div_s(c-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72063
	k = Fn15228(m, h, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72064
	Fn9042(m, l0, k)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = Y
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6893(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var v, w, b, x, g, y, d, i, j, k, l, c, z, h, e, A int32
	var n, B, f, C, o, p, D, E, q, F, G, H, I, J, r, s int32
	var t, u, K, L, N int32
	v = 0
	w = m.G0
	b = w - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	base.MemoryFill(m, b+28, v, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189268
	g = Fn22911(m, 82803536)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189269
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189270
	c = Fn6894(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189271
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = Fn22911(m, 83039216)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189272
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189273
	n = Fn12026(m, h, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189274
	if c != 0 {
		o = n
		goto c
	}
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
c:
	p = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	q = 2048
	F = base.I32_div_s(c-E, q)
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = base.I32_div_s(c-I, q)
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(p)
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189278
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	Fn6895(m, g, l, k, j, i, c, s, u, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 64
	return g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189275
	f = Fn22911(m, 83039216)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189276
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189277
	if c == 0 {
		goto b
	}
	o = f
	goto c
}
func Fn6914(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, c, Y int32
	var Z int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 203709
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203710
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = *(*int32)(unsafe.Add(a, _consts[121]))
	h = Fn1714(m, l0, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203711
	j = *(*int32)(unsafe.Add(a, _consts[122]))
	k = Fn1714(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203712
	n = *(*int32)(unsafe.Add(a, _consts[123]))
	o = Fn1714(m, l0, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203713
	q = *(*int32)(unsafe.Add(a, _consts[124]))
	r = Fn1714(m, l0, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203714
	t = *(*int32)(unsafe.Add(a, _consts[125]))
	u = Fn1714(m, l0, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203715
	w = *(*int32)(unsafe.Add(a, _consts[126]))
	x = Fn1714(m, l0, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203716
	z = *(*int32)(unsafe.Add(a, _consts[127]))
	A = Fn1714(m, l0, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203717
	C = *(*int32)(unsafe.Add(a, _consts[128]))
	D = Fn1714(m, l0, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203718
	F = *(*int32)(unsafe.Add(a, _consts[129]))
	G = Fn1714(m, l0, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203719
	I = *(*int32)(unsafe.Add(a, _consts[130]))
	J = Fn1714(m, l0, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203720
	L = *(*int32)(unsafe.Add(a, _consts[131]))
	N = Fn1714(m, l0, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto l
	}
	c = 0
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
	return c
e:
	Fn22909(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = *(*int32)(unsafe.Add(a, _consts[132]))
	c = X
	goto b
a:
	return 0
d:
	W = *(*int32)(unsafe.Add(a, _consts[133]))
	c = W
	goto b
f:
	V = *(*int32)(unsafe.Add(a, _consts[134]))
	c = V
	goto b
g:
	U = *(*int32)(unsafe.Add(a, _consts[135]))
	c = U
	goto b
h:
	T = *(*int32)(unsafe.Add(a, _consts[136]))
	c = T
	goto b
i:
	S = *(*int32)(unsafe.Add(a, _consts[137]))
	c = S
	goto b
j:
	R = *(*int32)(unsafe.Add(a, _consts[138]))
	c = R
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, _consts[139]))
	c = Q
	goto b
l:
	P = *(*int32)(unsafe.Add(a, _consts[140]))
	c = P
	goto b
}
func Fn7056(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, b, s, j, f, t, u, v, k, w, c, x, l, g, n int32
	var y, h, o, i, z, e, A, B, C, D, p, E, d, F, G, H int32
	var I, J, K, L, N, O int32
	var P, Q, R float64
	q = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 202836
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if l1 == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202837
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+184))
	k = m.T0[v].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202839
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if f == 0 {
		goto b
	}
	c = Fn6875(m, f, j, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202841
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == l {
		goto b
	}
	n = Fn6753(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202843
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if h == 0 {
		goto b
	}
	i = Fn6753(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202845
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if i == 0 {
		goto b
	}
	e = Fn17739(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202847
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+108))
	p = m.T0[D].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202848
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	d = Fn6906(m, n, o, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202849
	if c == 0 {
		goto b
	}
	P = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202850
	if d == 0 {
		goto b
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202851
	Fn6907(m, d, P, Q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202852
	R = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn6907(m, d, float64(12), R)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202853
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+120))
	m.T0[K].(func(*base.Module, int32, int32))(m, l1, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 48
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
func Fn7067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, A, b, B, g, c, C, D, E, e, F, o, G, p, h, i int32
	var H, I, J, q, r, s, K, f, L, N, O, d, P, Q, j, R int32
	var S, T, U int32
	var t, u, v, k, V, w, l, x, y, z, W, X float64
	n = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 866346443210754
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == n {
		goto b
	}
	c = Fn3477(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201713
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201714
	t = float64(0)
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(D < E) == 0 {
		y = t
		z = t
		goto d
	}
	u = float64(0)
	v = u
	k = u
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201715
	e = Fn3478(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201718
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	p = G << 3
	h = *(*int32)(unsafe.Add(a, uint32(o+p)+16))
	if uint32(h+-7665) < 168 {
		goto c
	}
	if uint32(h+-7835) < 4294965232 {
		goto c
	}
	if 1785 < uint32(h+-5855) {
		q = e
		r = o
		s = p
		goto f
	}
c:
	i = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	q = i
	r = J
	s = I << 3
f:
	K = *(*int32)(unsafe.Add(a, uint32(r+s)+228))
	f = m.T0[K].(func(*base.Module, int32, int32) int32)(m, q, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201719
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	V = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201714
	w = *(*float64)(unsafe.Add(a, uint32(f)+16))
	if base.F64_gt(w, k) != 0 {
		goto g
	}
	l = k
h:
	x = base.F64_add(v, V)
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if N < O {
		v = x
		k = l
		goto e
	}
	y = x
	z = l
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 201720
	d = Fn22911(m, 83101624)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201721
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn13485(m, d, y, z)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201722
	j = Fn22911(m, 82797704)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201723
	X = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn6766(m, j, d, base.F64_mul(W, float64(0.5)), float64(0), X)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
	l = w
	goto h
}
func Fn7078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, b, k, l, n, e, w, x, y, d, z, f, A, h, B int32
	var C, c, D, E, F, G, H, g, I, J, K, L, o, N, p, i int32
	var O, q, P, Q, j, R, S, T, U, V, r, s, W int32
	var X, Y, t float64
	_ = u
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l != 0 {
		r = k
		s = l
		goto c
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126173
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == n {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+228))
	d = m.T0[y].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126174
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn13013(m, l1, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126175
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	h = Fn22911(m, 83323040)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126176
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn18648(m, h, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126177
	c = Fn22911(m, 83081160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126178
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126180
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+148))
	m.T0[K].(func(*base.Module, int32, int32))(m, g, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126182
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if c == o {
		goto b
	}
	Fn13005(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126184
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if f == p {
		goto b
	}
	i = Fn13023(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126185
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126186
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if d == q {
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(d)+8))
	t = base.F64_sub(X, Y)
	if base.F64_gt(t, float64(0)) == 0 {
		j = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126188
	P = Fn6770(m, d, base.F64_add(t, float64(5)), float64(0))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = P
d:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = base.I32_div_s(l0-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = j
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	r = V
	s = j
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return s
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
a:
	return 0
}
func Fn7347(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, q, b, r, s, t, u, f, v, g, j, w, h, k, d, x int32
	var y, z, A, e, B, C, D, E, l, F, c, G, n, H, I, o int32
	var J, K, L, N, O, P, Q, R, S int32
	var p int64
	i = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 883470477819909
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 205700
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+184))
	f = m.T0[u].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 205702
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto b
	}
	j = Fn6602(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 205704
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if h == 0 {
		goto b
	}
	d = Fn6602(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 205706
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+224))
	e = m.T0[A].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 205708
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+104))
	l = m.T0[E].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 205709
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	c = Fn6906(m, j, k, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 205710
	n = Fn7345(m, l0, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 205711
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 205712
	Fn6911(m, c, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 205713
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = Fn7346(m, l0, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 205714
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	Fn6911(m, c, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 205715
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+120))
	m.T0[P].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 48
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
a:
	return
}
func Fn7455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, s, b, t, f, g, u, v, w, x, i, d, y, c, z, e int32
	var j, A, B, C, k, D, E, F, G, H, l, n, I, J, o, K int32
	var L, N, p, q, O, P, Q, R, S, T, U, V int32
	var r int64
	var W float64
	h = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 804460259442694
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == h {
		goto b
	}
	g = Fn17649(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187304
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	v = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if v&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187306
	x = 0
	i = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if g == x {
		goto b
	}
	d = Fn17680(m, g, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 187307
	c = Fn22911(m, 82827584)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187308
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(j)
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	k = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187309
	if d == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187310
	W = Fn17892(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187311
	H = 0
	l = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if e == H {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187312
	n = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187313
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	I = Fn12318(m, l2, d, l, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = base.I32_div_s(c-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187314
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	p = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	q = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	O = Fn12318(m, l2, d, p, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = base.I32_div_s(c-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 48
	return c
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
}
func Fn7508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, o, b, p, q, r, s, h, t, u, v, w, i, j, c, x int32
	var k, y, z, A, B, C, l, D, E, d, F, G, H, I, e, J int32
	var K, L, N, O, P, n, Q, R, S, T, U, f, V, W, X, Y int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 210536
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210537
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210538
	j = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if l3 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210539
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	c = Fn6202(m, l3, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = base.I32_div_s(l0-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210541
	if c == k {
		goto b
	}
	B = Fn9669(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210542
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	D = Fn6203(m, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		n = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210543
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn6602(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210545
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+224))
	e = m.T0[I].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210547
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+104))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = O
d:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = base.I32_div_s(l0-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 210548
	f = Fn22911(m, 82573472)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210549
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn1610(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210550
	Fn22925(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7575(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, q, b, r, s, t, u, g, v, h, j, w, d, k, e, x int32
	var y, z, A, f, B, C, D, E, l, F, c, G, n, H, I, o int32
	var J, K, L, N, O, P, Q, R, S int32
	var p int64
	i = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 906680481087493
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211104
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+184))
	g = m.T0[u].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211106
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	j = Fn6602(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211107
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211108
	k = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	e = Fn6602(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211110
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+224))
	f = m.T0[A].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211112
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+104))
	l = m.T0[E].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211113
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	c = Fn6906(m, j, k, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211114
	n = Fn7576(m, l0, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211115
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211116
	Fn6911(m, c, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211117
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = Fn7577(m, l0, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211118
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	Fn6911(m, c, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211119
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+120))
	m.T0[P].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 48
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
a:
	return
}
func Fn7894(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var l, n, b, o, p, q, r, s, g, t, u, c, v, w, x, y int32
	var z, A, B, C, D, E, F, G, h, H, I, d, J, K, L, N int32
	var O, P, Q, R, S, T, e, U int32
	var i float64
	var j, k, f int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	i = base.F64_abs(l1)
	if base.F64_eq(l1, float64(0)) != 0 {
		goto b
	}
	if base.F64_lt(i, float64(0.01)) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183256
	p = Fn7895(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return e
b:
	if base.F64_lt(i, float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	f = base.I64_trunc_sat_f64_s(l1)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if base.F64_ne(l1, base.F64_convert_i64_s(f)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183257
	r = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if r&1 != 0 {
		goto g
	}
	Fn4157(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183258
	g = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	t = Fn25510(m, 82571160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183259
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = Fn2076(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183260
	C = *(*int32)(unsafe.Add(a, _consts[147]))
	D = Fn2193(m, g, C, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		e = D
		goto c
	}
a:
	return 0
d:
	if base.F64_gt(l1, float64(0)) != 0 {
		goto h
	}
	j = int64(-9223372036854775807 - 1)
i:
	if base.F64_ne(l1, l1) != 0 {
		goto j
	}
	k = j
k:
	f = k
	goto e
h:
	j = 9223372036854775807
	goto i
j:
	k = 0
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183261
	F = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if F&1 != 0 {
		goto l
	}
	Fn4157(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183262
	h = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	H = Fn25510(m, 82571160)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = Fn22907(m, H, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183263
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	K = Fn1980(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = base.I32_div_s(d-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183264
	R = *(*int32)(unsafe.Add(a, _consts[148]))
	S = Fn2193(m, h, R, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = S
	goto c
}
func Fn7901(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var l, n, b, o, p, q, r, s, g, t, u, c, v, w, x, y int32
	var z, A, B, C, D, E, F, G, h, H, I, d, J, K, L, N int32
	var O, P, Q, R, S, T, e, U int32
	var i float64
	var j, k, f int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	i = base.F64_abs(l1)
	if base.F64_eq(l1, float64(0)) != 0 {
		goto b
	}
	if base.F64_lt(i, float64(0.01)) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183629
	p = Fn7895(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return e
b:
	if base.F64_lt(i, float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	f = base.I64_trunc_sat_f64_s(l1)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if base.F64_ne(l1, base.F64_convert_i64_s(f)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183630
	r = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if r&1 != 0 {
		goto g
	}
	Fn4157(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183631
	g = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	t = Fn25510(m, 82571160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183632
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = Fn2076(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183633
	C = *(*int32)(unsafe.Add(a, _consts[147]))
	D = Fn2193(m, g, C, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		e = D
		goto c
	}
a:
	return 0
d:
	if base.F64_gt(l1, float64(0)) != 0 {
		goto h
	}
	j = int64(-9223372036854775807 - 1)
i:
	if base.F64_ne(l1, l1) != 0 {
		goto j
	}
	k = j
k:
	f = k
	goto e
h:
	j = 9223372036854775807
	goto i
j:
	k = 0
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183634
	F = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if F&1 != 0 {
		goto l
	}
	Fn4157(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183635
	h = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	H = Fn25510(m, 82571160)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = Fn22907(m, H, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183636
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	K = Fn1980(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = base.I32_div_s(d-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183637
	R = *(*int32)(unsafe.Add(a, _consts[148]))
	S = Fn2193(m, h, R, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = S
	goto c
}
func Fn8097(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var l, n, b, o, p, q, r, s, g, t, u, c, v, w, x, y int32
	var z, A, B, C, D, E, F, G, h, H, I, d, J, K, L, N int32
	var O, P, Q, R, S, T, e, U int32
	var i float64
	var j, k, f int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	i = base.F64_abs(l1)
	if base.F64_eq(l1, float64(0)) != 0 {
		goto b
	}
	if base.F64_lt(i, float64(0.01)) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183082
	p = Fn7895(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return e
b:
	if base.F64_lt(i, float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	f = base.I64_trunc_sat_f64_s(l1)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if base.F64_ne(l1, base.F64_convert_i64_s(f)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183083
	r = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if r&1 != 0 {
		goto g
	}
	Fn4157(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183084
	g = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	t = Fn25510(m, 82571160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183085
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = Fn2076(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183086
	C = *(*int32)(unsafe.Add(a, _consts[147]))
	D = Fn2193(m, g, C, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		e = D
		goto c
	}
a:
	return 0
d:
	if base.F64_gt(l1, float64(0)) != 0 {
		goto h
	}
	j = int64(-9223372036854775807 - 1)
i:
	if base.F64_ne(l1, l1) != 0 {
		goto j
	}
	k = j
k:
	f = k
	goto e
h:
	j = 9223372036854775807
	goto i
j:
	k = 0
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183087
	F = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if F&1 != 0 {
		goto l
	}
	Fn4157(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183088
	h = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	H = Fn25510(m, 82571160)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = Fn22907(m, H, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183089
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	K = Fn1980(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = base.I32_div_s(d-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183090
	R = *(*int32)(unsafe.Add(a, _consts[148]))
	S = Fn2193(m, h, R, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = S
	goto c
}
func Fn8141(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var l, n, b, o, p, q, r, s, g, t, u, c, v, w, x, y int32
	var z, A, B, C, D, E, F, G, h, H, I, d, J, K, L, N int32
	var O, P, Q, R, S, T, e, U int32
	var i float64
	var j, k, f int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	i = base.F64_abs(l1)
	if base.F64_eq(l1, float64(0)) != 0 {
		goto b
	}
	if base.F64_lt(i, float64(0.01)) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183239
	p = Fn7895(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return e
b:
	if base.F64_lt(i, float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	f = base.I64_trunc_sat_f64_s(l1)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if base.F64_ne(l1, base.F64_convert_i64_s(f)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183240
	r = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if r&1 != 0 {
		goto g
	}
	Fn4157(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183241
	g = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	t = Fn25510(m, 82571160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183242
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = Fn2076(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183243
	C = *(*int32)(unsafe.Add(a, _consts[147]))
	D = Fn2193(m, g, C, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		e = D
		goto c
	}
a:
	return 0
d:
	if base.F64_gt(l1, float64(0)) != 0 {
		goto h
	}
	j = int64(-9223372036854775807 - 1)
i:
	if base.F64_ne(l1, l1) != 0 {
		goto j
	}
	k = j
k:
	f = k
	goto e
h:
	j = 9223372036854775807
	goto i
j:
	k = 0
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183244
	F = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if F&1 != 0 {
		goto l
	}
	Fn4157(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183245
	h = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	H = Fn25510(m, 82571160)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = Fn22907(m, H, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183246
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	K = Fn1980(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = base.I32_div_s(d-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183247
	R = *(*int32)(unsafe.Add(a, _consts[148]))
	S = Fn2193(m, h, R, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = S
	goto c
}
func Fn8164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, b, w, c, x, y, d, z, A, B, C, n, f, i, e int32
	var D, j, E, k, F, G, H, g, o, I, J, K, p, h, L, N int32
	var l, q, O, P, r, Q, R, S, s, T, U int32
	var t int64
	_, _, _, _ = u, J, L, R
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 544159471501316
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	c = Fn22911(m, 82646704)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126698
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn3419(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126699
	d = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126700
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126701
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126702
	B = Fn1709(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 1 {
		goto e
	}
	n = 0
	f = n
	i = n
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126703
	e = Fn1702(m, l0, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	if e == 34 {
		h = e
		goto c
	}
	if e != 39 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126704
	j = Fn1573(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126706
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	k = Fn2179(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126708
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	G = Fn1708(m, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		h = 39
		goto c
	}
d:
	if e == f {
		goto g
	}
	g = f
h:
	if e != l1 {
		h = g
		goto c
	}
	if g != 0 {
		h = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126709
	o = Fn1573(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126711
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if c == 0 {
		goto b
	}
	J = Fn3413(m, c, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	l = p
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126702
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	q = i + 1
	O = Fn1709(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if q < O {
		f = l
		i = q
		goto f
	}
	if l != 0 {
		s = 0
		goto j
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126713
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	r = Fn1573(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126715
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if c == 0 {
		goto b
	}
	R = Fn3413(m, c, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = c
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return s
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126712
	L = Fn1586(m, d, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = h
	goto i
g:
	g = 0
	goto h
}
func Fn8852(m *base.Module) {
	a := m.M
	var n, o, b, p, q, r, d, s, t, u, v, e, w, h, x, y int32
	var z, i, A, B, C, c, D, E, F, G, H, I, J, f, g, K int32
	var L, N, j, O, P, Q, R, S, T, U, V, W, k, X, Y, Z int32
	var aa int32
	var l int64
	_, _ = n, Z
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 363792319905796
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = Fn25510(m, 82575928)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = Fn22907(m, q, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84703
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	u = Fn3469(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = u
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 84704
	e = Fn22911(m, 82886776)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84705
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	h = *(*int32)(unsafe.Add(a, _consts[151]))
	if h&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = h | 1
	Fn8852(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84706
	y = Fn25522(m, 82886776)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = Fn1569(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84707
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	B = Fn25510(m, 83183456)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = Fn22907(m, B, 3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84708
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	E = Fn15630(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	f = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84709
	g = Fn22911(m, 83202184)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84710
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	L = *(*int32)(unsafe.Add(a, _consts[149]))
	Fn15622(m, g, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = base.I32_div_s(c-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84711
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	R = Fn15631(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84712
	k = Fn15228(m, i, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84713
	Fn9042(m, e, k)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		Z = 0
		*(*int32)(unsafe.Add(a, _consts[152])) = e
		aa = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = aa
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, r, s, e, t, u, d, v, w, x, y int32
	var z, A, B, C, D, E, F, f, G, g, H, j, I, J, h, K int32
	var i, L, k, N, O, P, Q, R, S, T, U, V int32
	var l int64
	_, _, _, _, _, _ = n, x, z, C, E, Q
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 202103981080580
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47057
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47058
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47059
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	s = *(*int32)(unsafe.Add(a, _consts[153]))
	e = Fn15667(m, l2, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47060
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	u = *(*int32)(unsafe.Add(a, _consts[154]))
	d = Fn15667(m, l2, u, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47061
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	w = *(*int32)(unsafe.Add(a, _consts[155]))
	x = Fn1723(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47062
	z = Fn1723(m, c, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47063
	B = *(*int32)(unsafe.Add(a, _consts[156]))
	C = Fn1723(m, c, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47064
	E = Fn1723(m, c, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47065
	f = Fn8857(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47067
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn5061(m, f, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47069
	if g == j {
		goto b
	}
	I = Fn5022(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto e
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47070
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn8857(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47072
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	i = Fn5061(m, h, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47074
	if i == k {
		goto b
	}
	N = Fn5022(m, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 47075
	P = *(*int32)(unsafe.Add(a, _consts[157]))
	Q = Fn1723(m, c, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 47076
	S = Fn1573(m, c)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = U
		m.G0 = b + 32
		return S
	}
a:
	return 0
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
}
func Fn8903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, b, s, c, t, u, v, f, w, x, j, y, z, A, d int32
	var B, g, h, C, i, D, k, e, E, l, F, G, n, H, I, J int32
	var K, L, N, O, o, P, Q int32
	var p int64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 362916146577412
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	c = Fn22911(m, 82896264)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84499
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	u = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if u&1 != 0 {
		goto c
	}
	Fn9060(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84500
	f = Fn22911(m, 82646704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84501
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn3419(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 84502
	if l2 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84503
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	d = Fn21010(m, l2, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84504
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84505
	h = Fn20799(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84507
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	i = Fn19197(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84508
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84510
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if g == 0 {
		goto b
	}
	e = Fn15345(m, g, k, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84511
	if e == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84512
	F = Fn15346(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84513
	n = Fn15347(m, e, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84514
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if l1 == 0 {
		goto b
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+72)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84515
	J = Fn9059(m, c, d, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = J
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return o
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 84516
	L = *(*int32)(unsafe.Add(a, _consts[159]))
	N = Fn8458(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = N
	goto e
}
func Fn9518(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, g, c, v, w, x, y, k, z, l, n, A, o int32
	var B, h, p, C, i, D, E, F, j, G, q, d, H, I, e, J int32
	var K, L, f, N, r, O, P, Q, R, S, T, U, V int32
	_, _, _ = K, O, Q
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 672819511820291
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == s {
		goto b
	}
	c = Fn3618(m, g, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156656
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-4977) < 2 {
		l = c
		goto c
	}
	k = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	l = k
c:
	n = Fn5544(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156657
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	o = Fn1583(m, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156659
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	p = Fn3631(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156660
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	i = Fn9516(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if i != 0 {
		goto d
	}
	q = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156663
	d = Fn22911(m, 82569200)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156664
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156665
	e = Fn1572(m, d, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156666
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156667
	K = Fn1586(m, e, 32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156668
	f = Fn1572(m, e, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156669
	if f == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156670
	O = Fn1586(m, f, 32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156671
	Q = Fn2225(m, f, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 156672
	S = Fn1573(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return S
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156661
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	E = Fn5825(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156662
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+16))
	q = base.B2i32(E == G)
	goto e
}
func Fn9915(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, u, b, v, w, x, y, i, z, j, A, k, B, g, c, C int32
	var l, n, d, D, o, p, q, e, E, f, F, G, H, I, r, J int32
	var s, K, L, N, O, P, Q int32
	var t int64
	var R, S float64
	h = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 754866272075781
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if l1 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175757
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+184))
	i = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175758
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	j = Fn9916(m, l0, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175759
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	k = Fn13052(m, l1, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175761
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	c = Fn12079(m, g, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175763
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if n == 0 {
		goto b
	}
	d = Fn9910(m, b, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175764
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	e = Fn13751(m, q, p, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175765
	f = Fn22911(m, 83039216)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175766
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if d == 0 {
		goto b
	}
	R = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175767
	S = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = S
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175769
	if c == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+192))
	r = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175771
	if e == s {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+148))
	m.T0[N].(func(*base.Module, int32, int32))(m, e, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 48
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
func Fn10590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, b, D, i, d, E, F, G, f, H, n, I, J, K, L int32
	var N, e, j, O, o, p, q, P, g, Q, r, R, S, k, T, U int32
	var V, W int32
	var s int64
	var t, u, v, c, X, h, w, x, l, y, z, A float64
	B = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 66855460929541
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == B {
		goto b
	}
	d = Fn3477(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15567
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15568
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F < G {
		goto f
	}
	t = float64(0)
	z = t
	A = t
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15577
	k = Fn22911(m, 83101624)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15578
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn13485(m, k, A, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 48
	return k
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
a:
	return 0
f:
	u = float64(0)
	v = u
	c = u
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15569
	f = Fn3478(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15570
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	n = 0
	if f == n {
		e = n
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if 4294967293 < uint32(K+-3645) {
		e = f
		goto d
	}
	L = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = L
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15571
	j = Fn22911(m, 82967896)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15572
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15573
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15574
	Fn10585(m, j, o, p, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15575
	g = Fn10588(m, j, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15576
	if g == r {
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(g)+16))
	h = *(*float64)(unsafe.Add(a, uint32(g)+8))
	if base.F64_ne(c, c) != 0 {
		x = c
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
	l = h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15568
	y = base.F64_add(v, X)
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if R < S {
		v = y
		c = l
		goto h
	}
	z = y
	A = l
	goto g
e:
	l = x
	goto i
c:
	if base.F64_ge(c, h) != 0 {
		goto j
	}
	w = h
k:
	x = w
	goto e
j:
	w = c
	goto k
}
func Fn11029(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, n, b, o, h, d, p, q, r, e, g, s, t, u, v, w int32
	var x, c, y, z, A, k, B, C, D, l, E, F, G, H, I, f int32
	var J, K, L, i, N, O, P, Q int32
	j = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 679257667796996
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == j {
		goto b
	}
	d = Fn3477(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158153
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158154
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(q < r) == 0 {
		goto c
	}
	e = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158155
	g = Fn3478(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158156
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967287 < uint32(v+-6029) {
		c = g
		goto f
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
f:
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158157
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158158
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+132))
	k = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158159
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	C = Fn11759(m, e, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C < 1 {
		f = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158161
i:
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+132))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158154
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J < K {
		e = f
		goto d
	}
	if f == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return f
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 158162
	i = Fn22911(m, 82591976)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158163
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	Fn1610(m, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158164
	Fn22925(m, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158161
	if c == l {
		goto b
	}
	goto i
e:
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158161
		*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158157
	goto b
}
func Fn11030(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, n, b, o, h, d, p, q, r, e, g, s, t, u, v, w int32
	var x, c, y, z, A, k, B, C, D, l, E, F, G, H, I, f int32
	var J, K, L, i, N, O, P, Q int32
	j = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 679317797339140
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == j {
		goto b
	}
	d = Fn3477(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158167
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158168
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(q < r) == 0 {
		goto c
	}
	e = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158169
	g = Fn3478(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158170
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967287 < uint32(v+-6029) {
		c = g
		goto f
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
f:
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158171
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158172
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+108))
	k = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158173
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	C = Fn11759(m, e, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if -1 < C {
		f = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158175
i:
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+108))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158168
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J < K {
		e = f
		goto d
	}
	if f == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return f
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 158176
	i = Fn22911(m, 82591976)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158177
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	Fn1610(m, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158178
	Fn22925(m, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158175
	if c == l {
		goto b
	}
	goto i
e:
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158175
		*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158171
	goto b
}
func Fn11130(m *base.Module, l0 float64, l1 float64, l2 float64) int32 {
	a := m.M
	var k, l, b, n, c, o, p, q, e, r, s, t, f, u, v, w int32
	var x, y, g, z, A, B int32
	var h, d, i, j float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 192848
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = Fn12007(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if base.F64_eq(l2, float64(0)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192849
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192850
	h = float64(0)
	Fn12013(m, c, h, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192851
	d = base.F64_mul(l2, float64(0.5))
	i = base.F64_sub(l0, d)
	Fn12015(m, c, i, float64(0))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192852
	e = Fn22911(m, 83102656)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192853
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = d
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192854
	Fn12153(m, c, e, d, float64(0), float64(1))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192855
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn12015(m, c, l0, base.F64_sub(l1, d))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192856
	f = Fn22911(m, 83102656)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192857
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = l1
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192858
	Fn12153(m, c, f, d, float64(0), float64(1))
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = 192859
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn12015(m, c, float64(0), l1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return c
	}
a:
	return 0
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192860
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192861
	j = float64(0)
	Fn12013(m, c, j, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192862
	Fn12015(m, c, l0, float64(0))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192863
	Fn12015(m, c, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 192864
	goto d
}
func Fn11288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, j, g, y, z, d, k, A, B, C, D, E, e int32
	var F, l, h, G, f, n, H, I, J, K, L, N, o, c, p, q int32
	var i, O, P, Q, r, R, s, S, t, T, U int32
	var V, W float64
	var u int64
	_ = v
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if j != 0 {
		o = j
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156692
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = *(*int32)(unsafe.Add(a, _consts[160]))
	if y != z {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 156693
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	k = Fn11777(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156695
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+100))
	V = m.T0[D].(func(*base.Module, int32, int32) float64)(m, d, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	e = l1
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F + 1
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156697
	if e == l {
		goto a
	}
	h = Fn2906(m, e, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156698
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	n = Fn11777(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156700
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if f == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+100))
	W = m.T0[K].(func(*base.Module, int32, int32) float64)(m, f, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if base.F64_lt(W, base.F64_add(V, float64(16))) != 0 {
		e = h
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = N
d:
	if 1 <= o {
		goto c
	}
	t = l1
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return t
a:
	Fn22909(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = l1
	p = 0
h:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156701
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == q {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int32)(unsafe.Add(a, _consts[161]))
	if O != Q {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156703
	if c == 0 {
		goto a
	}
	u = 7
j:
	r = Fn2906(m, c, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	s = p + 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if s < S {
		c = r
		p = s
		goto h
	}
	t = r
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1
	goto c
b:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156705
	if c == 0 {
		goto a
	}
	u = 1
	goto j
}
func Fn12633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, b, s, e, g, t, u, v, w, c, x, f, y, h, i int32
	var z, A, B, C, D, E, j, d, F, k, l, G, H, I, J, n int32
	var K, L, N, O, P, Q, R, S, T, U, V, W int32
	var o, p int64
	var X float64
	q = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e == q {
		goto c
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191656
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191657
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+212))
	m.T0[v].(func(*base.Module, int32, int32))(m, l1, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191658
	c = Fn22911(m, 83111256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191659
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = Fn22911(m, 82750104)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191660
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	Fn5598(m, f, h, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191661
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = base.I32_div_s(c-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191662
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	d = Fn22911(m, 83111256)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191663
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = base.I32_div_s(d-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191664
	X = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	n = Fn13840(m, d, X)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191665
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191666
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+120))
	m.T0[O].(func(*base.Module, int32, int32))(m, l1, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Q == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191667
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+216))
	m.T0[T].(func(*base.Module, int32))(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 48
	return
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
a:
	return
}
func Fn12734(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, j, e, c, s, t, u, v, f, w, x int32
	var g, y, h, z, A, i, B, C, D, E, F, G, k, H, d, I int32
	var J, K, L, N, O, P, Q int32
	var l int64
	_, _ = u, F
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 793701366366212
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l0 == n {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[163]))
	if l0 != q {
		goto c
	}
	j = 89364012
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184802
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184803
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184804
	u = Fn1586(m, c, 60)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184805
	f = Fn1572(m, c, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184807
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[165]))
	g = Fn1572(m, f, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184809
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184811
	if h != 0 {
		goto e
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
e:
	E = *(*int32)(unsafe.Add(a, _consts[166]))
	F = Fn1572(m, h, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184812
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	k = Fn1573(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184813
	d = Fn22911(m, 83069440)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184814
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	J = Fn398(m, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = base.I32_div_s(d-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184799
	i = Fn22911(m, 82591976)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184800
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	Fn1610(m, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184801
	Fn22925(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = *(*int32)(unsafe.Add(a, _consts[164]))
	if l0 != r {
		goto f
	}
	j = 89364008
	goto d
a:
	return 0
}
func Fn12878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, r, n, s, t, f, g, u, v, w, x, y, o, z int32
	var h, A, i, c, B, C, j, d, D, E, F, k, G, H, I, e int32
	var J, K, L, l, N, O, P int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 182356
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	n = *(*int32)(unsafe.Add(a, _consts[167]))
	if n&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = n | 1
	Fn12869(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182358
	t = 0
	f = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == t {
		goto b
	}
	g = Fn5061(m, f, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182360
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	v = Fn5022(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		e = 0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 182361
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182362
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	x = Fn1732(m, l1, 35)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182363
	o = Fn1732(m, l1, 62)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if o == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182364
	h = Fn1706(m, l1, x, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182366
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	i = 0
	c = Fn2190(m, h, 44, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182367
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= l2 {
		e = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182368
	if l2 <= -1 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l2<<2)))
	if j == 0 {
		e = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182370
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+176))
	k = m.T0[F].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182372
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	H = Fn12367(m, k, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return e
a:
	return 0
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 182373
	l = Fn22911(m, 82587408)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182374
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	Fn1610(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182375
	Fn22925(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn22930(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
}
func Fn13064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var g, q, b, r, s, t, u, v, w, x, c, y, l, z, A, B int32
	var n, h, d, o, e, f, i, C, D, E, F, G, H, j, p, I int32
	var J, K, L, k, N, O, P, Q, R int32
	g = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 154568
	if l6 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154570
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l6
	v = Fn1709(m, l6)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = base.I32_div_s(v, int32(2))
	c = Fn22907(m, 82492552, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = base.I32_div_s(l0-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154571
	if c == l {
		goto b
	}
	n = 0
	h = n
	d = n
	o = -1
	e = 1
	f = c
c:
	i = o + 1
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C <= i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154572
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if D <= i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32((f+15)&-4+h))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154573
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	E = Fn1702(m, l6, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154574
	G = Fn1702(m, l6, e+-1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154571
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j != 0 {
		h = h + 4
		d = d + E - G + 1
		o = i
		e = e + 2
		f = j
		goto c
	}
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
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 154577
	k = Fn22911(m, 82587408)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154578
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	O = *(*int32)(unsafe.Add(a, _consts[169]))
	Fn1605(m, k, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154579
	Fn22925(m, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn22930(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 154575
	if l7 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154576
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l7
	I = Fn1709(m, l7)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d != I {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return
}
func Fn13155(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var e, p, b, q, r, s, t, u, v, c, w, x, y, z, A, d int32
	var h, B, C, i, f, j, D, k, l, g, E, n, F, G, H int32
	var o int64
	var I, J, K, L float64
	e = 0
	p = m.G0
	b = p - 64
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 471617473871877
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if l1 == e {
		c = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if t&-2 == 4362 {
		c = l1
		goto c
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109808
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l6 == 0 {
		d = e
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(l6)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-5919) {
		d = l6
		goto d
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109809
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109810
	I = *(*float64)(unsafe.Add(a, uint32(c)+16))
	J = *(*float64)(unsafe.Add(a, uint32(c)+24))
	h = Fn13156(m, l2, l3, base.F64_add(l2, I), base.F64_add(l3, J))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109811
	if l5 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109812
	C = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 672119432151041
	f = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	if f == C {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109813
	Fn13137(m, j, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109814
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 672123727118337
	g = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	if g == k {
		goto b
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109815
	n = *(*int32)(unsafe.Add(a, uint32(g)+24))
	K = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	L = *(*float64)(unsafe.Add(a, uint32(c)+24))
	Fn13147(m, l5, n, l4, K, L, h, d, l2, l3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = G
		m.G0 = b + 64
		return
	}
a:
	return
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
func Fn13212(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, q, b, r, c, s, t, u, v, d, h, w, i, j, k, x int32
	var y, z, e, l, A, n, B, C, D, f, o, E, F, G, p, H int32
	var I, J, K, L int32
	g = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 462065466605570
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107584
	s = Fn1709(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 9 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107585
	u = Fn1702(m, c, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 35 {
		goto c
	}
	d = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107586
	h = Fn1702(m, c, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 4294967285 < uint32(h+-58) {
		goto f
	}
	if uint32(h&-33+-71) < 4294967290 {
		goto c
	}
f:
	i = d + 1
	if i == 9 {
		goto g
	}
	d = i
	goto e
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
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107588
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	l = Fn1706(m, e, 0, 7)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107589
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = Fn13236(m, b, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 107590
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107591
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	C = *(*int32)(unsafe.Add(a, _consts[170]))
	Fn13211(m, l1, C, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107593
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	o = Fn1703(m, f, 7)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107594
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	F = Fn2050(m, o, 16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107595
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	p = Fn13237(m, l0, base.F64_div(base.F64_convert_i32_s(F), float64(255)))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107596
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	I = *(*int32)(unsafe.Add(a, _consts[171]))
	Fn13211(m, l1, I, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107597
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = Fn13236(m, b, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 107598
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107599
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	y = *(*int32)(unsafe.Add(a, _consts[170]))
	Fn13211(m, l1, y, k)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto d
	}
a:
	return
}
func Fn13608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, c, t, d, u, e, v, f, w, h, x, i, y int32
	var j, z, k, A, l, B, n, C, o, D, E, F, g, G, H int32
	var p int64
	var I, J, K, L, N, O, P, Q, R, S, T, U float64
	q = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 776109180321797
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	c = Fn22911(m, 83102656)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	I = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	J = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = J
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180704
	d = Fn22911(m, 83102656)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	K = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	L = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	N = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(L, N)
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180706
	e = Fn22911(m, 83102656)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	O = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	P = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	R = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(Q, R)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_add(P, O)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180708
	f = Fn22911(m, 83102656)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	S = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	T = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	U = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = U
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_add(T, S)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180710
	h = Fn13590(m, c, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180711
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	i = Fn13590(m, d, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	j = Fn13590(m, e, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180713
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	k = Fn13590(m, f, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 180714
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180715
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	l = Fn13594(m, l1, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		g = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180716
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	n = Fn13594(m, l1, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n != 0 {
		g = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180717
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	o = Fn13594(m, l1, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o != 0 {
		g = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180718
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	E = Fn13594(m, l1, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 48
	return g
a:
	return 0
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
}
func Fn13938(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, s, t, u, v, c, w, x, y, d, z int32
	var e, A, i, B, C, D, j, E, f, F, g, G, H, I, k, J int32
	var K, L, l, N, h, O, P, Q, R int32
	_ = C
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 126743
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if l0 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126744
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	q = *(*int32)(unsafe.Add(a, _consts[172]))
	r = Fn2169(m, l0, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126745
	t = *(*int32)(unsafe.Add(a, _consts[173]))
	u = Fn2169(m, l0, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126746
	c = Fn22911(m, 82569200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126747
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126748
	y = *(*int32)(unsafe.Add(a, _consts[174]))
	d = Fn1572(m, c, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126750
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126752
	if e == i {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[173]))
	C = Fn1572(m, e, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 126753
	j = Fn1573(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126754
	f = Fn19209(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == 0 {
		l = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 126755
	g = Fn22911(m, 82575928)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126756
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	H = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if H&1 != 0 {
		goto e
	}
	Fn2562(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126757
	k = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	Fn2164(m, g, f, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 126758
	K = Fn19182(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = K
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return l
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 126759
	h = Fn22911(m, 82573472)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126760
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn1610(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126761
	Fn22925(m, h)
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
func Fn13994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, q, e, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, c, F, G, d, H, I, f int32
	var J, K, g, L, N, O, P, Q, R int32
	_, _, _ = v, A, L
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 166240
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l1 == h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 166241
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = Fn1709(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 166242
	n = Fn1709(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n <= l2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 166243
	p = Fn1702(m, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 92 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 166244
	e = l2 + 1
	r = Fn1702(m, l1, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 92 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 166245
	t = Fn1702(m, l1, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 32 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 166246
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 713690420609025
	x = Fn1703(m, l1, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	c = x
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 166248
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 166249
	F = Fn1709(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 1 {
		g = 0
		goto d
	}
	d = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 166250
	H = Fn1702(m, c, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 32 < H {
		g = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 166249
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = d + 1
	J = Fn1709(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if f < J {
		d = f
		goto f
	}
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 166251
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 713690420609025
	O = Fn1703(m, c, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 48
	return O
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 166247
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 713690420609025
	C = Fn1703(m, l1, l2)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		c = C
		goto e
	}
a:
	return 0
}
func Fn14258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, b, D, n, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, h, R, S, T, i, U, j, V, k, W, X int32
	var Y, o, p, c, Z, aa, d, q, r, s, e, t, u, v, f, w float64
	var x, y, g, z, A, l float64
	B = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101016
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	if l1 == B {
		goto k
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto l
	}
	o = *(*float64)(unsafe.Add(a, uint32(n)+8))
	if base.F64_ge(o, float64(0)) != 0 {
		c = o
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101017
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	E = *(*int32)(unsafe.Add(a, _consts[177]))
	F = Fn14257(m, l0, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto n
	}
	p = Y
o:
	c = p
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101018
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	H = *(*int32)(unsafe.Add(a, _consts[178]))
	I = Fn14257(m, l0, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101019
	K = *(*int32)(unsafe.Add(a, _consts[179]))
	L = Fn14257(m, l0, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101020
	O = *(*int32)(unsafe.Add(a, _consts[180]))
	P = Fn14257(m, l0, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101021
	h = Fn22911(m, 83045880)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101022
	Z = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = c
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = Z
	k = h
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 32
	return k
k:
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
n:
	p = float64(2)
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101026
	j = Fn22911(m, 83045880)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = float64(1)
	if base.F64_ne(f, f) != 0 {
		x = f
		goto g
	}
	if base.F64_ne(base.F64_div(float64(1), f), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	y = c
s:
	g = float64(1)
	if base.F64_ne(g, g) != 0 {
		A = g
		goto h
	}
	if base.F64_ne(base.F64_div(float64(1), g), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto d
	}
	l = c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101027
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = c
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_add(l, l)
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = base.F64_mul(y, float64(5))
	k = j
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101024
	i = Fn22911(m, 83045880)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = float64(1)
	if base.F64_ne(d, d) != 0 {
		r = d
		goto i
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto e
	}
	s = c
u:
	e = float64(1)
	if base.F64_ne(e, e) != 0 {
		u = e
		goto j
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto f
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto f
	}
	v = c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101025
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = c
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_mul(v, float64(5))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = s
	k = i
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101023
	S = Fn12180(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = S
	goto b
i:
	s = r
	goto u
e:
	if base.F64_ge(d, c) != 0 {
		goto w
	}
	q = c
x:
	r = q
	goto i
w:
	q = d
	goto x
j:
	v = u
	goto v
f:
	if base.F64_ge(e, c) != 0 {
		goto y
	}
	t = c
z:
	u = t
	goto j
y:
	t = e
	goto z
g:
	y = x
	goto s
c:
	if base.F64_ge(f, c) != 0 {
		goto A
	}
	w = c
B:
	x = w
	goto g
A:
	w = f
	goto B
h:
	l = A
	goto t
d:
	if base.F64_ge(g, c) != 0 {
		goto C
	}
	z = c
D:
	A = z
	goto h
C:
	z = g
	goto D
}
func Fn14505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, s, b, t, f, u, d, v, n, w, x, y, c, o, z, A int32
	var g, B, C, p, D, q, h, E, i, F, G, H, I, r, j, J int32
	var k, K, L, N, e, O, P int32
	l = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if l1 == l {
		e = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 100643
	f = Fn2179(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100645
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	d = Fn1740(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100646
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100647
	n = Fn1729(m, d, 58)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if n == -1 {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100648
	x = Fn1703(m, d, n+1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	o = *(*int32)(unsafe.Add(a, _consts[181]))
	if o&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = o | 1
	Fn14331(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100651
	A = 0
	g = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == A {
		goto b
	}
	B = Fn3475(m, g, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto f
	}
	e = 0
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return e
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
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, _consts[183]))
	if p != D {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100653
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if c == q {
		goto b
	}
	h = Fn1953(m, c, 110, 120)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100655
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	i = Fn1953(m, h, 115, 110)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100657
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	G = Fn1953(m, i, 120, 115)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
	goto c
g:
	I = *(*int32)(unsafe.Add(a, _consts[184]))
	if p != I {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100659
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if c == r {
		goto b
	}
	j = Fn1953(m, c, 101, 120)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100661
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	k = Fn1953(m, j, 119, 101)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100663
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	L = Fn1953(m, k, 120, 119)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = L
	goto c
}
func Fn14763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, B, b, C, g, d, D, c, e, p, q, r, s, E, t, F int32
	var u, f, G, v, H, w, h, I, x, i, J, y, j, K, z, k int32
	var l, n, A, L, N, O int32
	o = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 535758515470338
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == o {
		goto a
	}
	d = Fn14767(m, g, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124743
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if e != 0 {
		goto i
	}
	p = 43
j:
	if d == p {
		goto c
	}
	if e != 0 {
		goto k
	}
	q = 43
l:
	if d == q {
		goto c
	}
	if e != 0 {
		goto m
	}
	r = 61
n:
	if d == r {
		goto c
	}
	if e != 0 {
		goto o
	}
	s = 43
p:
	if d != s {
		goto q
	}
c:
	if l3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124745
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 0 {
		goto r
	}
	t = 43
s:
	if d == t {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124747
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 0 {
		goto t
	}
	u = 43
u:
	if d != u {
		f = 0
		goto v
	}
d:
	f = 1
v:
	if l4 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124749
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 0 {
		goto w
	}
	v = 43
x:
	if d == v {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124751
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H != 0 {
		goto y
	}
	w = 43
z:
	if f&base.B2i32(d == w) != 0 {
		goto f
	}
	if f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124757
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124759
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if h == x {
		goto a
	}
	k = 9575
	l = I
	n = h
h:
	if l&255 != 0 {
		goto A
	}
	A = 43
B:
	Fn14719(m, n, l1, l2, A)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
q:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return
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
b:
	return
i:
	p = 9578
	goto j
k:
	q = 9575
	goto l
m:
	r = 9552
	goto n
o:
	s = 9572
	goto p
r:
	t = 9575
	goto s
t:
	u = 9578
	goto u
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124761
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124763
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	if j == z {
		goto a
	}
	k = 9572
	l = K
	n = j
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124753
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124755
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	if i == y {
		goto a
	}
	k = 9578
	l = J
	n = i
	goto h
e:
	if f == 0 {
		goto g
	}
	goto f
w:
	v = 9572
	goto x
y:
	w = 9578
	goto z
A:
	A = k
	goto B
}
func Fn14813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, b, y, g, c, z, A, B, h, e, C, r, D, E, F int32
	var G, H, i, j, k, I, s, d, J, K, L, l, f, N, O, P int32
	var Q, R, S, n, o, t, T, p, U, V, q, W, X, u, Y, Z int32
	var v int64
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 558633511288836
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if l1 == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130069
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto b
	}
	c = Fn3477(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130070
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130071
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(A < B) == 0 {
		u = 0
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130072
	e = Fn3478(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	r = 0
	if e == r {
		i = r
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if 4294967293 < uint32(F+-6041) {
		i = e
		goto c
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = G
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130075
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	k = Fn14741(m, j, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130077
	if k == s {
		goto b
	}
	d = Fn3477(m, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130078
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130079
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(K < L) == 0 {
		q = h
		goto g
	}
	l = h
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130080
	f = Fn3478(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130081
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f != 0 {
		goto i
	}
	n = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130083
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto b
	}
	t = Fn14800(m, o, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130084
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if t < l {
		goto j
	}
	p = t
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130079
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if U < V {
		l = p
		goto h
	}
	q = p
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130071
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W < X {
		h = q
		goto f
	}
	u = q
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
	return u
b:
	Fn22909(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
i:
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+16))
	if 4294967289 < uint32(Q+-6047) {
		n = f
		goto d
	}
	R = Fn25607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = R
	goto d
j:
	p = l
	goto k
}
func Fn15859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, p, b, q, h, r, s, t, u, c, v, w, i, x, y, z int32
	var j, A, d, B, g, k, C, D, E, F, e, G, l, H, I, J int32
	var K, L, f, N, O, P, Q, R, S int32
	var n, T, U float64
	_ = o
	o = 0
	n = float64(0)
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 176889
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	h = Fn15815(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176890
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176891
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+192))
	c = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto c
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176892
	if c == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176893
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+184))
	j = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176894
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	d = Fn15854(m, l0, j, n, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176896
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	k = Fn12321(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176897
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+192))
	e = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176898
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	T = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176899
	U = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	l = Fn13684(m, T, U)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176901
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if e == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+120))
	m.T0[K].(func(*base.Module, int32, int32))(m, e, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176903
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+148))
	m.T0[P].(func(*base.Module, int32, int32))(m, f, c)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = R
		m.G0 = b + 32
		return
	}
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
func Fn15954(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, t, u, g, e, v, f, w, x, y, z, A, d int32
	var k, B, h, C, c, D, E, F, l, G, n, H, o, I, J, i int32
	var K, L, N, O int32
	var j, p int64
	_ = q
	q = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 578764023005190
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = Fn15955(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134756
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	e = Fn15761(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 134757
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134758
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f != 0 {
		goto e
	}
	d = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134759
	k = Fn13439(m, 12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134760
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	h = Fn22911(m, 83207752)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134761
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	c = Fn22911(m, 83215688)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134762
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134764
	E = Fn1709(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = Fn1706(m, d, 1, E+-1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134765
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	Fn15820(m, c, l, k, 1, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4612811918334230528
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134766
	Fn15758(m, h, c, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 48
	return h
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134767
	i = Fn22911(m, 82587408)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1610(m, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134769
	Fn22925(m, i)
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
e:
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-1) < 2 {
		d = f
		goto c
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto c
}
func Fn16012(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, u, v, f, c, w, d, l, x, y, z, A, B int32
	var g, n, C, h, D, i, E, F, G, e, H, I, J, K, L, o int32
	var N, p, O, q, P, Q, j, R, S, T, U int32
	var k int64
	_ = r
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 579653081235462
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	u = Fn16013(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134963
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = Fn15761(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 134964
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134965
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	l = 0
	if d == l {
		g = l
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-1) < 2 {
		g = d
		goto c
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134966
	n = Fn13439(m, 12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134967
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	h = Fn22911(m, 83207752)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134968
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	i = Fn22911(m, 83219840)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134969
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	F = Fn25510(m, 82575928)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = Fn22907(m, F, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = base.I32_div_s(e-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134970
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	o = Fn3469(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134971
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	Fn15887(m, i, o, n, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134972
	Fn15758(m, h, i, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 48
	return h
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134973
	j = Fn22911(m, 82587408)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134974
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1610(m, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134975
	Fn22925(m, j)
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
func Fn16034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, d, s, t, g, e, u, v, w, x, c int32
	var y, k, z, A, B, C, D, E, F, G, f, H, I, J, K, l int32
	var L, h, N, O, P, Q, R, S, T, U, V, W, X, i, Y, Z int32
	var j, aa, ab int32
	_, _ = n, Q
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 121851
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = Fn16033(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121852
	d = Fn22911(m, 82646704)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121853
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121855
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	e = Fn5528(m, g, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121857
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+224))
	c = m.T0[x].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121858
	if c == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121859
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+108))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		j = d
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121860
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	f = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121862
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if uint32(K+-4977) < 2 {
		h = f
		goto f
	}
	l = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	h = l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121863
	N = Fn5548(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[185]))
	if N == P {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121865
	if d == 0 {
		goto b
	}
	Q = Fn3413(m, d, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121859
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+108))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto e
	}
	j = d
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = b + 32
	return j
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121867
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	Y = Fn5528(m, i, l1)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		j = Y
		goto c
	}
a:
	return 0
}
func Fn16141(m *base.Module, l0 int32) float64 {
	a := m.M
	var o, p, b, q, h, r, d, s, t, u, c, v, w, x, y, z int32
	var A, B, C, D, e, E, F, G, H, i, I, f, g, J, j, K int32
	var L, N, O, P, Q, R, S, T int32
	var k, U, l, n float64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181349
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	h = *(*int32)(unsafe.Add(a, _consts[186]))
	if h&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[186])) = h | 1
	Fn16080(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181350
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181351
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181353
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+224))
	c = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181354
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181355
	w = *(*int32)(unsafe.Add(a, _consts[3]))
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
	n = float64(0)
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return n
a:
	return float64(0)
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
d:
	k = float64(0)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181356
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+104))
	e = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181358
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if uint32(H+-6265) < 2 {
		f = e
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
	f = i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181359
	g = Fn13573(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181360
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	j = Fn13574(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181362
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if g == 0 {
		goto b
	}
	U = Fn13602(m, g, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181355
	l = base.F64_add(k, U)
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+108))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		k = l
		goto f
	}
	n = l
	goto e
}
func Fn16159(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var p, q, b, r, h, s, t, u, v, w, x, c, y, z, A, B int32
	var d, C, i, D, E, F, G, H, f, I, J, K, e, L, N, O int32
	var P, Q, R, g, j, S, T, k, U, V, W, X, Y, Z, aa int32
	var l, ab, n, o float64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181677
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	h = *(*int32)(unsafe.Add(a, _consts[186]))
	if h&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[186])) = h | 1
	Fn16080(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181678
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181679
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+116))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 2 {
		o = float64(0)
		goto f
	}
	l = float64(0)
	c = 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181680
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+100))
	d = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, c+-1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181681
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	i = 0
	if d == i {
		f = i
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if uint32(F+-4653) < 2 {
		f = d
		goto b
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = G
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181682
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+100))
	e = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181684
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		g = y
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if uint32(P+-4653) < 2 {
		g = e
		goto c
	}
	Q = Fn25607(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = Q
c:
	j = Fn13525(m, f, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181685
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ab = Fn16147(m, j, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181679
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	n = base.F64_add(l, ab)
	k = c + 1
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+116))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if k < X {
		l = n
		c = k
		goto g
	}
	o = n
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	m.G0 = b + 32
	return o
a:
	return float64(0)
e:
	Fn22909(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16341(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, g, t, j, u, v, k, w, x, y, h, z, A int32
	var B, C, c, d, D, E, F, l, i, n, f, G, H, I, o, e int32
	var J, K, L, N, O, P, Q, R, S int32
	var p int64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 95743410962436
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	g = Fn22911(m, 82576512)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22293
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	j = Fn16332(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22294
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn1710(m, g, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22295
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	k = Fn1727(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	x = Fn25510(m, 82575928)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = Fn22907(m, x, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22297
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	A = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if A&1 != 0 {
		goto c
	}
	Fn2637(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22298
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == C {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22299
	d = Fn22911(m, 82569200)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22300
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22301
	Fn2635(m, c, d, 47, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l < 1 {
		goto d
	}
	i = (h + 15) & -4
	n = l
e:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 22302
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22303
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22304
	G = Fn1708(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22305
	Fn2635(m, c, d, 47, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	o = n + -1
	if o != 0 {
		i = i + 4
		n = o
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 22306
	e = Fn22911(m, 82610888)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22307
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	K = Fn1573(m, d)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[1]))
		P = *(*int32)(unsafe.Add(a, _consts[2]))
		Q = base.I32_div_s(e-P, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
		R = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = R
		m.G0 = b + 32
		return e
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
func Fn16357(m *base.Module) int32 {
	a := m.M
	var j, k, b, l, d, n, g, o, p, q, h, e, r, i, f, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, c, N, O int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 48174
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	d = 89442860
	n = *(*int32)(unsafe.Add(a, _consts[189]))
	g = Fn16342(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if g == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48175
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	p = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if p&1 != 0 {
		goto d
	}
	Fn4157(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48176
	h = *(*int32)(unsafe.Add(a, _consts[190]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	e = Fn2188(m, g, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48177
	if e == i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48178
	f = Fn1741(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if 762856271 < f {
		goto f
	}
	if f == -1711584601 {
		goto g
	}
	if f == -1135634617 {
		goto h
	}
	if f != -815169002 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48181
	t = *(*int32)(unsafe.Add(a, _consts[191]))
	u = Fn1714(m, e, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		c = d
		goto a
	}
	c = 89442816
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	m.G0 = b + 32
	return O
b:
	return 0
c:
	c = 89442828
	goto a
e:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48183
	I = *(*int32)(unsafe.Add(a, _consts[192]))
	J = Fn1714(m, e, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto c
	}
	c = d
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48182
	F = *(*int32)(unsafe.Add(a, _consts[193]))
	G = Fn1714(m, e, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		c = d
		goto a
	}
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48180
	C = *(*int32)(unsafe.Add(a, _consts[194]))
	D = Fn1714(m, e, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		c = d
		goto a
	}
	c = 89442820
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48179
	z = *(*int32)(unsafe.Add(a, _consts[195]))
	A = Fn1714(m, e, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		c = d
		goto a
	}
	c = 89442824
	goto a
f:
	if f == 762856272 {
		goto j
	}
	if f == 1323968732 {
		goto i
	}
	if f != 1353037633 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48184
	w = *(*int32)(unsafe.Add(a, _consts[196]))
	x = Fn1714(m, e, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		c = d
		goto a
	}
	c = 89442812
	goto a
}
func Fn16469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, s, b, t, u, v, w, g, x, y, z, h, A, B, C, D int32
	var E, i, F, j, G, k, H, d, l, c, I, J, K, L, N, n int32
	var e, O, o, p, P, Q, f, R, S, T, U, V, W int32
	var q int64
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150160
	g = Fn16467(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150161
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if l5 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150162
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	y = Fn17680(m, l5, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = base.I32_div_s(l0-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, _consts[197]))
	if D != E {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150163
	i = 89445652
	F = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if F&1 == 0 {
		k = i
		goto b
	}
	d = i
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150165
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	c = Fn17680(m, l5, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, _consts[197]))
	if J == K {
		f = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150166
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	L = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if L&1 != 0 {
		goto g
	}
	Fn18312(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150167
	n = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	e = Fn17680(m, l5, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	f = e
d:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = base.I32_div_s(l0-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
	return
a:
	return
e:
	Fn22909(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn18312(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = k
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150164
	j = 89445608
	G = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if G&1 != 0 {
		d = j
		goto c
	}
	k = j
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150168
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	P = Fn18264(m, c, e, o, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = P
	goto d
}
func Fn16595(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, d, o, p, e, q, r, s, c, t, g, u, v int32
	var w, x, y, z, A, B, f, C, D, E, F, h, G, i, j, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac int32
	_, _, _ = k, H, R
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 126008
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	d = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126009
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126011
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+224))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126012
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126013
	u = *(*int32)(unsafe.Add(a, _consts[3]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126014
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+104))
	f = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126016
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if 4294967293 < uint32(F+-4941) {
		i = f
		goto e
	}
	h = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	i = h
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126017
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	H = Fn1723(m, d, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126018
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+108))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126019
	Q = *(*int32)(unsafe.Add(a, _consts[200]))
	R = Fn1723(m, d, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126013
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+108))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Z = Fn1573(m, d)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ab
		m.G0 = b + 32
		return Z
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, r, b, s, c, t, u, f, v, w, x, d, y, k, l, z int32
	var e, A, B, C, g, D, h, E, n, F, G, H, I, J, o, K int32
	var L, N, O, i, P, Q, p, R, S int32
	var q int64
	_, _ = G, P
	j = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 541256073609221
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if l1 == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	t = *(*int32)(unsafe.Add(a, _consts[201]))
	if c == t {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[202]))
	if c == u {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	f = Fn22911(m, 83442056)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126023
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	w = Fn25510(m, 82575928)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = Fn22907(m, w, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126024
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126025
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = Fn5742(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126026
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	e = Fn22911(m, 82569200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126027
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	Fn1584(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126028
	C = *(*int32)(unsafe.Add(a, _consts[203]))
	g = Fn1572(m, e, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126030
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126032
	if h == n {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[204]))
	G = Fn1572(m, h, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126033
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	I = Fn1573(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = base.I32_div_s(d-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126034
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	Fn21184(m, f, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = f
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 48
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126036
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i == 0 {
		goto b
	}
	P = Fn3413(m, i, l1)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		p = 0
		goto d
	}
a:
	return 0
}
func Fn17017(m *base.Module, l0 int32) {
	a := m.M
	var l, x, b, y, e, f, z, g, A, B, d, h, n, C, D, o int32
	var E, F, G, p, c, H, q, r, I, s, J, K, L, i, N, t int32
	var j, O, u, k, P, Q, R int32
	var v, S, w float64
	_ = E
	l = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 636733196599300
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == l {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148253
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	v = Fn15477(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148255
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto b
	}
	A = Fn16417(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148256
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148257
	h = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	n = Fn1980(m, v)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148259
	D = 0
	o = *(*int32)(unsafe.Add(a, _consts[205]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if h == D {
		goto b
	}
	E = Fn4289(m, h, n, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(G)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148260
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	c = Fn17008(m, l0, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148261
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148262
	r = Fn16958(m, c, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148263
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+228))
	i = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, c, s, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148264
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148266
	S = *(*float64)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == 0 {
		goto b
	}
	w = base.F64_add(v, S)
	Fn16980(m, j, t, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148268
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if k == 0 {
		goto b
	}
	Fn16980(m, k, u, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return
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
	return
}
func Fn17167(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, b, t, j, u, c, v, d, w, k, x, e, y, z, A int32
	var B, g, C, h, i, D, l, E, f, F, n, G, o, H, p, I int32
	var J, K, L int32
	var q int64
	var N, O, P, Q float64
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 640315199324165
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if l1 == r {
		goto b
	}
	j = Fn13004(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149086
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	c = Fn17163(m, l0, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149087
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149088
	d = Fn16958(m, c, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149089
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if d == 0 {
		goto b
	}
	N = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149090
	O = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	k = Fn16970(m, N, O)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149092
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+148))
	m.T0[A].(func(*base.Module, int32, int32))(m, e, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149093
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	g = Fn17166(m, l0, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149094
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149096
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	P = Fn15477(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 149097
	l = Fn12062(m, P)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149099
	f = Fn16962(m, l1, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149101
	if g == n {
		goto b
	}
	Q = Fn15477(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149102
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = Fn12063(m, Q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149104
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if f == 0 {
		goto b
	}
	p = Fn16962(m, f, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149105
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	Fn16971(m, c, p, k, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 48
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
func Fn17688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, v, w, d, f, x, y, z, c, g, A, B, C int32
	var j, D, e, E, F, G, h, H, i, I, k, J, K, L, l, N int32
	var n, o, p, q, O, P, r, Q, R int32
	_ = K
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 45180
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = Fn17690(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		r = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45181
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45197
	n = d
e:
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 45198
	if l1 == 0 {
		goto b
	}
	p = o
	q = 45199
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	O = Fn19280(m, l1, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = O
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return r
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45182
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	x = *(*int32)(unsafe.Add(a, _consts[206]))
	y = Fn1952(m, f, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45183
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45185
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45186
	A = *(*int32)(unsafe.Add(a, _consts[206]))
	B = Fn1709(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = Fn1703(m, g, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45187
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	e = Fn22911(m, 82569200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45188
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45189
	G = *(*int32)(unsafe.Add(a, _consts[207]))
	h = Fn1572(m, e, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45191
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45193
	if i == k {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[208]))
	K = Fn1572(m, i, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 45194
	l = Fn1573(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45195
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l1 == 0 {
		goto b
	}
	p = l
	q = 45196
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45197
	if c == 0 {
		goto b
	}
	n = c
	goto e
}
func Fn17691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, u, v, h, i, w, d, x, y, z, e, A, B int32
	var C, j, D, k, E, F, l, G, H, n, I, J, f, o, c, p int32
	var g, K, L, q, N, O, P int32
	_ = B
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if l1 == r {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43649
	u = int32(*(*uint8)(unsafe.Add(a, _consts[210])))
	if u&1 != 0 {
		goto e
	}
	Fn19281(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43650
	h = *(*int32)(unsafe.Add(a, _consts[211]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn17688(m, l1, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43651
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43652
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43653
	z = *(*int32)(unsafe.Add(a, _consts[209]))
	e = Fn1572(m, d, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43655
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	B = Fn1572(m, e, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43656
	j = Fn1573(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43657
	k = Fn17689(m, l0, j, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k != 0 {
		c = k
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43658
	F = *(*int32)(unsafe.Add(a, _consts[209]))
	l = Fn17689(m, l0, F, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43659
	H = *(*int32)(unsafe.Add(a, _consts[212]))
	n = Fn17676(m, l0, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if n != 0 {
		c = n
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43660
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43661
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J <= 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43662
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if o != 0 {
		c = o
		goto c
	}
	q = 0
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return q
f:
	Fn22930(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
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
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43664
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == p {
		goto b
	}
	K = Fn12367(m, g, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		q = K
		goto g
	}
a:
	return 0
}
func Fn17921(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, b, u, c, h, d, v, i, n, w, x, y, e, z, o int32
	var j, A, f, B, k, p, l, C, q, D, E, F, G, g, H, r int32
	var I, J, K, L, N, O int32
	var P, Q, R, S float64
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 177085
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	if l2 == s {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177087
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto a
	}
	d = Fn12080(m, h, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177088
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+192))
	e = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177091
	if c == o {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177092
	Q = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn13684(m, P, Q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177094
	if j == 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	f = Fn13685(m, j, R)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177095
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177096
	S = *(*float64)(unsafe.Add(a, uint32(k)+24))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if f == p {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177097
	l = Fn12394(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177099
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto a
	}
	q = Fn12321(m, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177101
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+192))
	g = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177103
	if g == r {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+120))
	m.T0[K].(func(*base.Module, int32, int32))(m, g, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return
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
b:
	return
}
func Fn19010(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) int32 {
	a := m.M
	var r, s, b, t, c, u, v, d, w, x, e, y, z, f, A, B int32
	var C, D, E, F, G, o, p, q, k, H int32
	var g, h, l, i, n, j float64
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162369
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	c = Fn22911(m, 83108672)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162370
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = l2
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = float64(0)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162371
	g = Fn19017(m, c, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162372
	d = Fn22911(m, 83108672)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162373
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = l2
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = l1
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = float64(0)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162374
	h = Fn19017(m, d, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162375
	e = Fn22911(m, 83108672)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162376
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	l = float64(0)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = l2
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = l
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162377
	i = Fn19017(m, e, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162378
	f = Fn22911(m, 83108672)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	n = float64(0)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = n
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = l1
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = n
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162380
	j = Fn19017(m, f, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if base.F64_le(i, g) == 0 {
		goto b
	}
	if base.F64_le(i, h) == 0 {
		goto b
	}
	if base.F64_le(i, j) == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[213]))
	k = C
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return k
a:
	return 0
b:
	if base.F64_le(g, h) == 0 {
		goto d
	}
	if base.F64_le(g, i) == 0 {
		goto d
	}
	if base.F64_le(g, j) != 0 {
		D = *(*int32)(unsafe.Add(a, _consts[214]))
		k = D
		goto c
	}
d:
	if base.F64_le(j, g) == 0 {
		goto e
	}
	if base.F64_le(j, h) == 0 {
		goto e
	}
	if base.F64_le(j, i) != 0 {
		E = *(*int32)(unsafe.Add(a, _consts[215]))
		k = E
		goto c
	}
e:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[216]))
	if base.F64_le(h, j) != 0 {
		goto f
	}
	o = F
g:
	if base.F64_le(h, i) != 0 {
		goto h
	}
	p = 0
i:
	if base.F64_le(h, g) != 0 {
		goto j
	}
	q = 0
k:
	k = q
	goto c
f:
	o = G
	goto g
h:
	p = o
	goto i
j:
	q = p
	goto k
}
func Fn19758(m *base.Module, l0 int32) {
	a := m.M
	var p, q, b, r, h, s, t, i, u, o, v, j, w, c, x, y int32
	var d, z, e, k, A, B, C, D, E, l, f, F, G, H, I, J int32
	var n, g, K, L, N, O, P int32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 10900
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	h = Fn22911(m, 83382128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10901
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn21080(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 10902
	i = Fn22911(m, 82682920)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10903
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn4284(m, i, o)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10904
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn4303(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10906
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	c = Fn4323(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10907
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10908
	y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(0 < y) == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10909
	d = Fn4319(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10910
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10911
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	k = 0
	if e == k {
		l = k
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-1) < 2 {
		l = e
		goto c
	}
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = D
c:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10912
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		n = k
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if uint32(H+-1775) < 2 {
		n = f
		goto d
	}
	I = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = I
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10913
	g = Fn22911(m, 83382384)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10914
	Fn21080(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10908
	N = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < N {
		goto f
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return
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
func Fn20425(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o, p, d, q, r int32
	var s, t int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74577812127745
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+116))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if l <= h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17365
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17371
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17377
	d = Fn22911(m, 82587408)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17378
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17379
	Fn22925(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20939(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var o, y, b, z, j, f, A, B, C, D, p, E, q, c, F, G int32
	var H, r, g, I, s, J, K, L, N, O, k, P, h, Q, R, S int32
	var T, U, V, l, W, t, i, X, Y, Z, aa, ab, ac, n, ad, ae int32
	var af int32
	var d, e, u, v, w, ag, x float64
	o = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 772552947400706
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == o {
		goto b
	}
	f = Fn3618(m, j, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179877
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if uint32(D+-6721) < 2 {
		q = f
		goto h
	}
	p = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	q = p
h:
	c = Fn20477(m, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179878
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179879
	G = Fn3654(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 2 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179880
	r = 0
	g = Fn3652(m, c, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179882
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	s = 0
	if g == s {
		k = s
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if uint32(L+-1) < 2 {
		k = g
		goto d
	}
	N = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = N
d:
	d = Fn20935(m, l0, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179883
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn3652(m, c, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179885
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		l = r
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+16))
	if uint32(T+-1) < 2 {
		l = h
		goto e
	}
	U = Fn25607(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = U
e:
	e = Fn20935(m, l0, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if base.F64_ne(d, d) != 0 {
		v = d
		goto f
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	w = e
j:
	x = w
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ae
	m.G0 = b + 32
	return x
b:
	Fn22909(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179886
	t = 0
	i = Fn3652(m, c, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179888
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		n = t
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+16))
	if uint32(aa+-1) < 2 {
		n = i
		goto g
	}
	ab = Fn25607(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = ab
g:
	ag = Fn20935(m, l0, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = ag
	goto k
f:
	w = v
	goto j
c:
	if base.F64_le(d, e) != 0 {
		goto l
	}
	u = e
m:
	v = u
	goto f
l:
	u = d
	goto m
}
func Fn20940(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var o, y, b, z, j, e, A, B, C, D, p, E, q, d, F, G int32
	var H, r, f, I, s, J, K, L, N, O, k, P, g, Q, R, S int32
	var T, U, V, l, W, t, h, X, Y, Z, aa, ab, ac, n, ad, ae int32
	var af int32
	var c, i, u, v, w, ag, x float64
	o = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 772621666877442
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == o {
		goto b
	}
	e = Fn3618(m, j, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179893
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if uint32(D+-6721) < 2 {
		q = e
		goto h
	}
	p = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	q = p
h:
	d = Fn20477(m, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179894
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179895
	G = Fn3654(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 2 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179896
	r = 0
	f = Fn3652(m, d, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179898
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	s = 0
	if f == s {
		k = s
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if uint32(L+-1) < 2 {
		k = f
		goto d
	}
	N = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = N
d:
	c = Fn20935(m, l0, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179899
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn3652(m, d, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179901
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		l = r
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+16))
	if uint32(T+-1) < 2 {
		l = g
		goto e
	}
	U = Fn25607(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = U
e:
	i = Fn20935(m, l0, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if base.F64_ne(c, c) != 0 {
		v = c
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto c
	}
	w = i
j:
	x = w
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ae
	m.G0 = b + 32
	return x
b:
	Fn22909(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179902
	t = 0
	h = Fn3652(m, d, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179904
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		n = t
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+16))
	if uint32(aa+-1) < 2 {
		n = h
		goto g
	}
	ab = Fn25607(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = ab
g:
	ag = Fn20935(m, l0, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = ag
	goto k
f:
	w = v
	goto j
c:
	if base.F64_ge(c, i) != 0 {
		goto l
	}
	u = i
m:
	v = u
	goto f
l:
	u = c
	goto m
}
func Fn21025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, b, s, d, t, u, v, w, x, c, y, j, z, f, A int32
	var B, C, D, E, k, e, F, G, H, I, l, J, g, h, K, L int32
	var n, o, N, O, P, i, Q, R, S, T, U, p, V, W int32
	_, _ = C, O
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 192418829828099
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == q {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+116))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		p = l0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44802
	c = Fn22911(m, 82646704)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44803
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn3617(m, c, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44804
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn22911(m, 83347544)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44805
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn19194(m, f, l1, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44806
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44807
	C = Fn3621(m, c, 0, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l2 < 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44808
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	k = E + -1
	e = Fn3618(m, c, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44810
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if uint32(I+-1403) < 2 {
		g = e
		goto e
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
	g = l
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44812
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	K = Fn1709(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44813
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = Fn19308(m, g, n, K-l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44814
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	O = Fn3621(m, c, k, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44815
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	i = Fn22911(m, 83434128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = base.I32_div_s(i-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	p = i
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
	return p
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
a:
	return 0
}
func Fn21504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, y, z, c, A, g, B, n, d, h, o int32
	var C, i, D, E, j, F, G, p, H, k, q, e, l, I, r, J int32
	var s, K, L, N, O, f, P, Q, R int32
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if w != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if x == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52332
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52334
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	y = Fn1709(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = Fn22907(m, 82491528, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52335
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = Fn1709(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 1 <= g {
		goto g
	}
	e = 0
h:
	if e < g {
		goto i
	}
	f = c
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return f
d:
	Fn22930(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52346
	N = Fn21506(m, l1, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = N
	goto c
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52345
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	K = Fn21506(m, l1, s)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		f = K
		goto c
	}
a:
	return 0
g:
	n = 0
	d = n
	h = n
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52336
	o = Fn1702(m, l1, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52338
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	D = Fn21505(m, i, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		k = d
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52340
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	F = Fn21503(m, j, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52341
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if c == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52342
	if d < 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H <= d {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(c+12+d))) = uint8(F)
	k = d + 1
k:
	q = h + 1
	if g != q {
		d = k
		h = q
		goto j
	}
	e = k
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52343
	l = Fn22907(m, 82491528, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52344
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	r = 0
	Fn1608(m, c, r, l, r, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = l
	goto c
}
func Fn21612(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, l, b, n, c, o, p, q, d, r, s, t, u, v, w, x int32
	var y, g, z, A, e, B, C, h, D, E, F, G, H int32
	var i, I, J, j, K, L, k, N, O, P, Q float32
	f = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 94242
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l1 == f {
		goto c
	}
	i = *(*float32)(unsafe.Add(a, uint32(l1)+108))
	if base.F32_ne(i, i) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94243
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn21458(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94244
	if c == 0 {
		goto c
	}
	I = *(*float32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94246
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p <= 4 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94245
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q <= 4 {
		goto a
	}
	d = (c + 15) & -4
	J = *(*float32)(unsafe.Add(a, uint32(d)+16))
	j = base.F32_sub(I, J)
	*(*float32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94248
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r <= 5 {
		goto a
	}
	K = *(*float32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94247
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= 5 {
		goto a
	}
	L = *(*float32)(unsafe.Add(a, uint32(d)+20))
	k = base.F32_sub(K, L)
	*(*float32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94249
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t <= 0 {
		goto a
	}
	N = *(*float32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94250
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= 1 {
		goto a
	}
	O = *(*float32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94251
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v <= 2 {
		goto a
	}
	P = *(*float32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94252
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= 3 {
		goto a
	}
	Q = *(*float32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94253
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x <= 4 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94254
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y <= 5 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94255
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn21613(m, l0, l1, N, O, P, Q, j, k, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return
a:
	Fn22930(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94256
	e = Fn22911(m, 83450944)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94257
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	C = *(*int32)(unsafe.Add(a, _consts[217]))
	h = Fn21408(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94258
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn1605(m, e, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94259
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn21655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, b, y, e, z, f, c, A, o, d, h, i, B, j, p int32
	var C, D, k, q, E, r, F, G, s, l, t, g, n, H, u, I int32
	var v, J, K, L int32
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 90324
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	if l1 == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90325
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	e = Fn1707(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90326
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90327
	c = Fn22907(m, 82491528, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 1 <= f {
		goto f
	}
	g = 0
g:
	if g != f {
		goto h
	}
	v = c
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return v
c:
	Fn22930(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
a:
	return 0
f:
	o = 0
	d = o
	h = (e + 13) & -2
	i = o
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90328
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B <= i {
		goto c
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(j) < 128 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90329
	p = *(*int32)(unsafe.Add(a, _consts[218]))
	if p&1 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[218])) = p | 1
	Fn21651(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90331
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[219]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == D {
		goto b
	}
	q = Fn21503(m, k, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if q&255 == 0 {
		l = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90332
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if c == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90333
	if d < 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < F {
		s = q
		goto e
	}
	goto c
m:
	g = l
	goto g
d:
	t = i + 1
	if f != t {
		d = l
		h = h + 2
		i = t
		goto j
	}
	goto m
e:
	*(*uint8)(unsafe.Add(a, uint32(c+12+d))) = uint8(s)
	l = d + 1
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90334
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90335
	if d < 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G <= d {
		goto c
	}
	s = j
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 90336
	n = Fn22907(m, 82491528, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90337
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	u = 0
	Fn1608(m, c, u, n, u, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = n
	goto i
}
func Fn21671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, b, y, e, z, f, c, A, o, d, j, k, B, l, C int32
	var g, p, D, q, r, E, F, s, h, t, i, n, G, u, H, v int32
	var I, J, K int32
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 90259
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	if l1 == w {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90260
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	e = Fn1707(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90261
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90262
	c = Fn22907(m, 82491528, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 1 <= f {
		goto f
	}
	i = 0
g:
	if i != f {
		goto h
	}
	v = c
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return v
b:
	Fn22930(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
f:
	o = 0
	d = o
	j = (e + 13) & -2
	k = o
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90263
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B <= k {
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if l == 32 {
		goto k
	}
	if 189 < uint32((l+-9985)&65535) {
		h = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90264
	C = 0
	g = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90265
	p = l + -9984
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if D <= p {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g+p)+12)))
	if q == 0 {
		h = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90266
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if c == r {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90267
	if d < 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < E {
		s = q
		goto e
	}
	goto b
l:
	i = h
	goto g
d:
	t = k + 1
	if f != t {
		d = h
		j = j + 2
		k = t
		goto j
	}
	goto l
e:
	*(*uint8)(unsafe.Add(a, uint32(c+12+d))) = uint8(s)
	h = d + 1
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90268
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90269
	if d < 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F <= d {
		goto b
	}
	s = 32
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 90270
	n = Fn22907(m, 82491528, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90271
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	u = 0
	Fn1608(m, c, u, n, u, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	v = n
	goto i
}
func Fn21857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float32 {
	a := m.M
	var p, q, b, r, d, s, j, t, u, e, v, f, w, x, y, z int32
	var A, h, c, B, k, C, D, E, g, F, G, H, I, l, J, n int32
	var K, L, N int32
	var o, O, P, Q, i float32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199587
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l1 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199588
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if l2 == 0 {
		goto b
	}
	o = float32(0)
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if d != s {
		i = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199589
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	j = *(*int32)(unsafe.Add(a, _consts[221]))
	if j&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[221])) = j | 1
	Fn21856(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199590
	u = 0
	e = *(*int32)(unsafe.Add(a, _consts[222]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199591
	if d < 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v <= d {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+d<<2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199592
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	O = Fn21867(m, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199593
	z = int32(*(*uint8)(unsafe.Add(a, _consts[223])))
	if z&1 != 0 {
		goto f
	}
	Fn22774(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199594
	if f == 0 {
		goto b
	}
	P = *(*float32)(unsafe.Add(a, _consts[224]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199595
	h = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	c = Fn22911(m, 83478032)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	k = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = base.I32_div_s(c-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199598
	if h == k {
		goto b
	}
	g = Fn3383(m, h, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g == 0 {
		i = o
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199600
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if I&-2 == 744 {
		n = g
		goto g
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
	n = l
g:
	Q = *(*float32)(unsafe.Add(a, uint32(n)+8))
	i = base.F32_mul(base.F32_mul(O, P), Q)
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return i
d:
	Fn22930(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
a:
	return float32(0)
}
func Fn22005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, b, s, f, t, l, u, v, g, w, d, x, y, i, c int32
	var z, j, A, B, C, h, D, e, E, F, G, H, n, I, o, J int32
	var p, k, K, L, N int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199601
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	if l1 == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199602
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if f != t {
		k = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199603
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	l = *(*int32)(unsafe.Add(a, _consts[221]))
	if l&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[221])) = l | 1
	Fn21856(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199604
	v = 0
	g = *(*int32)(unsafe.Add(a, _consts[222]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199605
	if f < 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w <= f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32((g+15)&-4+f<<2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199606
	if d == 0 {
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199607
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	c = Fn22911(m, 83478032)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	j = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199610
	if i == j {
		goto b
	}
	h = Fn3383(m, i, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if h == 0 {
		k = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199611
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	e = Fn22911(m, 83472240)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199613
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if uint32(H+-1559) < 2 {
		o = h
		goto f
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
	o = n
f:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(o)+8)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(J)
	k = e
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return k
d:
	Fn22930(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
a:
	return 0
}
func Fn22170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, e, y, f, z, A, j, B, C, g, D, h, E int32
	var k, F, G, l, H, I, c, J, K, d, n, i, L, o, N, p int32
	var q, O, r, P, Q, R, S int32
	var s int64
	var t, u float32
	_ = v
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 894882205925380
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	e = Fn22911(m, 83472496)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208357
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208359
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[225]))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = Fn21858(m, f, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208360
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn21862(m, e, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208361
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = Fn22911(m, 83472496)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208363
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if E&255 != 0 {
		goto c
	}
	k = 108
d:
	F = *(*int32)(unsafe.Add(a, _consts[226]))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = Fn21894(m, h, k, F, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208364
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn21862(m, g, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208365
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 83472760)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208366
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn21863(m, c, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if d != 0 {
		goto e
	}
	n = 208371
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	i = Fn22911(m, 83490080)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	o = 208372
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if d != 0 {
		goto i
	}
	t = float32(-0.13)
j:
	u = float32(0)
	Fn22236(m, i, 0, t, u, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	p = 208373
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = Fn22237(m, i, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if d != 0 {
		goto m
	}
	r = 208374
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	Fn21864(m, c, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 208375
	Fn21864(m, c, e)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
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
c:
	k = 76
	goto d
e:
	n = 208367
	goto f
g:
	o = 208368
	goto h
i:
	t = float32(-0.3)
	goto j
k:
	p = 208369
	goto l
m:
	r = 208370
	goto n
}
func Fn23737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, b, w, x, y, z, A, B, C, e, D, f, c, l, n int32
	var E, g, o, h, F, p, q, G, d, H, I, J, i, K, j, L int32
	var r, N, O, s, P, k, Q, R, S, T int32
	var t int64
	_ = N
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if l1 == u {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if base.B2i32(uint32(z+-2549) < 2) == 0 {
		goto c
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32914
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if base.B2i32(uint32(C+-2549) < 2) == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32915
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	f = l1
g:
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32917
	if c == 0 {
		goto b
	}
	n = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == n {
		h = n
		goto d
	}
	g = c
h:
	if g != l {
		goto i
	}
	h = 1
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	if h != 0 {
		goto j
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32918
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	p = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	q = Fn24180(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32919
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	d = Fn22911(m, 82569200)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32920
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32921
	J = *(*int32)(unsafe.Add(a, _consts[228]))
	i = Fn1572(m, d, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32923
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	j = Fn1572(m, i, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32925
	if j == r {
		goto b
	}
	N = Fn1586(m, j, 39)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32926
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	s = Fn1573(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32927
	k = Fn24163(m, p, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32929
	if k != 0 {
		goto k
	}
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
k:
	Fn22925(m, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return f
f:
	e = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32915
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	f = e
	goto g
a:
	return 0
e:
	h = 0
	goto d
i:
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o != 0 {
		g = o
		goto h
	}
	goto e
	goto e
}
func Fn23775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, c, u, d, i, g, v, w, j, x, y, z, A int32
	var e, B, C, D, k, E, l, n, F, o, G, H, f, I, J, K int32
	var L, N, h, O, p, P, Q, q, R, S, T int32
	var U, V int64
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 38531
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38532
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38533
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u <= 0 {
		goto c
	}
	d = (l2 + 15) & -4
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38534
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	g = Fn23737(m, c, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38535
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w <= 1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if base.B2i32(uint32(z+-2549) < 2) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38536
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A <= 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38538
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if uint32(D+-2549) < 2 {
		l = e
		goto f
	}
	k = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	l = k
f:
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38539
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if n != F {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38540
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	U = Fn23740(m, c, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38541
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H <= 1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38543
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		h = o
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if uint32(K+-2549) < 2 {
		h = f
		goto e
	}
	L = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = L
e:
	V = Fn23740(m, c, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 38544
	if U == V {
		goto g
	}
	p = 89435048
h:
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	q = P
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return q
c:
	Fn22930(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	Q = *(*int32)(unsafe.Add(a, _consts[229]))
	q = Q
	goto i
g:
	p = 89435044
	goto h
}
func Fn23967(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, u, b, j, k, l, n, o, c, v, w, f, x, y, d, z int32
	var A, B, C, g, D, h, E, p, F, e, G, H, I, J, K, L int32
	var q, N, i, O, r, P, Q int32
	var s int64
	_, _, _ = A, H, K
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 189442417491972
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if l1 == t {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == l2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44109
	l = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if l2 == 1 {
		goto d
	}
	n = 2108
e:
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44110
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44111
	f = Fn1572(m, c, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44113
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[231]))
	d = Fn1572(m, f, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44114
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44115
	A = Fn1626(m, d, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44116
	C = *(*int32)(unsafe.Add(a, _consts[232]))
	g = Fn1572(m, d, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44118
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44120
	if h == p {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[233]))
	e = Fn1572(m, h, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44121
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44122
	H = Fn1626(m, e, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44123
	J = *(*int32)(unsafe.Add(a, _consts[234]))
	K = Fn1572(m, e, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44124
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	q = Fn1573(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44125
	i = Fn24163(m, l, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44127
	if i == r {
		goto b
	}
	Fn22925(m, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return
d:
	n = 8
	goto e
a:
	return
}
func Fn24094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, b, u, h, v, w, d, i, x, y, j, k, l, z, c int32
	var A, B, e, C, D, f, E, F, G, n, o, H, g, I, p, J int32
	var q, K, L, N, O, P int32
	var r int64
	_, _ = s, F
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 161825777778692
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	h = *(*int32)(unsafe.Add(a, _consts[235]))
	if h&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[235])) = h | 1
	Fn23996(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37679
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37680
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if l1 < 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w <= l1 {
		goto c
	}
	d = (l0+15)&-4 + l1<<2
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37681
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	x = Fn24207(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37682
	l = Fn24180(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37683
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	c = Fn22911(m, 82569200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37684
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37685
	e = Fn1572(m, c, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37687
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[236]))
	f = Fn1572(m, e, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37689
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	F = Fn1572(m, f, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37690
	o = Fn1573(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37691
	g = Fn24163(m, k, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37693
	if g == p {
		goto b
	}
	Fn22925(m, g)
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
c:
	Fn22930(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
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
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37694
	K = Fn24209(m, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return K
}
func Fn24379(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, f, t, g, u, v, c, w, x, y, z, A, B int32
	var h, C, D, d, E, F, G, e, H, I, J, K, k, L, l, N int32
	var n, O, o, P, i, Q, R, p, S, j, T, U, V int32
	q = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 164295383973889
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == q {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	t = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 33617
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if g == t {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u != v {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38255
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+108))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		n = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38256
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if C != D {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38258
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	e = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38260
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if 4294967293 < uint32(K+-2651) {
		l = e
		goto f
	}
	k = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	l = k
f:
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = N
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 48
	return n
a:
	Fn22909(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38264
	p = *(*int32)(unsafe.Add(a, _consts[237]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	S = *(*int32)(unsafe.Add(a, _consts[238]))
	j = Fn24163(m, p, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38266
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto a
	}
	Fn22925(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38261
	o = *(*int32)(unsafe.Add(a, _consts[237]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	P = *(*int32)(unsafe.Add(a, _consts[238]))
	i = Fn24163(m, o, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38263
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto a
	}
	Fn22925(m, i)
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
}
func Fn24574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, j, u, v, w, e, c, x, y, z, k, A, l int32
	var B, n, f, C, D, g, d, E, F, G, H, I, J, h, i, o int32
	var p, K, L, N, q, O, P, Q, R int32
	var S int64
	_ = r
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 40092
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	j = 1
	u = *(*int32)(unsafe.Add(a, _consts[239]))
	Fn24093(m, l2, j, j, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40093
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40094
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w <= 0 {
		goto c
	}
	e = (l2 + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40097
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if 4294967293 < uint32(z+-2657) {
		l = c
		goto e
	}
	k = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	l = k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	B = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 35013
	if f == B {
		goto b
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	S = int64(*(*int32)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 40098
	if l1 == C {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40099
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn23673(m, l1, S)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40100
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g <= 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40101
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto f
	}
	h = 0
	i = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40102
	if i <= 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40103
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	p = Fn24545(m, l1, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40104
	L = Fn24464(m, h, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 40105
	if L != 0 {
		goto g
	}
	q = 89435048
h:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 48
	return O
a:
	return 0
c:
	Fn22930(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
f:
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if 4294967293 < uint32(G+-2657) {
		h = d
		i = g
		goto d
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = H
	i = J
	goto d
g:
	q = 89435044
	goto h
}
