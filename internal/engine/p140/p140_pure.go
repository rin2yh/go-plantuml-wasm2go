package p140

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p139"
	"math"
	"unsafe"
)

func Fn89(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, i, A, B, C, D int64
	var E, F, j, ah, G, k, b, f, H, l, n, c, o, I, J, g int32
	var K, L, N, O, P, Q, R, S, p, T, q, U, V, W, r, d int32
	var s, ai, aj, t, u, v, e, X, w, h, ak, Y, Z, aa, x, ab int32
	var ac, ad, al, ae, af, ag, am, an, y int32
	if l1 != 0 {
		goto d
	}
	if l0 == 0 {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	E = base.I32_wrap_i64(z)
	F = int32(1) << (uint(E) % 32)
	Fn86(m, l0-F, int32(int64(F)+int64(base.I32_wrap_i64(int64(uint64(z)>>5)))), E)
	a = m.M
e:
	return 0
d:
	if l0 != 0 {
		goto f
	}
	j = Fn84(m, l1+16, 4)
	a = m.M
	if j == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(l1)<<5 | 4
	G = j + 16
h:
	return G
f:
	i = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	k = base.I32_wrap_i64(i)
	b = int32(1) << (uint(k) % 32)
	f = int32(int64(b) + int64(l1))
	H = f + 4
	if uint32(H) < uint32(f) {
		goto i
	}
	l = H
j:
	if uint32(b) < uint32(l) {
		goto k
	}
	n = b
l:
	c = l0 - b
	o = base.I32_wrap_i64(int64(uint64(i) >> 5))
	I = int32(int64(b) + int64(o))
	J = I + 4
	if uint32(b) < uint32(J) {
		goto m
	}
	g = b
n:
	if 32768 < uint32(g) {
		goto o
	}
	K = base.I32_clz(n + -1)
	if K == 0 {
		goto a
	}
	A = 1
	L = 32
	B = 65535
	if base.I32_wrap_i64(A<<(uint(base.I64_extend_i32_u(L-base.I32_clz(g+-1))&B)%64)) != base.I32_wrap_i64(A<<(uint(base.I64_extend_i32_u(L-K)&B)%64)) {
		goto a
	}
p:
	y = int32(int64(c) + int64(b))
q:
	*(*int64)(unsafe.Add(a, uint32(y+-8))) = i&31 | base.I64_extend_i32_u(l1)<<5
	return y
g:
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = 48
	G = ah
	goto h
i:
	l = -1
	goto j
k:
	n = l
	goto l
a:
	R = 0
	S = f + 4
	if uint32(S) < uint32(f) {
		goto r
	}
	p = S
s:
	T = int32(1) << (uint(k) % 32)
	if uint32(T) < uint32(p) {
		goto t
	}
	q = T
u:
	U = base.I32_clz(q + -1)
	if U == 0 {
		v = R
		goto b
	}
	V = 32 - U
	W = V&65535 + -3
	if 13 <= uint32(W) {
		goto v
	}
	r = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(V)&65535) % 64))
	d = W << 2
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	if s == 0 {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r+s+-4)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1]))) = ai
	e = s
c:
	if e == 0 {
		goto x
	}
	X = int32(int64(e) + int64(b))
	if uint32(l1) < uint32(o) {
		goto y
	}
	w = o
z:
	if w == 0 {
		goto A
	}
	h = 0
B:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h))))
	*(*uint8)(unsafe.Add(a, uint32(X+h))) = uint8(ak)
	Y = h + 1
	if uint32(Y) < uint32(w) {
		h = Y
		goto B
	}
A:
	Z = I + 4
	aa = int32(1) << (uint(k) % 32)
	if uint32(aa) < uint32(Z) {
		goto C
	}
	x = aa
D:
	ab = 32 - base.I32_clz(x+-1)
	ac = ab&65535 + -3
	if 13 <= uint32(ac) {
		goto E
	}
	ad = ac << 2
	al = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_s(ab))%64))+-4))) = al
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[1]))) = c
F:
	y = X
	goto q
o:
	C = 1
	N = 32
	O = 65539
	P = 16
	Q = -1
	D = 65535
	if base.I32_wrap_i64(C<<(uint(base.I64_extend_i32_u(N-base.I32_clz(int32(uint32(g+O)>>(uint(P)%32))+Q))&D)%64)) == base.I32_wrap_i64(C<<(uint(base.I64_extend_i32_u(N-base.I32_clz(int32(uint32(n+O)>>(uint(P)%32))+Q))&D)%64)) {
		goto p
	}
	goto a
m:
	g = J
	goto n
x:
	an = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = 48
	return an
b:
	e = v
	goto c
r:
	p = -1
	goto s
t:
	q = p
	goto u
w:
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	if t&65535 != 0 {
		goto G
	}
	u = Fn87(m, 1)
	a = m.M
	if u == 0 {
		v = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))) = u + r
	e = u
	goto c
v:
	aj = Fn87(m, int32(uint32(q+65539)>>16))
	a = m.M
	v = aj
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))) = t + r
	e = t
	goto c
y:
	w = l1
	goto z
E:
	ae = 16
	af = 32 - base.I32_clz(int32(uint32(x+65539)>>(uint(ae)%32))+-1)
	ag = af & 65535 << 2
	am = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(af)&65535)%64))<<(uint(ae)%32)+-4))) = am
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3]))) = c
	goto F
C:
	x = Z
	goto D
}
func Fn149(m *base.Module, l0 int32) {
	a := m.M
	var h, o, b, p, e, i, j, c, f, g, q, k, r, s, t, l int32
	var d, u, v, n, w, x int32
	var y int64
	h = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 615941259919362
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+28))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i < j {
		goto d
	}
	c = j
e:
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143411
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if q <= k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143412
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143413
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn1608(m, f, k, g, r, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t + c
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143414
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == l {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u + c
	y = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = y + base.I64_extend_i32_s(c)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v - c
	n = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n - c
	if n != c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = w
	m.G0 = b + 32
	return
a:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = i
	goto e
c:
	return
}
func Fn165(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, b, j, k, l, e, n, d, o, c, p, q, r, s, t int32
	var u, v, f, w, x, g, y, z, A, B int32
	_, _, _, _ = h, r, u, w
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 170490
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	Fn166(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170491
	e = Fn167(m, l0, l1, 15, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170492
	d = Fn22911(m, 82494976)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170493
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170494
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170495
	r = Fn1626(m, c, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170496
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = Fn1723(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170497
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	w = Fn1723(m, c, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170498
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170499
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1605(m, d, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170500
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, d)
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = B
	m.G0 = b + 32
	return
}
func Fn204(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, k, l, e, n, d, o, c, p, q, r, s, t int32
	var u, v, f, w, x, g, y, z, A, B int32
	_, _, _, _ = h, r, u, w
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 143380
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	Fn166(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143381
	e = Fn205(m, l0, 15, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143382
	d = Fn22911(m, 82494976)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143383
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143384
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143385
	r = Fn1626(m, c, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143386
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = Fn1723(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143387
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	w = Fn1723(m, c, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143388
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143389
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1605(m, d, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143390
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, d)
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = B
	m.G0 = b + 32
	return
}
func Fn262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, c, n, o, p, q, r, s, t, u, v, d int32
	var w, x, y, z, h, A, f, g, B, C, D, i, E, F int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 729882447314947
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == j {
		goto b
	}
	c = Fn260(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 169940
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169941
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+108))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	i = 0
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = E
	m.G0 = b + 32
	return i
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
c:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = D
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169942
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+104))
	d = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169944
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if 4294967293 < uint32(z+-7617) {
		f = d
		goto g
	}
	h = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	f = h
g:
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169946
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	B = Fn1714(m, g, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, b, l, n, h, d, o, p, q, r, s, e, t, c, u int32
	var v, i, w, x, y, z, A, f, B, C, j, D, E, F int32
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121390
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l2 == g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121391
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n <= 0 {
		goto b
	}
	h = (l2 + 15) & -4
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121392
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto f
	}
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121393
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t <= 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121394
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	u = Fn554(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == e {
		j = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121396
	i = 0
	if c == i {
		f = i
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-5333) < 2 {
		f = c
		goto d
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
d:
	B = Fn544(m, l1, e, f, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = D
	m.G0 = b + 32
	return j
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
e:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-5331) < 2 {
		e = d
		goto c
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		e = r
		goto c
	}
a:
	return 0
}
func Fn496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, b, l, n, h, d, o, p, q, r, s, e, t, c, u int32
	var v, i, w, x, y, z, A, f, B, C, j, D, E, F int32
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121397
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l2 == g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121398
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n <= 0 {
		goto b
	}
	h = (l2 + 15) & -4
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121399
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto f
	}
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121400
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t <= 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121401
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	u = Fn554(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == e {
		j = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121403
	i = 0
	if c == i {
		f = i
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-5335) < 2 {
		f = c
		goto d
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
d:
	B = Fn559(m, l1, e, f, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = D
	m.G0 = b + 32
	return j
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
e:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-5331) < 2 {
		e = d
		goto c
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		e = r
		goto c
	}
a:
	return 0
}
func Fn562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, h, b, i, c, j, k, l, n, o, p, e, q, r, s, t int32
	var g, u, v, w, x, f, y, z, A, B int32
	_ = q
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 111110
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l2 == d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111111
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	c = Fn24743(m, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111113
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if uint32(n+-5416) < 6 {
		e = c
		goto b
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
b:
	q = Fn445(m, l1, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111114
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = Fn24992(m, l0, l1, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111118
	g = Fn452(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111119
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn24744(m, l2, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = w
	m.G0 = b + 32
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 111115
	f = Fn22911(m, 82587408)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111116
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn1605(m, f, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111117
	Fn22925(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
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
a:
	return
}
func Fn995(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, e, n, o, p, q, r, f, s, d, g, t, c int32
	var u, v, w, h, x, i, y, z, A, B, C, D int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 140992
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = e | 1
	Fn994(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 140993
	o = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if o&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 140994
	q = Fn24828(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 140995
	f = Fn626(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	d = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 140996
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = Fn526(m, l0, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	c = g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 140998
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	u = Fn24811(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn24954(m, c, u<<1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 140999
	h = Fn528(m, l0, l1, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141000
	i = Fn627(m, l0, l1, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141002
	z = Fn24867(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = base.I32_div_s(z+1, int32(2))
	Fn24868(m, l1, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = D
	m.G0 = b + 32
	return
a:
	return
}
func Fn1015(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, k, b, l, d, n, i, o, p, q, r, e, f, s, c, t int32
	var u, v, w, x, y, g, z, j, A, B, C, D int32
	_ = o
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 513235706970114
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l1 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119499
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = 0
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if d == n {
		goto b
	}
	o = Fn4008(m, d, l0, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 119500
	q = Fn24857(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 1 {
		goto d
	}
	e = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119501
	f = Fn24821(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119503
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = Fn24729(m, f, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119505
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto f
	}
	g = 0
c:
	Fn1015(m, g, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 119500
	j = e + 1
	A = Fn24857(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j <= A {
		e = j
		goto e
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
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
a:
	return
f:
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-5331) < 2 {
		g = c
		goto c
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
	goto c
}
func Fn1381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, d, r, f, s, c, t, u, v, e, w int32
	var x, y, g, h, z, i, A, B, C, j, D, E int32
	var k int64
	_, _ = l, x
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = Fn25522(m, 82554536)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l1 == p {
		j = l0
		goto c
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114646
	d = Fn1696(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114647
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn1583(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114648
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114650
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	e = Fn1572(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114652
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	x = Fn1572(m, e, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114653
	h = Fn1573(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114655
	if d == i {
		goto b
	}
	Fn1794(m, d, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 114656
	B = Fn25017(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = D
	m.G0 = b + 32
	return j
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
func Fn1630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, b, n, c, d, o, e, p, q, r, s, t, h, i int32
	var f, u, v, g, w, x, y, z, A int32
	j = l1
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == k {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d != o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94932
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto d
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	m.T0[s].(func(*base.Module, int32, int32, int32, int32))(m, e, c, p, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94933
	f = h
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(u <= f) {
		*(*uint8)(unsafe.Add(a, uint32(c+f)+12)) = uint8(j)
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[4])) = v
		m.G0 = b + 32
		return
	}
f:
	Fn22930(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 94934
	g = Fn22911(m, 82571424)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94935
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1610(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94936
	Fn22925(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94933
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d < i {
		goto f
	}
	f = d
	goto e
a:
	return
}
func Fn2535(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, g, j, e, k, l, n, f, o, p, q, c, r, s int32
	var t, u, d, v, w, x, y int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch j {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = g
	m.G0 = b + 32
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 8107
	d = Fn22911(m, 82605032)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8108
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn1610(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8109
	Fn22925(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 8104
	c = Fn22911(m, 82604776)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8105
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn1610(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8106
	Fn22925(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 8101
	f = Fn22911(m, 82601680)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8102
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1610(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8103
	Fn22925(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 8098
	e = Fn22911(m, 82601936)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8099
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8100
	Fn22925(m, e)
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
func Fn2655(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, e, j, c, f, g, k, l, n, d, r, h, s int32
	var t, u, i, v, w, x, y, z, A, B int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106566
	i = e
d:
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+72))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = A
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
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106562
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == j {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	if k != 0 {
		n = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106563
	l = 83594288
	*(*int32)(unsafe.Add(a, _consts[12])) = l
	n = l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106564
	d = Fn23071(m, n, g, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106566
	if d == h {
		goto b
	}
	i = d
	goto d
a:
	return 0
}
func Fn2672(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, e, j, c, f, g, k, l, n, d, r, h, s int32
	var t, u, i, v, w, x, y, z, A, B int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106571
	i = e
d:
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+72))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = A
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
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106567
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == j {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, _consts[15]))
	if k != 0 {
		n = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106568
	l = 83594212
	*(*int32)(unsafe.Add(a, _consts[15])) = l
	n = l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106569
	d = Fn23071(m, n, g, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106571
	if d == h {
		goto b
	}
	i = d
	goto d
a:
	return 0
}
func Fn2689(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, e, j, c, f, g, k, l, n, d, r, h, s int32
	var t, u, i, v, w, x, y, z, A, B int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106576
	i = e
d:
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+72))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = A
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
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106572
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == j {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	if k != 0 {
		n = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106573
	l = 83594524
	*(*int32)(unsafe.Add(a, _consts[16])) = l
	n = l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106574
	d = Fn23071(m, n, g, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106576
	if d == h {
		goto b
	}
	i = d
	goto d
a:
	return 0
}
func Fn2690(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, e, j, c, f, g, k, l, n, d, r, h, s int32
	var t, u, i, v, w, x, y, z, A, B int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106581
	i = e
d:
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+72))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = A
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
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106577
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == j {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, _consts[17]))
	if k != 0 {
		n = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106578
	l = 83594760
	*(*int32)(unsafe.Add(a, _consts[17])) = l
	n = l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106579
	d = Fn23071(m, n, g, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106581
	if d == h {
		goto b
	}
	i = d
	goto d
a:
	return 0
}
func Fn2994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, n, o, b, p, i, j, q, r, g, s, t, h, u, d int32
	var v, k, w, e, x, y, l, z, A, B int32
	var C, D int64
	_, _, _ = n, C, D
	c = l0
	f = l1
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54941
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	if j&i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = j | 1
	Fn2850(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54943
	r = 0
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == r {
		goto b
	}
	C = Fn2871(m, g, base.I64_extend_i32_s(c))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54945
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == t {
		goto b
	}
	D = Fn2871(m, h, base.I64_extend_i32_s(f))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54946
	d = Fn22911(m, 82624016)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(c)
	l = d
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = z
	m.G0 = b + 32
	return l
a:
	return 0
c:
	Fn22930(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54948
	w = 0
	e = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54949
	if c < 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x <= c {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+c<<2)))
	l = y
	goto f
}
func Fn3145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, g, e, l, d, n, o, p, f, q, r, s, h, t int32
	var u, v, c, i, w int32
	_ = r
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if j < l1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 51912
	e = Fn22911(m, 82573472)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51913
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	d = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51914
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51915
	p = *(*int32)(unsafe.Add(a, _consts[22]))
	f = Fn1572(m, d, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51917
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	r = Fn1626(m, f, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51918
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn1573(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51919
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1605(m, e, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51920
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, e)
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
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51921
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	i = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(a, _consts[4])) = g
	m.G0 = b + i
	return l0
a:
	return 0
}
func Fn3392(m *base.Module, l0 int32, l1 int32, l2 float32) {
	a := m.M
	var e, l, b, n, f, g, h, i, j, k, c, o, p, q, r, s int32
	var t, u, v, w, x, y, z, d, A, B, C int32
	e = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l1 < e {
		goto b
	}
	if base.F32_gt(l2, float32(0)) == 0 {
		goto b
	}
	if uint32(l1) <= 1073741823 {
		goto d
	}
	c = 1073741824
c:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2700
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+144))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*float32)(unsafe.Add(a, uint32(l0)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2701
	Fn3912(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = z
	m.G0 = b + 32
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2702
	d = Fn22911(m, 82573472)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2703
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2704
	Fn22925(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l1 == 0 {
		c = 16
		goto c
	}
	f = l1 + -1
	g = 1
	h = int32(uint32(f)>>(uint(g)%32)) | f
	i = int32(uint32(h)>>2) | h
	j = int32(uint32(i)>>4) | i
	k = int32(uint32(j)>>8) | j
	c = int32(uint32(k)>>16) | k + g
	goto c
a:
	return
}
func Fn3431(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, g, h, i, j, o, d, p, q, r, e, s int32
	var f, t, u, v, w, x, y, z, A int32
	_ = w
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 830788408967171
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193434
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g <= 0 {
		goto c
	}
	h = -4
	i = *(*int32)(unsafe.Add(a, uint32((c+15)&h+g<<2+h)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193435
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = Fn1583(m, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193436
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	d = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193437
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193438
	r = *(*int32)(unsafe.Add(a, _consts[23]))
	e = Fn1572(m, d, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193440
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193442
	if f != 0 {
		goto d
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
d:
	w = Fn1586(m, f, 93)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 193443
	y = Fn1573(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = A
	m.G0 = b + 32
	return y
c:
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
	return 0
}
func Fn3441(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, q, d, i, r, j, s, t, u, e int32
	var v, f, w, g, x, h, y, z, A int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 828804134076417
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == k {
		goto a
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(c)+9)))
	p = int32(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(c)+10)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 192972
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		goto b
	}
	j = 28
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0)+12)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 192973
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 192974
	if f == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 192975
	if g == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 192976
	if h != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[4])) = y
		z = *(*int32)(unsafe.Add(a, uint32(h)+8))
		m.G0 = b + 32
		return z ^ (w ^ (t<<5 + (u<<11 + (s+(o*60+p*3600+q))<<15) + j + v + 1024) ^ x)
	}
a:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = r << 2
	goto c
d:
	return 0
}
func Fn3505(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, p, q, r, s, d, t int32
	var u, e, v, w, x, f, y, z, A, B int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 65644280152065
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != k {
		goto d
	}
	if l1 < 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l < l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15285
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+96))
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, c, n+l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15286
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[4])) = t
		u = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
		m.G0 = b + 32
		return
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15290
	f = Fn22911(m, 82650384)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15291
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1610(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15292
	Fn22925(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15287
	e = Fn22911(m, 82571680)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15288
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15289
	Fn22925(m, e)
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
}
func Fn3552(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, i, b, j, k, l, n, c, o, p, q, r, s, t, e, u int32
	var v, w, d, x, y, z, A, B, C, f, D, E, F, G, H, h int32
	var I, J int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 7962
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+224))
	c = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7963
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7964
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+108))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		h = g
		goto c
	}
	e = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7965
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+104))
	d = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7966
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+76))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B + e
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7964
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+108))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		e = f
		goto d
	}
	h = f
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = I
	m.G0 = b + 32
	return h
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
}
func Fn3641(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, f, c, n, o, p, q, r, s, d, e, t, u, v int32
	var g, w, x, h, y, z, A, B, C, D, E, F, i, j int32
	_, _, _, _ = q, u, w, A
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l0 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 832
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 833
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 834
	p = *(*int32)(unsafe.Add(a, _consts[24]))
	q = Fn1723(m, c, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s < 1 {
		goto c
	}
	d = (l0 + 15) & -4
	e = 0
d:
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 835
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	t = *(*int32)(unsafe.Add(a, _consts[25]))
	u = Fn1723(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 836
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 837
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	w = Fn1572(m, c, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = e + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < y {
		d = d + 4
		e = h
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 838
	z = *(*int32)(unsafe.Add(a, _consts[26]))
	A = Fn1723(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 839
	C = Fn1573(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = E
	j = C
f:
	*(*int32)(unsafe.Add(a, _consts[4])) = i
	m.G0 = b + 32
	return j
b:
	F = *(*int32)(unsafe.Add(a, _consts[27]))
	i = f
	j = F
	goto f
a:
	return 0
}
func Fn3709(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, b, e, f, c, d, g, o, p, q, h, r, s, t, u int32
	var i, v, w, x, y, z, A, B, C, D, E, F, G, j, H, k int32
	var I int32
	_, _, _ = l, z, F
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	f = base.I32_div_s(l2+l1, int32(2))
	if f <= l1 {
		k = e
		goto b
	}
	c = l1
	d = l2 + -1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4149
	if l0 == g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4150
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+100))
	h = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4151
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+100))
	i = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4152
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+104))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4153
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+104))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = c + 1
	if f != j {
		c = j
		d = d + -1
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = H
b:
	*(*int32)(unsafe.Add(a, _consts[4])) = k
	m.G0 = b + 32
	return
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
a:
	return
}
func Fn3906(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var H, I, c, r, s, t, u, v, b, k, J, K, w, L, x, N int32
	var O, y, f, d, z, g, P, A, Q, B, R, l, n, S, o, T int32
	var C, D, h, U, V, W int32
	var X, Y, p, Z, q, i, aa, ab, ac, E, ad, e, F, ae, j, G int64
	_ = H
	H = 0
	I = m.G0
	c = I - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	X = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if X <= l2 {
		p = l1
		goto d
	}
	Y = int64(*(*int32)(unsafe.Add(a, uint32(l0)+68)))
	p = l1 - Y
d:
	s = 1970
	Z = base.I64_div_s(p, int64(365))
	t = base.I32_wrap_i64(Z)
	if t == 0 {
		j = p
		f = s
		goto e
	}
	u = s
	v = t
f:
	b = v + u
	q = base.I64_extend_i32_s(b)
	if b < 1970 {
		goto g
	}
	i = q*365 + int64(uint64(q+-1969)>>2) + -719050
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if k < b {
		goto h
	}
	if b == k {
		goto i
	}
	if b != k+-1 {
		goto j
	}
	aa = int64(*(*int32)(unsafe.Add(a, uint32(l0)+100)))
	e = i + aa
a:
	F = l1 - e
	ae = base.I64_div_s(F, int64(365))
	y = base.I32_wrap_i64(ae)
	if y != 0 {
		u = b
		v = y
		goto f
	}
	j = F
	f = b
e:
	if j <= -1 {
		goto k
	}
	G = j
	D = f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 87080
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	if h == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 87081
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if U <= 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = r
	*(*int32)(unsafe.Add(a, uint32((h+15)&-4)+4)) = D
	m.G0 = c + 32
	return base.I32_wrap_i64(G) + 1
g:
	w = int32(uint32(1972-b) >> 2)
	E = q*365 + -719050
	L = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b <= L {
		goto o
	}
	x = 2000 - b
	N = base.I32_div_u_s(x, int32(100))
	O = base.I32_div_u_s(x, int32(400))
	e = E + base.I64_extend_i32_u(N) - base.I64_extend_i32_u(w+O)
	goto a
h:
	J = base.I32_div_u_s(b+-1601, int32(400))
	K = base.I32_div_u_s(b+-1901, int32(100))
	e = base.I64_extend_i32_u(J) - base.I64_extend_i32_u(K) + i
	goto a
i:
	ac = int64(*(*int32)(unsafe.Add(a, uint32(l0)+96)))
	e = i + ac
	goto a
j:
	ab = int64(*(*int32)(unsafe.Add(a, uint32(l0)+68)))
	e = i + ab
	goto a
o:
	ad = int64(*(*int32)(unsafe.Add(a, uint32(l0)+68)))
	e = E - base.I64_extend_i32_u(w) + ad
	goto a
k:
	d = f + -1
	z = d & 3
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	P = base.B2i32(d <= g)
	A = base.B2i32(z == 0) & P
	if d <= g {
		l = A
		goto b
	}
	if z != 0 {
		l = A
		goto b
	}
	Q = base.I32_rem_s(d, int32(100))
	B = 0
	R = base.I32_rem_s(d, int32(400))
	l = base.B2i32(Q != B) | base.B2i32(R == B)
b:
	if l != 0 {
		goto p
	}
	n = 365
q:
	if d != g {
		o = n
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	o = n - S
r:
	if f != g {
		C = o
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	C = o - T
s:
	G = j + base.I64_extend_i32_u(C)
	D = d
	goto l
p:
	n = 366
	goto q
n:
	Fn22930(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn22909(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn5023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, q, f, r, g, s, t, u, c, h, i, j, k, d int32
	var e, v, w, x, y, z, l, A, n, B, C int32
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 15599321219075
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == o {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 16793322127360
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 4
	g = -1
	Fn5005(m, f, r, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[4])) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3633
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == t {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l2
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if i < h {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3636
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+116))
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, l1, k, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y < 0 {
		n = h
		goto e
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3638
	if d == l {
		goto a
	}
	Fn5004(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	n = 1
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = B
	m.G0 = b + 48
	return n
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
b:
	return 0
c:
	j = l1
	goto d
}
func Fn5041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, b, p, e, i, f, g, c, q, r, s, t, j, u, h int32
	var v, w, x, y, z, k, d, A, B, C, D, E, l, F, G int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157058364080129
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == n {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if i < 1 {
		goto c
	}
	f = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36572
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	c = Fn3618(m, g, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36575
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-971) < 154 {
		h = c
		goto e
	}
	j = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if j == 0 {
		goto a
	}
	h = j
e:
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+116))
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, l1, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if 0 <= y {
		goto f
	}
	k = f + 1
	if i != k {
		f = k
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36570
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+116))
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l1, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	l = D
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = F
	m.G0 = b + 32
	return l
a:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = -1
	goto g
b:
	return 0
}
func Fn5109(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, b, k, l, n, o, d, p, q, e, r, g, s, t, f int32
	var u, h, v, c, w, x, y int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l0 != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3784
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
d:
	Fn3665(m, c, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = y
	m.G0 = b + 32
	return
c:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = n + o<<3
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if uint32(p+-1131) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3779
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 4294967293 < uint32(q+-1131) {
		g = l0
		goto f
	}
	e = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3780
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	g = e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3782
	s = *(*int32)(unsafe.Add(a, uint32(g)+28))
	c = s
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto d
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3783
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(t+-1131) < 2 {
		h = l0
		goto h
	}
	f = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3784
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	h = f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3786
	v = *(*int32)(unsafe.Add(a, uint32(h)+36))
	c = v
	goto g
a:
	return
}
func Fn5152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, b, p, f, q, g, c, h, d, r, s, t, i, u, j int32
	var k, v, e, w, x, y, z, A, l, B, C int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 166911019057153
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == n {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38864
	if g == 0 {
		goto a
	}
	c = l1
	h = g
	d = 0
d:
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+116))
	i = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, c, l2, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if i <= c {
		goto c
	}
	if q <= d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38864
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j != 0 {
		c = i
		h = j
		d = d + 1
		goto d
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
c:
	if -1 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38865
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if d < v {
		l = -1
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38867
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+116))
	z = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, c, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	l = z
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = B
	m.G0 = b + 32
	return l
b:
	return 0
}
func Fn5158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, b, q, e, j, k, f, g, c, r, s, t, u, l, v int32
	var h, w, x, y, z, A, n, d, B, C, D, E, F, i, G, H int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156959579832321
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == o {
		goto a
	}
	j = -1
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if k < 1 {
		i = j
		goto c
	}
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36547
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	c = Fn3618(m, g, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36550
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-971) < 154 {
		h = c
		goto f
	}
	l = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	h = l
f:
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+116))
	z = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if 0 <= z {
		goto d
	}
	n = f + 1
	if k == n {
		i = j
		goto c
	}
	f = n
	goto e
a:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = G
	m.G0 = b + 32
	return i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36552
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+116))
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l1, l2, l3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		i = E
		goto c
	}
b:
	return 0
	goto d
}
func Fn5606(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, b, n, c, g, o, p, q, d, r, h, i, s, e, t int32
	var f, u, v, w, x, y int32
	var z, j float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 523161376391170
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121810
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+152))
	d = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121811
	if d == h {
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121812
	i = Fn12063(m, z)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121814
	e = Fn12434(m, l1, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121815
	f = Fn22911(m, 83113704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121816
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	j = float64(1)
	Fn13724(m, f, j, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121818
	if e == 0 {
		goto b
	}
	Fn12435(m, e, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = x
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
func Fn5639(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, s, b, i, j, k, l, t, u, e, c, d, v, w, n, x int32
	var o, y, z, A, B, C, D, E, F, p, q, f, r, G, g, H int32
	var I int32
	var J int64
	_ = D
	h = 0
	s = m.G0
	b = s - 192
	m.G0 = b
	i = -1
	j = h
	k = h
d:
	if i == 1 {
		c = j
		d = k
		goto e
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	e = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	c = t
	d = b + 176
e:
	if c != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 50116
	if l1 != 0 {
		goto h
	}
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, _consts[4])) = I
	m.G0 = b + 192
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto j
a:
	F = int32(m.ExcTag)
	J = int64(m.ExcVals[0])
	m.ExcPending = 0
	if F == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 50117
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l1
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+184))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(w)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if c != 1 {
		goto m
	}
	x = 0
	o = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = x
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 50118
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = o
	Fn13983(m, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
m:
	Fn95(m, n, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto i
k:
	p = int32(J)
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if G == b {
		goto n
	}
	g = 0
o:
	if g != 0 {
		goto p
	}
	Fn95(m, f, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i = g
	j = q
	k = d
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g = r
	goto o
}
func Fn5754(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, i, j, q, k, r, l, f, c, d, s, t, u int32
	var v, w, x, y, z, g, h, A, B, C, D, e, E, F int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 12478
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = *(*int32)(unsafe.Add(a, _consts[29]))
	if j&i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = j | 1
	Fn5513(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12479
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12480
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	k = Fn1709(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	l = 0
	f = k + -1
	if f < l {
		e = l0
		goto b
	}
	c = l
	d = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12482
	s = Fn1702(m, l0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn5636(m, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12484
	w = Fn1702(m, l0, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn5636(m, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto h
	}
	g = c
	h = d + -1
i:
	if g <= h {
		c = g
		d = h
		goto f
	}
	if g != 0 {
		goto j
	}
	if h == f {
		e = l0
		goto b
	}
j:
	A = *(*int32)(unsafe.Add(a, _consts[30]))
	e = A
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = E
	m.G0 = b + 32
	return e
a:
	return 0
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
e:
	D = *(*int32)(unsafe.Add(a, _consts[30]))
	e = D
	goto b
h:
	if c != 0 {
		goto k
	}
	if d == f {
		e = l0
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12485
	B = Fn1706(m, l0, c, d+1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
	goto b
g:
	g = c + 1
	h = d
	goto i
}
func Fn5759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, g, l, c, n, d, o, p, q, e, r, s, t int32
	var u, v, w, h, x, y, z, f, A, B int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12467
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	g = *(*int32)(unsafe.Add(a, _consts[29]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = g | 1
	Fn5513(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12468
	c = Fn5754(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12469
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12470
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	d = Fn1709(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12471
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12472
	p = Fn1709(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= d {
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12473
	e = 0
	r = Fn1984(m, c, 1, e, l1, e, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		f = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12475
	t = Fn1702(m, c, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn5636(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12476
	h = Fn1703(m, c, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12477
	y = Fn5754(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = A
	m.G0 = b + 32
	return f
a:
	return 0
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
}
func Fn5885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, c, d, f, o, g, p, q, r, s, t int32
	var h, u, e, v, w, x, y int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 168243
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l0 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168244
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	l = Fn5523(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168245
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168247
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	f = Fn5544(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168249
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == 0 {
		goto b
	}
	g = Fn5544(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168250
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	q = Fn5884(m, f, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168251
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	s = Fn5884(m, g, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		h = 1
		goto e
	}
d:
	h = 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = u
	m.G0 = b + 32
	return h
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 168252
	e = Fn22911(m, 82573472)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168253
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn1610(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168254
	Fn22925(m, e)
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
func Fn6349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, h, i, c, g, e, q, j, r, s, t, d, f, u int32
	var v, w, x, y, z, A, k, l, B int32
	var C, D, E, F, n float64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		k = h
		l = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 123125
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 123128
	f = Fn22911(m, 83104104)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(d)+8))
	D = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 123129
	E = *(*float64)(unsafe.Add(a, uint32(d)+24))
	F = *(*float64)(unsafe.Add(a, uint32(d)+32))
	n = float64(15)
	Fn13480(m, f, E, F, base.F64_add(C, n), base.F64_add(D, n))
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	y = *(*int32)(unsafe.Add(a, _consts[14]))
	z = base.I32_div_s(l0-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = A
	l = f
c:
	*(*int32)(unsafe.Add(a, _consts[4])) = k
	m.G0 = b + 32
	return l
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 123126
	e = Fn13613(m, c, l1, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = 0
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 123127
	if e == j {
		goto b
	}
	d = e
	goto e
a:
	return 0
}
func Fn6670(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var e, i, b, j, c, k, l, n, o, p, q, r, s, t, u, v int32
	var w int32
	var x, f, d, g, h float64
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 591498601037826
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l0 == e {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137720
	x = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22911(m, 83119808)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137721
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn13868(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137722
	f = base.F64_mul(base.F64_sub(l2, x), float64(0.5))
	d = base.F64_div(l3, float64(3))
	g = base.F64_sub(f, d)
	Fn13873(m, c, g, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137723
	h = base.F64_add(d, f)
	Fn13873(m, c, h, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137724
	Fn13873(m, c, g, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137725
	Fn13873(m, c, h, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137726
	if c == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137727
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137728
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+120))
	m.T0[t].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = v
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
func Fn6797(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, b, h, i, j, k, l, n, o, p, e, q, r, s, t int32
	var u, v, c, w, f, x, y, z, A, B, C int32
	var D float64
	_, _ = o, r
	d = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209764
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209765
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+184))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209766
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 900925224910848
	D = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	e = Fn12062(m, D)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[4])) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209767
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+192))
	c = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l1, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209769
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+120))
	m.T0[z].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = B
	m.G0 = b + 48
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
func Fn6818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, b, i, e, j, k, l, c, n, d, o, p, q, r, s int32
	var t int32
	var u, v, w, x, y, z, g float64
	f = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 835293829660674
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == f {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+228))
	c = m.T0[l].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194483
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82797704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194484
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+16))
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194486
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 32
	w = *(*float64)(unsafe.Add(a, uint32(c)+24))
	x = *(*float64)(unsafe.Add(a, uint32(c)+32))
	y = *(*float64)(unsafe.Add(a, uint32(c)+40))
	z = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	g = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 819660148703232
	Fn13485(m, d, base.F64_add(z, base.F64_add(v, g)), u)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = y
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = x
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_add(g, w)
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = s
	m.G0 = b + 48
	return d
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
func Fn6853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, e, o, p, q, c, r, d, s, h, t, u, f int32
	var v, w, g, i, x, y, z, j, A, B, C int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 192091
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	e = Fn22911(m, 82801168)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192092
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	p = Fn25510(m, 82795928)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = Fn22907(m, p, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192093
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn4163(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192094
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	h = 0
	if d == h {
		g = h
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(f+-8041) < 2 {
		goto c
	}
	if uint32(f+-8045) < 4294967086 {
		goto c
	}
	if 87 < uint32(f+-7951) {
		g = d
		goto b
	}
c:
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = v
b:
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	y = *(*int32)(unsafe.Add(a, _consts[14]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192095
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = Fn3469(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192096
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn6854(m, e, l0, j)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[4])) = C
		m.G0 = b + 32
		return e
	}
a:
	return 0
}
func Fn6878(m *base.Module, l0 float64, l1 float64, l2 float64) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, p, q, r, s, t int32
	var d, e float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 209271
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 83119808)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209272
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn13868(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209273
	Fn13873(m, c, float64(12), float64(0))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209274
	d = base.F64_add(l1, float64(-12))
	Fn13873(m, c, d, float64(0))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209275
	e = base.F64_mul(l2, float64(0.5))
	Fn13873(m, c, l1, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209276
	Fn13873(m, c, d, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209277
	Fn13873(m, c, float64(12), l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209278
	Fn13873(m, c, float64(0), e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209279
	Fn13873(m, c, float64(12), float64(0))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209280
	if c != 0 {
		goto b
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
b:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l0
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = t
	m.G0 = b + 32
	return c
}
func Fn7077(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, k, b, l, c, n, d, o, p, q, e, r, f, g, s, h int32
	var t, u int32
	var v, w, x, i, y, z, A float64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 126163
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = Fn7078(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126165
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+152))
	e = m.T0[q].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126167
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	g = Fn13758(m, f, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126168
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126169
	if e == 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126170
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if g == h {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126171
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = float64(20)
	y = Fn2114(m, v, base.F64_add(w, i))
	a = m.M
	z = Fn2114(m, y, base.F64_add(x, i))
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = t
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = b + 32
	return base.F64_sub(z, A)
b:
	return float64(0)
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
}
func Fn7091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, f, g, o, c, p, q, r, h, s, i int32
	var d, t, u, v int32
	var w, x, y float64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 208729
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = Fn6611(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208731
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	g = Fn6611(m, f, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208733
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208734
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208735
	w = *(*float64)(unsafe.Add(a, uint32(h)+16))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if e == i {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 208736
	if g == 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208737
	y = *(*float64)(unsafe.Add(a, uint32(g)+24))
	d = Fn22911(m, 83039216)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208738
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
		*(*float64)(unsafe.Add(a, uint32(d)+16)) = w
		*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_sub(x, y)
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[4])) = u
		m.G0 = b + 32
		return d
	}
b:
	return 0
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
}
func Fn7179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, d, n, o, e, p, q, g, r, s, t int32
	var u, v, w, x, y, c, z, A, f, B, C, D int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l1 == k {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l1 == l {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202481
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	n = Fn3475(m, d, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202483
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	p = Fn3475(m, e, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if p == g {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202487
	r = Fn7180(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = z
	m.G0 = b + 32
	return c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202484
	f = Fn22911(m, 82591976)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202485
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1610(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202486
	Fn22925(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 202490
	x = Fn7183(m, l0, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 202489
	v = Fn7182(m, l0, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 202488
	t = Fn7181(m, l0, l1, l2)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		c = t
		goto b
	}
a:
	return 0
}
func Fn7816(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, l, n, e, o, c, p, q, r, s, f, t, g int32
	var u, v, w, d, x, y, z, h, A, B, C, D int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 124113
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn7819(m, l0, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124115
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = Fn3618(m, e, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124116
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124117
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
	return
c:
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967294 <= uint32(s+-6017) {
		g = c
		goto d
	}
	f = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124117
	if f == 0 {
		goto b
	}
	g = f
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124118
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124119
	v = Fn1709(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v < 1 {
		goto e
	}
	d = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124121
	x = Fn1702(m, l1, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn7820(m, g, u+d, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124119
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = d + 1
	A = Fn1709(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h < A {
		d = h
		goto f
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return
}
func Fn7820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, i, b, l, n, o, e, c, p, q, r, f, s, g, d int32
	var t, u, v, h, w, x, y int32
	_, _, _ = j, q, u
	j = 0
	k = m.G0
	i = 32
	b = k - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l2 != i {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 130424
	n = Fn7877(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
d:
	if -1 < l1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130425
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	c = e
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0-l1 <= p {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130426
	q = Fn1586(m, c, 32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130425
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f != 0 {
		c = f
		goto f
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = x
	m.G0 = b + 32
	return
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130428
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	d = g
h:
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l1+1 <= t {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130429
	u = Fn1586(m, d, 32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130428
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto c
	}
	d = h
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130427
	Fn2228(m, c, l1^-1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130430
	Fn2228(m, d, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7840(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, n, o, e, f, c, p, q, g, r, s, t, u int32
	var v, w, d, h, i, x, y, z, A int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n < 3 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o < 3 {
		goto c
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190880
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190881
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	f = 1
	c = Fn7812(m, l1, f, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190883
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = -2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn7841(m, c, q+g, r+g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190885
	t = Fn7813(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190886
	Fn7842(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190888
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	h = 1
	i = Fn7812(m, l1, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190890
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto b
	}
	Fn7844(m, d, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = z
	m.G0 = b + 32
	return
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190884
	if l1 == 0 {
		goto b
	}
	goto e
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190887
	Fn7843(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, i, b, j, k, l, n, o, p, c, f, q, r, d, s, t int32
	var u, v, w, x, y, z, g, A, B, C, D, E int32
	var h int64
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 383587824173060
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if l1 == e {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if uint32(n+-1429) < 50 {
		c = l1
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 89312
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 89313
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 89314
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	t = *(*int32)(unsafe.Add(a, _consts[31]))
	u = Fn15667(m, l3, t, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	y = *(*int32)(unsafe.Add(a, _consts[14]))
	z = base.I32_div_s(d-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 89315
	g = Fn3469(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 89317
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if f == 0 {
		goto c
	}
	B = Fn8665(m, b, c, l3, g)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[4])) = D
		m.G0 = b + 32
		return B
	}
a:
	return 0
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
}
func Fn9058(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, n, f, c, o, p, q, e, r, h, s int32
	var t, u, v, w, g, x, y, z, A, B, C, D, E int32
	_, _ = i, x
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 126965
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	d = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126966
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126968
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126969
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126970
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(p < q) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126971
	e = Fn3478(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126973
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	h = 0
	if e == h {
		g = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-1) < 2 {
		g = e
		goto c
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = v
c:
	x = Fn1723(m, d, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126970
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z < A {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126974
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	B = Fn1573(m, d)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[4])) = D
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
func Fn9224(m *base.Module) {
	a := m.M
	var q, r, b, s, t, u, d, v, h, w, x, y, z, A, i, e int32
	var B, f, g, j, k, l, C, n, D, E, c, F, o, G, p, H int32
	var I, J, K, L int32
	var N, O, P int64
	_ = K
	q = 0
	r = m.G0
	b = r - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 61353
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	t = Fn25510(m, 82575928)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = Fn22907(m, t, 10)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 16
	w = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b+h))) = w
	N = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b+20))) = N
	x = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = x
	O = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = O
	y = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	P = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	A = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = A - h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if i < 1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (d + 15) & -4
	g = B
	j = i
c:
	k = 4
	l = g + k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	n = j + -1
	if n != 0 {
		f = f + k
		g = l
		j = n
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 61354
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	D = Fn3469(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = D
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 61355
	c = Fn22911(m, 82755664)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 61356
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	o = Fn22911(m, 82904440)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 61357
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
		p = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(p)
		H = *(*int32)(unsafe.Add(a, _consts[13]))
		I = *(*int32)(unsafe.Add(a, _consts[14]))
		J = base.I32_div_s(c-I, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
		K = 0
		*(*int32)(unsafe.Add(a, _consts[40])) = c
		L = *(*int32)(unsafe.Add(a, uint32(b)+40))
		*(*int32)(unsafe.Add(a, _consts[4])) = L
		m.G0 = b + 64
		return
	}
a:
	return
}
func Fn9456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, f, c, s, t, h, g, d, u int32
	var i, v, w, x, y, e, z, A, B, C, D, E int32
	var j int64
	var F float64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177920
	o = Fn13745(m, l0, float64(6), float64(4))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177922
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 83113448)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177924
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == t {
		goto b
	}
	d = Fn17681(m, g, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177926
	if d == i {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+132))
	F = m.T0[x].(func(*base.Module, int32) float64)(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177927
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, _consts[13]))
	B = *(*int32)(unsafe.Add(a, _consts[14]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(e)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, _consts[4])) = z
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = D
	m.G0 = b + 32
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177921
	q = Fn13746(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		f = q
		goto d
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
func Fn9485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, l, b, n, o, p, q, r, e, s, f, t, u, v, w, g int32
	var x, c, y, z, h, i, A, B, j, C, D int32
	var k int64
	d = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 732133010178052
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170464
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	o = Fn1709(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o < 5 {
		j = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170466
	q = Fn1709(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = Fn1706(m, l1, 2, q+-2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170467
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	f = Fn5754(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 170468
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170469
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+172))
	g = m.T0[w].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170470
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn12457(m, g, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170472
	z = 0
	h = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if c == z {
		goto b
	}
	A = Fn12499(m, c, i, h, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = A
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return j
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
}
func Fn9559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, b, l, d, f, g, n, o, p, e, q, c, r, i, s int32
	var t int32
	var u, v, j float64
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 191284
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191286
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto a
	}
	g = Fn9533(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191288
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191289
	if l1 == 0 {
		goto a
	}
	o = Fn1714(m, g, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		i = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 191290
	e = Fn9549(m, d, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191291
	c = Fn22911(m, 83108928)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191292
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if e == 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191293
	v = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	j = float64(0)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = v
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = u
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = j
	i = c
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = s
	m.G0 = b + 32
	return i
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
b:
	return 0
}
func Fn9701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, p, c, q, r, s, h, t, d, u, v, w, e, x int32
	var i, j, f, y, k, l, z, n, A, B, C, D int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 752877702217732
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	h = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175295
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+152))
	e = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175297
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn9695(m, b, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175299
	if e == k {
		goto b
	}
	l = Fn13584(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175301
	if f == n {
		goto b
	}
	A = Fn9690(m, f, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return A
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
}
func Fn9745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, p, c, q, r, s, h, t, d, u, v, w, e, x int32
	var i, j, f, y, k, l, z, n, A, B, C, D int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 753466112737284
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	h = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175432
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+152))
	e = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175434
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn9739(m, b, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175436
	if e == k {
		goto b
	}
	l = Fn13584(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175438
	if f == n {
		goto b
	}
	A = Fn9690(m, f, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return A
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
}
func Fn9764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, p, c, q, r, s, h, t, d, u, v, w, e, x int32
	var i, j, f, y, k, l, z, n, A, B, C, D int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 753594961756164
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	h = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175462
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+152))
	e = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175464
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn9758(m, b, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175466
	if e == k {
		goto b
	}
	l = Fn13584(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175468
	if f == n {
		goto b
	}
	A = Fn9690(m, f, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return A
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
}
func Fn9778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, p, c, q, r, s, h, t, d, u, v, w, e, x int32
	var i, j, f, y, k, l, z, n, A, B, C, D int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 753728105742340
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	h = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175493
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+152))
	e = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175495
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn9772(m, b, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175497
	if e == k {
		goto b
	}
	l = Fn13584(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175499
	if f == n {
		goto b
	}
	A = Fn9690(m, f, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return A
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
}
func Fn9823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, p, c, q, r, s, h, t, d, u, v, w, e, x int32
	var i, j, f, y, k, l, z, n, A, B, C, D int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 754209142079492
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	h = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175605
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+152))
	e = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175607
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn9816(m, b, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175609
	if e == k {
		goto b
	}
	l = Fn13584(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175611
	if f == n {
		goto b
	}
	A = Fn9690(m, f, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return A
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
}
func Fn9845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, p, c, q, r, s, h, t, d, u, v, w, e, x int32
	var i, j, f, y, k, l, z, n, A, B, C, D int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 754337991098372
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	h = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175635
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+152))
	e = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175637
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn9839(m, b, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175639
	if e == k {
		goto b
	}
	l = Fn13584(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175641
	if f == n {
		goto b
	}
	A = Fn9690(m, f, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return A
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
}
func Fn9885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, p, c, q, r, s, h, t, d, u, v, w, e, x int32
	var i, j, f, y, k, l, z, n, A, B, C, D int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 754694473383940
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	h = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175718
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+152))
	e = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175720
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn9879(m, b, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175722
	if e == k {
		goto b
	}
	l = Fn13584(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175724
	if f == n {
		goto b
	}
	A = Fn9690(m, f, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return A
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
}
func Fn9916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, p, c, q, r, s, h, t, d, u, v, w, e, x int32
	var i, j, f, y, k, l, z, n, A, B, C, D int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 754939286519812
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	h = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175775
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+152))
	e = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175777
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn9910(m, b, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175779
	if e == k {
		goto b
	}
	l = Fn13584(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175781
	if f == n {
		goto b
	}
	A = Fn9690(m, f, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return A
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
}
func Fn9932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, p, c, q, r, s, h, t, d, u, v, w, e, x int32
	var i, j, f, y, k, l, z, n, A, B, C, D int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 755072430505988
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	h = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175806
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+152))
	e = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175808
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn9924(m, b, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175810
	if e == k {
		goto b
	}
	l = Fn13584(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175812
	if f == n {
		goto b
	}
	A = Fn9690(m, f, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return A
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
}
func Fn9951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, p, c, q, r, s, h, t, d, u, v, w, e, x int32
	var i, j, f, y, k, l, z, n, A, B, C, D int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 755295768805380
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	h = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175858
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+152))
	e = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175860
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn9944(m, b, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175862
	if e == k {
		goto b
	}
	l = Fn13584(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175864
	if f == n {
		goto b
	}
	A = Fn9690(m, f, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return A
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
}
func Fn9962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, p, c, q, r, s, h, t, d, u, v, w, e, x int32
	var i, j, f, y, k, l, z, n, A, B, C, D int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 755424617824260
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	h = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175888
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+152))
	e = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175890
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn9956(m, b, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175892
	if e == k {
		goto b
	}
	l = Fn13584(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175894
	if f == n {
		goto b
	}
	A = Fn9690(m, f, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return A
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
}
func Fn9976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, p, c, q, r, s, h, t, d, u, v, w, e, x int32
	var i, j, f, y, k, l, z, n, A, B, C, D int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 755557761810436
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	h = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175919
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+152))
	e = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175921
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn9970(m, b, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175923
	if e == k {
		goto b
	}
	l = Fn13584(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175925
	if f == n {
		goto b
	}
	A = Fn9690(m, f, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return A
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
}
func Fn9996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, p, c, q, r, s, h, t, d, u, v, w, e, x int32
	var i, j, f, y, k, l, z, n, A, B, C, D int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 753195529797636
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	h = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175369
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+152))
	e = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175371
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn9990(m, b, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175373
	if e == k {
		goto b
	}
	l = Fn13584(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175375
	if f == n {
		goto b
	}
	A = Fn9690(m, f, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return A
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
}
func Fn10016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, p, c, q, r, s, h, t, d, u, v, w, e, x int32
	var i, j, f, y, k, l, z, n, A, B, C, D int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 755686610829316
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	h = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175949
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+152))
	e = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175951
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn10010(m, b, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175953
	if e == k {
		goto b
	}
	l = Fn13584(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175955
	if f == n {
		goto b
	}
	A = Fn9690(m, f, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return A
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
}
func Fn10030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, p, c, q, r, s, h, t, d, u, v, w, e, x int32
	var i, j, f, y, k, l, z, n, A, B, C, D int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 755815459848196
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	h = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175979
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+152))
	e = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175981
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn10024(m, b, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175983
	if e == k {
		goto b
	}
	l = Fn13584(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175985
	if f == n {
		goto b
	}
	A = Fn9690(m, f, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return A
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
}
func Fn10311(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, q, b, r, g, d, s, t, u, e, v, w, x, y, k, z int32
	var l, h, A, B, C, D, E int32
	var c, f, n, o, i, p float64
	j = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 701320914796546
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == j {
		goto a
	}
	d = Fn3477(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163290
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163291
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if t < u {
		goto e
	}
	p = float64(48)
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = D
	m.G0 = b + 32
	return p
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
b:
	return float64(0)
e:
	c = float64(0)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163292
	e = Fn3478(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163295
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967267 < uint32(y+-1926) {
		l = e
		goto h
	}
	k = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	l = k
h:
	h = Fn13616(m, l, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if base.F64_ne(c, c) != 0 {
		o = c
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
	i = f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163291
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if B < C {
		c = i
		goto g
	}
	p = base.F64_add(i, float64(48))
	goto f
d:
	i = o
	goto i
c:
	if base.F64_ge(c, f) != 0 {
		goto j
	}
	n = f
k:
	o = n
	goto d
j:
	n = c
	goto k
}
func Fn10335(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, t, b, u, g, d, v, w, x, e, y, k, z, l, A, h int32
	var B, C, D, n, o, p, E, F, G, H, I, J int32
	var c, f, q, r, i, s float64
	j = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 701123346300930
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == j {
		goto b
	}
	d = Fn3477(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163244
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163245
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w < x {
		goto e
	}
	s = float64(0)
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = I
	m.G0 = b + 32
	return s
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
	return float64(0)
e:
	c = float64(0)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163246
	e = Fn3478(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163249
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	l = z << 3
	A = *(*int32)(unsafe.Add(a, uint32(k+l)+16))
	if 4294967267 < uint32(A+-1926) {
		n = e
		o = k
		p = l
		goto h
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
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	n = h
	o = D
	p = C << 3
h:
	E = *(*int32)(unsafe.Add(a, uint32(o+p)+132))
	f = m.T0[E].(func(*base.Module, int32, int32) float64)(m, n, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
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
	i = f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163245
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G < H {
		c = i
		goto g
	}
	s = i
	goto f
d:
	i = r
	goto i
c:
	if base.F64_ge(c, f) != 0 {
		goto j
	}
	q = f
k:
	r = q
	goto d
j:
	q = c
	goto k
}
func Fn10336(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, t, b, u, g, d, v, w, x, e, y, k, z, l, A, h int32
	var B, C, D, n, o, p, E, F, G, H, I, J int32
	var c, f, q, r, i, s float64
	j = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 701157706039298
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == j {
		goto b
	}
	d = Fn3477(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163252
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163253
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w < x {
		goto e
	}
	s = float64(0)
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = I
	m.G0 = b + 32
	return s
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
	return float64(0)
e:
	c = float64(0)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163254
	e = Fn3478(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163257
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	l = z << 3
	A = *(*int32)(unsafe.Add(a, uint32(k+l)+16))
	if 4294967267 < uint32(A+-1926) {
		n = e
		o = k
		p = l
		goto h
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
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	n = h
	o = D
	p = C << 3
h:
	E = *(*int32)(unsafe.Add(a, uint32(o+p)+136))
	f = m.T0[E].(func(*base.Module, int32, int32) float64)(m, n, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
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
	i = f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163253
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G < H {
		c = i
		goto g
	}
	s = i
	goto f
d:
	i = r
	goto i
c:
	if base.F64_ge(c, f) != 0 {
		goto j
	}
	q = f
k:
	r = q
	goto d
j:
	q = c
	goto k
}
func Fn10337(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var v, w, b, x, c, y, i, d, e, z, j, A, k, B, g, C int32
	var D, E, l, n, o, F, G, f, p, q, H, I int32
	var r, s, J, t, h, u float64
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 701187770810369
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == v {
		goto a
	}
	r = float64(0)
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y < 1 {
		u = r
		goto c
	}
	i = c
	s = r
	d = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163259
	e = Fn3618(m, i, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163262
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	k = A << 3
	B = *(*int32)(unsafe.Add(a, uint32(j+k)+16))
	if 4294967267 < uint32(B+-1926) {
		l = e
		n = j
		o = k
		goto e
	}
	g = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	l = g
	n = E
	o = D << 3
e:
	F = *(*int32)(unsafe.Add(a, uint32(n+o)+128))
	J = m.T0[F].(func(*base.Module, int32, int32) float64)(m, l, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163263
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163258
	t = base.F64_add(s, J)
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if d == p+-1 {
		goto f
	}
	h = base.F64_add(t, float64(20))
g:
	q = d + 1
	if q < p {
		i = f
		s = h
		d = q
		goto d
	}
	u = h
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = H
	m.G0 = b + 32
	return u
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
	return float64(0)
f:
	h = t
	goto g
}
func Fn10420(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, k, f, d, l, n, o, p, q, r, g, h, c, s int32
	var e, t, u, v, w, x, y, z int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 532051958693891
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == i {
		goto b
	}
	d = Fn3603(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 123879
	if d == 0 {
		g = i
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967267 < uint32(p+-1926) {
		g = d
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 123880
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	c = Fn22911(m, 82955784)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4624633867356078080
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(e)
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 123883
	if h == e {
		goto b
	}
	Fn3599(m, h, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = y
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
func Fn10426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, e, n, d, o, p, q, r, s int32
	var f, t, u, v, w, x, y int32
	_ = w
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158501
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158502
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158503
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158504
	Fn21047(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 158505
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn21047(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158506
	d = Fn21045(m, l1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 42 {
		goto e
	}
	if d == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158511
	w = Fn1586(m, c, d)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		e = 158512
		goto d
	}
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	t = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = v
	m.G0 = b + 32
	return t
f:
	f = 158513
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158507
	p = Fn21045(m, l1, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 41 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158508
	Fn21047(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158509
	Fn21047(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 158510
	goto b
}
func Fn10605(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, j, c, h, d, s, t, u, v, k, w int32
	var l, x, y, i, e, z, n, A, B, C, D, E, f, F, G int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 204156975448065
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == o {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	j = r
d:
	c = j + -1
	if 0 <= c {
		goto e
	}
	f = 0
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = F
	m.G0 = b + 32
	return f
a:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 47541
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	e = Fn3618(m, i, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 47542
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = 0
	if e == n {
		f = n
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if 4294967293 < uint32(C+-3681) {
		f = e
		goto c
	}
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	f = D
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 47536
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	d = Fn3618(m, h, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 47539
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-3681) {
		l = d
		goto g
	}
	k = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	l = k
g:
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	y = *(*int32)(unsafe.Add(a, _consts[43]))
	if x == y {
		j = c
		goto d
	}
	goto f
b:
	return 0
}
func Fn10739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, o, f, d, g, p, c, q, r, s, t, e, u int32
	var v, w, h, i, x, y, z, A, B, j, C, D int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == k {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102251
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == f {
		goto b
	}
	g = Fn2906(m, d, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102252
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn11777(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 102253
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102254
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+108))
	e = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102255
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102256
	v = Fn11759(m, c, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v < 1 {
		goto d
	}
	h = e
e:
	j = h
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return j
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
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 102257
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102258
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+108))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		j = A
		goto f
	}
a:
	return 0
d:
	h = c
	goto e
}
func Fn10886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, c, n, d, o, p, q, r, s, t int32
	var e, u, v, w, x, y, f, z, A int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 91927
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91928
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+108))
	c = m.T0[l].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 91929
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91930
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91931
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91932
	o = Fn2953(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91933
	q = Fn2954(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91934
	s = Fn2955(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91935
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn11779(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91936
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	v = Fn10882(m, l2, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = z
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91937
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	x = Fn10881(m, l2, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
	goto d
}
func Fn11122(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var k, l, b, n, d, o, e, p, f, q, r, s, t, u, v, w int32
	var x, y, z, A, B int32
	var C, D, E, c, g, i, j, h float64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160878
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = Fn11116(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160880
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn18004(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160881
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	C = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160882
	f = Fn11121(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160884
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	D = Fn15477(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160885
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+164))
	E = m.T0[u].(func(*base.Module, int32, int32) float64)(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160886
	if l2 == 0 {
		goto b
	}
	c = base.F64_add(C, D)
	w = *(*int32)(unsafe.Add(a, _consts[44]))
	if l2 == w {
		h = c
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[45]))
	if l2 == x {
		h = c
		goto c
	}
	g = base.F64_add(c, E)
	y = *(*int32)(unsafe.Add(a, _consts[46]))
	if l2 != y {
		goto d
	}
	i = g
e:
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	if l2 != z {
		goto f
	}
	j = g
g:
	h = j
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = A
	m.G0 = b + 32
	return h
a:
	return float64(0)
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
d:
	i = base.F64_mul(base.F64_add(c, g), float64(0.5))
	goto e
f:
	j = i
	goto g
}
func Fn11589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, h, b, i, j, k, l, n, o, c, p, q, r, s, t, e int32
	var f, u, g, v, w, x, y, z, A, B, C, D int32
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127944
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l2 == d {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-6021) < 8 {
		c = l2
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127945
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		e = d
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if r&-2 == 3960 {
		e = l3
		goto c
	}
	s = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127946
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn11777(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127948
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto d
	}
	g = Fn11789(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127950
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+152))
	m.T0[y].(func(*base.Module, int32, int32))(m, c, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127951
	A = Fn8460(m)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[4])) = C
		m.G0 = b + 32
		return A
	}
a:
	return 0
d:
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
func Fn11601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, h, b, i, j, k, l, n, o, c, p, q, r, e, s, f int32
	var t, g, u, v, w, x, y, z, A, B int32
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128011
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l2 == d {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-6021) < 8 {
		c = l2
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128012
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128013
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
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
a:
	return 0
d:
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if base.B2i32(uint32(r+-7047) < 2) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128013
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	f = l3
f:
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128015
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == g {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+160))
	m.T0[w].(func(*base.Module, int32, int32))(m, c, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128016
	y = Fn8460(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = A
	m.G0 = b + 32
	return y
e:
	e = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128013
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	f = e
	goto f
}
func Fn11652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, k, b, l, n, o, p, q, r, c, h, i, s, t, u, v int32
	var w, d, e, j, f, x, y, z, A, B, C int32
	_ = x
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 127199
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l3 == g {
		c = g
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967293 < uint32(p+-5889) {
		c = l3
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127200
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if h != 0 {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127201
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	i = Fn11780(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = base.I32_div_s(l1-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = i
	d = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127202
	e = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127203
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127205
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	x = Fn3462(m, f, d, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 127206
	z = Fn8460(m)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[4])) = B
		m.G0 = b + 32
		return z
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
func Fn11664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, k, b, l, n, o, p, q, r, c, d, e, f, s, t, g int32
	var j, h, u, v, w, x, y, z int32
	_, _ = s, u
	i = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128567
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l2 == i {
		c = i
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-5075) < 2 {
		c = l2
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128568
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128569
	d = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128570
	e = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128572
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	s = Fn3413(m, f, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128573
	if g == j {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128575
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	u = Fn3413(m, h, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128576
	w = Fn8460(m)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[4])) = y
		m.G0 = b + 32
		return w
	}
b:
	return 0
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
}
func Fn12119(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) int32 {
	a := m.M
	var g, h, b, i, j, c, k, l, n, e, d, o, p, q, f, r int32
	var s int32
	var t, u, v, w float64
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 95837
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l3 == g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95839
	j = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 398250842521601
	c = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if c == j {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95840
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	t = *(*float64)(unsafe.Add(a, uint32(c)+24))
	u = *(*float64)(unsafe.Add(a, uint32(c)+32))
	k = Fn12116(m, l0, base.F64_add(l1, t), base.F64_add(l2, u))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95841
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 398242252587009
	d = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == n {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = e
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95843
	w = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	p = Fn12116(m, l0, base.F64_add(l1, v), base.F64_add(l2, w))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		f = 1
		goto d
	}
c:
	f = 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = r
	m.G0 = b + 48
	return f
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
func Fn12379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, g, o, c, h, p, e, q, f, r, s int32
	var i, t, u, v, w, x int32
	var y, z float32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 25704
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	d = Fn22911(m, 83055232)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25705
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn12380(m, d, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25706
	if c == h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25707
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p <= 2 {
		goto b
	}
	e = (c + 15) & -4
	y = *(*float32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25708
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q <= 2 {
		goto b
	}
	z = *(*float32)(unsafe.Add(a, uint32(e)+8))
	*(*float32)(unsafe.Add(a, uint32(e)+8)) = base.F32_demote_f64(base.F64_add(base.F64_mul(base.F64_div(base.F64_convert_i32_s(l1), float64(100)), base.F64_promote_f32(z)), base.F64_promote_f32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25709
	f = Fn22911(m, 83055232)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25710
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn12381(m, f, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25711
	t = Fn12370(m, i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[4])) = v
		m.G0 = b + 32
		return t
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn12383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, g, o, c, h, p, e, q, f, r, s int32
	var i, t, u, v, w, x int32
	var y, z float32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 25712
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	d = Fn22911(m, 83055232)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25713
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn12380(m, d, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25714
	if c == h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25715
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p <= 2 {
		goto b
	}
	e = (c + 15) & -4
	y = *(*float32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25716
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q <= 2 {
		goto b
	}
	z = *(*float32)(unsafe.Add(a, uint32(e)+8))
	*(*float32)(unsafe.Add(a, uint32(e)+8)) = base.F32_demote_f64(base.F64_add(base.F64_promote_f32(y), base.F64_mul(base.F64_div(base.F64_convert_i32_s(l1), float64(-100)), base.F64_promote_f32(z))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25717
	f = Fn22911(m, 83055232)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25718
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn12381(m, f, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25719
	t = Fn12370(m, i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[4])) = v
		m.G0 = b + 32
		return t
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn12541(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, g, e, p, h, q, i, c, r, s, d, t, u, v int32
	var f, w, j, x, y, z, A, B, C, k, l, D int32
	_, _, _ = n, u, x
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, _consts[48]))
	if e == p {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177588
	h = Fn1583(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177589
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177590
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177591
	d = Fn1572(m, c, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177592
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177593
	u = Fn1586(m, d, 40)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177594
	f = Fn1572(m, d, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177596
	if f == j {
		goto b
	}
	x = Fn1586(m, f, 41)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 177597
	z = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = z
	l = B
d:
	*(*int32)(unsafe.Add(a, _consts[4])) = l
	m.G0 = b + 32
	return k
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
	C = *(*int32)(unsafe.Add(a, _consts[49]))
	k = C
	l = g
	goto d
a:
	return 0
}
func Fn12644(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, e, n, o, p, h, q, r, c, f, s, t, u int32
	var i, v, w, d, g, x, y, z int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == j {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if p&-2 == 2170 {
		c = e
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 187119
	h = *(*int32)(unsafe.Add(a, _consts[50]))
	if h&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = h | 1
	Fn12307(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = *(*int32)(unsafe.Add(a, _consts[51]))
	c = r
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != 0 {
		goto f
	}
	d = 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187122
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		goto g
	}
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
f:
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if u&-2 == 2170 {
		d = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187120
	i = *(*int32)(unsafe.Add(a, _consts[50]))
	if i&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = i | 1
	Fn12307(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
h:
	w = *(*int32)(unsafe.Add(a, _consts[52]))
	d = w
	goto b
g:
	Fn14058(m, g, l1, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = z
	m.G0 = b + 32
	return
}
func Fn13074(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, t, u, v, w, f, g, x, h, i, y, j, z int32
	var A, k, l, B, n, o, p, d, e, C, c, D, E, F int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48712
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if l0 == q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48713
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	t = Fn13427(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48714
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, _consts[53]))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if base.B2i32(v == w) == f {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48715
	g = 89440980
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[54]))
	if h&1 == x {
		d = g
		e = h
		goto a
	}
	c = g
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = E
	m.G0 = b + 32
	return D
d:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[54])) = e | 1
	Fn13067(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	c = d
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48717
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, _consts[53]))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if base.B2i32(z == A) == k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48718
	l = 89440976
	B = 0
	n = *(*int32)(unsafe.Add(a, _consts[54]))
	if n&1 == B {
		d = l
		e = n
		goto a
	}
	c = l
	goto b
c:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48716
	i = 89440972
	y = 0
	j = *(*int32)(unsafe.Add(a, _consts[54]))
	if j&1 == y {
		d = i
		e = j
		goto a
	}
	c = i
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48719
	o = 89440968
	p = *(*int32)(unsafe.Add(a, _consts[54]))
	if p&1 != 0 {
		c = o
		goto b
	}
	d = o
	e = p
	goto a
}
func Fn13101(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, n, f, c, o, p, q, e, r, s, t int32
	var u, h, v, g, w, x, y, z, A int32
	var B, C float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137442
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	d = Fn22911(m, 83119808)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137443
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn13868(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137445
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137446
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137447
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(p < q) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137448
	e = Fn3478(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137450
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-4653) < 2 {
		g = e
		goto e
	}
	h = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	g = h
e:
	B = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137451
	C = *(*float64)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn13873(m, d, B, C)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137447
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x < y {
		goto d
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = z
	m.G0 = b + 32
	return d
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
}
func Fn13314(m *base.Module, l0 int32) {
	a := m.M
	var k, l, b, n, e, c, o, p, q, r, s, t, d, f, g, u int32
	var i, v, h, j, w, x, y int32
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 444224172457986
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	e = b + 4
	*(*int32)(unsafe.Add(a, _consts[4])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c != 0 {
		goto d
	}
	d = 0
	f = e
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103430
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 243511760781312
	g = Fn22911(m, 83078664)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103432
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	v = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 156489
	if h == v {
		goto c
	}
	j = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103433
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if d == j {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+97)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = x
	m.G0 = b + 48
	return
d:
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if 4294967293 < uint32(q+-5089) {
		d = c
		f = e
		goto a
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		d = r
		f = t
		goto a
	}
b:
	return
c:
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
func Fn13450(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var k, l, b, n, o, p, q, r, s, t, u, v, c, w, d, x int32
	var y, e, z, A, f, g, B, C, D, E, F, G int32
	var h, H, i, j float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179597
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179598
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+108))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	j = float64(0)
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = F
	m.G0 = b + 32
	return j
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
	h = float64(0)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179599
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+104))
	c = m.T0[v].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179601
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(d+x<<3)+16))
	if 4294967291 < uint32(y+-3077) {
		f = c
		g = d
		goto f
	}
	e = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	f = e
	g = A
f:
	H = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179598
	i = base.F64_add(h, H)
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(g+B<<3)+108))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		h = i
		goto e
	}
	j = i
	goto d
a:
	return float64(0)
}
func Fn13575(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r float64
	var s, t, u, v, w float64
	var x, y int32
	c = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	d = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	b = float64(0.5)
	e = base.F64_mul(base.F64_add(c, d), b)
	f = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	g = base.F64_mul(base.F64_add(d, f), b)
	h = base.F64_mul(base.F64_add(e, g), b)
	i = *(*float64)(unsafe.Add(a, uint32(l0)+64))
	j = base.F64_mul(base.F64_add(f, i), b)
	k = base.F64_mul(base.F64_add(g, j), b)
	l = base.F64_mul(base.F64_add(h, k), b)
	n = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	p = base.F64_mul(base.F64_add(n, o), b)
	q = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	r = base.F64_mul(base.F64_add(o, q), b)
	s = base.F64_mul(base.F64_add(p, r), b)
	t = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	u = base.F64_mul(base.F64_add(q, t), b)
	v = base.F64_mul(base.F64_add(r, u), b)
	w = base.F64_mul(base.F64_add(s, v), b)
	if l1 == 0 {
	} else {
		*(*float64)(unsafe.Add(a, uint32(l1)+64)) = l
		*(*float64)(unsafe.Add(a, uint32(l1)+56)) = w
		*(*float64)(unsafe.Add(a, uint32(l1)+48)) = h
		*(*float64)(unsafe.Add(a, uint32(l1)+40)) = s
		*(*float64)(unsafe.Add(a, uint32(l1)+32)) = e
		*(*float64)(unsafe.Add(a, uint32(l1)+24)) = p
		*(*float64)(unsafe.Add(a, uint32(l1)+16)) = c
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = n
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	if l2 == x {
	} else {
		*(*float64)(unsafe.Add(a, uint32(l2)+64)) = i
		*(*float64)(unsafe.Add(a, uint32(l2)+56)) = t
		*(*float64)(unsafe.Add(a, uint32(l2)+48)) = j
		*(*float64)(unsafe.Add(a, uint32(l2)+40)) = u
		*(*float64)(unsafe.Add(a, uint32(l2)+32)) = k
		*(*float64)(unsafe.Add(a, uint32(l2)+24)) = v
		*(*float64)(unsafe.Add(a, uint32(l2)+16)) = l
		*(*float64)(unsafe.Add(a, uint32(l2)+8)) = w
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = y
	return
}
func Fn14000(m *base.Module) int32 {
	a := m.M
	var o, p, b, q, g, r, h, i, c, s, t, u, d, v, e, w int32
	var j, x, y, k, l, f, z, A, n, B int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 168204
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	g = *(*int32)(unsafe.Add(a, _consts[55]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = g | 1
	Fn13990(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[56]))
	if h != 0 {
		n = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168205
	i = 0
	c = Fn5107(m, i, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168206
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn5109(m, c, 123, 124)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168207
	Fn5109(m, c, 125, 126)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168208
	d = Fn5120(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168209
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn5127(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168210
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	j = Fn5133(m, d, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168211
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	y = *(*int32)(unsafe.Add(a, _consts[57]))
	k = 0
	l = -1
	f = Fn5102(m, y, k, j, k, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168212
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn5103(m, d, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = f
	n = f
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = B
	m.G0 = b + 32
	return n
a:
	return 0
}
func Fn14168(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, e, v, i, w, j, x, k, c, d, f, y, g int32
	var z, l, A, h, n, B, C, o, p, D, q, r, E, F int32
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 614700014370820
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = Fn14177(m, l0, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143123
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if e == 0 {
		goto b
	}
	j = Fn18291(m, e, i, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		r = j
		goto c
	}
	c = j
	d = k
	f = -1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143124
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = Fn14177(m, d, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143126
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	l = Fn18233(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143128
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	n = Fn18291(m, h, l, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143130
	C = 0
	o = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if c == C {
		goto b
	}
	p = Fn17659(m, c, n, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if q != 0 {
		c = p
		d = q
		f = f + -1
		goto d
	}
	r = p
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = E
	m.G0 = b + 32
	return r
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
func Fn14325(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, f, o, d, p, g, q, c, r, s, t, e, u int32
	var v, w, x, h, i, y, z, A int32
	var j int64
	_, _ = k, w
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 474250288824324
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	f = *(*int32)(unsafe.Add(a, _consts[59]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = f | 1
	Fn14316(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110421
	d = Fn22911(m, 83147680)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110422
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	g = Fn1583(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110423
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110424
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110425
	t = *(*int32)(unsafe.Add(a, _consts[60]))
	e = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110427
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto c
	}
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
c:
	w = Fn1572(m, e, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110428
	i = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110429
	Fn1605(m, d, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = A
	m.G0 = b + 32
	return d
}
func Fn14329(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, f, k, c, l, n, o, d, p, g, q, r, s int32
	var t, u, e, v, w, x, y, z, A, B int32
	_ = v
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 48787
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l0 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48788
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	f = Fn14526(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48790
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 48791
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48792
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(n < o) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48793
	d = Fn3478(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48794
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	g = 0
	if d == g {
		e = g
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if uint32(s+-3745) < 2 {
		e = d
		goto c
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48796
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if l1 == 0 {
		goto b
	}
	v = Fn3413(m, l1, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 48797
	Fn14329(m, e, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48792
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y < z {
		goto e
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = A
	m.G0 = b + 32
	return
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
	return
}
func Fn14480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64) int32 {
	a := m.M
	var k, l, b, n, d, o, p, q int32
	var e int64
	var r, s, t, c, f, g, h, i, j, u, v, w, x, y float64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 517869976682500
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	d = Fn22911(m, 83102656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120577
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120578
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if l1 == 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120579
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if l2 == 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120580
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	if l3 == 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 120581
	c = base.F64_sub(float64(1), l4)
	f = base.F64_mul(c, base.F64_mul(c, c))
	g = base.F64_mul(c, float64(3))
	h = base.F64_mul(l4, base.F64_mul(c, g))
	i = base.F64_mul(l4, base.F64_mul(l4, g))
	j = base.F64_mul(l4, base.F64_mul(l4, l4))
	u = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	v = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	w = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	x = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	y = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(base.F64_add(base.F64_add(base.F64_mul(f, v), base.F64_mul(h, w)), base.F64_mul(i, x)), base.F64_mul(j, y))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(base.F64_add(base.F64_add(base.F64_mul(f, r), base.F64_mul(h, s)), base.F64_mul(t, i)), base.F64_mul(j, u))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = p
	m.G0 = b + 32
	return d
b:
	return 0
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
}
func Fn14481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64) int32 {
	a := m.M
	var l, n, b, o, d, p, e, q, h, r, f, s, i, t, j, u int32
	var v, w, g, x, y, z, A, B, c, C int32
	var k int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 517912926355460
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	d = Fn14482(m, l0, l1, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120587
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = Fn14482(m, l1, l2, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120588
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	h = Fn14482(m, l2, l3, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120589
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	f = Fn14482(m, d, e, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120590
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	i = Fn14482(m, e, h, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120591
	j = Fn14482(m, f, i, l4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120592
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	v = Fn25510(m, 83102656)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = Fn22907(m, v, 4)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[13]))
		A = *(*int32)(unsafe.Add(a, _consts[14]))
		B = base.I32_div_s(g-A, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
		c = (g + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(c))) = l0
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
		C = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[4])) = C
		m.G0 = b + 32
		return g
	}
a:
	return 0
}
func Fn14669(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, k, l, c, n, o, p, q, r, s, e, t, u int32
	var v, w, f, d, x, y, z, A, B, g, C, D int32
	_ = k
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156683
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = Fn4163(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n != 0 {
		goto d
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return
b:
	return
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156684
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156685
	if l1 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	if s < e {
		goto f
	}
	f = l1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156686
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	A = *(*int32)(unsafe.Add(a, _consts[14]))
	B = base.I32_div_s(l0-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	if e < x {
		goto h
	}
	g = l1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	goto e
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156684
	goto a
f:
	f = c
	goto g
h:
	g = d
	goto i
}
func Fn14677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, e, q, f, c, r, s, t, h, g int32
	var d, i, u, v, w, x, y, z int32
	_, _ = s, u
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 77149
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77150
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
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if p&-2 != 1464 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	f = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77151
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r < 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77152
	s = Fn3624(m, c, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77153
	g = *(*int32)(unsafe.Add(a, uint32(f)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == h {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77154
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i < 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77155
	u = Fn3624(m, d, i+-1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 77156
	w = Fn8460(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = y
	m.G0 = b + 32
	return w
d:
	e = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77150
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = e
	goto e
a:
	return 0
}
func Fn14742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, h, s, t, d, u, i, e, c, v, w int32
	var x, y, j, z, k, l, f, A, B, C, g, D, E int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if l2 == n {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = q + r<<3
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if s&-2 != 6044 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 131584
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if t&-2 == 6044 {
		i = l2
		goto e
	}
	d = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131585
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	i = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131587
	e = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	c = Fn4067(m, e, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131588
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-6391) {
		k = c
		goto f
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
	k = j
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != 0 {
		g = l
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131590
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	A = Fn14761(m, f, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != l2 {
		g = 0
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 131591
	if l1 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	g = C
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = D
	m.G0 = b + 32
	return g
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
	return 0
}
func Fn14877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, f, q, d, r, s, g, e, t, h, i int32
	var u, j, v, w, x, y int32
	var k int64
	_ = l
	l = 0
	n = m.G0
	b = n - 64
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 695728867377156
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	c = Fn14875(m, l0, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161989
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	f = Fn18016(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161990
	d = Fn14875(m, l0, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161991
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	s = 0
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 695711687507969
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	if e == s {
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161993
	h = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if d == t {
		goto b
	}
	i = Fn17976(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161994
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161995
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	v = Fn12499(m, l1, i, f, j)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[4])) = x
		m.G0 = b + 64
		return v
	}
a:
	return 0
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
}
func Fn14967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, q, r, s, t, d, u, v, w, f, x int32
	var y, z, A, h, B, e, i, j, k, g, C, D int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 95906
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95907
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95908
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+116))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s + -1
c:
	if 0 <= d {
		goto f
	}
	g = 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
	return g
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
e:
	g = e
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95909
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+100))
	f = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95911
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if A&-2 == 4984 {
		e = f
		goto g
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
	e = h
g:
	i = *(*int32)(unsafe.Add(a, uint32(e)+28))
	j = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if l1 != j {
		goto h
	}
	if l2 == i {
		g = e
		goto d
	}
h:
	k = d + -1
	if l2 != j {
		d = k
		goto c
	}
	if l1 != i {
		d = k
		goto c
	}
	goto e
	goto e
}
func Fn15043(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, f, l, e, n, o, d, p, q, r, s, g int32
	var t, u, v, c, w int32
	_ = r
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 54297
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	f = Fn5747(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	switch f + -97 {
	case 0:
		goto c
	case 1, 3, 4, 5, 6, 8, 9, 10, 13, 14, 15, 17, 20:
		goto d
	case 2:
		c = 6
		goto b
	case 7, 21:
		goto e
	case 11, 12, 19:
		goto f
	case 16, 18:
		goto g
	default:
	}
	if f == 122 {
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54298
	e = Fn22911(m, 82591976)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54299
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	d = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54300
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54301
	r = Fn1586(m, d, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54302
	g = Fn1573(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54303
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1605(m, e, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54304
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = w
	m.G0 = b + 32
	return c
h:
	c = 0
	goto b
c:
	c = 7
	goto b
g:
	c = 4
	goto b
f:
	c = 2
	goto b
e:
	c = 1
	goto b
a:
	return 0
}
func Fn15189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, n, o, c, p, q, r, f, e, s int32
	var t, u, d, v, w, x, y, z, A, B, C, D, E, F int32
	_, _ = g, x
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 99481
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = Fn15187(m, l2, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99482
	l = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	n = Fn15187(m, l2, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99483
	c = Fn22911(m, 83181416)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99484
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	q = Fn15184(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(base.B2i32(n == e))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(j == e))
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99485
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	d = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99486
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99487
	x = Fn1626(m, d, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99488
	z = Fn1573(m, d)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[13]))
		D = *(*int32)(unsafe.Add(a, _consts[14]))
		E = base.I32_div_s(c-D, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
		F = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[4])) = F
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn15340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, g, d, n, c, o, p, q, e, r, f, s, t, u int32
	var v, h, w, x, y, z, i, j, A int32
	_, _ = k, u
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if l1 != 0 {
		goto c
	}
	i = 1
	j = g
d:
	*(*int32)(unsafe.Add(a, _consts[4])) = j
	m.G0 = b + 32
	return i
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26379
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26380
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	d = Fn19305(m, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26381
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26382
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26383
	q = *(*int32)(unsafe.Add(a, _consts[61]))
	e = Fn1572(m, c, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26385
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26387
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[62]))
	u = Fn1572(m, f, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26388
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26390
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if d == 0 {
		goto b
	}
	x = Fn2189(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		i = base.B2i32(x != 0)
		j = z
		goto d
	}
a:
	return 0
}
func Fn15632(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, f, o, g, h, c, p, q, d, r, s, t, e int32
	var u, i, v, w, x, y, z, A, B, C int32
	var j int64
	_, _, _, _ = k, s, v, x
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 110921825386500
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	f = Fn1568(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25827
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25828
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25829
	d = Fn1572(m, c, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25830
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25831
	s = Fn1586(m, d, 32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25832
	e = Fn1572(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25833
	if e == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25834
	v = Fn1586(m, e, 32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25835
	x = Fn1572(m, e, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 25836
	z = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[4])) = B
		m.G0 = b + 32
		return z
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
func Fn15634(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, b, n, o, c, p, q, r, s, d, e, t, u, f, v int32
	var g, w, h, i, x, y, j, z, A int32
	_ = x
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == k {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 25837
	c = Fn22911(m, 83202696)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25838
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15635(m, c, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s < 1 {
		goto e
	}
	d = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25840
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if l1 == 0 {
		goto b
	}
	e = Fn15600(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25841
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn15636(m, c, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = d + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f < v {
		d = f
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25842
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25843
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	Fn15637(m, l2, g, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = z
	m.G0 = b + 32
	return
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
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h < 1 {
		goto c
	}
	i = h + 1
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25845
	if l1 == 0 {
		goto b
	}
	x = Fn15600(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = i + -1
	if 1 < j {
		i = j
		goto g
	}
	goto c
a:
	return
}
func Fn15675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, i, b, j, k, l, n, o, p, c, q, f, r, d, s, t int32
	var g, u, h, v, w, x, y, z int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 80422
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == e {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if n&-2 == 1474 {
		c = l1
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80423
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80424
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	q = *(*int32)(unsafe.Add(a, _consts[63]))
	f = Fn15667(m, l3, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80425
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	d = Fn22911(m, 83347544)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80426
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn19194(m, d, f, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80427
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = Fn3704(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80428
	h = Fn21015(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80430
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if c == 0 {
		goto c
	}
	w = Fn15676(m, c, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[4])) = y
		m.G0 = b + 32
		return w
	}
a:
	return 0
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
func Fn15719(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, j, c, k, l, n, o, p, e, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = s
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 681954907258882
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l0 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158781
	Fn21047(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158782
	Fn21047(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158783
	Fn21047(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158784
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158785
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn1721(m, c, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158786
	o = Fn21045(m, l0, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158787
	e = Fn21045(m, l0, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158788
	Fn21047(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158789
	s = Fn1586(m, c, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != 58 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158790
	Fn21047(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158791
	Fn21047(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158792
	w = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = y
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
func Fn16411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, i, b, j, k, l, n, o, e, p, q, r, c, s, t, f int32
	var u, v, w, d, x, y, g, z, A, B, C int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104625
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = Fn25522(m, 83239952)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn3849(m, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104626
	c = Fn22911(m, 82646704)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104627
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104628
	d = Fn22911(m, 82648584)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104629
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3962(m, d)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		g = 0
		z = *(*int32)(unsafe.Add(a, _consts[13]))
		A = *(*int32)(unsafe.Add(a, _consts[14]))
		B = base.I32_div_s(l0-A, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l5
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l4
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
		C = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[4])) = C
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16468(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, t, u, c, v, f, d, w, g, x, y, z, h int32
	var A, B, C, i, j, D, E, F, k, e, l, n, G, H, o, I int32
	var p int64
	_ = w
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 644915109298180
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = Fn25510(m, 83283184)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, 2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == f {
		i = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150157
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+104))
	h = m.T0[z].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150158
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	B = Fn18009(m, d, g, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = B
b:
	j = 0
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	E = *(*int32)(unsafe.Add(a, _consts[14]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(j)
	k = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == j {
		o = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150159
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	n = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	G = Fn18009(m, e, n, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = G
c:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = I
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn16497(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, f, g, o, h, i, p, c, q, r, s, e, t int32
	var d, u, j, v, w, x, y, z, A, B, C int32
	_, _ = v, x
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 569521253384196
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	g = Fn1583(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132603
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn1583(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132604
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132605
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132606
	s = *(*int32)(unsafe.Add(a, _consts[66]))
	e = Fn1572(m, c, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132608
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	d = Fn1572(m, e, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132609
	if d == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132610
	v = Fn1586(m, d, 32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132611
	x = Fn1572(m, d, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 132612
	z = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[4])) = B
		m.G0 = b + 32
		return z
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
func Fn16924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, l, b, n, o, p, q, r, s, e, t, u, v, w, x, f int32
	var i, j, k, y, z int32
	var A, B, c, h, d float64
	g = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 193175
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l1 == g {
		e = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if 4294967293 < uint32(q+-7487) {
		e = l1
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193176
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l2 == 0 {
		f = g
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-7487) {
		f = l2
		goto c
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193177
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if e == 0 {
		goto d
	}
	A = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 193178
	if f == 0 {
		goto d
	}
	B = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193179
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = base.F64_sub(A, B)
	if base.F64_eq(c, c) != 0 {
		goto f
	}
	d = c
g:
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
		goto h
	}
	k = base.I32_trunc_sat_f64_s(d)
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = y
	m.G0 = b + 32
	return k
a:
	return 0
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
h:
	if base.F64_gt(d, float64(0)) != 0 {
		goto j
	}
	i = -2147483648
k:
	if base.F64_ne(d, d) != 0 {
		goto l
	}
	j = i
m:
	k = j
	goto i
f:
	if base.F64_lt(c, float64(0)) != 0 {
		h = float64(-1)
		goto e
	}
	if base.F64_gt(c, float64(0)) == 0 {
		h = c
		goto e
	}
	h = float64(1)
e:
	d = h
	goto g
j:
	i = 2147483647
	goto k
l:
	j = 0
	goto m
}
func Fn17059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, e, f, g, u, c, h, i, v, j, w, k, l int32
	var n, x, d, o, p, y, z, A, B int32
	var q int64
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 639782623379462
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if e == r {
		goto a
	}
	g = Fn16546(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148962
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148965
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	v = *(*int32)(unsafe.Add(a, _consts[67]))
	if h == v {
		goto c
	}
	j = 89443304
d:
	w = *(*int32)(unsafe.Add(a, _consts[68]))
	if h == w {
		goto e
	}
	k = j
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	n = Fn16552(m, c, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148966
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148968
	o = *(*int32)(unsafe.Add(a, uint32(d)+32))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if f == 0 {
		goto a
	}
	y = Fn17997(m, f, g, l, n, p, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = A
	m.G0 = b + 48
	return y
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
c:
	j = 89443436
	goto d
e:
	k = 89443440
	goto f
}
func Fn17079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, e, f, g, u, c, h, i, v, j, w, k, l int32
	var n, x, d, o, p, y, z, A, B int32
	var q int64
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 640826300432390
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if e == r {
		goto a
	}
	g = Fn16546(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149205
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149208
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	v = *(*int32)(unsafe.Add(a, _consts[67]))
	if h == v {
		goto c
	}
	j = 89443304
d:
	w = *(*int32)(unsafe.Add(a, _consts[68]))
	if h == w {
		goto e
	}
	k = j
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	n = Fn16552(m, c, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149209
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149211
	o = *(*int32)(unsafe.Add(a, uint32(d)+32))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if f == 0 {
		goto a
	}
	y = Fn17997(m, f, g, l, n, p, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = A
	m.G0 = b + 48
	return y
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
c:
	j = 89443436
	goto d
e:
	k = 89443440
	goto f
}
func Fn17089(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, n, b, o, c, p, q, r, d, s, i, t, e, u, j, v int32
	var w, f, x, k, g, y, l, z, A, B int32
	h = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 641126948143106
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == h {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+112))
	d = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149275
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149276
	e = Fn22911(m, 82841664)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149277
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	j = Fn17088(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149278
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn7837(m, e, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149279
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn7839(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149280
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149281
	g = Fn22911(m, 82840616)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149283
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if k < i {
		goto c
	}
	l = k
d:
	Fn7802(m, g, t, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = A
	m.G0 = b + 32
	return g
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
c:
	l = i
	goto d
}
func Fn17244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, f, o, g, h, p, q, r, s, i, t int32
	var u, v, d, w, x, y, z, A, B, C int32
	var e, D, E int64
	j = 0
	e = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 583574386376711
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = Fn22911(m, 83285352)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135875
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l1 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135876
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	i = 0
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, _consts[14]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135877
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn22911(m, 83273440)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	A = *(*int32)(unsafe.Add(a, _consts[14]))
	B = base.I32_div_s(d-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = D
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 48
	return d
}
func Fn17299(m *base.Module, l0 int32) {
	a := m.M
	var o, p, b, q, c, d, r, i, e, s, j, f, t, u, g, h int32
	var k, v, w, l, x, y, z, A int32
	var n float64
	_ = x
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 650528631554051
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == o {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151465
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto a
	}
	n = Fn15477(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151467
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto a
	}
	Fn16980(m, e, i, n)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151468
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == j {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = *(*int32)(unsafe.Add(a, _consts[69]))
	if t != u {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151469
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 151470
	h = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	k = Fn1980(m, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151472
	w = 0
	l = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if h == w {
		goto a
	}
	x = Fn4289(m, h, k, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = z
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
func Fn17433(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var n, o, b, p, e, q, d, r, s, t, u, v, w, x, y, z int32
	var i, g, A, h, B, C, D int32
	var f, c, j, k, l float64
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 136124
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	e = Fn13013(m, l1, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136125
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	d = Fn22911(m, 83272624)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136126
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 816327254081536
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = base.I32_div_s(d-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[4])) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136127
	f = Fn17431(m, l0, d, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136129
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if e == i {
		goto b
	}
	g = Fn13023(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136131
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	h = Fn13484(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136132
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(h)+16))
	if base.F64_ne(c, c) != 0 {
		k = c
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
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 48
	return base.F64_add(l, float64(10))
a:
	return float64(0)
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
d:
	l = k
	goto e
c:
	if base.F64_ge(c, f) != 0 {
		goto f
	}
	j = f
g:
	k = j
	goto d
f:
	j = c
	goto g
}
func Fn17525(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, q, r, f, s, g, t, h, u, i int32
	var v, d, w, c, x, y, e, z, A, B int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = *(*int32)(unsafe.Add(a, _consts[71]))
	if l0 == n {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[73]))
	if l0 == o {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[74]))
	if l0 == p {
		goto f
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	r = *(*int32)(unsafe.Add(a, _consts[75]))
	if l0 != r {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121692
	f = 89438972
	s = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if s&1 == 0 {
		d = f
		goto a
	}
	c = f
b:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = y
	m.G0 = b + 32
	return x
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121689
	e = Fn22911(m, 82587408)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121690
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121691
	Fn22925(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn10057(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	c = d
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121695
	i = 89439060
	v = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if v&1 != 0 {
		c = i
		goto b
	}
	d = i
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121694
	h = 89439052
	u = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if u&1 == 0 {
		d = h
		goto a
	}
	c = h
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121693
	g = 89439056
	t = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if t&1 == 0 {
		d = g
		goto a
	}
	c = g
	goto b
c:
	return 0
}
func Fn17629(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, k, b, l, c, g, n, o, f, d, e, p, i, q, r, j int32
	var s, t, u, v, w int32
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26422
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26424
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto a
	}
	n = Fn1943(m, g, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26425
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26426
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26427
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26428
	if d < 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p <= d {
		goto b
	}
	i = e + d
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26429
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if r <= d {
		goto b
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(i+12))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26430
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s <= d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32((f+15)&-4+d<<2))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t + -1
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = u
	m.G0 = b + 32
	return
b:
	Fn22930(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn17810(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, f, k, l, n, o, p, q, r, g, s, t int32
	var u, d, v, w, x, y, z, A, c, B, C int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 88974
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[76]))
	if f&e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = f | 1
	Fn17803(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88975
	if l0 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88976
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+100))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 3 {
		c = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88977
	g = 0
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+104))
	d = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88978
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+104))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == z {
		c = g
		goto b
	}
	switch d + -43 {
	case 0, 2:
		c = 1
		goto b
	case 1:
		goto c
	default:
	}
	if d != 35 {
		goto f
	}
	c = 1
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = B
	m.G0 = b + 32
	return c
a:
	return 0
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
c:
	c = base.B2i32(d == 42)
	goto b
f:
	if d == 126 {
		c = 1
		goto b
	}
	goto c
	goto c
}
func Fn18170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, b, n, g, h, o, p, q, r, d, s, t, j, c, i int32
	var k, u, v, w, x, y, e, z, A int32
	var B float64
	f = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 193900593545219
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == f {
		goto c
	}
	if l1 == 0 {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if h == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45147
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+104))
	d = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if d == 0 {
		e = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45148
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	t = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 193892003610625
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if c == t {
		goto c
	}
	i = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45150
	B = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+108))
	x = m.T0[w].(func(*base.Module, int32, int32, int32, float64, int32) int32)(m, d, k, i, B, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = x
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = z
	m.G0 = b + 48
	return e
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
b:
	return 0
}
func Fn18437(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, d, p, f, c, q, r, s, e, t, u int32
	var v, w, h, x, i, g, y, z, A, B, C, D, E int32
	_, _ = j, z
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 141867
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = Fn25522(m, 82763560)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = Fn3849(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141869
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141870
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141871
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(r < s) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141872
	e = Fn3478(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141874
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-6819) {
		i = e
		goto e
	}
	h = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	i = h
e:
	g = *(*int32)(unsafe.Add(a, uint32(i)+44))
	y = *(*int32)(unsafe.Add(a, _consts[77]))
	if g == y {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141876
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == 0 {
		goto b
	}
	z = Fn3897(m, d, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141871
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B < C {
		goto d
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = D
	m.G0 = b + 32
	return d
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
func Fn18813(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, d, l, n, o, p, e, q, r, f, s, g, t int32
	var u, v, w, x, c, h, y, z, A, B, C, D int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189620
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+152))
	e = m.T0[p].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189621
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189622
	g = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+192))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189627
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+120))
	m.T0[A].(func(*base.Module, int32, int32))(m, c, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = C
	m.G0 = b + 32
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
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if r == 0 {
		c = l1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189623
	f = Fn12396(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189624
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189625
	g = f
	goto d
a:
	return
}
func Fn19155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, b, g, h, e, c, s, t, u, v, i, w, x, y, j int32
	var z, f, A, d, k, l, n, o, B, p, C int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l1 == q {
		p = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133410
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	e = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto b
	}
	c = Fn12367(m, e, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133411
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	t = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if t&1 != 0 {
		goto d
	}
	Fn12236(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133413
	v = 0
	i = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if c == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+180))
	j = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133414
	f = Fn12262(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133415
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 133416
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k < d {
		goto e
	}
	l = d
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133417
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d < n {
		goto g
	}
	o = d
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = B
c:
	*(*int32)(unsafe.Add(a, _consts[4])) = p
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
e:
	l = k
	goto f
g:
	o = n
	goto h
}
func Fn19295(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, k, b, l, i, n, d, o, p, q, g, e, r, s, t, u int32
	var v, j, w, x, h, y, z, c, A, B int32
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18995
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	i = *(*int32)(unsafe.Add(a, _consts[81]))
	if i&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = i | 1
	Fn19285(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18996
	d = Fn19289(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d < 0 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18997
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18998
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	p = Fn1709(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= d {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18999
	g = 1
	e = Fn1702(m, l0, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == 40 {
		c = g
		goto b
	}
	if e == 91 {
		c = g
		goto b
	}
	if 4294967285 < uint32(e+-58) {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19000
	s = Fn19292(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19002
	u = Fn19291(m, l0, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = Fn1706(m, l0, d, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19004
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == x {
		goto c
	}
	y = Fn4356(m, h, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = base.B2i32(y == 0)
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = A
	m.G0 = b + 32
	return c
a:
	return 0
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
}
func Fn19512(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, f, k, c, l, n, o, p, e, q, r, s, t int32
	var g, u, v, w, x, d, y, z int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 19397
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	f = *(*int32)(unsafe.Add(a, _consts[83]))
	if f&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = f | 1
	Fn19510(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19398
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19399
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn19521(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19400
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19401
	o = Fn1709(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o < 2 {
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19402
	e = 0
	q = Fn1702(m, c, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 33 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19403
	s = Fn1702(m, c, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 32 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19404
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn19315(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19405
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	v = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if v&1 != 0 {
		goto e
	}
	Fn19339(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	x = *(*int32)(unsafe.Add(a, _consts[85]))
	d = base.B2i32(g == x)
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = y
	m.G0 = b + 32
	return d
a:
	return 0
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
func Fn19522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, k, l, u, v, w, n, c, d, i, h, x, j int32
	var o, e, f, g, p, y, z, q, A, B int32
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 19384
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = *(*int32)(unsafe.Add(a, _consts[83]))
	if l&k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = l | 1
	Fn19510(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19385
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19386
	v = Fn1709(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v <= l1 {
		goto e
	}
	n = 0
	c = l1
	d = n
	i = n
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19387
	h = Fn1702(m, l0, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if i != 0 {
		goto g
	}
	j = 0
	switch h + -123 {
	case 0:
		goto h
	case 1:
		e = c
		f = d
		g = j
		goto a
	case 2:
		goto i
	default:
	}
	if h == 34 {
		goto j
	}
	if h != 39 {
		e = c
		f = d
		g = j
		goto a
	}
j:
	e = c
	f = d
	g = h
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19386
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	p = e + 1
	y = Fn1709(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if p < y {
		c = p
		d = f
		i = g
		goto f
	}
e:
	q = -1
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = A
	m.G0 = b + 32
	return q
b:
	return 0
d:
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if h != 92 {
		goto l
	}
	e = c + 1
	f = d
	g = i
	goto a
i:
	if d == 0 {
		q = c
		goto k
	}
	e = c
	f = d + -1
	g = j
	goto a
h:
	e = c
	f = d + 1
	g = j
	goto a
l:
	if h == i {
		goto m
	}
	o = i
n:
	e = c
	f = d
	g = o
	goto a
m:
	o = 0
	goto n
}
func Fn19659(m *base.Module) {
	a := m.M
	var h, i, b, j, c, k, l, n, o, e, p, q, r, d, s, t int32
	var u, f, v, g, w, x, y, z int32
	_, _, _ = l, q, y
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13632
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = Fn22911(m, 83380360)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13633
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 28
	o = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	e = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 64549063491585
	Fn19698(m, c, o, 3, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[4])) = r
	*(*int32)(unsafe.Add(a, _consts[88])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13634
	d = Fn22911(m, 82648584)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13635
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	t = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if t&1 != 0 {
		goto b
	}
	Fn4279(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13636
	f = Fn23059(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13637
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn3469(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13638
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn3470(m, d, g)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = 0
		*(*int32)(unsafe.Add(a, _consts[90])) = d
		z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[4])) = z
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn19734(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, f, g, o, h, i, p, c, q, r, s, e, t int32
	var d, u, j, v, w, x, y, z, A, B, C int32
	_, _ = v, x
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 67521180860420
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	g = Fn1583(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15722
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn1583(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15723
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15724
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15725
	s = *(*int32)(unsafe.Add(a, _consts[91]))
	e = Fn1572(m, c, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15727
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	d = Fn1572(m, e, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15728
	if d == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15729
	v = Fn1586(m, d, 32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15730
	x = Fn1572(m, d, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 15731
	z = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[4])) = B
		m.G0 = b + 32
		return z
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
func Fn19765(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, i, c, j, k, l, n, o, p, q, r, s, t int32
	var u, v, d, w, x, y, z, A, B, e, C, D, E int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177616
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	Fn19473(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177617
	c = Fn22911(m, 82645600)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177618
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3393(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	o = *(*int32)(unsafe.Add(a, _consts[14]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177619
	q = Fn22911(m, 83364688)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, _consts[14]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177620
	d = Fn22911(m, 82645600)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177621
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3393(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	A = *(*int32)(unsafe.Add(a, _consts[14]))
	B = base.I32_div_s(l0-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177623
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto b
	}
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
b:
	Fn3923(m, e, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = E
	m.G0 = b + 32
	return
}
func Fn19923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, i, b, j, k, l, n, o, c, p, q, r, s, f, t, g int32
	var h, u, v, w, x, y, d, z, A, B, C int32
	e = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13737
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l4 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13738
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	c = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l4, k)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13741
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-1777) {
		g = c
		goto c
	}
	f = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	g = f
c:
	h = Fn19924(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13742
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13743
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	v = Fn19711(m, l1, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13744
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	d = Fn22911(m, 83387520)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(v != A)
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = B
	m.G0 = b + 48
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
}
func Fn20418(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, o, d, p, q, r, c, s, t, f, g, u, v int32
	var w, x, e, y, h, i, z, A, B, C int32
	var j int64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 76197014798340
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = *(*int32)(unsafe.Add(a, _consts[92]))
	d = Fn20416(m, l0, l1, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17742
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17743
	c = Fn22911(m, 83358136)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17744
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn19363(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17745
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn19379(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17746
	v = *(*int32)(unsafe.Add(a, _consts[93]))
	Fn19382(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17747
	Fn19379(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17748
	e = Fn19368(m, c, g, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17750
	if e == h {
		goto c
	}
	i = Fn20092(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if i == 0 {
		goto b
	}
	A = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(A)
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = B
	m.G0 = b + 32
	return
a:
	return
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
}
func Fn20469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 float64) {
	a := m.M
	var f, g, b, h, i, c, j, k, l, n, o, p, d, q, r, s int32
	var t, u, v, e, w, x, y, z, A, B, C int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 159148
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	Fn20499(m, l0, l1, l2, l3, l4, l5, l6, l7, f)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159149
	c = Fn22911(m, 82683728)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159150
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4338(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	o = *(*int32)(unsafe.Add(a, _consts[14]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 159151
	d = Fn22911(m, 82646704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159152
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, _consts[14]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 159153
	e = Fn22911(m, 82673568)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159154
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn4057(m, e)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[13]))
		A = *(*int32)(unsafe.Add(a, _consts[14]))
		B = base.I32_div_s(l0-A, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
		*(*float64)(unsafe.Add(a, uint32(l0)+72)) = l8
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = e
		C = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[4])) = C
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, c, n, o, p, e, d, q, r, s, g int32
	var t, u, v, w, x, y, f, z, A int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, _consts[94]))
	if k == l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190529
	c = Fn243(m, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190530
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190531
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o-p+-2 < 1 {
		goto e
	}
	e = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190534
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l1 == 0 {
		goto b
	}
	d = Fn397(m, l1, c, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190536
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	r = Fn404(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190531
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = e + 1
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g < t-u+-2 {
		e = g
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190532
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	v = Fn22911(m, 83432208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = z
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190537
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190538
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	x = Fn394(m, l1, l2, 0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		f = x
		goto c
	}
a:
	return 0
}
func Fn21099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, v, c, w, x, y, z, A, k, B, l, n, o, d, e, p int32
	var C, q, f, g, D, E, F, G, H, h, I, r, s, t, i, u int32
	var b, J int32
	j = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if l0 == j {
		b = l4
		goto a
	}
	if l2 <= l1 {
		b = l4
		goto a
	}
	if 34 < uint32(l3+-2) {
		b = l4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 29127
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	k = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if k <= 47 {
		goto d
	}
	d = l1
	e = -2147483647
	p = 0
e:
	C = base.I32_div_u_s(0-e, l3)
	if l2 <= d {
		i = x
		goto f
	}
	q = 0
	f = d
	g = q
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 29129
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+104))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	h = Fn21100(m, G, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if g < q-C {
		b = l4
		goto a
	}
	if h < 0 {
		b = l4
		goto a
	}
	r = g * l3
	if r < h+e {
		b = l4
		goto a
	}
	s = r - h
	t = f + 1
	if l2 != t {
		f = t
		g = s
		goto g
	}
	i = s
f:
	if p != 0 {
		goto h
	}
	u = 0 - i
i:
	b = u
a:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[4])) = J
	m.G0 = c + 16
	return b
d:
	switch k + -43 {
	case 0:
		l = -2147483647
		n = 0
		goto c
	default:
		b = l4
		goto a
	case 2:
		goto j
	}
b:
	return 0
c:
	o = l1 + 1
	if o == l2 {
		b = l4
		goto a
	}
	d = o
	e = l
	p = n
	goto e
j:
	l = -2147483648
	n = 1
	goto c
h:
	u = i
	goto i
}
func Fn21244(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, e, v, i, w, j, x, k, c, d, f, y, g int32
	var z, l, A, h, n, B, C, o, p, D, q, r, E, F int32
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 588427699421188
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = Fn21261(m, l0, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137006
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if e == 0 {
		goto b
	}
	j = Fn18291(m, e, i, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		r = j
		goto c
	}
	c = j
	d = k
	f = -1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137007
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = Fn21261(m, d, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137009
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	l = Fn18233(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137011
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	n = Fn18291(m, h, l, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137013
	C = 0
	o = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if c == C {
		goto b
	}
	p = Fn17659(m, c, n, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if q != 0 {
		c = p
		d = q
		f = f + -1
		goto d
	}
	r = p
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = E
	m.G0 = b + 32
	return r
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
func Fn21268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) float64 {
	b := m.M
	var l, w, c, x, e, y, z, A, f, B, C, D, a, n, d, o int32
	var p, q, g, h, i, r, s, E, j, F, G, H, k, I, J, K int32
	var L, N int32
	var t, O, u, v float64
	l = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l2
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 705886465032194
	x = *(*int32)(unsafe.Add(b, _consts[4]))
	*(*int32)(unsafe.Add(b, _consts[4])) = c + 8
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = x
	if l2 == l {
		goto a
	}
	e = Fn3477(m, l2)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 164353
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = e
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 164354
	z = *(*int32)(unsafe.Add(b, uint32(e)+8))
	A = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if z < A {
		goto c
	}
	v = float64(0)
d:
	L = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, _consts[4])) = L
	m.G0 = c + 32
	return v
a:
	Fn22909(m)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
c:
	t = float64(0)
e:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 164355
	f = Fn3478(m, e)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 164358
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = f
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, _consts[6]))
	D = *(*int32)(unsafe.Add(b, uint32(f)))
	a = *(*int32)(unsafe.Add(b, uint32(C+D<<3)+16))
	n = -28
	d = -2
	o = -4
	p = -42
	q = -12
	g = -14
	h = -22
	i = -10
	r = -20
	if base.B2i32(uint32(a+-1415) < 6894)&base.B2i32(uint32(a+-1432) < 4294967291)&(base.B2i32(uint32(a+-1462) < uint32(n))&base.B2i32(uint32(a+-1839) < 4294966921))&(base.B2i32(uint32(a+-1843) < uint32(d))&base.B2i32(uint32(a+-2051) < uint32(d)))&(base.B2i32(uint32(a+-2183) < 4294967166)&base.B2i32(uint32(a+-3705) < 4294965776))&(base.B2i32(uint32(a+-3769) < 4294967234)&base.B2i32(uint32(a+-4049) < 4294967018))&(base.B2i32(uint32(a+-4371) < 4294966976)&base.B2i32(uint32(a+-4381) < uint32(o)))&(base.B2i32(uint32(a+-4719) < 4294966960)&base.B2i32(uint32(a+-4865) < 4294967152))&(base.B2i32(uint32(a+-4875) < 4294967288)&base.B2i32(uint32(a+-5019) < 4294967154))&(base.B2i32(uint32(a+-5109) < 4294967208)&base.B2i32(uint32(a+-5607) < 4294966800))&(base.B2i32(uint32(a+-5703) < 4294967202)&base.B2i32(uint32(a+-5711) < uint32(d)))&base.B2i32(uint32(a&-9+-5717) < uint32(d))&(base.B2i32(uint32(a+-5771) < uint32(p))&base.B2i32(uint32(a+-6061) < 4294967090))&(base.B2i32(uint32(a+-6529) < 4294966832)&base.B2i32(uint32(a+-6763) < 4294967064))&(base.B2i32(uint32(a+-6819) < 4294967246)&base.B2i32(uint32(a+-6835) < uint32(q)))&(base.B2i32(uint32(a+-6857) < 4294967278)&base.B2i32(uint32(a+-6873) < uint32(g)))&(base.B2i32(uint32(a+-6901) < uint32(h))&base.B2i32(uint32(a+-6915) < uint32(i)))&(base.B2i32(uint32(a+-6925) < uint32(d))&base.B2i32(uint32(a+-6955) < uint32(n)))&(base.B2i32(uint32(a+-7069) < 4294967226)&base.B2i32(uint32(a+-7073) < uint32(d)))&(base.B2i32(uint32(a+-7191) < 4294967180)&base.B2i32(uint32(a+-7203) < uint32(i)))&(base.B2i32(uint32(a+-7221) < 4294967280)&base.B2i32(uint32(a+-7247) < 4294967272))&(base.B2i32(uint32(a+-7341) < 4294967204)&base.B2i32(uint32(a+-7363) < uint32(r)))&(base.B2i32(uint32(a+-7377) < uint32(q))&base.B2i32(uint32(a+-7391) < uint32(o)))&(base.B2i32(uint32(a+-7431) < 4294967258)&base.B2i32(uint32(a+-7447) < uint32(i)))&(base.B2i32(uint32(a+-7455) < 4294967290)&base.B2i32(uint32(a+-7483) < uint32(h)))&(base.B2i32(uint32(a+-7641) < 4294967140)&base.B2i32(uint32(a+-7707) < uint32(p)))&(base.B2i32(uint32(a+-7717) < uint32(d))&base.B2i32(uint32(a+-7741) < uint32(h)))&(base.B2i32(uint32(a+-7797) < uint32(r))&base.B2i32(uint32(a+-7813) < uint32(g)))&(base.B2i32(uint32(a+-7817) < uint32(d))&base.B2i32(uint32(a+-7833) < uint32(g)))&base.B2i32(uint32(a+-8307) < 4294966824) != 0 {
		j = f
		goto f
	}
	s = Fn25607(m)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if s == 0 {
		goto a
	}
	j = s
f:
	F = *(*int32)(unsafe.Add(b, _consts[6]))
	G = *(*int32)(unsafe.Add(b, uint32(j)))
	H = *(*int32)(unsafe.Add(b, uint32(F+G<<3)+152))
	k = m.T0[H].(func(*base.Module, int32, int32) int32)(m, j, l1)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 164359
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = k
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 164354
	O = *(*float64)(unsafe.Add(b, uint32(k)+16))
	u = base.F64_add(t, base.F64_add(l3, O))
	J = *(*int32)(unsafe.Add(b, uint32(e)+8))
	K = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if J < K {
		t = u
		goto e
	}
	v = u
	goto d
}
func Fn21809(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, h, b, i, d, j, k, l, n, o, p, c, q, r, s, g int32
	var e, t, u, v, w, x, y int32
	var z int64
	_ = r
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191761
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = Fn22911(m, 82683728)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191762
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn4338(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	o = *(*int32)(unsafe.Add(a, _consts[14]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191763
	c = Fn22911(m, 83469104)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 281470681743360
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191765
	r = Fn4344(m, d, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191766
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191767
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = z
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = x
	m.G0 = b + 32
	return
a:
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
}
func Fn21963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, f, p, q, g, h, d, i, c, r, j, e, s int32
	var t, u, k, v, w int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 212189
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	f = *(*int32)(unsafe.Add(a, _consts[95]))
	if f&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = f | 1
	Fn21965(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212190
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212191
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q < 1 {
		goto a
	}
	g = (l1 + 15) & -4
	h = 0
	d = h
	i = h
f:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212192
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212193
	if c < 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r <= c {
		goto a
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0+12+c))))
	e = int32(int64(j&127<<(uint(d)%32)) | int64(i))
	if 0 <= j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212191
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s <= 0 {
		goto a
	}
	d = d + 7
	i = e
	goto f
b:
	return 0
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
d:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = u
	m.G0 = b + 32
	k = 1
	return int32(uint32(e)>>(uint(k)%32)) ^ (t - e&k)
	goto d
}
func Fn22122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, g, d, k, c, l, n, o, e, p, f, q, r, s int32
	var t, h, u, v, w, x, y int32
	_, _ = i, s
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if l0 != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199894
	d = Fn22911(m, 83511080)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199895
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199896
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199897
	o = *(*int32)(unsafe.Add(a, _consts[96]))
	e = Fn1572(m, c, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199899
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199901
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[97]))
	s = Fn1572(m, f, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199902
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199903
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	v = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn22742(m, d, v, l1, l2, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199904
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, d)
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
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[4])) = g
	m.G0 = b + 32
	return
a:
	return
}
func Fn22263(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32) {
	a := m.M
	var g, k, b, l, f, d, n, o, e, p, q, r, s, h, t, c int32
	var u, v, w, x, y, z, A int32
	var B, i, C, D, E, j, F float32
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 908815079833602
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == g {
		goto b
	}
	B = *(*float32)(unsafe.Add(a, uint32(l0)+24))
	d = Fn3585(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211601
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211602
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(o != 0) == 0 {
		goto c
	}
	i = base.F32_sub(l3, B)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211603
	e = Fn4134(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211605
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if uint32(s+-8245) < 32 {
		c = e
		goto e
	}
	h = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	c = h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211606
	C = *(*float32)(unsafe.Add(a, uint32(c)+32))
	D = *(*float32)(unsafe.Add(a, uint32(l0)+56))
	E = *(*float32)(unsafe.Add(a, uint32(c)+24))
	j = base.F32_add(i, E)
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+100))
	m.T0[w].(func(*base.Module, int32, int32, float32, float32))(m, c, l1, base.F32_sub(base.F32_add(l2, C), D), j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211602
	F = *(*float32)(unsafe.Add(a, uint32(c)+28))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y != 0 {
		i = base.F32_add(j, F)
		goto d
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = z
	m.G0 = b + 32
	return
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
	return
}
func Fn22292(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, k, b, l, c, e, n, o, i, p, q, r, s, f, d, t int32
	var u, v, w, g, x, y, z int32
	var j int64
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 834671059402754
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194338
	e = Fn22911(m, 82590736)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194339
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1721(m, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	r = base.I32_div_s(c-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194340
	if f == i {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	t = 256
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194341
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn22633(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 194342
	v = Fn1709(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194344
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	Fn22537(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = y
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
func Fn22339(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, e, p, c, q, d, r, s, f, g, t, h, i int32
	var u, j, v, w, x, y int32
	var k int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 847186594103300
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	e = *(*int32)(unsafe.Add(a, _consts[99]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = e | 1
	Fn22516(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197252
	c = Fn22911(m, 83471176)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197253
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197254
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197255
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s <= 1 {
		goto b
	}
	f = (l1 + 15) & -4
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197256
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn22521(m, d, l0, g, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197257
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u <= i {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197258
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn21854(m, c, h, j)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[4])) = w
		m.G0 = b + 32
		return c
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
func Fn22369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, e, o, c, p, d, q, r, f, g, s, h, t int32
	var i, u, v, w, x int32
	var j int64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 848612523245572
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	e = *(*int32)(unsafe.Add(a, _consts[99]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = e | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197584
	c = Fn22911(m, 83495264)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197585
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197586
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197587
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r <= 1 {
		goto b
	}
	f = (l1 + 15) & -4
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197588
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn22521(m, d, l0, g, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197589
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t <= 2 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197590
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	Fn22542(m, c, h, i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[4])) = v
		m.G0 = b + 32
		return c
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, c, l, d, n, o, f, p, g, q, r int32
	var s, t, u, v, w int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197289
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, _consts[99]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = e | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197290
	c = Fn22911(m, 83475704)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197291
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197292
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197293
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197294
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22520(m, d, l0, f)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197295
		g = *(*int32)(unsafe.Add(a, uint32(d)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[13]))
		s = *(*int32)(unsafe.Add(a, _consts[14]))
		t = base.I32_div_s(c-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[4])) = u
		m.G0 = b + 32
		return c
	}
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
}
func Fn22453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, c, l, d, n, o, f, p, g, q, r int32
	var s, t, u, v, w int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197320
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, _consts[99]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = e | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197321
	c = Fn22911(m, 83491392)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197322
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197323
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197324
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197325
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22520(m, d, l0, f)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197326
		g = *(*int32)(unsafe.Add(a, uint32(d)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[13]))
		s = *(*int32)(unsafe.Add(a, _consts[14]))
		t = base.I32_div_s(c-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[4])) = u
		m.G0 = b + 32
		return c
	}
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
}
func Fn22509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, c, l, d, n, o, f, p, g, q, r int32
	var s, t, u, v, w int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 196751
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, _consts[99]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = e | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 196752
	c = Fn22911(m, 83494496)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 196753
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 196754
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 196755
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 196756
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 196757
		g = *(*int32)(unsafe.Add(a, uint32(d)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[13]))
		s = *(*int32)(unsafe.Add(a, _consts[14]))
		t = base.I32_div_s(c-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[4])) = u
		m.G0 = b + 32
		return c
	}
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
}
func Fn22575(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, q, r, f, g, s, t, u, v, k, w int32
	var x, y, d, z, A, B, C, D, h, E, F, e, G, H, i, I int32
	var J, K int32
	var j float32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 886481249894401
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == l {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206402
	q = Fn3474(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206406
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f != 0 {
		goto f
	}
	d = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206407
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto h
	}
	e = 0
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = G
	m.G0 = b + 32
	return e
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 206403
	i = Fn22911(m, 82670264)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206404
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn1610(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206405
	Fn22925(m, i)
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
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 206408
	h = Fn22911(m, 83490080)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206409
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	j = float32(0)
	Fn22236(m, h, 3, j, j, j)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		e = h
		goto b
	}
a:
	return 0
f:
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, _consts[14]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	if g != 0 {
		goto i
	}
	k = c
j:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w + -1
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = y
	goto g
i:
	k = g
	goto j
h:
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if uint32(B+-8053) < 146 {
		e = d
		goto b
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
	goto b
}
func Fn22610(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) {
	a := m.M
	var i, j, b, k, l, n, o, p, q, r, s int32
	var f, c, t float64
	var u, d, v, w, x, e, y, g, h, z float32
	_ = i
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 909665483358208
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn21921(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[13]))
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l1
	if base.F64_ne(l2, l2) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211799
	if base.F64_eq(base.F64_abs(l2), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		f = l2
		goto c
	}
b:
	f = float64(0)
c:
	*(*float64)(unsafe.Add(a, uint32(l0)+64)) = f
	if base.F64_ne(l3, l3) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211800
	if base.F64_eq(base.F64_abs(l3), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		c = l3
		goto e
	}
d:
	c = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(l0)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211801
	if l1 == 0 {
		goto f
	}
	u = *(*float32)(unsafe.Add(a, uint32(l1)+20))
	t = *(*float64)(unsafe.Add(a, uint32(l0)+64))
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = base.F32_mul(u, base.F32_abs(base.F32_demote_f64(t)))
	if base.F64_gt(c, float64(0)) != 0 {
		goto g
	}
	d = base.F32_demote_f64(c)
	v = *(*float32)(unsafe.Add(a, uint32(l1)+28))
	*(*float32)(unsafe.Add(a, uint32(l0)+24)) = base.F32_mul(d, base.F32_neg(v))
	w = *(*float32)(unsafe.Add(a, uint32(l1)+24))
	g = d
	h = base.F32_mul(d, base.F32_neg(w))
h:
	*(*float32)(unsafe.Add(a, uint32(l0)+28)) = h
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[4])) = r
	z = *(*float32)(unsafe.Add(a, uint32(l1)+32))
	*(*float32)(unsafe.Add(a, uint32(l0)+32)) = base.F32_mul(z, g)
	m.G0 = b + 16
	return
a:
	return
f:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = *(*float32)(unsafe.Add(a, uint32(l1)+24))
	e = base.F32_demote_f64(c)
	*(*float32)(unsafe.Add(a, uint32(l0)+24)) = base.F32_mul(x, e)
	y = *(*float32)(unsafe.Add(a, uint32(l1)+28))
	g = e
	h = base.F32_mul(y, e)
	goto h
}
func Fn22777(m *base.Module, l0 int32, l1 int32, l2 float32, l3 int32) {
	a := m.M
	var o, p, c, q, b, r, g, s, t, u, v, h, i, d, w, x int32
	var y, z int32
	var j int64
	var k, f, l, n, e float32
	_ = o
	o = 0
	p = m.G0
	c = p - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 194532
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	b = Fn22911(m, 83511408)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	g = 0
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	k = *(*float32)(unsafe.Add(a, _consts[100]))
	if base.F32_eq(k, float32(-1)) != 0 {
		f = l2
	} else {
		f = k
	}
	l = *(*float32)(unsafe.Add(a, _consts[101]))
	if base.F32_ne(l, float32(0)) != 0 {
		n = base.F32_mul(f, base.F32_abs(l))
	} else {
		n = f
	}
	*(*float32)(unsafe.Add(a, uint32(l0)+12)) = n
	if l3 != 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = 194534
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
		e = base.F32_mul(f, float32(0.18))
		if base.F32_lt(base.F32_abs(e), float32(2.1474836e+09)) == 0 {
			if base.F32_gt(e, float32(0)) != 0 {
				h = 2147483647
			} else {
				h = -2147483648
			}
			if base.F32_ne(e, e) != 0 {
				i = 0
			} else {
				i = h
			}
			d = i
		} else {
			d = base.I32_trunc_sat_f32_s(e)
		}
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + v
		w = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + d
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + d
		y = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = z
	m.G0 = c + 32
	return
}
func Fn23686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, n, b, o, e, d, p, q, r, s, k, t, f, u, c, v int32
	var g, w, x, h, y, z, A, i, l, B, C int32
	_, _ = w, y
	j = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104363410325506
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == j {
		goto b
	}
	d = Fn3383(m, e, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24300
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if s&-2 == 738 {
		i = d
		goto c
	}
	k = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k != 0 {
		i = k
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24301
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 24302
	c = Fn2054(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24304
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	w = Fn3413(m, g, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24306
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	y = Fn3462(m, h, l1, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24307
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		l = c
		goto d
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
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.G0 = b + 32
	return C
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24307
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	l = i
	goto d
a:
	return 0
}
func Fn23704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, q, r, c, s, f, t, u int32
	var d, v, w, e, x, y, z, A, B int32
	var g int64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l1 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[102]))
	d = k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = v
	m.G0 = b + 32
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25048
	e = Fn22911(m, 83700952)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25049
	y = *(*int32)(unsafe.Add(a, _consts[103]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn24404(m, e, y, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25050
	Fn22925(m, e)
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
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if base.B2i32(o&-2 == 746) == 0 {
		d = l1
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 25045
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if base.B2i32(r&-2 == 746) == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25046
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	f = l1
g:
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 25047
	if base.B2i32(uint64(g+2147483648) < 4294967296) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25051
	t = Fn2054(m, base.I32_wrap_i64(g))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
	goto b
f:
	c = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25046
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto e
	}
	f = c
	goto g
a:
	return 0
}
func Fn23765(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, d, r, c, s, t, u, f, v, g, h, i, w int32
	var x, y, j, e, k, z, l, A, B, n, C, D, E, F, G, H int32
	_, _, _, _, _ = u, v, x, A, C
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 35463
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = Fn2049(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35464
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35465
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = base.B2i32(uint32(l0) < 65536)
	if uint32(l0) < 65536 {
		goto b
	}
	f = 35467
c:
	v = base.B2i32(255 < l0)
	if 255 < l0 {
		goto d
	}
	g = 35468
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if uint32(l0) < 65536 {
		goto f
	}
	h = 32000
g:
	if 255 < l0 {
		goto h
	}
	i = 32004
i:
	w = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	x = Fn1723(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35469
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35470
	if uint32(l0) < 65536 {
		goto k
	}
	j = 8
l:
	if 255 < l0 {
		goto m
	}
	e = 2
n:
	k = Fn1709(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e <= k {
		goto o
	}
	l = e - k
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35471
	A = Fn1586(m, c, 48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = l + -1
	if n != 0 {
		l = n
		goto p
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35472
	C = Fn1723(m, c, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 35473
	E = Fn1573(m, c)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[4])) = G
		m.G0 = b + 32
		return E
	}
a:
	return 0
b:
	f = 35466
	goto c
d:
	g = f
	goto e
f:
	h = 30880
	goto g
h:
	i = h
	goto i
j:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	j = 4
	goto l
m:
	e = j
	goto n
}
func Fn24166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, d, r, s, e, f, c, t, u, v, g int32
	var w, x, h, i, j, k, y, z, A, B, C, D int32
	_ = z
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39614
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if p&1 != 0 {
		goto d
	}
	Fn24110(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39615
	d = 1
	r = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn24093(m, l2, d, d, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39616
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39617
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e <= 0 {
		goto c
	}
	f = (l2 + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39619
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-2533) {
		h = c
		i = e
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
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = g
	i = x
e:
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39620
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if i <= 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39621
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn24167(m, l1, j, k)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = 0
		A = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[4])) = A
		B = *(*int32)(unsafe.Add(a, _consts[102]))
		m.G0 = b + 32
		return B
	}
a:
	return 0
c:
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
}
func Fn24562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, c, o, p, q, f, r, g, h, s, d, t int32
	var i, u, v, w, x, y, e, z, A, B, C int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40046
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l2 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40047
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n <= 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40050
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if 4294967293 < uint32(q+-2657) {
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
	h = Fn24446(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40051
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40052
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	d = Fn23828(m, l1, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40053
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = 0
	if d == i {
		e = i
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-2657) {
		e = d
		goto c
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40054
	Fn24549(m, l1, e, l2, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = A
	m.G0 = b + 32
	return e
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
func Fn24583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, g, n, o, d, e, c, p, q, r, s, t, u int32
	var f, h, i, v, w, x, y, z, A, B, C int32
	_, _ = v, x
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39978
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	g = 1
	n = *(*int32)(unsafe.Add(a, _consts[107]))
	Fn24093(m, l2, g, g, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39979
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39980
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d <= 0 {
		goto c
	}
	e = (l2 + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39981
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if 4294967293 < uint32(r+-2657) {
		f = c
		h = d
		goto e
	}
	s = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = s
	h = u
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39982
	if h <= 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39984
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if f == 0 {
		goto b
	}
	v = Fn24449(m, f, i)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[4])) = y
		z = *(*int32)(unsafe.Add(a, _consts[102]))
		m.G0 = b + 32
		return z
	}
a:
	return 0
c:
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
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39982
	if d == 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39984
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	goto b
}
func Fn24601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, c, o, p, q, f, r, g, h, s, d, t int32
	var i, u, v, w, x, y, e, z, A, B, C int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40033
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l2 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40034
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n <= 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40037
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if 4294967293 < uint32(q+-2657) {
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
	h = Fn24446(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40038
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40039
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	d = Fn23828(m, l1, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40040
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = 0
	if d == i {
		e = i
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-2657) {
		e = d
		goto c
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40041
	Fn24549(m, l1, e, l2, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[4])) = A
	m.G0 = b + 32
	return e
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
func Fn24669(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, c, p, d, f, g, q, r, h, s, t int32
	var u, v, w, x, i, e, y, z, A, B, C, D, E, F int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32646
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = Fn25510(m, 82571160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = Fn22907(m, n, 9)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	f = (l0 + 19) & -8
	g = (c + 15) & -4
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32647
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32648
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q <= d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32649
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	h = Fn2054(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32650
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t <= d {
		goto b
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	x = base.I32_div_s(c-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	i = d + 1
	if i != 9 {
		d = i
		f = f + 8
		g = g + 4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32651
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = Fn22911(m, 83684952)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32652
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[13]))
		B = *(*int32)(unsafe.Add(a, _consts[14]))
		C = base.I32_div_s(e-B, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[4])) = D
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
d:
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
func Fn24732(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, o, b, p, c, f, d, q, g, h, i, e, r, j, k, s int32
	var l, t, u, v, w, x, y, z, A, B, C, D int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 517337400737795
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == n {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120453
	d = f + l1
	if d < 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q <= d {
		goto a
	}
	g = (c + 15) & -4
	h = g + d<<2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120454
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = f + l2
	if e < 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r <= e {
		goto a
	}
	j = g + e<<2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120455
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= d {
		goto a
	}
	l = 0
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, _consts[14]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120456
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(w <= e) {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[13]))
		z = *(*int32)(unsafe.Add(a, _consts[14]))
		A = base.I32_div_s(c-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*int32)(unsafe.Add(a, uint32(j))) = i
		B = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[4])) = B
		m.G0 = b + 32
		return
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
c:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn25076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float32 {
	a := m.M
	var aJ, b, t, P, u, aK, aL, aM, Q, A, R, aN, aO, S, aP, g int32
	var T, aQ, aR, U, c, aS, V, aT, aU, B, o, W, X, aV, aW, Y int32
	var C, v, Z, D, E, aX, aa, ab, w, F, aY, ac, ad, aZ, a0, ae int32
	var a1, a2, af, p, G, a3, ag, q, a4, a5, ah, ai, i, a6, a7, a8 int32
	var a9, ba, bb, bc, aj, ak, al, am, an, bd, be int32
	var r, s, H, ao, ap, d, e, bf, x, aq, bg, bh, f, bi, bj, bk float32
	var j, h, bl, k, ar, as, at, I, au, av, aw, y, l, bm, n, ax float32
	var ay, az, J, aA, aB, aC, z, K, L, N, O, aD, aE, aF, aG, aH float32
	var aI float32
	aJ = m.G0
	b = aJ - 48
	m.G0 = b
	t = b + 32
	P = 2
	if l2 != -1 {
		g = l2
		goto a
	}
	u = 0
	switch P {
	case 0, 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
		g = u
	}
a:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(t))) = l1
	r = float32(0)
	T = b + 32
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if base.B2i32(aQ < aR) == 0 {
		aE = r
		aF = r
		aG = r
		aH = r
		aI = r
		goto o
	}
	s = float32(0)
	U = 0
	H = s
	ao = s
	ap = s
	d = s
	e = s
p:
	c = b + 32
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch aS {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
		af = 0
	}
u:
	p = af
b:
	G = Fn25077(m, l0, p)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto v
	}
	bf = *(*float32)(unsafe.Add(a, uint32(l0)+12))
	ag = b + 28
	q = b + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(G)+52))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(a4+a5)+18)))
	ai = 8
	x = base.F32_div(bf, base.F32_convert_i32_u((ah<<(uint(ai)%32)|int32(uint32(ah)>>(uint(ai)%32)))&65535))
	i = Fn25304(m, G, p)
	a = m.M
	if ag == 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*float32)(unsafe.Add(a, uint32(ag))) = base.F32_mul(x, base.F32_convert_i32_s(a6))
w:
	if q == 0 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*float32)(unsafe.Add(a, uint32(q))) = base.F32_mul(x, base.F32_convert_i32_s(a7))
	aq = base.F32_neg(x)
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*float32)(unsafe.Add(a, uint32(q)+4)) = base.F32_mul(aq, base.F32_convert_i32_s(a8))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*float32)(unsafe.Add(a, uint32(q)+8)) = base.F32_mul(x, base.F32_convert_i32_s(a9-ba))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*float32)(unsafe.Add(a, uint32(q)+12)) = base.F32_mul(aq, base.F32_convert_i32_s(bb-bc))
x:
	bg = *(*float32)(unsafe.Add(a, uint32(b)+28))
	bh = *(*float32)(unsafe.Add(a, uint32(b)+12))
	f = base.F32_add(H, bh)
	if U&1 != 0 {
		goto y
	}
	bi = *(*float32)(unsafe.Add(a, uint32(b)+24))
	bj = *(*float32)(unsafe.Add(a, uint32(b)+20))
	bk = *(*float32)(unsafe.Add(a, uint32(b)+16))
	K = bi
	L = bj
	N = bk
	O = f
z:
	aD = base.F32_add(H, bg)
	an = b + 32
	bd = *(*int32)(unsafe.Add(a, uint32(an)+12))
	be = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if bd < be {
		U = 1
		H = aD
		ao = K
		ap = L
		d = N
		e = O
		goto p
	}
	aE = aD
	aF = K
	aG = L
	aH = N
	aI = O
o:
	if l3 == 0 {
		goto A
	}
	*(*float32)(unsafe.Add(a, uint32(l3)+12)) = aF
	*(*float32)(unsafe.Add(a, uint32(l3)+8)) = aG
	*(*float32)(unsafe.Add(a, uint32(l3)+4)) = aH
	*(*float32)(unsafe.Add(a, uint32(l3))) = aI
A:
	m.G0 = b + 48
	return aE
l:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aO == 0 {
		g = u
		goto a
	}
	S = 1
	aP = Fn25635(m, l1+S)
	a = m.M
	g = aP + S
	goto a
m:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if aM == 0 {
		g = u
		goto a
	}
	Q = 0
	A = l1 + 2
B:
	R = Q + 1
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if aN != 0 {
		Q = R
		A = A + 2
		goto B
	}
	g = R
	goto a
n:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aK == 0 {
		g = u
		goto a
	}
	aL = Fn44(m, l1+4)
	a = m.M
	g = aL + 1
	goto a
t:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+ae<<2)))
	af = a2
	goto u
s:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac + ad
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+ac<<(uint(ad)%32)))))
	p = a0
	goto b
r:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B+o))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[108]))))
	aV = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[109])))
	if 192 <= uint32(W) {
		goto C
	}
	w = o
	F = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w + 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(B+w))))
	p = F - aV + aY
	goto b
q:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V + 1
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(V+aT))))
	p = aU
	goto b
C:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = aW + -1
	if Y < o {
		goto D
	}
	C = Y
E:
	v = o
	Z = X
	D = 0
F:
	if C != v {
		goto G
	}
	w = C
	F = D
	goto c
D:
	C = o
	goto E
H:
	w = E
	F = aa
	goto c
G:
	E = v + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(B+v))))
	aa = (D + aX) << 6
	ab = Z + -1
	if ab&255 != 0 {
		v = E
		Z = ab
		D = aa
		goto F
	}
	goto H
v:
	return float32(0)
y:
	j = base.F32_add(ao, d)
	h = *(*float32)(unsafe.Add(a, uint32(b)+16))
	bl = *(*float32)(unsafe.Add(a, uint32(b)+24))
	k = base.F32_add(h, bl)
	if base.F32_ne(j, j) != 0 {
		at = k
		goto d
	}
	if base.F32_eq(k, k) != 0 {
		goto I
	}
	I = j
e:
	if base.F32_ne(d, d) != 0 {
		aw = h
		goto f
	}
	if base.F32_eq(h, h) != 0 {
		goto J
	}
	y = d
g:
	l = base.F32_add(ap, e)
	bm = *(*float32)(unsafe.Add(a, uint32(b)+20))
	n = base.F32_add(f, bm)
	if base.F32_ne(l, l) != 0 {
		az = n
		goto h
	}
	if base.F32_eq(n, n) != 0 {
		goto K
	}
	J = l
i:
	if base.F32_ne(e, e) != 0 {
		aC = f
		goto j
	}
	if base.F32_eq(f, f) != 0 {
		goto L
	}
	z = e
k:
	K = base.F32_sub(I, y)
	L = base.F32_sub(J, z)
	N = y
	O = z
	goto z
d:
	I = at
	goto e
I:
	aj = base.I32_reinterpret_f32(j)
	if -1 < base.I32_reinterpret_f32(k)^aj {
		goto M
	}
	if aj < 0 {
		goto N
	}
	ar = j
O:
	I = ar
	goto e
M:
	if base.F32_lt(j, k) != 0 {
		goto P
	}
	as = j
Q:
	at = as
	goto d
N:
	ar = k
	goto O
P:
	as = k
	goto Q
f:
	y = aw
	goto g
J:
	ak = base.I32_reinterpret_f32(d)
	if -1 < base.I32_reinterpret_f32(h)^ak {
		goto R
	}
	if ak < 0 {
		goto S
	}
	au = h
T:
	y = au
	goto g
R:
	if base.F32_lt(d, h) != 0 {
		goto U
	}
	av = h
V:
	aw = av
	goto f
S:
	au = d
	goto T
U:
	av = d
	goto V
h:
	J = az
	goto i
K:
	al = base.I32_reinterpret_f32(l)
	if -1 < base.I32_reinterpret_f32(n)^al {
		goto W
	}
	if al < 0 {
		goto X
	}
	ax = l
Y:
	J = ax
	goto i
W:
	if base.F32_lt(l, n) != 0 {
		goto Z
	}
	ay = l
aa:
	az = ay
	goto h
X:
	ax = n
	goto Y
Z:
	ay = n
	goto aa
j:
	z = aC
	goto k
L:
	am = base.I32_reinterpret_f32(e)
	if -1 < base.I32_reinterpret_f32(f)^am {
		goto ab
	}
	if am < 0 {
		goto ac
	}
	aA = f
ad:
	z = aA
	goto k
ab:
	if base.F32_lt(e, f) != 0 {
		goto ae
	}
	aB = f
af:
	aC = aB
	goto j
ac:
	aA = e
	goto ad
ae:
	aB = e
	goto af
}
func Fn25081(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64, l6 float64) {
	a := m.M
	var d, U, V, v, W, e, X, Y, l, w, n, o, p, x, f, h int32
	var g, q, r, Z, y, aa, z, ab, s, A, B, C, i, t, ac, ad int32
	var b, c, ae, af, ag, ah, D, E, k, u, ai, F, j, aj, G, ak int32
	var al, am, H, I, J, K, L, an, ao, N, ap, aq, ar, as, at, au int32
	var av, aw, O, P, Q, ax, ay, az, aA, aB, aC, aD, aE, R int32
	var aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, S, T float32
	if l2 < 1 {
		goto a
	}
	if l3 < 1 {
		goto a
	}
	d = Fn25417(m, l2, l3)
	a = m.M
	if d == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = U * V
	if v == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryFill(m, W, int32(0), v)
b:
	if d == 0 {
		goto a
	}
	e = base.I32_wrap_i64(l0)
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = l1
	w = 0
	n = Y
f:
	o = l
	p = n
	x = l2
g:
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	h = int32(uint32(f) >> 24)
	if h == 255 {
		s = f
		goto c
	}
	if h != 0 {
		goto h
	}
	s = 0
c:
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	A = 4
	B = x + -1
	if B != 0 {
		o = o + A
		p = p + A
		x = B
		goto g
	}
	C = w + 1
	if C != l3 {
		l = l + l2<<2
		w = C
		n = n + X
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 0 {
		goto i
	}
	ac = Fn25238(m)
	a = m.M
	b = ac
j:
	c = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = Fn25383(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = Fn25301(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	aF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*float32)(unsafe.Add(a, uint32(c)+64))
	*(*float32)(unsafe.Add(a, uint32(b)+64)) = aM
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if E == D {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if k < 1 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u < k {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+68))
	H = E
	I = k
	J = ai
	K = 0
l:
	L = I << 2
	if L == 0 {
		goto m
	}
	base.MemoryCopy(m, J+K<<2, H, L)
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an + ao
d:
	N = 80
	Fn25409(m, b+N, c+N)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	aN = *(*float32)(unsafe.Add(a, uint32(c)+116))
	*(*float32)(unsafe.Add(a, uint32(b)+116)) = aN
	aO = *(*float32)(unsafe.Add(a, uint32(c)+120))
	*(*float32)(unsafe.Add(a, uint32(b)+120)) = aO
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	Fn25373(m, au+24, base.F32_demote_f64(l4), base.F32_demote_f64(l5))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = base.F32_demote_f64(l6)
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	Fn25375(m, aw+24, S, S)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = 0
	Q = Fn25382(m, d, P, float32(1), P)
	a = m.M
	ax = Fn25383(m, Q)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(O)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	Fn25384(m, az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ax
	Fn25384(m, Q)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = float32(0)
	Fn25270(m, aB, T, T, base.F32_convert_i32_u(l2), base.F32_convert_i32_u(l3))
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn25242(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
	if d == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = R + -1
	if R != 1 {
		goto a
	}
	Fn88(m, d)
	a = m.M
a:
	return
h:
	g = 255
	q = 127
	r = 65535
	Z = base.I32_div_u_s((f&g*h+q)&r, g)
	y = 16
	aa = base.I32_div_u_s((int32(uint32(f)>>(uint(y)%32))&g*h+q)&r, g)
	z = 8
	ab = base.I32_div_u_s((int32(uint32(f)>>(uint(z)%32))&g*h+q)&r, g)
	s = f&-16777216 | Z | aa<<(uint(y)%32) | ab<<(uint(z)%32)
	goto c
i:
	ad = *(*int32)(unsafe.Add(a, uint32(t)+128))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ad
	b = t
	goto j
k:
	if u != 0 {
		goto n
	}
	F = 8
o:
	j = F
p:
	if j < k {
		j = j << 1
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	G = Fn89(m, aj, j<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(c)+72))
	am = *(*int32)(unsafe.Add(a, uint32(c)+68))
	H = am
	I = al
	J = G
	K = ak
	goto l
n:
	F = u
	goto o
e:
	return
}
func Fn25174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, d, u, e, f, E, l, v, n, o, w, p, x, q int32
	var y, g, c, h, r, z, F, A, i, s, B, t, G, C, D int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 15 < uint32(d) {
		w = b
		p = k
		x = d
		goto b
	}
	u = k
	e = b
	f = d
c:
	if e == j {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	l = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	v = 8
	n = f + v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	o = int32(int64(E<<(uint(f)%32)) | int64(u))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	if uint32(f) < uint32(v) {
		u = o
		e = l
		f = n
		goto c
	}
	w = l
	p = o
	x = n
b:
	q = int32(uint32(p) >> 16)
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	y = -16
	g = x + y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	c = l1 + y
	if uint32(g) < uint32(c) {
		goto d
	}
	B = g
	t = q
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32(t) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B - c
	G = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = G&t<<16 | p&65535
	return 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	C = j - b
	D = b + C
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	if 4294967266 < uint32(C+-28) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D + -27
g:
	return 0
d:
	h = w
	r = g
	z = q
h:
	if h == j {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	A = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	i = r + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	s = int32(int64(F<<(uint(r)%32)) | int64(z))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	if uint32(i) < uint32(c) {
		h = A
		r = i
		z = s
		goto h
	}
	B = i
	t = s
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	goto g
}
func Fn25220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	g := m.M
	var k, d, l, E, n, o, p, h, i, q, r, s, a, t, b, u int32
	var v, w, e, x, j, f, c, y, z, A, B, C, D int32
	if l3 != 255 {
		if l1 < 1 {
		} else {
			a = 16711935
			t = l2 & a * l3
			b = 8
			u = 8388736
			v = 255 - l3
			w = int32(uint32(l2)>>(uint(b)%32)) & a * l3
			e = l0
			x = l1
			for {
				j = *(*int32)(unsafe.Add(g, uint32(e)))
				f = 8
				c = 16711935
				y = -1
				z = int32(uint32(j^y) >> 24)
				A = int32(uint32(j)>>(uint(f)%32))&c*v + z*(int32(uint32(w+int32(uint32(w)>>(uint(b)%32))&a+u)>>(uint(b)%32))&a)
				B = 8388736
				C = j&c*v + z*(int32(uint32(t+int32(uint32(t)>>(uint(b)%32))&a+u)>>(uint(b)%32))&a)
				*(*int32)(unsafe.Add(g, uint32(e))) = (A+int32(uint32(A)>>(uint(f)%32))&c+B)&-16711936 | int32(uint32(C+int32(uint32(C)>>(uint(f)%32))&c+B)>>(uint(f)%32))&c
				D = x + y
				if D != 0 {
					e = e + 4
					x = D
					continue
				}
				break
				break
			}
		}
	} else {
		if l1 < 1 {
		} else {
			k = 16711935
			d = l0
			l = l1
			for {
				E = *(*int32)(unsafe.Add(g, uint32(d)))
				n = -1
				o = int32(uint32(E^n) >> 24)
				p = o * (l2 & k)
				h = 8
				i = 16711935
				q = 8388736
				r = o * (int32(uint32(l2)>>8) & k)
				*(*int32)(unsafe.Add(g, uint32(d))) = int32(uint32(p+int32(uint32(p)>>(uint(h)%32))&i+q)>>(uint(h)%32))&i | (r+int32(uint32(r)>>(uint(h)%32))&i+q)&-16711936
				s = l + n
				if s != 0 {
					d = d + 4
					l = s
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn25230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var e, l, i, E, n, o, d, p, f, q, r, s, t, u, g, v int32
	var j, w, b, a, x, h, k, y, z, A, B, C, D int32
	if l3 != 255 {
		if l1 < 1 {
		} else {
			u = 255 - l3
			g = l0
			v = l1
			j = l2
			for {
				w = *(*int32)(unsafe.Add(c, uint32(j)))
				b = 8
				a = 16711935
				x = int32(uint32(w)>>(uint(b)%32)) & a * l3
				h = 8388736
				k = *(*int32)(unsafe.Add(c, uint32(g)))
				y = int32(uint32(k) >> 24)
				z = int32(uint32(x+int32(uint32(x)>>(uint(b)%32))&a+h)>>(uint(b)%32))&a*y + int32(uint32(k)>>(uint(b)%32))&a*u
				A = w & a * l3
				B = int32(uint32(A+int32(uint32(A)>>(uint(b)%32))&a+h)>>(uint(b)%32))&a*y + k&a*u
				*(*int32)(unsafe.Add(c, uint32(g))) = (z+int32(uint32(z)>>(uint(b)%32))&a+h)&-16711936 | int32(uint32(B+int32(uint32(B)>>(uint(b)%32))&a+h)>>(uint(b)%32))&a
				C = 4
				D = v + -1
				if D != 0 {
					g = g + C
					v = D
					j = j + C
					continue
				}
				break
				break
			}
		}
	} else {
		if l1 < 1 {
		} else {
			e = l0
			l = l1
			i = l2
			for {
				E = *(*int32)(unsafe.Add(c, uint32(e)))
				n = int32(uint32(E) >> 24)
				o = *(*int32)(unsafe.Add(c, uint32(i)))
				d = 16711935
				p = n * (o & d)
				f = 8
				q = 8388736
				r = int32(uint32(o)>>(uint(f)%32)) & d * n
				*(*int32)(unsafe.Add(c, uint32(e))) = int32(uint32(p+int32(uint32(p)>>(uint(f)%32))&d+q)>>(uint(f)%32))&d | (r+int32(uint32(r)>>(uint(f)%32))&d+q)&-16711936
				s = 4
				t = l + -1
				if t != 0 {
					e = e + s
					l = t
					i = i + s
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn25282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, d, l, v, n, o, Y, w, Z, p, aa, b, x, ab, f, ac int32
	var y, ad, ae, z, q, r, af, g, ag, A, ah, ai, B, C, aj, h int32
	var D, ak, E, al, F, am, e, G, k, an, H, c, ao, i, I, ap int32
	var J, K, L, aq, j, N, O, ar, as, s, at, P, Q, t, u int32
	var R, S, T, U, V, W int64
	X = m.G0
	d = X - 32
	m.G0 = d
	l = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	v = 68805796
	n = 4
h:
	if n != 0 {
		goto i
	}
	w = 0
j:
	if w != 0 {
		goto k
	}
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
	u = Z
e:
	m.G0 = d + 32
	return u
k:
	p = Fn84(m, 1160, 4)
	a = m.M
	if p == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(1144))<<5 | 4
	b = p + 16
m:
	if b != 0 {
		goto n
	}
	u = 0
	goto e
o:
	w = o
	goto j
i:
	o = v + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Y != l&255 {
		v = o
		n = n + -1
		goto h
	}
	goto o
n:
	x = 0
	base.MemoryFill(m, b, x, int32(112))
	ab = m.G0
	f = ab - 16
	m.G0 = f
	ac = Fn49(m, l1)
	a = m.M
	Fn47(m, f+8, l1, ac, 43)
	a = m.M
	y = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if ad&1 == y {
		z = y
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = l1 + ae
p:
	m.G0 = f + 16
	if z != 0 {
		r = x
		goto q
	}
	if l == 114 {
		goto r
	}
	q = 4
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = q
q:
	af = m.G0
	g = af - 16
	m.G0 = g
	ag = Fn49(m, l1)
	a = m.M
	Fn47(m, g+8, l1, ag, 101)
	a = m.M
	A = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if ah&1 == A {
		B = A
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = l1 + ai
t:
	m.G0 = g + 16
	if B == 0 {
		F = l
		goto u
	}
	C = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	aj = m.G0
	h = aj - 32
	m.G0 = h
	switch C {
	case 0:
		goto a
	case 1:
		goto a
	case 2:
		goto v
	case 3:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
a:
	m.G0 = h + 32
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	F = al
u:
	if F&255 != 97 {
		L = r
		goto x
	}
	am = m.G0
	e = am - 32
	m.G0 = e
	switch int32(2) {
	case 0:
		c = 3
		goto c
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
f:
	c = -1
c:
	m.G0 = e + 32
	if c&1 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c | 1
	ao = m.G0
	i = ao - 32
	m.G0 = i
	switch int32(3) {
	case 0:
		goto b
	case 1:
		goto b
	case 2:
		goto C
	case 3:
		goto D
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
b:
	m.G0 = i + 32
B:
	K = r | 128
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	L = K
x:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 120
	if L&8 != 0 {
		goto g
	}
	aq = m.G0
	j = aq - 32
	m.G0 = j
	N = Fn26(m, l0, j+8)
	a = m.M
	if N != 0 {
		s = N
		goto d
	}
	O = 59
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ar != 2 {
		s = O
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if as&36 != 0 {
		s = O
		goto d
	}
	P = 1
E:
	m.G0 = j + 32
	if P == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 10
g:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 10561
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 10560
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 10590
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10559
	Q = Fn25117(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	if t == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = b
F:
	*(*int32)(unsafe.Add(a, uint32(Q))) = b
	Fn25118(m)
	a = m.M
	u = b
	goto e
l:
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = 48
	b = aa
	goto m
r:
	q = 8
	goto s
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d + 20
	ak = *(*int32)(unsafe.Add(a, uint32(d+16)))
	E = Fn27(m, l0, ak&4095)
	a = m.M
	if E != 0 {
		goto G
	}
	goto a
v:
	D = Fn26(m, l0, h+8)
	a = m.M
	if D != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(h)+16))
	S = R & 64
	if R&16386 == 0 {
		goto H
	}
	if S == 0 {
		goto a
	}
	goto a
H:
	if S == 0 {
		goto a
	}
	goto a
G:
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	an = *(*int32)(unsafe.Add(a, 0))
	H = Fn27(m, l0, an&4095)
	a = m.M
	if H != 0 {
		goto I
	}
	c = 0
	goto c
z:
	G = Fn26(m, l0, e+8)
	a = m.M
	if G == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	goto f
y:
	c = 0
	goto c
J:
	T = *(*int64)(unsafe.Add(a, uint32(e)+16))
	U = T & 64
	k = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if T&16386 == 0 {
		goto K
	}
	if U == 0 {
		goto L
	}
	c = k | 335544320
	goto c
K:
	if U == 0 {
		goto M
	}
	c = k | 268435456
	goto c
L:
	c = k | 67108864
	goto c
M:
	c = k | 134217728
	goto c
I:
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d + 4
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	J = Fn27(m, l0, ap&4095)
	a = m.M
	if J != 0 {
		goto N
	}
	goto b
C:
	I = Fn26(m, l0, i+8)
	a = m.M
	if I != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(i)+16))
	W = V & 64
	if V&16386 == 0 {
		goto O
	}
	if W == 0 {
		goto b
	}
	goto b
O:
	if W == 0 {
		goto b
	}
	goto b
N:
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	goto b
d:
	at = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	P = at
	goto E
}
func Fn25332(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aq, b, c, d, K, L, N, p, e, f, O, P, Q, g, q, r int32
	var s, t, u, v, R, w, S, T, x, y, z, A, U, B, V, W int32
	var C, D, E, X, h, i, j, k, l, F, Y, Z, aa, ab, G, H int32
	var ac, ad, ae, I, af, ag, n, ah, J, ai, aj, o, ak, al, am, an int32
	var ao, ap int64
	aq = m.G0
	b = aq - 16
	m.G0 = b
	ao = *(*int64)(unsafe.Add(a, uint32(l0)))
	ap = int64(uint64(ao) >> 32)
	c = base.I32_wrap_i64(ao)
	if c != 0 {
		goto b
	}
	if ap == 0 {
		goto c
	}
b:
	d = base.I32_wrap_i64(ap)
	K = 31
	L = d >> (uint(K) % 32)
	N = c >> (uint(K) % 32)
	p = d ^ L - L | (c ^ N - N)
	e = base.I32_clz(p)
	f = e + -2
	if 1073741823 < uint32(p) {
		goto d
	}
	P = c << (uint(f) % 32)
	Q = d << (uint(f) % 32)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	g = b + 8
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if -2949121 < l1 {
		goto f
	}
	t = l1
	v = q
	w = r
	s = t
	u = v
	R = w
g:
	S = s + 5898240
	T = 0 - R
	if uint32(s) < 4286119936 {
		t = S
		v = T
		w = u
		s = t
		u = v
		R = w
		goto g
	}
	C = S
	D = T
	E = u
a:
	X = 1
	h = C
	i = D
	j = E
	k = X
	l = X
	F = 68944352
h:
	Y = (l + j) >> (uint(k) % 32)
	Z = (l + i) >> (uint(k) % 32)
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if -1 < h {
		goto i
	}
	ab = aa + h
	G = i - Y
	H = Z + j
j:
	ac = 1
	ad = k + ac
	if ad != 23 {
		h = ab
		i = G
		j = H
		k = ad
		l = l << (uint(ac) % 32)
		F = F + 4
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	ae = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = I >> 31
	ag = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(I^af-af)*3688454934+4294967296) >> 32))
	if I < ae {
		goto k
	}
	n = ag
l:
	ah = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = J >> 31
	aj = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(J^ai-ai)*3688454934+4294967296) >> 32))
	if J < ah {
		goto m
	}
	o = aj
n:
	if 536870911 < uint32(p) {
		goto o
	}
	ak = int32(1) << (uint(e+-3) % 32)
	al = 31
	*(*int32)(unsafe.Add(a, uint32(l0))) = (int32(int64(o)+int64(ak)) + o>>(uint(al)%32)) >> (uint(f) % 32)
	an = (int32(int64(n)+int64(ak)) + n>>(uint(al)%32)) >> (uint(f) % 32)
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
c:
	m.G0 = b + 16
	return
d:
	O = 2 - e
	P = c >> (uint(O) % 32)
	Q = d >> (uint(O) % 32)
	goto e
f:
	if l1 < 2949121 {
		C = l1
		D = q
		E = r
		goto a
	}
	y = l1
	A = r
	B = q
	x = y
	z = A
	U = B
q:
	V = x + -5898240
	W = 0 - U
	if 8847360 < uint32(x) {
		y = V
		A = W
		B = z
		x = y
		z = A
		U = B
		goto q
	}
	C = V
	D = z
	E = W
	goto a
i:
	ab = h - aa
	G = Y + i
	H = j - Z
	goto j
k:
	n = ae - ag
	goto l
m:
	o = ah - aj
	goto n
o:
	am = 2 - e
	*(*int32)(unsafe.Add(a, uint32(l0))) = o << (uint(am) % 32)
	an = n << (uint(am) % 32)
	goto p
}
func Fn25435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, G, H, I, J, K, d, f, L, g, N, O, q, h, r, b int32
	var i, s, P, t, u, v, w, x, y, z, A, B, C, D, j, k int32
	var l, E, e, Q, n, F, R, S, o, T, U, V, c int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < p {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(G) < uint32(H) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I != 0 {
		c = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + 16
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1+b&511<<1))))
	if i == 0 {
		goto d
	}
	s = int32(uint32(i) >> 9)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(uint32(b) >> (uint(s) % 32))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P - s
	return i & 511
a:
	return c
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = J
	f = K
e:
	if int32(uint32(f)>>(uint(d)%32)) == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
g:
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) <= uint32(g) {
		q = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = O
h:
	h = d + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	r = int32(int64(q<<(uint(d)%32)) | int64(f))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	if h < 25 {
		d = h
		f = r
		goto e
	}
	goto g
d:
	t = 8
	u = b<<(uint(t)%32) | int32(uint32(b&65280)>>(uint(t)%32))
	v = 4
	w = 3855
	x = int32(uint32(u)>>(uint(v)%32))&w | u&w<<(uint(v)%32)
	y = 2
	z = 13107
	A = int32(uint32(x)>>(uint(y)%32))&z | x&z<<(uint(y)%32)
	B = 1
	C = 21845
	D = int32(uint32(A)>>(uint(B)%32))&C | A&C<<(uint(B)%32)
	j = l1 + 1096
	k = -9
	l = l1 + 1042
i:
	E = l + 2
	e = k + -1
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q <= D {
		j = j + 4
		k = e
		l = E
		goto i
	}
	n = -1
	F = 0 - e
	if 15 < F {
		c = n
		goto a
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l+102))))
	o = int32(uint32(D)>>(uint(k+15)%32)) - R + S
	if 287 < o {
		c = n
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o+1156))))
	if 0-T != e {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(uint32(b) >> (uint(F) % 32))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U + e
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l1+o<<1+1444))))
	c = V
	goto a
}
