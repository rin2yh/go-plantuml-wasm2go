package p116

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p115"
	"math"
	"unsafe"
)

func Fn69(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, e, q, t, P, u, v, Q, d, c, w, x, y, z, A int32
	var B, C, i, r, D, j, E, R, S, F, k, l, G, s, n, f int32
	var o, g, H, p, I, T, U, J, V, K, L, h int32
	var N int64
	O = m.G0
	b = O - 16
	m.G0 = b
	if 36 < uint32(l2) {
		goto c
	}
	if l2 == 1 {
		goto c
	}
	e = l0
l:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	t = q + -9
	if 23 < uint32(t) {
		goto d
	}
	if int32(1)<<(uint(t)%32)&8388639 == 0 {
		goto d
	}
	e = e + 1
	goto l
a:
	m.G0 = b + 16
	return h
d:
	switch q + -43 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	d = e
	c = q
	w = 0
o:
	if c&255 != 48 {
		goto p
	}
	x = 16
	if l2|x != x {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((y+-65)&255) < 26 {
		goto q
	}
	z = 0
r:
	if (z|y)&255 != 120 {
		goto s
	}
	A = d + 2
	B = 16
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32((C+-48)&255) < 10 {
		k = A
		l = B
		goto b
	}
	if uint32((C&-33+-65)&255) < 6 {
		k = A
		l = B
		goto b
	}
s:
	if l2 != 0 {
		goto e
	}
	F = 8
t:
	k = d
	l = F
b:
	G = l & 63
	n = 0
	f = k
u:
	o = b + 12
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	H = g + -48
	if uint32(H&255) <= 9 {
		p = H
		goto f
	}
	if uint32((g+-65)&255) < 26 {
		goto v
	}
	if 26 <= uint32((g+-97)&255) {
		goto w
	}
	p = g + -87
f:
	I = 255
	if uint32(p&I) < uint32(G&I) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
g:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if U != 0 {
		goto y
	}
	N = base.I64_extend_i32_u(n) * base.I64_extend_i32_u(G)
	if base.I32_wrap_i64(int64(uint64(N)>>32)) != 0 {
		goto h
	}
	J = base.I32_wrap_i64(N)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	K = J + V
	if uint32(K) < uint32(J) {
		goto h
	}
	n = K
	f = f + 1
	goto u
c:
	if l1 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
z:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
	h = P
	goto a
i:
	v = e + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	d = v
	c = Q
	w = u
	goto o
m:
	u = 0
	goto i
n:
	u = 1
	goto i
A:
	s = 0
	if l1 == s {
		h = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	h = s
	goto a
p:
	i = b + 8
	if l2 != 0 {
		goto B
	}
	r = 10
C:
	D = c + -48
	if uint32(D&255) <= 9 {
		j = D
		goto j
	}
	if uint32((c+-65)&255) < 26 {
		goto D
	}
	if 26 <= uint32((c+-97)&255) {
		goto E
	}
	j = c + -87
j:
	E = 255
	if uint32(j&E) < uint32(r&E) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
k:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if S != 0 {
		goto A
	}
	F = r
	goto t
e:
	k = d
	l = l2
	goto b
q:
	z = 32
	goto r
B:
	r = l2
	goto C
D:
	j = c + -55
	goto j
E:
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	goto k
F:
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(j)
	R = 0
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(R)
	goto k
h:
	if l1 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
G:
	*(*int32)(unsafe.Add(a, _consts[0])) = 68
	h = -1
	goto a
y:
	if l1 == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
H:
	if w != 0 {
		goto I
	}
	L = n
J:
	h = L
	goto a
v:
	p = g + -55
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
	goto g
x:
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(p)
	T = 0
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(T)
	goto g
I:
	L = 0 - n
	goto J
}
func Fn244(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, B, b, n, C, D, o, p, c, d, q, r, s, h, t, i int32
	var E, F, G, H, j, I, e, J, K, L, f, N, O, P, Q, g int32
	var R, S, T, U, V, W, u, X, Y, Z, aa int32
	var v, w, ab, x, y, k, z, l, ac int64
	_, _, _, _ = A, O, S, V
	A = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l2 < l1 {
		goto e
	}
	if l1 < 32 {
		goto b
	}
	if 128 < l2 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	if C != D {
		c = l1
		d = l2
		goto f
	}
	if uint32(l2+-65) < 26 {
		goto g
	}
	o = l2
h:
	if uint32(l1+-65) < 26 {
		goto i
	}
	p = l1
j:
	c = p
	d = o
f:
	q = -32
	r = c + q
	if d+q < 64 {
		goto k
	}
	if 95 < uint32(c) {
		goto l
	}
	if c == 32 {
		w = -1
		goto m
	}
	v = -1
	w = v<<(uint(base.I64_extend_i32_u(32-c))%64) ^ v
m:
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab | w<<(uint(base.I64_extend_i32_u(r))%64)
	x = -1
	h = 24
	l = x<<(uint(base.I64_extend_i32_u(d+33))%64) ^ x
c:
	t = l0 + h
	ac = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(t))) = ac | l
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 110045
	j = Fn22911(m, 82573472)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110046
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	e = Fn22911(m, 82569200)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110047
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110048
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	f = Fn1572(m, e, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110049
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110050
	O = Fn1586(m, f, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110051
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	g = Fn1572(m, f, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110052
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110053
	S = Fn1586(m, g, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110054
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	V = Fn1572(m, g, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110055
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = Fn1573(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110056
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	Fn1605(m, j, u)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110057
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 110042
	i = Fn22911(m, 82573472)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110043
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn1605(m, i, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110044
	Fn22925(m, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = l2 | 32
	goto h
i:
	p = l1 | 32
	goto j
k:
	k = -1
	s = d - c + 1
	if s == 64 {
		goto n
	}
	z = k<<(uint(base.I64_extend_i32_u(s))%64) ^ k
o:
	h = 16
	l = z << (uint(base.I64_extend_i32_u(r)) % 64)
	goto c
l:
	y = -1
	h = 24
	l = (y<<(uint(base.I64_extend_i32_u(d-c+1))%64) ^ y) << (uint(base.I64_extend_i32_u(c&63^32)) % 64)
	goto c
n:
	z = k
	goto o
a:
	return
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
}
func Fn553(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, s, b, t, u, v, l, w, x, y, z, e, A, B, n, C int32
	var D, E, f, F, o, G, H, I, J, K, c, L, N, O, P, Q int32
	var R, S, g, d, p, T, U, V, h, i, W, X, Y, Z, aa, j int32
	var k, ab, ac, ad, ae, af, ag, ah int32
	var q int64
	_, _, _, _ = r, w, Z, ae
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 475873786462212
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110799
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110800
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	w = Fn439(m, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110801
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	y = Fn543(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l1 == y {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110802
	e = Fn22911(m, 83717064)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110803
	B = 0
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = base.I32_div_s(e-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110804
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn545(m, b, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110806
	if f == o {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+100))
	J = Fn25522(m, 82554536)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = m.T0[I].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110807
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110809
b:
	Fn22909(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	p = 0
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	V = base.I32_div_s(d-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110810
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == p {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110812
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+108))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l0, h, d, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110813
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110815
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+108))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, k, l0, j, d, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = ag
	m.G0 = b + 32
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110809
	if g == 0 {
		goto b
	}
	d = g
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110808
	if l2 == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	g = S
	goto d
g:
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if base.B2i32(P&-2 == 5366) != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
		d = c
		goto c
	}
	Q = Fn25607(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = Q
	goto d
}
func Fn716(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, b, y, z, A, r, c, B, s, C, D, E, F, G, i int32
	var d, H, I, J, K, L, N, j, e, O, k, P, Q, R, S, T int32
	var l, U, t, f, V, W, X, Y, Z, aa, n, g, ab, o, ac, ad int32
	var ae, af, ag, p, h, ah, ai, aj, ak, al, am, q, an, ao, ap int32
	var u int64
	var aq, ar, v float64
	_ = w
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 483415749033988
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if z&1 != 0 {
		goto h
	}
	Fn25031(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112555
	if l0 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112556
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	r = 0
	c = Fn24721(m, l0, r)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112557
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	s = 0
	if c == s {
		i = s
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if E&-2 == 5360 {
		i = c
		goto b
	}
	F = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = F
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112558
	d = Fn24721(m, l0, 3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112559
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		j = r
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if K&-2 == 5360 {
		j = d
		goto c
	}
	L = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = L
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112560
	e = Fn24721(m, l0, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112562
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	k = 0
	if e == k {
		l = k
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+16))
	if R&-2 == 5360 {
		l = e
		goto d
	}
	S = Fn25607(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = S
d:
	aq = Fn717(m, i, j, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112563
	f = Fn24721(m, l0, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112564
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		n = k
		goto e
	}
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+16))
	if Y&-2 == 5360 {
		n = f
		goto e
	}
	Z = Fn25607(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = Z
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112565
	g = Fn24721(m, l0, 3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112566
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	o = 0
	if g == o {
		p = o
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad<<3)+16))
	if ae&-2 == 5360 {
		p = g
		goto f
	}
	af = Fn25607(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = af
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112567
	h = Fn24721(m, l0, 2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112569
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == 0 {
		q = o
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj<<3)+16))
	if ak&-2 == 5360 {
		q = h
		goto g
	}
	al = Fn25607(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = al
g:
	ar = Fn717(m, n, p, q)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = ao
		m.G0 = b + 32
		v = float64(4)
		return base.F64_lt(aq, v) & base.F64_lt(ar, v)
	}
a:
	return 0
i:
	Fn22909(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, D, b, E, r, F, G, H, I, J, s, K, h, i, c, L int32
	var N, t, O, p, P, u, Q, R, j, S, T, k, U, V, v, W int32
	var q, X, w, Y, Z, l, aa, ab, n, x, ac, d, e, y, ad, ae int32
	var f, g, z, af, o, ag, A, ah, ai int32
	var B int64
	_, _, _ = C, S, aa
	C = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 608248973492228
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	if r&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = r | 1
	Fn994(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141620
	G = Fn1150(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		f = l3
		g = l4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141621
	I = Fn999(m, l0, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		f = l3
		g = l4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141622
	s = Fn626(m, l0, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s == 0 {
		d = l3
		e = l4
		goto d
	}
	h = l3
	i = l4
	c = s
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141623
	L = Fn529(m, l0, l1, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		k = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141624
	t = Fn997(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141625
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	p = Fn24923(m, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if h != 0 {
		j = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141626
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	Q = Fn998(m, l0, l2, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = Q
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141627
	S = Fn1001(m, l0, l2, j, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141628
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	U = Fn526(m, l0, l1, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		n = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141629
	v = Fn997(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141630
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	q = Fn24923(m, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if i != 0 {
		l = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141631
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	Y = Fn998(m, l0, l2, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = Y
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141632
	aa = Fn1001(m, l0, l2, q, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141633
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	x = Fn627(m, l0, l1, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if x != 0 {
		h = k
		i = n
		c = x
		goto e
	}
	d = k
	e = n
d:
	if d == 0 {
		f = d
		g = e
		goto b
	}
	if e == 0 {
		f = d
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141634
	y = Fn1001(m, l0, l2, d, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141635
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	Fn1153(m, y, 0, 1000)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = d
	g = e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141636
	z = Fn673(m, l0, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if z == 0 {
		goto j
	}
	o = z
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141637
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn1002(m, l0, o, l2, f, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141638
	A = Fn674(m, l0, o)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if A != 0 {
		o = A
		goto k
	}
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = ai
	m.G0 = b + 32
	return
a:
	return
}
func Fn1712(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, B, b, C, c, D, e, E, j, g, F, G, H, I, t, J int32
	var k, K, d, L, f, N, u, O, l, P, Q, R, n, S, T, h int32
	var o, v, i, U, V, W, w, X, p, q, Y, Z, r, x, aa, ab int32
	var s, ac, y, ad, ae int32
	var z int64
	_, _ = S, aa
	A = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 46656229736453
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	c = Fn1704(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10864
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = Fn1713(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10865
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10867
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if j == 0 {
		goto b
	}
	g = Fn3383(m, j, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if uint32(I+-6367) < 2 {
		k = g
		goto e
	}
	t = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	k = t
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10870
	K = Fn25602(m, k)
	a = m.M
	if K != 0 {
		h = k
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10871
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	d = Fn22911(m, 83515312)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10872
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	f = Fn22911(m, 83515832)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10873
	Fn25604(m, d, f, u)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = 0
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = base.I32_div_s(d-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10875
	if n == l {
		goto b
	}
	S = Fn3462(m, n, e, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = d
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10877
	if o == 0 {
		goto b
	}
	v = o
g:
	i = Fn25603(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10878
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if i == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+16))
	if uint32(W+-6367) < 2 {
		p = i
		goto h
	}
	w = Fn25607(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	p = w
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10880
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	if q == 0 {
		goto b
	}
	Y = Fn1714(m, q, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10882
	if r == 0 {
		goto b
	}
	aa = Fn3924(m, r, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10877
	if s != 0 {
		v = s
		goto g
	}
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
	return 0
d:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 10884
	ad = Fn25602(m, h)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = ae
	m.G0 = b + 48
	return ad
}
func Fn2007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, x, b, y, c, z, A, B, C, d, D, n, o, f, e, g int32
	var E, F, p, h, G, q, H, r, I, i, J, K, L, j, N, s int32
	var O, P, t, Q, u, R, S, T, U, v, V, W, X, Y, k, Z int32
	var aa, ab, ac, ad int32
	var w int64
	l = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 6940667150341
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	if l0 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1617
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn1948(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1618
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+72))
	d = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n < 1 {
		goto d
	}
	o = n
	f = (d + 15) & -4
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1636
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g == 0 {
		goto b
	}
	E = Fn1714(m, g, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto f
	}
	p = o + -1
	if p != 0 {
		o = p
		f = f + 4
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1619
	h = Fn22911(m, 82573472)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1620
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	q = Fn1583(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1621
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	r = Fn1583(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1622
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	i = Fn22911(m, 82569200)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1623
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	Fn1584(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1624
	L = *(*int32)(unsafe.Add(a, _consts[15]))
	j = Fn1572(m, i, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1626
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j == 0 {
		goto b
	}
	s = Fn1572(m, j, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1628
	P = *(*int32)(unsafe.Add(a, _consts[16]))
	t = Fn1572(m, s, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1630
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	u = Fn1572(m, t, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1632
	S = *(*int32)(unsafe.Add(a, _consts[17]))
	T = Fn1572(m, u, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1633
	v = Fn1573(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1634
	Fn1605(m, h, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1635
	Fn22925(m, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1640
	k = Fn22911(m, 82573472)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1641
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	aa = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn1605(m, k, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1642
	Fn22925(m, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = Y
	m.G0 = b + 48
	return e
}
func Fn2377(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, b, z, d, n, o, p, q, r, e, A, B, C, f, D int32
	var s, E, c, F, t, G, u, g, H, v, I, J, h, K, L, N int32
	var O, i, P, w, Q, R, S, T, U, j, V, W, X, k, Y, Z int32
	var aa, ab int32
	var ac, ad, ae int64
	var l float64
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == x {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n != 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if ac != -1 {
		goto c
	}
g:
	if d < 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < o {
		r = o
		goto i
	}
	l = base.F64_mul(base.F64_convert_i32_s(n+-1), float64(0.3010299956639812))
	if base.F64_gt(l, float64(0)) != 0 {
		goto j
	}
	p = -2147483648
k:
	if base.F64_lt(base.F64_abs(l), float64(2.147483648e+09)) != 0 {
		goto l
	}
	q = p
m:
	r = q + 1
i:
	if r < d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21893
	e = Fn2336(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21895
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	B = Fn2378(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < d {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 21896
	f = Fn2336(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21897
	ad = int64(*(*int32)(unsafe.Add(a, uint32(l0)+32)))
	s = Fn2341(m, ad)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21899
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if f == 0 {
		goto b
	}
	c = Fn2356(m, f, s)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21900
	if c == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21901
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G <= 1 {
		goto e
	}
	u = (c + 15) & -4
	g = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21902
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if H != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21906
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I <= v {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	j = J
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = V
	m.G0 = b + 32
	return j
n:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 21903
	k = Fn22911(m, 82581424)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21904
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn1605(m, k, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21905
	Fn22925(m, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn22930(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 21914
	T = Fn2336(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = T
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21910
	i = Fn2336(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21911
	ae = int64(*(*int32)(unsafe.Add(a, uint32(l0)+32)))
	w = Fn2341(m, 0-ae)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21913
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	if i == 0 {
		goto b
	}
	R = Fn2317(m, i, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = R
	goto f
j:
	p = 2147483647
	goto k
l:
	q = base.I32_trunc_sat_f64_s(l)
	goto m
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21907
	h = Fn22911(m, 82581424)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21908
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	L = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn1605(m, h, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21909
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
}
func Fn2640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, y, b, z, A, B, C, D, t, g, E, F, h, u, G, d int32
	var H, I, i, J, K, e, j, k, L, N, O, P, v, Q, R, l int32
	var S, T, n, U, V, w, f, W, X, Y, Z, o, p, aa, ab, q int32
	var ac, ad, x, r, ae, af, ag, c, ah int32
	s = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if l1 == s {
		c = s
		goto c
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if uint32(D+-7029) < 4294967294 {
		c = A
		goto c
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176494
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == t {
		goto a
	}
	E = Fn1708(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176495
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176497
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if u == 0 {
		goto a
	}
	G = Fn25566(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176499
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	H = Fn1709(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176501
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto a
	}
	J = Fn1709(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if H < J {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176503
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176505
	if e == 0 {
		goto a
	}
	k = 0
	L = Fn1709(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn1984(m, j, 1, k, e, k, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		goto d
	}
	c = k
c:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = ah
	m.G0 = b + 32
	return c
e:
	c = 0
	goto c
a:
	Fn22909(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176521
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if r == x {
		goto a
	}
	ae = Fn1708(m, r)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		c = ae
		goto c
	}
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176509
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto a
	}
	S = Fn1709(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176511
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto a
	}
	U = Fn1709(m, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if S == U {
		c = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176512
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	if w == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176513
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176515
	W = Fn1709(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = Fn1702(m, f, W+-1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 47 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176517
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if o == 0 {
		goto a
	}
	aa = Fn1709(m, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176519
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if p == q {
		goto a
	}
	ac = Fn1702(m, p, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 47 {
		c = q
		goto c
	}
h:
	c = 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176507
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if d == 0 {
		goto a
	}
	Q = Fn1952(m, d, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn2804(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, an, b, ao, ap, aq, ar, i, e, u, v, c, f, as, at, w int32
	var x, j, au, y, z, av, aw, A, B, C, ax, D, E, k, ay, F int32
	var G, az, aA, H, I, J, K, L, aB, N, O, l, aC, P, Q, aD int32
	var aE, R, S, n, aF, T, U, o, aG, V, W, aH, aI, X, Y, p int32
	var Z, aJ, aa, ab, q, aK, ac, ad, aL, aM, ae, af, r, s, aN, d int32
	var aO, aP, g, aQ, aR, aS, ag, aT, ah, ai, aU, aV, aW, aj, aX, ak int32
	var t, aY, aZ, a0, a1, a2, al, a3, am, a4, a5, a6, a7, a8, a9 int32
	h = 0
	an = m.G0
	b = an - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	ar = base.I32_div_s(l0-aq, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ap+ar))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 20899
	if l1 == h {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	if u != 0 {
		c = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20900
	v = 83616836
	*(*int32)(unsafe.Add(a, _consts[20])) = v
	c = v
p:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20901
	f = Fn23069(m, e, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20902
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	at = Fn25614(m, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w < 1 {
		goto b
	}
	x = w
	j = 0
q:
	au = base.I32_rem_u_s(at+j, x)
	y = c + 4 + au<<3
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	aw = Fn25615(m, av, f)
	a = m.M
	if aw != 0 {
		goto r
	}
	A = j + 1
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B <= A {
		goto b
	}
	x = B
	j = A
	goto q
o:
	Fn22909(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	return
a:
	aO = 48
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(aP)
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 20908
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20909
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+22)) = 3866659
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20911
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ag == g {
		ah = g
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = aT
s:
	ai = 0
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	aV = *(*int32)(unsafe.Add(a, _consts[10]))
	aW = base.I32_div_s(l0-aV, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aU+aW))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20912
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aj == ai {
		ak = g
		goto t
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = aX
t:
	t = 0
	aY = *(*int32)(unsafe.Add(a, _consts[9]))
	aZ = *(*int32)(unsafe.Add(a, _consts[10]))
	a0 = base.I32_div_s(l0-aZ, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aY+a0))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20913
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20914
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint16)(unsafe.Add(a, uint32(l0)+38)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20915
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al == t {
		am = t
		goto u
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	am = a3
u:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[9]))
	a6 = *(*int32)(unsafe.Add(a, _consts[10]))
	a7 = base.I32_div_s(l0-a6, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a5+a7))) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = am
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = a8
	m.G0 = b + 32
	return
c:
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = aN
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20906
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	aJ = Fn25614(m, f)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa < 1 {
		goto d
	}
	ab = aa
	q = 0
w:
	aK = base.I32_rem_u_s(aJ+q, ab)
	ac = c + 4 + aK<<3
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	aM = Fn25615(m, aL, f)
	a = m.M
	if aM != 0 {
		goto i
	}
	ae = q + 1
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af <= ae {
		goto d
	}
	ab = af
	q = ae
	goto w
j:
	if C != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 20903
	ax = Fn25614(m, e)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D < 1 {
		goto e
	}
	E = D
	k = 0
x:
	ay = base.I32_rem_u_s(ax+k, E)
	F = c + 4 + ay<<3
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	aA = Fn25615(m, az, e)
	a = m.M
	if aA != 0 {
		goto y
	}
	H = k + 1
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I <= H {
		goto e
	}
	E = I
	k = H
	goto x
b:
	C = 0
	goto j
r:
	C = y
	goto j
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20905
	aF = Fn25614(m, e)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T < 1 {
		goto f
	}
	U = T
	o = 0
A:
	aG = base.I32_rem_u_s(aF+o, U)
	V = c + 4 + aG<<3
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(W)))
	aI = Fn25615(m, aH, e)
	a = m.M
	if aI != 0 {
		goto B
	}
	X = o + 1
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y <= X {
		goto f
	}
	U = Y
	o = X
	goto A
k:
	if J != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20904
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	L = *(*int32)(unsafe.Add(a, _consts[21]))
	aB = Fn25614(m, L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N < 1 {
		goto g
	}
	O = N
	l = 0
C:
	aC = base.I32_rem_u_s(aB+l, O)
	P = c + 4 + aC<<3
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Q)))
	aE = Fn25615(m, aD, L)
	a = m.M
	if aE != 0 {
		goto D
	}
	R = l + 1
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S <= R {
		goto g
	}
	O = S
	l = R
	goto C
e:
	J = 0
	goto k
y:
	J = F
	goto k
l:
	if n != 0 {
		s = n
		goto c
	}
	d = K
	goto a
g:
	n = 0
	goto l
D:
	n = P
	goto l
m:
	if p != 0 {
		s = p
		goto c
	}
	d = 0
	goto a
f:
	p = 0
	goto m
B:
	p = V
	goto m
n:
	if r == 0 {
		d = Z
		goto a
	}
	s = r
	goto c
d:
	r = 0
	goto n
i:
	r = ac
	goto n
	goto i
}
func Fn2853(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, b, w, x, c, y, z, A, B, C, D, g, E, F, G int32
	var H, I, J, K, k, l, L, N, O, P, n, Q, o, R, S, T int32
	var U, V, d, W, X, h, i, Y, p, Z, aa, ab, ac, ad, ae, q int32
	var af, ag, ah, ai, aj, ak, al, am, an, j, ao, ap int32
	var e, f, r, s, t int64
	_, _, _, _, _, _, _, _, _, _ = u, B, F, H, J, R, U, W, Z, aj
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int32)(unsafe.Add(a, _consts[22]))
	if l0 == x {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56045
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	c = Fn22911(m, 82569200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56046
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1571(m, c, 24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56047
	A = *(*int32)(unsafe.Add(a, _consts[23]))
	B = Fn1723(m, c, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = base.I64_rem_s(e, int64(60))
	r = 3600
	s = base.I64_div_s(e, r)
	t = e - s*r
	D = base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(t)), int32(60))
	if uint64(e+3599) < 7199 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56048
	g = Fn1751(m, c, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56050
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto g
	}
	F = Fn1586(m, g, 72)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	if uint64(t+59) < 119 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56051
	H = Fn1626(m, c, base.I32_extend16_s(D))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56052
	J = Fn1586(m, c, 77)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	k = base.I32_wrap_i64(f)
	if f != 0 {
		goto i
	}
	l = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L != 0 {
		d = l
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N < 3 {
		d = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56053
	O = Fn1573(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = O
d:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = ao
	m.G0 = b + 32
	return j
g:
	Fn22909(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = *(*int32)(unsafe.Add(a, _consts[24]))
	j = an
	goto d
a:
	return 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i < 1 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56057
	p = 2000000000 - i
l:
	Z = Fn1626(m, c, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56059
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = Fn1846(m, c, ab+-1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 48 {
		goto m
	}
n:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56059
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = Fn1846(m, c, af+q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 48 {
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56060
	Fn2228(m, c, Y, 46)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56061
	aj = Fn1586(m, c, 83)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56062
	al = Fn1573(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = al
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56056
	W = Fn1626(m, c, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = d
	goto c
i:
	if -1 < f {
		d = 0
		goto b
	}
	n = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q < n {
		d = n
		goto b
	}
	if f == -1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56054
	o = 1
	R = Fn1626(m, c, k+o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = o
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56055
	T = *(*int32)(unsafe.Add(a, _consts[25]))
	U = Fn1723(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = 1
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56058
	p = i + 1000000000
	goto l
}
func Fn3303(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var g, s, b, t, u, v, w, x, y, h, z, A, i, B, C, D int32
	var E, F, G, j, H, I, J, K, L, N, k, O, P, Q, R, S int32
	var l, T, U, c, V, n, W, X, o, p, q, d, Y, Z, aa, e int32
	var ab, ac, ad, ae, af, ag int32
	var f, ah, r, ai int64
	_, _, _, _ = A, G, N, U
	g = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56089
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+136))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56091
	h = *(*int32)(unsafe.Add(a, _consts[26]))
	if h&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = h | 1
	Fn2850(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56092
	A = 0
	i = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+140))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56093
	G = 0
	j = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+140))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56094
	N = 0
	k = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+132))
	f = m.T0[Q].(func(*base.Module, int32, int32) int64)(m, l1, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56095
	l = *(*int32)(unsafe.Add(a, _consts[30]))
	if l&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = l | 1
	Fn3285(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56096
	U = 0
	c = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	V = base.I32_div_s(K+-1, int32(3))
	n = *(*int32)(unsafe.Add(a, _consts[32]))
	if n&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = n | 1
	Fn2873(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56098
	X = 0
	o = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == X {
		goto b
	}
	if f&3 != 0 {
		goto g
	}
	ah = base.I64_rem_s(f, int64(100))
	r = 0
	ai = base.I64_rem_s(f, int64(400))
	if base.B2i32(ah == r)&base.B2i32(ai != r) != 1 {
		p = 4
		goto h
	}
g:
	p = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56099
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if c == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56100
	d = p + V
	if d < 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(Y <= d) {
		Z = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
		aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = aa
		m.G0 = b + 32
		return base.I64_extend_i32_s(E - Z)
	}
i:
	Fn22930(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56101
	e = Fn22911(m, 82644576)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56102
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	ac = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn1605(m, e, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56103
	Fn22925(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn3687(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) {
	a := m.M
	var g, k, b, l, c, n, o, e, p, d, q, f, r, h, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var i, j int64
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 372747326717954
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86788
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n <= 16 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if o == 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if i <= l2 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if l2 <= j {
		goto b
	}
	e = (c + 15) & -4
	p = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86789
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86790
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q <= 4 {
		goto a
	}
	f = (d + 15) & -4
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if r != l5 {
		goto b
	}
	h = base.B2i32(p == 0)
	if base.B2i32(i <= l3)&h != 0 {
		goto b
	}
	if h|base.B2i32(j < l3) != 0 {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 86791
	Fn3688(m, l0, l1, l4, l5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(t)
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = W
	m.G0 = b + 32
	return
a:
	Fn22930(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86792
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u <= 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86793
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86794
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x <= 1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86795
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z <= 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86796
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A <= 2 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86797
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= 5 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86798
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D <= 3 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86799
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F <= 7 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86800
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G <= 5 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86801
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H <= 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86802
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J <= 6 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86803
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K <= 3 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86804
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N <= 7 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86805
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O <= 4 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86806
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q <= 8 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86807
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R <= 6 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86808
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if T <= 9 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86809
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U <= 8 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = V
	goto f
c:
	return
}
func Fn4837(m *base.Module, l0 int32) {
	a := m.M
	var p, q, b, r, s, f, t, u, v, w, x, g, y, d, z, A int32
	var B, C, D, i, E, F, G, H, c, I, J, K, L, N, h, O int32
	var e, P, Q, R, S, T, j, U, V, W, X, l, Y, Z, aa, ab int32
	var n, ac, o, k, ad, ae, af, ag, ah, ai, aj, ak int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if t != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9151
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+140))
	g = m.T0[x].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9152
	if d == 0 {
		goto b
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(z)
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = base.I32_div_s(l0-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9154
	i = g
f:
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+100))
	m.T0[G].(func(*base.Module, int32))(m, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if I != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9155
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+140))
	h = m.T0[N].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9156
	if e == 0 {
		goto b
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(P)
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	T = base.I32_div_s(l0-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9158
	j = h
i:
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+100))
	m.T0[W].(func(*base.Module, int32))(m, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = aj
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9154
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	i = d
	goto f
g:
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(l+Y<<3)+16))
	if uint32(Z+-989) < 4294967292 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9160
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(l+aa<<3)+16))
	if 4294967263 < uint32(ab+-1016) {
		o = c
		goto j
	}
	n = Fn25607(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = n
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9161
	k = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if ad == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = base.I32_div_s(l0-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9158
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	j = e
	goto i
}
func Fn4842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, G, b, H, f, s, d, w, g, h, I, J, K, L, N, O int32
	var P, i, Q, R, S, x, T, y, z, j, t, k, c, l, U, V int32
	var W, X, Y, Z, aa, n, ab, ac, ad, A, ae, B, C, e, o, D int32
	var u, p, af, ag, ah, E, ai, q, aj, ak, al, am, an, F, v, ao int32
	var ap int32
	r = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64226940944386
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == r {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d < 1 {
		j = r
		t = l1
		goto d
	}
	w = d
	g = l1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14965
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+192))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14966
	if l3 == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if L+g <= O {
		goto i
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+46)) = uint8(P)
e:
	v = -1
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = ao
	m.G0 = b + 32
	return v
a:
	Fn22909(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	D = e
	u = o
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14961
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[11]))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+116))
	E = m.T0[ah].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, u, l2, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if -1 < E {
		v = E
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14963
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak<<3)+200))
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, u, l1, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	F = D + -1
	if d <= F {
		D = F
		u = am
		goto k
	}
	v = -1
	goto f
d:
	if s <= j {
		e = j
		o = t
		goto c
	}
	k = j
	c = t
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14956
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+192))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14957
	if l3 == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if X+c <= Z {
		goto m
	}
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+46)) = uint8(aa)
	e = k
	o = c
c:
	if d <= e {
		goto j
	}
	goto e
n:
	j = d
	t = y
	goto d
b:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14968
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+120))
	x = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, g, l2, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if x < 1 {
		goto e
	}
	y = x + g
	z = w + -1
	if z != 0 {
		w = z
		g = y
		goto h
	}
	goto n
g:
	e = s
	o = B
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14959
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+120))
	A = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, c, l2, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if A < 1 {
		e = k
		o = c
		goto c
	}
	B = A + c
	C = k + 1
	if s != C {
		k = C
		c = B
		goto l
	}
	goto g
	goto g
}
func Fn5488(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, b, z, A, n, c, B, C, D, E, F, G, o, p, H int32
	var q, e, I, r, s, f, J, t, u, g, K, v, w, h, i, L int32
	var d, j, N, O, P, k, Q, R, S, T, l, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af int64
	_ = F
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if A == x {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134139
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+104))
	F = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, n, B, 16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134140
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	Y = Fn5490(m, b, p, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if Y != 134695760 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134141
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Z = Fn5490(m, b, q, 4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134142
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if e == r {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134143
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	aa = Fn5490(m, b, s, 8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134144
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if f == t {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134145
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	ab = Fn5490(m, b, u, 12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134146
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if g == v {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ab
c:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134150
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134152
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(h)+24))
	ad = Fn5443(m, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if ac != ad {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134153
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if ae != base.I64_extend_i32_s(l1) {
		goto f
	}
	af = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if af == base.I64_extend_i32_s(l2) {
		goto g
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 134154
	j = Fn22911(m, 82747672)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134155
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1610(m, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134156
	Fn22925(m, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = X
	m.G0 = b + 32
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 134147
	l = Fn22911(m, 82747672)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134148
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	Fn1610(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134149
	Fn22925(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 134157
	k = Fn22911(m, 82747672)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134158
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn1610(m, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134159
	Fn22925(m, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5543(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, e, o, p, q, r, s, f, t, g, u, v, i int32
	var d, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, j, T, U, V, W, X, Y, h, Z int32
	var aa, ab, ac, ad, ae, af, ag, c, ah, ai int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 450241421639682
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	o = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if o&1 != 0 {
		goto c
	}
	Fn5900(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[36]))
	if e == q {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[38]))
	if e == r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[40]))
	if e != s {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104832
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104833
	u = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if u&1 != 0 {
		goto j
	}
	Fn19281(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104834
	i = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	d = Fn17688(m, g, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104835
	x = *(*int32)(unsafe.Add(a, _consts[43]))
	y = Fn1736(m, x, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104836
	A = *(*int32)(unsafe.Add(a, _consts[44]))
	B = Fn1736(m, A, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104837
	D = *(*int32)(unsafe.Add(a, _consts[45]))
	E = Fn1736(m, D, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104838
	G = *(*int32)(unsafe.Add(a, _consts[46]))
	H = Fn1736(m, G, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104839
	J = *(*int32)(unsafe.Add(a, _consts[47]))
	K = Fn1736(m, J, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104840
	N = *(*int32)(unsafe.Add(a, _consts[48]))
	O = Fn1736(m, N, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104841
	Q = *(*int32)(unsafe.Add(a, _consts[49]))
	R = Fn1736(m, Q, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto q
	}
	j = 89436756
r:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	c = T
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = ah
	m.G0 = b + 32
	return c
a:
	return 0
g:
	Fn22909(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = *(*int32)(unsafe.Add(a, _consts[37]))
	c = ag
	goto b
e:
	af = *(*int32)(unsafe.Add(a, _consts[39]))
	c = af
	goto b
f:
	ae = *(*int32)(unsafe.Add(a, _consts[50]))
	c = ae
	goto b
h:
	ad = *(*int32)(unsafe.Add(a, _consts[50]))
	c = ad
	goto b
i:
	ac = *(*int32)(unsafe.Add(a, _consts[50]))
	c = ac
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104842
	h = Fn22911(m, 82591976)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104843
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1610(m, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104844
	Fn22925(m, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Y = *(*int32)(unsafe.Add(a, _consts[51]))
	c = Y
	goto b
m:
	X = *(*int32)(unsafe.Add(a, _consts[52]))
	c = X
	goto b
n:
	W = *(*int32)(unsafe.Add(a, _consts[53]))
	c = W
	goto b
o:
	V = *(*int32)(unsafe.Add(a, _consts[54]))
	c = V
	goto b
p:
	U = *(*int32)(unsafe.Add(a, _consts[55]))
	c = U
	goto b
q:
	j = 89436780
	goto r
}
func Fn5750(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, f, n, o, p, q, r, s, t, g, c, u, h int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, i, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, d, af, e, ag, ah, ai, aj int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12354
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	f = *(*int32)(unsafe.Add(a, _consts[56]))
	if f&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = f | 1
	Fn5513(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12355
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12356
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	o = Fn1732(m, l0, 60)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12357
	q = Fn1732(m, l0, 62)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12358
	s = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if s&1 != 0 {
		goto f
	}
	Fn4157(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12359
	g = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	c = Fn2186(m, l0, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12360
	if c == h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12361
	v = *(*int32)(unsafe.Add(a, _consts[59]))
	w = Fn2174(m, c, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12362
	y = *(*int32)(unsafe.Add(a, _consts[60]))
	z = Fn2174(m, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12363
	B = *(*int32)(unsafe.Add(a, _consts[61]))
	C = Fn2174(m, c, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12364
	E = *(*int32)(unsafe.Add(a, _consts[62]))
	F = Fn2174(m, c, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12365
	H = *(*int32)(unsafe.Add(a, _consts[63]))
	I = Fn2174(m, c, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12366
	K = *(*int32)(unsafe.Add(a, _consts[64]))
	L = Fn2174(m, c, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12367
	O = *(*int32)(unsafe.Add(a, _consts[65]))
	P = Fn2174(m, c, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12368
	R = *(*int32)(unsafe.Add(a, _consts[66]))
	S = Fn2174(m, c, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12369
	U = Fn1709(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 1 {
		goto o
	}
	i = 89447288
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	d = W
b:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = af
	m.G0 = b + 32
	return d
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12370
	e = Fn22911(m, 82573472)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12371
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1605(m, e, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12372
	Fn22925(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ae = *(*int32)(unsafe.Add(a, _consts[67]))
	d = ae
	goto b
h:
	ad = *(*int32)(unsafe.Add(a, _consts[68]))
	d = ad
	goto b
i:
	ac = *(*int32)(unsafe.Add(a, _consts[69]))
	d = ac
	goto b
j:
	ab = *(*int32)(unsafe.Add(a, _consts[70]))
	d = ab
	goto b
k:
	aa = *(*int32)(unsafe.Add(a, _consts[67]))
	d = aa
	goto b
l:
	Z = *(*int32)(unsafe.Add(a, _consts[68]))
	d = Z
	goto b
m:
	Y = *(*int32)(unsafe.Add(a, _consts[69]))
	d = Y
	goto b
n:
	X = *(*int32)(unsafe.Add(a, _consts[70]))
	d = X
	goto b
o:
	i = 89447116
	goto p
}
func Fn6073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, t, b, u, j, v, w, x, y, z, A, B, f, C, g, D int32
	var c, k, E, F, G, H, I, l, J, h, n, d, o, p, K, L int32
	var N, O, P, Q, q, R, S, T, U, r, V, e, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, i, ag, ah int32
	_, _ = s, Q
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	j = b + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if v != 0 {
		f = j
		goto e
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[71]))
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	A = base.I32_div_s(l0-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = x
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	f = B
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97084
	C = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 416435734052865
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == C {
		goto b
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	c = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if c == D {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(k+E<<3)+16))
	if F&-2 != 5058 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97086
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(k+G<<3)+16))
	if H&-2 != 5058 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+28))
	d = c
	o = I
i:
	p = 0
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	N = base.I32_div_s(d-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 97089
	O = Fn8460(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = O
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = ag
	m.G0 = b + 48
	return i
b:
	Fn22909(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97095
	ad = *(*int32)(unsafe.Add(a, _consts[72]))
	ae = Fn8458(m, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = ae
	goto c
f:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97090
	goto d
g:
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97090
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(q+R<<3)+16))
	if uint32(S+-5031) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97093
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(q+T<<3)+16))
	if 4294967293 < uint32(U+-5031) {
		e = c
		goto j
	}
	r = Fn25607(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	e = r
j:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = base.I32_div_s(e-Y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(W)
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 97094
	ab = Fn8460(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	i = ab
	goto c
h:
	l = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97087
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97088
	n = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if l == 0 {
		goto b
	}
	d = l
	o = n
	goto i
a:
	return 0
}
func Fn6399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, t, b, u, v, w, x, h, y, d, z, A, B, C, D, E int32
	var F, l, i, e, c, G, f, n, o, H, I, J, p, K, L, N int32
	var O, g, P, q, Q, R, S, T, U, j, k, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag int32
	var r int64
	_, _, _ = s, H, ab
	s = 0
	t = m.G0
	b = t - 64
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 320404560281604
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if l1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74601
b:
	Fn22909(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if x&-2 != 1454 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	d = l1
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if z != 0 {
		goto g
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[71]))
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = base.I32_div_s(d-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = B
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74603
	F = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 416435734052865
	i = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	if i == F {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74604
	e = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	c = Fn22911(m, 82786856)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74605
	f = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74607
	n = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 677801673883648
	Fn6048(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 0
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	N = base.I32_div_s(c-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[1])) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74608
	g = Fn4163(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74609
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	q = 0
	if g == q {
		j = q
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+16))
	if 4294967293 < uint32(S+-5065) {
		j = g
		goto c
	}
	T = Fn25607(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = T
c:
	k = 0
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = base.I32_div_s(c-W, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74611
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if e == k {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+128))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74612
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	ad = Fn8460(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = af
	m.G0 = b + 64
	return ad
e:
	h = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74601
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	d = h
	goto f
a:
	return 0
}
func Fn6427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, o, p, q, r, d, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, e, J, K int32
	var L, N, O, P, f, Q, R, S, g, T, U, V, W, X, Y, Z int32
	var h, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	_, _, _, _, _, _, _, _, _, _ = i, p, w, y, B, N, R, X, ab, ae
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 72995
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72996
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72997
	o = *(*int32)(unsafe.Add(a, _consts[73]))
	p = Fn1723(m, c, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72998
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72999
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	r = *(*int32)(unsafe.Add(a, _consts[74]))
	d = Fn15667(m, l2, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73000
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73001
	t = Fn1709(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73002
	v = *(*int32)(unsafe.Add(a, _consts[75]))
	w = Fn1723(m, c, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73003
	y = Fn1723(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73004
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	A = *(*int32)(unsafe.Add(a, _consts[76]))
	B = Fn1723(m, c, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73005
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	D = *(*int32)(unsafe.Add(a, _consts[77]))
	E = *(*int32)(unsafe.Add(a, _consts[78]))
	Fn6386(m, c, l2, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73006
	G = *(*int32)(unsafe.Add(a, _consts[79]))
	H = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn6386(m, c, l2, G, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73007
	e = Fn18072(m, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73009
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if K == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73010
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	L = *(*int32)(unsafe.Add(a, _consts[81]))
	N = Fn1723(m, c, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73011
	P = *(*int32)(unsafe.Add(a, _consts[82]))
	f = Fn15667(m, l2, P, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73012
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	R = Fn1723(m, c, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73013
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	T = *(*int32)(unsafe.Add(a, _consts[83]))
	U = Fn15667(m, l2, T, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73014
	W = *(*int32)(unsafe.Add(a, _consts[84]))
	X = Fn1723(m, c, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73015
	Z = *(*int32)(unsafe.Add(a, _consts[83]))
	h = Fn15667(m, l2, Z, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73016
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	ab = Fn1723(m, c, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73017
	ad = *(*int32)(unsafe.Add(a, _consts[85]))
	ae = Fn1723(m, c, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73018
	ag = Fn1573(m, c)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = ai
		m.G0 = b + 32
		return ag
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6887(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, b, w, g, x, y, z, A, B, C, h, D, E, k, c int32
	var F, i, l, G, H, I, n, J, j, K, o, L, p, N, O, P int32
	var Q, d, R, q, S, T, U, e, V, r, W, X, Y, f, Z, s int32
	var aa, ab, ac, ad, ae, af, ag int32
	var t int64
	var ah, ai, aj, ak float64
	_ = u
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 807797449031684
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	g = Fn22911(m, 83113704)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188081
	ah = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	ai = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	Fn13724(m, g, base.F64_add(ah, ai), float64(1))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188082
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188083
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+120))
	m.T0[B].(func(*base.Module, int32, int32))(m, l1, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188084
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	h = Fn6885(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188086
	E = 0
	k = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if h == E {
		goto b
	}
	c = Fn17681(m, h, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188087
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188089
	l = *(*int32)(unsafe.Add(a, uint32(i)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if c == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+100))
	n = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188090
	j = Fn6885(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	o = Fn18269(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188093
	aj = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	p = Fn12063(m, aj)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188094
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+192))
	d = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, l1, p)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188096
	if d == q {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+192))
	e = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188098
	if e == r {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+192))
	f = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188099
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	s = Fn13861(m, ak)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188101
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if f == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+120))
	m.T0[ad].(func(*base.Module, int32, int32))(m, f, s)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		af = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = af
		m.G0 = b + 32
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6940(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, x, b, y, g, z, r, s, A, B, C, c, D, E, F, G int32
	var H, I, d, t, J, h, K, L, N, i, O, j, P, u, e, Q int32
	var k, R, v, l, S, n, T, U, o, w, V, W, p, X, f, Y int32
	var Z int32
	var aa, ab, ac, ad float64
	_, _ = T, V
	q = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 831737596739586
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 831552913145857
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if g == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if z < 5 {
		f = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193655
	r = 0
	s = Fn6942(m, l0, r)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193656
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	B = Fn25510(m, 83435232)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = Fn22907(m, B, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[68]))
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(E)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	t = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	J = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193657
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = Fn3469(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193659
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	L = Fn3499(m, h, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		f = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 193660
	i = Fn6919(m, l0, 3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193661
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	aa = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 193662
	j = Fn6919(m, l0, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193663
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	u = 0
	ab = *(*float64)(unsafe.Add(a, uint32(j)+8))
	if base.F64_gt(aa, ab) == u {
		f = u
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 193664
	e = Fn22911(m, 83102656)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193665
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	k = Fn6919(m, l0, 3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193666
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	ac = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193667
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	l = Fn6919(m, l0, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193668
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193669
	ad = *(*float64)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = ad
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193671
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto b
	}
	T = Fn3624(m, n, 2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193673
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == 0 {
		goto b
	}
	w = 1
	V = Fn3624(m, o, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193675
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto b
	}
	Fn3622(m, p, 1, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = w
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = Y
	m.G0 = b + 48
	return f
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
}
func Fn7251(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, b, t, u, v, w, c, x, h, y, z, A, B, d, C int32
	var i, D, E, F, G, j, H, I, J, K, e, L, k, N, O, P int32
	var Q, l, R, S, T, U, f, V, n, W, X, Y, Z, aa, o, ab int32
	var ac, ad, ae, g, af, p, ag, ah, ai, aj, ak, al int32
	var q int64
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 864439477731332
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if l1 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201269
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+184))
	c = m.T0[w].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201270
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	h = Fn7252(m, l0, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201271
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+192))
	d = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201273
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+120))
	m.T0[F].(func(*base.Module, int32, int32))(m, d, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201274
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn7253(m, l0, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201275
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+192))
	e = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201277
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if e == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+120))
	m.T0[P].(func(*base.Module, int32, int32))(m, e, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201278
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	l = Fn7254(m, l0, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201279
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+192))
	f = m.T0[U].(func(*base.Module, int32, int32) int32)(m, l1, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201281
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if f == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+120))
	m.T0[Y].(func(*base.Module, int32, int32))(m, f, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aa == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201282
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	o = Fn7255(m, l0, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201283
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad<<3)+192))
	g = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, l1, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201285
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if g == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<3)+120))
	m.T0[ai].(func(*base.Module, int32, int32))(m, g, p)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = ak
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn7304(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, v, b, w, x, y, z, d, A, e, B, C, D, h, E, i int32
	var n, F, j, o, f, G, H, I, J, g, K, L, N, O, p, P int32
	var k, Q, q, r, R, c, S, s, T, U, t, V, W, X, Y, Z int32
	var aa, ab, ac, ad int32
	var u int64
	var ae float64
	l = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 876173328384005
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	if l1 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204001
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+184))
	d = m.T0[z].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204003
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+228))
	h = m.T0[D].(func(*base.Module, int32, int32) int32)(m, e, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204005
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(h)+40))
	if base.F64_ne(ae, float64(2.2250738585072014e-308)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204007
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i == 0 {
		goto b
	}
	n = Fn6602(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204009
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if j == 0 {
		goto b
	}
	f = Fn6602(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204011
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+224))
	g = m.T0[J].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204013
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+104))
	p = m.T0[O].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204014
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	k = Fn6906(m, n, o, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204015
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	r = Fn6598(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204017
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	if k == 0 {
		goto b
	}
	c = Fn6901(m, k, q, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204018
	s = Fn7302(m, l0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204019
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204020
	Fn6911(m, c, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204021
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	t = Fn7303(m, l0, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204022
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	Fn6911(m, c, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204023
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+120))
	m.T0[aa].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = ac
	m.G0 = b + 48
	return
b:
	Fn22909(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn8068(m *base.Module, l0 int32) {
	a := m.M
	var n, o, b, p, g, q, r, s, h, t, u, v, c, w, x, y int32
	var z, A, B, C, d, D, E, F, G, H, I, e, J, K, L, i int32
	var N, O, P, Q, R, S, T, U, V, f, W, X, Y, Z, j, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, k, ap int32
	var l, aq, ar int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 79842
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	g = *(*int32)(unsafe.Add(a, _consts[87]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = g | 1
	Fn8072(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79843
	r = Fn25522(m, 82853352)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = Fn1569(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79844
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	u = Fn25510(m, 83183456)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = Fn22907(m, u, 7)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79845
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	x = Fn15630(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79846
	D = Fn15626(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79847
	e = Fn22911(m, 83202184)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79848
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	K = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn15622(m, e, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = 0
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	P = base.I32_div_s(c-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79849
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Q = Fn15629(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	V = base.I32_div_s(c-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79850
	f = Fn22911(m, 83202184)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79851
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	X = *(*int32)(unsafe.Add(a, _consts[89]))
	Y = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn15624(m, f, 1, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = 0
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	ac = base.I32_div_s(c-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79852
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	ad = Fn15626(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = base.I32_div_s(c-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79853
	aj = Fn15631(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	an = *(*int32)(unsafe.Add(a, _consts[10]))
	ao = base.I32_div_s(c-an, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(am+ao))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79854
	k = Fn15228(m, h, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79855
	Fn9043(m, l0, l, k)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = ar
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8069(m *base.Module, l0 int32) {
	a := m.M
	var n, o, b, p, g, q, r, s, h, t, u, v, c, w, x, y int32
	var z, A, B, C, d, D, E, F, G, H, I, e, J, K, L, i int32
	var N, O, P, Q, R, S, T, U, V, f, W, X, Y, Z, j, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, k, ap int32
	var l, aq, ar int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 79879
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	g = *(*int32)(unsafe.Add(a, _consts[91]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = g | 1
	Fn8073(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79880
	r = Fn25522(m, 82853608)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = Fn1569(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79881
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	u = Fn25510(m, 83183456)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = Fn22907(m, u, 7)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79882
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	x = Fn15630(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79883
	D = Fn15626(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79884
	e = Fn22911(m, 83202184)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79885
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	K = *(*int32)(unsafe.Add(a, _consts[92]))
	Fn15622(m, e, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = 0
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	P = base.I32_div_s(c-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79886
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Q = Fn15629(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	V = base.I32_div_s(c-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79887
	f = Fn22911(m, 83202184)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79888
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	X = *(*int32)(unsafe.Add(a, _consts[93]))
	Y = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn15624(m, f, 1, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = 0
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	ac = base.I32_div_s(c-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79889
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	ad = Fn15626(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = base.I32_div_s(c-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79890
	aj = Fn15631(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	an = *(*int32)(unsafe.Add(a, _consts[10]))
	ao = base.I32_div_s(c-an, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(am+ao))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79891
	k = Fn15228(m, h, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79892
	Fn9043(m, l0, l, k)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = ar
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, D, b, E, f, F, G, g, H, I, J, K, n, l, c, o int32
	var h, L, p, N, j, O, i, P, Q, R, S, k, T, v, w, U int32
	var V, W, q, x, r, y, d, e, X, Y, s, t, z, Z, aa, A int32
	var ab, ac, ad, u, ae, af int32
	var B int64
	_, _, _, _ = C, V, X, ac
	C = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 543528111308804
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	f = Fn22911(m, 82646704)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126551
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn3419(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126552
	g = Fn22911(m, 82569200)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126553
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn1584(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126554
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126555
	J = Fn1709(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J < 1 {
		goto h
	}
	n = 0
	l = n
	c = n
	o = n
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126559
	h = Fn1702(m, l0, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if l != 0 {
		goto j
	}
	switch h + -34 {
	case 0:
		d = h
		e = c
		goto b
	case 1, 2, 3, 4:
		goto d
	case 5:
		goto k
	case 6:
		goto e
	case 7:
		goto f
	default:
	}
	switch h + -91 {
	case 0:
		goto e
	case 1:
		goto d
	case 2:
		goto f
	default:
	}
	switch h + -123 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
d:
	v = 0
	if h != l1 {
		d = v
		e = c
		goto b
	}
	if c != 0 {
		d = v
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126569
	w = Fn1573(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126571
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	if f == 0 {
		goto c
	}
	V = Fn3413(m, f, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	s = q
	t = q
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126555
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	z = o + 1
	Z = Fn1709(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if z < Z {
		l = s
		c = t
		o = z
		goto i
	}
	if s|t != 0 {
		u = 0
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126556
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	A = Fn1573(m, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126558
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	if f == 0 {
		goto c
	}
	ac = Fn3413(m, f, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = f
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = ae
	m.G0 = b + 32
	return u
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126572
	X = Fn1586(m, g, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = d
	t = e
	goto l
f:
	r = 0
	y = c + -1
	if y < r {
		u = r
		goto g
	}
	d = r
	e = y
	goto b
j:
	if h == l {
		goto m
	}
	x = l
n:
	d = x
	e = c
	goto b
e:
	d = 0
	e = c + 1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126560
	p = Fn1573(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126562
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == 0 {
		goto c
	}
	j = Fn2179(m, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126563
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126564
	i = 39
	P = Fn1708(m, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		d = i
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126566
	R = Fn1709(m, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = Fn1702(m, j, R+-1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if k == 44 {
		d = i
		e = c
		goto b
	}
	if k == 58 {
		d = i
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if k == 40 {
		d = i
		e = c
		goto b
	}
	if k == 91 {
		d = i
		e = c
		goto b
	}
	if k == 123 {
		d = i
		e = c
		goto b
	}
	goto d
m:
	x = 0
	goto n
}
func Fn8722(m *base.Module) {
	a := m.M
	var p, q, b, r, s, t, e, u, v, w, x, f, y, i, z, A int32
	var B, j, C, D, E, c, F, G, H, I, J, K, L, d, g, N int32
	var O, P, k, Q, R, S, T, U, V, W, X, Y, h, Z, aa, ab int32
	var ac, l, ad, ae, af, ag, ah, ai, aj, ak, al, n, am, an, ao, ap int32
	var o int64
	_, _ = p, ao
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 363435837620228
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = Fn25510(m, 82575928)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = Fn22907(m, s, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84620
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	w = Fn3469(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = w
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 84621
	f = Fn22911(m, 82881552)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84622
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	i = *(*int32)(unsafe.Add(a, _consts[97]))
	if i&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = i | 1
	Fn8722(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84623
	A = Fn25522(m, 82881552)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = Fn1569(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84624
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	D = Fn25510(m, 83183456)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = Fn22907(m, D, 5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84625
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	G = Fn15630(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84626
	g = Fn22911(m, 83202184)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84627
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	O = *(*int32)(unsafe.Add(a, _consts[95]))
	Fn15622(m, g, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 0
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	S = base.I32_div_s(c-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84628
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	T = Fn15629(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84629
	h = Fn22911(m, 83202184)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84630
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	aa = *(*int32)(unsafe.Add(a, _consts[98]))
	ab = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn15624(m, h, 1, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = 0
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	af = base.I32_div_s(c-ae, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ad+af))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84631
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	ag = Fn15631(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	al = base.I32_div_s(c-ak, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aj+al))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84632
	n = Fn15228(m, j, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84633
	Fn9042(m, f, n)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		ao = 0
		*(*int32)(unsafe.Add(a, _consts[100])) = f
		ap = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = ap
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn9777(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, A, b, B, C, D, E, k, F, c, G, l, H, i, d, I int32
	var n, e, o, J, p, q, f, K, r, s, t, g, L, h, N, u int32
	var v, O, P, Q, w, R, x, S, T, U, V, W, X int32
	var y int64
	var Y, Z, aa, ab, ac, ad, z float64
	j = 0
	A = m.G0
	b = A - 48
	m.G0 = b
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 753633616461829
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	if l1 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175470
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+184))
	k = m.T0[E].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175471
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	c = Fn9778(m, l0, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175472
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	l = Fn13052(m, l1, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175474
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i == 0 {
		goto b
	}
	d = Fn12079(m, i, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175475
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if c == 0 {
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)+16))
	Z = *(*float64)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175476
	if e == 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175478
	if n == o {
		goto b
	}
	aa = *(*float64)(unsafe.Add(a, uint32(e)+24))
	ab = *(*float64)(unsafe.Add(a, uint32(e)+32))
	Fn9771(m, b, d, Z, Y, aa, ab)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175480
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	if q == 0 {
		goto b
	}
	f = Fn9772(m, b, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175481
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	g = Fn13751(m, t, s, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175482
	h = Fn22911(m, 83039216)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175483
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if f == 0 {
		goto b
	}
	ac = *(*float64)(unsafe.Add(a, uint32(f)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175484
	if u == 0 {
		goto b
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175485
	ad = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	z = float64(-2)
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_add(ad, z)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = base.F64_add(ac, z)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175487
	if d == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+192))
	w = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175489
	if g == x {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+148))
	m.T0[U].(func(*base.Module, int32, int32))(m, g, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = W
	m.G0 = b + 48
	return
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
	return
}
func Fn10081(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, C, b, D, E, i, c, d, F, G, H, j, k, I, l, J int32
	var n, o, K, L, N, p, O, P, Q, q, R, S, r, T, U, e int32
	var s, V, t, W, f, X, u, v, w, Y, x, y, z, Z, aa, ab int32
	var ac, ad, ae, g, af, ag, ah int32
	var h int64
	var A float64
	_ = B
	B = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 745524718206982
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	Fn18404(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173582
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173583
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	F = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if F&1 != 0 {
		goto d
	}
	Fn13372(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173584
	H = 0
	j = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = Fn13354(m, i, j, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173586
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	J = 0
	n = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if d == J {
		goto b
	}
	o = Fn12499(m, d, k, n, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173587
	A = float64(2)
	L = Fn13745(m, o, A, A)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = 0
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = base.I32_div_s(l0-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = L
	if c == p {
		g = H
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173588
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	R = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if R&1 != 0 {
		goto e
	}
	Fn19281(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173589
	r = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	T = Fn17688(m, c, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		g = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173591
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	s = Fn17720(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173592
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	t = Fn18007(m, c, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173593
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	f = Fn12484(m, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173594
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	v = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	w = Fn13354(m, u, v, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173596
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if f == x {
		goto b
	}
	Z = Fn12499(m, f, w, z, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = *(*int32)(unsafe.Add(a, _consts[10]))
	ae = base.I32_div_s(l0-ad, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ac+ae))) = uint8(ab)
	g = Z
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ag
	m.G0 = b + 48
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10096(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, C, b, D, E, i, c, d, F, G, H, j, k, I, l, J int32
	var n, o, K, L, N, p, O, P, Q, q, R, S, r, T, U, e int32
	var s, V, t, W, f, X, u, v, w, Y, x, y, z, Z, aa, ab int32
	var ac, ad, ae, g, af, ag, ah int32
	var h int64
	var A float64
	_ = B
	B = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 745189710757894
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	Fn18404(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173504
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173505
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	F = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if F&1 != 0 {
		goto d
	}
	Fn13372(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173506
	H = 0
	j = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = Fn13354(m, i, j, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173508
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	J = 0
	n = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if d == J {
		goto b
	}
	o = Fn12499(m, d, k, n, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173509
	A = float64(2)
	L = Fn13745(m, o, A, A)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = 0
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = base.I32_div_s(l0-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = L
	if c == p {
		g = H
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173510
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	R = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if R&1 != 0 {
		goto e
	}
	Fn19281(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173511
	r = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	T = Fn17688(m, c, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		g = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173513
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	s = Fn17720(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173514
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	t = Fn18007(m, c, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173515
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	f = Fn12484(m, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173516
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	v = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	w = Fn13354(m, u, v, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173518
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if f == x {
		goto b
	}
	Z = Fn12499(m, f, w, z, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = *(*int32)(unsafe.Add(a, _consts[10]))
	ae = base.I32_div_s(l0-ad, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ac+ae))) = uint8(ab)
	g = Z
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ag
	m.G0 = b + 48
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, r, s, f, t, g, u, v, w, x, y int32
	var z, A, B, C, D, h, E, d, F, G, H, I, J, K, L, N int32
	var O, i, P, j, Q, e, R, S, T, U, V, W, X, Y, Z, k int32
	var aa, ab, ac, ad, ae, af, ag, l, ah, ai, aj, ak, al, am, an int32
	_, _, _, _, _, _, _, _, _, _, _, _ = n, w, y, B, H, J, N, T, V, Y, ae, ai
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 70136
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70137
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70138
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70139
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	s = *(*int32)(unsafe.Add(a, _consts[107]))
	f = Fn15668(m, l2, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70140
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn5512(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70141
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	v = *(*int32)(unsafe.Add(a, _consts[108]))
	w = Fn1723(m, c, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70142
	y = Fn1723(m, c, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70143
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	A = *(*int32)(unsafe.Add(a, _consts[109]))
	B = Fn1723(m, c, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70144
	D = *(*int32)(unsafe.Add(a, _consts[110]))
	h = Fn15668(m, l2, D, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70145
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	d = Fn5512(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70146
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	H = Fn1723(m, c, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70147
	J = Fn1723(m, c, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70148
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	L = *(*int32)(unsafe.Add(a, _consts[76]))
	N = Fn1723(m, c, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70149
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	P = *(*int32)(unsafe.Add(a, _consts[112]))
	j = Fn15668(m, l2, P, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70150
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	e = Fn18185(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70151
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	S = *(*int32)(unsafe.Add(a, _consts[113]))
	T = Fn1723(m, c, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70152
	V = Fn1723(m, c, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70153
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	X = *(*int32)(unsafe.Add(a, _consts[109]))
	Y = Fn1723(m, c, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70154
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	aa = *(*int32)(unsafe.Add(a, _consts[83]))
	ab = Fn15667(m, l2, aa, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70155
	ad = *(*int32)(unsafe.Add(a, _consts[114]))
	ae = Fn1723(m, c, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70156
	ag = *(*int32)(unsafe.Add(a, _consts[83]))
	l = Fn15667(m, l2, ag, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70157
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	ai = Fn1723(m, c, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 70158
	ak = Fn1573(m, c)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		am = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = am
		m.G0 = b + 32
		return ak
	}
a:
	return 0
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
}
func Fn10143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, r, s, f, t, g, u, v, w, x, y int32
	var z, A, B, C, D, h, E, d, F, G, H, I, J, K, L, N int32
	var O, i, P, j, Q, e, R, S, T, U, V, W, X, Y, Z, k int32
	var aa, ab, ac, ad, ae, af, ag, l, ah, ai, aj, ak, al, am, an int32
	_, _, _, _, _, _, _, _, _, _, _, _ = n, w, y, B, H, J, N, T, V, Y, ae, ai
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 70397
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70398
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70399
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70400
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	s = *(*int32)(unsafe.Add(a, _consts[107]))
	f = Fn15668(m, l2, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70401
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn5512(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70402
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	v = *(*int32)(unsafe.Add(a, _consts[115]))
	w = Fn1723(m, c, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70403
	y = Fn1723(m, c, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70404
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	A = *(*int32)(unsafe.Add(a, _consts[109]))
	B = Fn1723(m, c, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70405
	D = *(*int32)(unsafe.Add(a, _consts[110]))
	h = Fn15668(m, l2, D, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70406
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	d = Fn5512(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70407
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	H = Fn1723(m, c, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70408
	J = Fn1723(m, c, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70409
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	L = *(*int32)(unsafe.Add(a, _consts[76]))
	N = Fn1723(m, c, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70410
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	P = *(*int32)(unsafe.Add(a, _consts[112]))
	j = Fn15668(m, l2, P, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70411
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	e = Fn18185(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70412
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	S = *(*int32)(unsafe.Add(a, _consts[113]))
	T = Fn1723(m, c, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70413
	V = Fn1723(m, c, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70414
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	X = *(*int32)(unsafe.Add(a, _consts[109]))
	Y = Fn1723(m, c, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70415
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	aa = *(*int32)(unsafe.Add(a, _consts[83]))
	ab = Fn15667(m, l2, aa, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70416
	ad = *(*int32)(unsafe.Add(a, _consts[114]))
	ae = Fn1723(m, c, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70417
	ag = *(*int32)(unsafe.Add(a, _consts[83]))
	l = Fn15667(m, l2, ag, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70418
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	ai = Fn1723(m, c, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 70419
	ak = Fn1573(m, c)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		am = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = am
		m.G0 = b + 32
		return ak
	}
a:
	return 0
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
}
func Fn10316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var q, r, b, s, k, t, e, u, v, w, l, n, x, y, z, A int32
	var f, B, C, D, o, g, E, F, p, h, c, G, H, I, J, K int32
	var L, i, d, N, O, P, j, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag int32
	_, _, _, _ = q, E, R, T
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 162781
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	k = *(*int32)(unsafe.Add(a, _consts[116]))
	if k&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = k | 1
	Fn10317(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(e)
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162783
	l = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l7 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162784
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l7
	n = Fn15323(m, l7, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162785
	y = Fn1880(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162787
	A = 0
	f = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == A {
		goto b
	}
	B = Fn3917(m, f, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162789
	D = 0
	o = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == D {
		goto b
	}
	E = Fn15323(m, g, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162791
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	h = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == p {
		goto b
	}
	c = Fn3383(m, h, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162792
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c != 0 {
		goto f
	}
	i = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162793
	d = Fn22911(m, 82569200)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162794
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162795
	P = *(*int32)(unsafe.Add(a, _consts[120]))
	j = Fn1572(m, d, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	R = Fn1572(m, j, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 162798
	T = Fn1573(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = base.I32_div_s(l0-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 162799
	Z = Fn13790(m, l1, l3)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		ab = 0
		ac = *(*int32)(unsafe.Add(a, _consts[9]))
		ad = *(*int32)(unsafe.Add(a, _consts[10]))
		ae = base.I32_div_s(l0-ad, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ac+ae))) = uint8(ab)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l5
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l4
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
		af = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = af
		m.G0 = b + 32
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if uint32(J+-1) < 2 {
		i = c
		goto d
	}
	K = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = K
	goto d
}
func Fn10533(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, b, y, d, z, h, A, B, C, D, i, E, F, G, H int32
	var I, J, c, e, K, L, j, N, O, f, P, Q, R, S, T, U int32
	var o, V, W, k, X, Y, g, l, Z, aa, ab, ac, ad, n, p, q int32
	var ae, af, r, s, t, ag, ah, ai, u, aj, ak, al, am, an int32
	var v int64
	_, _, _, _, _ = B, V, ae, ah, ak
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 43383464656900
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	d = Fn10534(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10102
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	h = Fn10535(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10103
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10104
	B = Fn3482(m, d, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10106
	D = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = Fn3618(m, h, D+-1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10107
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		c = w
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if uint32(H+-1) < 2 {
		c = i
		goto c
	}
	I = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = I
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10108
	e = Fn22911(m, 82569200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10109
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10110
	if c == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10111
	N = Fn1709(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 1 {
		g = j
		goto d
	}
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10113
	P = Fn1702(m, c, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn1936(m, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		g = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10115
	T = Fn1702(m, c, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 9 {
		goto f
	}
	o = 32
g:
	V = Fn1586(m, e, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10111
	k = f + 1
	X = Fn1709(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if k < X {
		f = k
		goto e
	}
	g = k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10116
	l = Fn2179(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10118
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == 0 {
		goto b
	}
	aa = Fn1708(m, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10119
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ac = Fn1709(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = ac
i:
	if n <= g {
		goto j
	}
	p = n - g
k:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10120
	ae = Fn1586(m, e, 94)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = p + -1
	if r != 0 {
		p = r
		goto k
	}
j:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10121
	t = Fn1573(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10123
	ah = Fn3413(m, d, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10124
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	u = Fn10536(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10125
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	ak = Fn3482(m, d, u)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		am = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = am
		m.G0 = b + 32
		return d
	}
a:
	return 0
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
f:
	o = 9
	goto g
h:
	n = g + 1
	goto i
}
func Fn10586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, B, b, C, i, e, D, E, F, c, G, H, I, J, K, L int32
	var N, O, P, f, Q, p, R, S, T, U, V, j, q, W, X, k int32
	var r, Y, Z, aa, ab, g, ac, s, ad, ae, af, ag, ah, l, ai, aj int32
	var ak, al int32
	var t, u, d, v, am, h, w, x, n, y, z, A float64
	o = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 569594267828228
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == o {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132621
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+224))
	c = m.T0[F].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 132622
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132623
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+108))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto f
	}
	t = float64(0)
	z = t
	A = t
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132632
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	l = Fn22911(m, 83101624)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132633
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Fn13485(m, l, z, A)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = ak
	m.G0 = b + 32
	return l
b:
	Fn22909(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	u = float64(0)
	d = u
	v = u
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132624
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+104))
	f = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132625
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	p = 0
	if f == p {
		j = p
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+16))
	if uint32(T+-1) < 2 {
		j = f
		goto d
	}
	U = Fn25607(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = U
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132626
	q = *(*int32)(unsafe.Add(a, _consts[121]))
	if q&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = q | 1
	Fn10589(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132628
	X = 0
	k = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == X {
		goto b
	}
	r = Fn12854(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132629
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132630
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+100))
	g = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, l1, r, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132631
	if g == s {
		goto b
	}
	am = *(*float64)(unsafe.Add(a, uint32(g)+16))
	h = *(*float64)(unsafe.Add(a, uint32(g)+8))
	if base.F64_ne(d, d) != 0 {
		x = d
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
	n = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 132623
	y = base.F64_add(v, am)
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae<<3)+108))
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		d = n
		v = y
		goto h
	}
	z = n
	A = y
	goto g
e:
	n = x
	goto j
c:
	if base.F64_ge(d, h) != 0 {
		goto k
	}
	w = h
l:
	x = w
	goto e
k:
	w = d
	goto l
}
func Fn10639(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, b, u, v, w, x, y, l, z, c, A, i, B, n, C int32
	var j, o, D, E, F, G, d, H, e, I, J, K, L, f, N, p int32
	var O, k, P, Q, R, g, S, q, T, U, V, W, h, X, Y, Z int32
	var aa, ab, ac int32
	var r int64
	var ad, ae float64
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == s {
		goto c
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105931
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105932
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+184))
	l = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105933
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	c = Fn13616(m, l0, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105934
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	ad = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105935
	ae = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	i = Fn13684(m, base.F64_add(ad, float64(4)), base.F64_add(ae, float64(2)))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105937
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	n = Fn13685(m, i, float64(4))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105939
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	o = Fn12321(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105940
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+192))
	d = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l1, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105941
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn22911(m, 83039216)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105942
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = float64(-1)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = float64(-2)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105944
	if d == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+192))
	f = m.T0[L].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p != 0 {
		k = p
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = O
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105946
	if f == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+192))
	g = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105948
	if g == q {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+120))
	m.T0[V].(func(*base.Module, int32, int32))(m, g, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105950
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+148))
	m.T0[Z].(func(*base.Module, int32, int32))(m, h, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = ab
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
func Fn11224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var z, A, b, B, k, l, e, g, C, h, D, n, i, E, o, p int32
	var F, d, G, H, I, J, q, K, L, N, O, j, P, r, Q, R int32
	var S, T, s, U, V, W, X, Y, Z, aa, ab, ac int32
	var t int64
	var u, v, c, f, w, x, y float64
	z = 0
	A = m.G0
	b = A - 64
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 664637599121412
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	if l7 == z {
		goto b
	}
	u = base.F64_sub(l4, l3)
	k = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	l = -4
	e = k + -1
	g = k<<2 + (l7+15)&l + l
e:
	if e < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154749
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l7
	C = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if C <= e {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154751
	if l0 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 674185311420417
	D = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	if i == D {
		goto b
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154753
	if h == E {
		goto b
	}
	p = Fn11782(m, h, l5, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154754
	d = Fn11221(m, l0, p, l6)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154755
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154756
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+184))
	q = m.T0[J].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154757
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154758
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+152))
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154759
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if j == 0 {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(j)+8))
	if e|l2 == 0 {
		goto h
	}
	if base.F64_le(v, u) == 0 {
		e = e + -1
		g = g + -4
		goto e
	}
h:
	c = float64(0)
	f = base.F64_sub(u, v)
	if base.F64_ne(c, c) != 0 {
		x = c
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
	y = f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154760
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	r = Fn12063(m, base.F64_add(l3, base.F64_mul(y, float64(0.5))))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154761
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+192))
	s = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l1, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154762
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+148))
	m.T0[Y].(func(*base.Module, int32, int32))(m, d, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = aa
	m.G0 = b + 64
	return
g:
	Fn22930(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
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
a:
	return
d:
	y = x
	goto i
c:
	if base.F64_ge(c, f) != 0 {
		goto j
	}
	w = f
k:
	x = w
	goto d
j:
	w = c
	goto k
}
func Fn11249(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, b, y, d, j, k, l, e, n, z, o, A, B, c, C int32
	var D, E, f, F, G, H, I, p, g, q, J, K, L, N, O, r int32
	var P, Q, R, h, S, s, T, U, V, W, X, t, Y, Z, u, i int32
	var aa, ab int32
	var v int64
	var ac, ad float64
	_ = Z
	w = 0
	x = m.G0
	b = x - 64
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 674760837038084
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 44
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 664186627555329
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 12
	if d == w {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157106
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 664190922522625
	k = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	l = d
	e = j
	n = k
c:
	z = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157107
	if e == z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157108
	A = Fn2923(m, e, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 0 < A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157109
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	c = Fn11777(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157110
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	D = Fn11251(m, l0, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157112
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+100))
	ac = m.T0[H].(func(*base.Module, int32, int32) float64)(m, f, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157113
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if c == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157114
	q = Fn11789(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157116
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+100))
	ad = m.T0[N].(func(*base.Module, int32, int32) float64)(m, g, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157117
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	r = Fn11253(m, l0, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157118
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	Q = Fn25510(m, 83029648)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = Fn22907(m, Q, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = 0
	T = *(*int32)(unsafe.Add(a, _consts[123]))
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	W = base.I32_div_s(h-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32((h+15)&-4))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	Fn11224(m, l0, l1, s, ac, ad, c, r, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157120
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	t = Fn2906(m, e, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157106
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	Z = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 664190922522625
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	if i != 0 {
		l = i
		e = t
		n = u
		goto c
	}
b:
	Fn22909(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = ab
	m.G0 = b + 64
	return
a:
	return
}
func Fn11250(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, b, y, d, j, k, l, e, n, z, o, A, B, c, C int32
	var D, E, f, F, G, H, I, p, g, q, J, K, L, N, O, r int32
	var P, Q, R, h, S, s, T, U, V, W, X, t, Y, Z, u, i int32
	var aa, ab int32
	var v int64
	var ac, ad float64
	_ = Z
	w = 0
	x = m.G0
	b = x - 64
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 674829556514820
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 44
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 664186627555329
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 12
	if d == w {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157122
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 664190922522625
	k = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	l = d
	e = j
	n = k
c:
	z = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157123
	if e == z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157124
	A = Fn2923(m, e, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 0 < A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157125
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	c = Fn11777(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157126
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	D = Fn11251(m, l0, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157128
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+100))
	ac = m.T0[H].(func(*base.Module, int32, int32) float64)(m, f, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157129
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if c == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157130
	q = Fn11789(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+100))
	ad = m.T0[N].(func(*base.Module, int32, int32) float64)(m, g, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157133
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	r = Fn11253(m, l0, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157134
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	Q = Fn25510(m, 83029648)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = Fn22907(m, Q, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = 0
	T = *(*int32)(unsafe.Add(a, _consts[124]))
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	W = base.I32_div_s(h-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32((h+15)&-4))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157135
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	Fn11224(m, l0, l1, s, ac, ad, c, r, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157136
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	t = Fn2906(m, e, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157122
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	Z = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 664190922522625
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	if i != 0 {
		l = i
		e = t
		n = u
		goto c
	}
b:
	Fn22909(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = ab
	m.G0 = b + 64
	return
a:
	return
}
func Fn11358(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, c, r, e, s, f, t, u, v, w, x int32
	var j, y, z, A, d, B, C, D, E, F, G, g, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, h, V, W, X, k, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, i, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89602
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = Fn25510(m, 82509136)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = Fn22907(m, p, 7)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = Fn22911(m, 82509904)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89604
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn22911(m, 82509392)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89605
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = *(*int32)(unsafe.Add(a, _consts[125]))
	Fn413(m, f, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89606
	w = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn419(m, e, w, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(j)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89607
	B = Fn415(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89608
	g = Fn22911(m, 82509392)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89609
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	I = *(*int32)(unsafe.Add(a, _consts[127]))
	Fn413(m, g, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89610
	P = Fn415(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89611
	h = Fn22911(m, 82509392)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89612
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	W = *(*int32)(unsafe.Add(a, _consts[128]))
	Fn413(m, h, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = 0
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = base.I32_div_s(c-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89613
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	ab = Fn415(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = base.I32_div_s(c-af, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89614
	i = Fn22911(m, 82509392)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89615
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	ai = *(*int32)(unsafe.Add(a, _consts[129]))
	Fn413(m, i, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	an = base.I32_div_s(c-am, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(al+an))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89616
	ao = Fn409(m, c)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = aq
		m.G0 = b + 32
		return ao
	}
a:
	return 0
}
func Fn11362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, b, v, e, w, x, y, f, z, A, B, C, D, n, E int32
	var F, G, H, I, o, J, c, g, K, d, L, N, O, h, P, i int32
	var Q, p, R, S, q, T, U, V, j, W, r, s, X, Y, Z, k int32
	var aa, ab, ac, ad, ae, l, af, ag int32
	var ah int64
	_, _ = t, R
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89625
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	e = Fn22911(m, 83001288)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89626
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	x = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn11357(m, e, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89627
	f = Fn11363(m, e, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89628
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89629
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	A = *(*int32)(unsafe.Add(a, _consts[126]))
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+100))
	n = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l2, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n != 0 {
		c = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89630
	F = *(*int32)(unsafe.Add(a, _consts[131]))
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+100))
	o = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l2, F)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	c = o
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89631
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	g = Fn21101(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89632
	d = Fn22911(m, 82569200)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89633
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89634
	O = *(*int32)(unsafe.Add(a, _consts[132]))
	h = Fn1572(m, d, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89636
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89638
	if i == p {
		goto b
	}
	R = Fn1586(m, i, 34)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89639
	q = Fn1573(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89640
	U = Fn10691(m, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = U
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = af
	m.G0 = b + 32
	return l
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89649
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	ad = Fn10689(m, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	l = ad
	goto c
f:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89646
	k = Fn22911(m, 82587408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89647
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	Fn1610(m, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89648
	Fn22925(m, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89641
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89642
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	j = Fn10774(m, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ah = int64(*(*int32)(unsafe.Add(a, uint32(g)+8)))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89644
	if j == r {
		goto b
	}
	s = Fn2906(m, j, ah)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89645
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	Y = Fn10689(m, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = Y
	goto c
}
func Fn11822(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var w, x, b, y, l, z, A, n, B, C, g, h, e, D, E, F int32
	var G, o, H, p, I, c, q, J, K, L, d, N, O, i, r, s int32
	var P, Q, R, S, T, j, f, U, t, V, W, X, u, Y, v, Z int32
	var aa, k, ab, ac, ad, ae int32
	var af, ag float64
	_, _ = K, Q
	w = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 162494
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l1 == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162495
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	z = Fn11759(m, l1, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162496
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	B = Fn11759(m, l1, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162498
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if g == 0 {
		goto b
	}
	e = Fn3383(m, g, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162500
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if G&-2 == 738 {
		p = e
		goto e
	}
	o = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	p = o
e:
	I = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = h
	q = I
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162501
	af = Fn11823(m, l0, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162503
	if c == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 455811994222592
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	d = Fn11790(m, c, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[1])) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162504
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	r = q + base.F64_gt(af, float64(0))
	s = Fn2054(m, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162506
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if i == 0 {
		goto b
	}
	Q = Fn3462(m, i, d, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162507
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162508
	S = Fn11759(m, d, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S < 0 {
		c = d
		q = r
		goto f
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162510
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	f = Fn3383(m, j, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162512
	if f == t {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+16))
	if X&-2 == 738 {
		v = f
		goto g
	}
	u = Fn25607(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	v = u
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = Z
	ag = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.G0 = b + 48
	return base.F64_mul(ag, base.F64_convert_i32_s(aa))
b:
	Fn22909(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 162513
	k = Fn22911(m, 82573472)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162514
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn1610(m, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162515
	Fn22925(m, k)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn12054(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) int32 {
	a := m.M
	var r, s, b, t, i, c, u, v, w, j, d, e, x, y, z, f int32
	var A, B, C, D, E, n, F, G, H, g, I, J, K, k, L, h int32
	var N, O, P, l, Q, R, S, o, T, U, V, W, X, Y, p, Z int32
	var aa, ab, ac int32
	var q int64
	var ad float64
	_, _, _, _, _, _, _ = B, D, G, O, R, U, X
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 410147901931524
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if l3 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95496
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95497
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	v = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn1721(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i < 1 {
		goto c
	}
	j = (l3 + 19) & -8
	d = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95498
	e = Fn22911(m, 82569200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95499
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95500
	z = *(*int32)(unsafe.Add(a, _consts[133]))
	f = Fn1572(m, e, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95501
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95502
	B = Fn1626(m, f, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95503
	D = Fn1586(m, f, 62)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95504
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n = Fn1573(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95505
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	G = Fn1723(m, c, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95506
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ad = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95507
	g = Fn22911(m, 82569200)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95508
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1584(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95509
	K = *(*int32)(unsafe.Add(a, _consts[134]))
	k = Fn1572(m, g, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95511
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	h = Fn1982(m, k, ad)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95512
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95513
	O = Fn1586(m, h, 95)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95514
	l = Fn1982(m, h, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95516
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	R = Fn1586(m, l, 95)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95517
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn1573(m, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95518
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	U = Fn1723(m, c, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if i+-1 <= d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95519
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	W = *(*int32)(unsafe.Add(a, _consts[135]))
	X = Fn1723(m, c, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	p = d + 1
	if i != p {
		j = j + 8
		d = p
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 95520
	Z = Fn1573(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = ab
	m.G0 = b + 32
	return Z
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
	return 0
}
func Fn12198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var aH, aI, b, Q, R, S, A, T, U, V, W, l, e, f, B, X int32
	var C, Y, D, Z, E, aa, ab, F, ac, n, G, o, p, H, ad, I int32
	var ae, J, K, q, L, af, N, ag, ah, ai, O, r, P, s, aj, t int32
	var u, ak, al, am, v, w, an, ao, ap, x, y, aq, ar, as, g, z int32
	var at, au, av, aJ, aw, aK, ax, aL, aM int32
	var ay, c, d, az, aA, h, aB, aC, i, aD, aE, j, aF, aG, k float64
	_ = aH
	aH = 0
	aI = m.G0
	b = aI - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	if l7 <= l6 {
		ax = Q
		goto d
	}
	R = 15
	S = -4
	A = l6 + l5*l4
	T = -32768
	U = -1
	V = l1 + U
	W = l2 + U
	l = (l0 + R) & S
	e = l8 + T
	f = l9 + T
	B = (l3+R)&S + A<<2
	X = l7 - l6
	C = A
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176847
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176848
	Y = f >> 16
	D = Y + int32(uint32(f)>>31)
	if D < l2 {
		goto f
	}
	Z = W
g:
	if D < 0 {
		goto h
	}
	E = Z
i:
	aa = E * l1
	ab = e >> 16
	F = ab + int32(uint32(e)>>31)
	if F < l1 {
		goto j
	}
	ac = V
k:
	if F < 0 {
		goto l
	}
	n = ac
m:
	G = aa + n
	if G < 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o <= G {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l+G<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176850
	H = 0
	if e < H {
		goto n
	}
	ad = int32(uint32(ab-l1+1) >> 31)
o:
	I = n + ad
	if I < l1 {
		goto p
	}
	ae = V
q:
	if I < 0 {
		goto r
	}
	J = ae
s:
	K = J + aa
	if K < 0 {
		goto a
	}
	if uint32(o) <= uint32(K) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l+K<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176852
	L = 0
	if f < L {
		goto t
	}
	af = int32(uint32(Y-l2+1) >> 31)
u:
	N = E + af
	if N < l2 {
		goto v
	}
	ag = W
w:
	if N < 0 {
		goto x
	}
	ah = ag
y:
	ai = ah * l1
	O = ai + n
	if O < 0 {
		goto a
	}
	if uint32(o) <= uint32(O) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l+O<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176855
	P = ai + J
	if P < 0 {
		goto a
	}
	if uint32(o) <= uint32(P) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l+P<<2)))
	aj = 65535
	ay = float64(1.52587890625e-05)
	c = base.F64_mul(base.F64_convert_i32_u(e&aj), ay)
	d = base.F64_mul(base.F64_convert_i32_u(f&aj), ay)
	t = 24
	az = float64(1)
	aA = base.F64_sub(az, c)
	u = 255
	h = base.F64_add(base.F64_mul(base.F64_sub(az, d), base.F64_add(base.F64_mul(aA, base.F64_convert_i32_u(int32(uint32(p)>>(uint(t)%32))&u)), base.F64_mul(c, base.F64_convert_i32_u(int32(uint32(q)>>(uint(t)%32))&u)))), base.F64_mul(d, base.F64_add(base.F64_mul(aA, base.F64_convert_i32_u(int32(uint32(r)>>(uint(t)%32))&u)), base.F64_mul(c, base.F64_convert_i32_u(int32(uint32(s)>>(uint(t)%32))&u)))))
	if base.F64_lt(base.F64_abs(h), float64(2.147483648e+09)) == 0 {
		goto z
	}
	am = base.I32_trunc_sat_f64_s(h)
A:
	v = 16
	aB = float64(1)
	aC = base.F64_sub(aB, c)
	w = 255
	i = base.F64_add(base.F64_mul(base.F64_sub(aB, d), base.F64_add(base.F64_mul(aC, base.F64_convert_i32_u(int32(uint32(p)>>(uint(v)%32))&w)), base.F64_mul(c, base.F64_convert_i32_u(int32(uint32(q)>>(uint(v)%32))&w)))), base.F64_mul(d, base.F64_add(base.F64_mul(aC, base.F64_convert_i32_u(int32(uint32(r)>>(uint(v)%32))&w)), base.F64_mul(c, base.F64_convert_i32_u(int32(uint32(s)>>(uint(v)%32))&w)))))
	if base.F64_lt(base.F64_abs(i), float64(2.147483648e+09)) == 0 {
		goto B
	}
	ap = base.I32_trunc_sat_f64_s(i)
C:
	x = 8
	aD = float64(1)
	aE = base.F64_sub(aD, c)
	y = 255
	j = base.F64_add(base.F64_mul(base.F64_sub(aD, d), base.F64_add(base.F64_mul(aE, base.F64_convert_i32_u(int32(uint32(p)>>(uint(x)%32))&y)), base.F64_mul(c, base.F64_convert_i32_u(int32(uint32(q)>>(uint(x)%32))&y)))), base.F64_mul(d, base.F64_add(base.F64_mul(aE, base.F64_convert_i32_u(int32(uint32(r)>>(uint(x)%32))&y)), base.F64_mul(c, base.F64_convert_i32_u(int32(uint32(s)>>(uint(x)%32))&y)))))
	if base.F64_lt(base.F64_abs(j), float64(2.147483648e+09)) == 0 {
		goto D
	}
	as = base.I32_trunc_sat_f64_s(j)
E:
	g = 0
	aF = float64(1)
	aG = base.F64_sub(aF, c)
	z = 255
	k = base.F64_add(base.F64_mul(base.F64_sub(aF, d), base.F64_add(base.F64_mul(aG, base.F64_convert_i32_u(int32(uint32(p)>>(uint(g)%32))&z)), base.F64_mul(c, base.F64_convert_i32_u(int32(uint32(q)>>(uint(g)%32))&z)))), base.F64_mul(d, base.F64_add(base.F64_mul(aG, base.F64_convert_i32_u(int32(uint32(r)>>(uint(g)%32))&z)), base.F64_mul(c, base.F64_convert_i32_u(int32(uint32(s)>>(uint(g)%32))&z)))))
	if base.F64_lt(base.F64_abs(k), float64(2.147483648e+09)) == g {
		goto F
	}
	av = base.I32_trunc_sat_f64_s(k)
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176860
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176861
	if A < 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ <= C {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ap&255<<16 | am&255<<24 | as&255<<8 | av&255
	aw = X + -1
	if aw != 0 {
		e = e + l10
		f = f + l11
		B = B + 4
		X = aw
		C = C + 1
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = aK
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = ax
	m.G0 = b + 32
	return
a:
	Fn22930(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Z = D
	goto g
h:
	E = 0
	goto i
j:
	ac = F
	goto k
l:
	n = 0
	goto m
n:
	ad = H
	goto o
p:
	ae = I
	goto q
r:
	J = H
	goto s
t:
	af = L
	goto u
v:
	ag = N
	goto w
x:
	ah = L
	goto y
z:
	if base.F64_gt(h, float64(0)) != 0 {
		goto H
	}
	ak = -2147483648
I:
	if base.F64_ne(h, h) != 0 {
		goto J
	}
	al = ak
K:
	am = al
	goto A
H:
	ak = 2147483647
	goto I
J:
	al = 0
	goto K
B:
	if base.F64_gt(i, float64(0)) != 0 {
		goto L
	}
	an = -2147483648
M:
	if base.F64_ne(i, i) != 0 {
		goto N
	}
	ao = an
O:
	ap = ao
	goto C
L:
	an = 2147483647
	goto M
N:
	ao = 0
	goto O
D:
	if base.F64_gt(j, float64(0)) != 0 {
		goto P
	}
	aq = -2147483648
Q:
	if base.F64_ne(j, j) != 0 {
		goto R
	}
	ar = aq
S:
	as = ar
	goto E
P:
	aq = 2147483647
	goto Q
R:
	ar = 0
	goto S
F:
	if base.F64_gt(k, float64(0)) != 0 {
		goto T
	}
	at = -2147483648
U:
	if base.F64_ne(k, k) != 0 {
		goto V
	}
	au = at
W:
	av = au
	goto G
T:
	at = 2147483647
	goto U
V:
	au = 0
	goto W
c:
	return
}
func Fn12270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, b, w, x, y, z, A, B, C, D, k, E, j, F, G int32
	var H, l, I, n, J, o, K, p, L, q, N, r, s, t, c, f int32
	var g, h, O, P, Q, i, e, R, S, T, U, d, V, W int32
	_ = u
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	x = *(*int32)(unsafe.Add(a, _consts[136]))
	if l0 == x {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[137]))
	if l0 == y {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, _consts[138]))
	if l0 == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[139]))
	if l0 == A {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, _consts[140]))
	if l0 == B {
		goto i
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	D = *(*int32)(unsafe.Add(a, _consts[141]))
	if l0 != D {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57900
	k = Fn22911(m, 83047504)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57901
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57902
	c = k
	f = 8
	g = 12
	h = 16
c:
	O = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	P = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	i = 255
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q & i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P & i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O & i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57921
	e = Fn22911(m, 83047504)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57922
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	d = 255
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = (d - U) & d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = (d - T) & d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = (d - S) & d
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = V
	m.G0 = b + 32
	return e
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
d:
	c = r
	f = s
	g = t
	h = 8
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57918
	q = Fn22911(m, 83047504)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57919
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57920
	r = q
	s = 16
	t = 12
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57915
	p = Fn22911(m, 83047504)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57916
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57917
	r = p
	s = 12
	t = 16
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57912
	o = Fn22911(m, 83047504)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57913
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57914
	c = o
	f = 16
	g = 8
	h = 12
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57909
	n = Fn22911(m, 83047504)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57910
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57911
	c = n
	f = 8
	g = 16
	h = 12
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57906
	l = Fn22911(m, 83047504)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57907
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57908
	c = l
	f = 12
	g = 8
	h = 16
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57903
	j = Fn22911(m, 82587408)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57904
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn1610(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57905
	Fn22925(m, j)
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
func Fn12380(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, I, b, J, K, L, N, h, O, P, i, Q, R, S, T, U int32
	var V, W, X, t, Y, o, Z, aa, ab, ac, ad, ae, af, ag int32
	var c, d, e, u, v, j, w, x, g, y, z, k, A, B, f, C float32
	var ah, D, l, E, F, G, p, q, r, s, H float32
	n = 0
	I = m.G0
	b = I - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	N = base.I32_div_s(l0-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 82347
	if l1 == n {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82348
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = Fn22907(m, 82492296, 3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82349
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if P <= 0 {
		goto a
	}
	i = (h + 15) & -4
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*float32)(unsafe.Add(a, uint32(i))) = base.F32_div(base.F32_convert_i32_s(Q), float32(255))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82350
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if R <= 1 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*float32)(unsafe.Add(a, uint32(i)+4)) = base.F32_div(base.F32_convert_i32_s(S), float32(255))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82351
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if T <= 2 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*float32)(unsafe.Add(a, uint32(i)+8)) = base.F32_div(base.F32_convert_i32_s(U), float32(255))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82352
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if V <= 0 {
		goto a
	}
	c = *(*float32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82353
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if W <= 1 {
		goto a
	}
	d = *(*float32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82354
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if X <= 2 {
		goto a
	}
	e = *(*float32)(unsafe.Add(a, uint32(i)+8))
	if base.F32_ne(d, d) != 0 {
		v = d
		goto h
	}
	if base.F32_ne(d, float32(0)) != 0 {
		goto c
	}
	if base.F32_ne(e, float32(0)) != 0 {
		goto c
	}
	if base.F32_ne(base.F32_div(float32(1), e), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto c
	}
	j = e
n:
	if base.F32_ne(c, c) != 0 {
		x = c
		goto i
	}
	if base.F32_ne(c, float32(0)) != 0 {
		goto d
	}
	if base.F32_ne(j, float32(0)) != 0 {
		goto d
	}
	if base.F32_ne(base.F32_div(float32(1), j), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto d
	}
	g = j
o:
	if base.F32_ne(d, d) != 0 {
		z = d
		goto j
	}
	if base.F32_ne(base.F32_div(float32(1), d), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto e
	}
	if base.F32_ne(d, float32(0)) != 0 {
		goto e
	}
	if base.F32_ne(e, float32(0)) != 0 {
		goto e
	}
	k = e
p:
	if base.F32_ne(c, c) != 0 {
		B = c
		goto k
	}
	if base.F32_ne(base.F32_div(float32(1), c), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto f
	}
	if base.F32_ne(c, float32(0)) != 0 {
		goto f
	}
	if base.F32_ne(k, float32(0)) != 0 {
		goto f
	}
	f = k
q:
	if base.F32_eq(g, f) != 0 {
		goto r
	}
	if base.F32_eq(f, c) != 0 {
		goto s
	}
	if base.F32_ne(f, d) != 0 {
		goto t
	}
	l = base.F32_add(base.F32_div(base.F32_mul(base.F32_sub(e, c), float32(60)), base.F32_sub(f, g)), float32(120))
g:
	E = base.F32_sub(f, g)
	F = base.F32_add(g, f)
	G = float32(0.5)
	p = base.F32_mul(F, G)
	if base.F32_le(p, G) != 0 {
		goto u
	}
	q = l
	r = p
	s = base.F32_div(E, base.F32_sub(base.F32_sub(float32(2), f), g))
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82355
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = Fn22907(m, 82492296, 3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	o = (t + 15) & -4
	*(*float32)(unsafe.Add(a, uint32(o))) = q
	H = float32(100)
	*(*float32)(unsafe.Add(a, uint32(o)+8)) = base.F32_mul(r, H)
	*(*float32)(unsafe.Add(a, uint32(o)+4)) = base.F32_mul(s, H)
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	ac = base.I32_div_s(l0-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*float32)(unsafe.Add(a, uint32(l0)+16)) = base.F32_div(base.F32_convert_i32_s(ae), float32(255))
	m.G0 = b + 32
	return
a:
	Fn22930(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn22909(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
v:
	l = base.F32_add(base.F32_div(base.F32_mul(base.F32_sub(c, d), float32(60)), base.F32_sub(f, g)), float32(240))
	goto g
r:
	D = float32(0)
	q = D
	r = base.F32_mul(base.F32_add(g, f), float32(0.5))
	s = D
	goto l
h:
	j = v
	goto n
c:
	if base.F32_le(d, e) != 0 {
		goto w
	}
	u = e
x:
	v = u
	goto h
w:
	u = d
	goto x
i:
	g = x
	goto o
d:
	if base.F32_le(c, j) != 0 {
		goto y
	}
	w = j
z:
	x = w
	goto i
y:
	w = c
	goto z
j:
	k = z
	goto p
e:
	if base.F32_ge(d, e) != 0 {
		goto A
	}
	y = e
B:
	z = y
	goto j
A:
	y = d
	goto B
k:
	f = B
	goto q
f:
	if base.F32_ge(c, k) != 0 {
		goto C
	}
	A = k
D:
	B = A
	goto k
C:
	A = c
	goto D
s:
	C = float32(360)
	ah = Fn25656(m, base.F32_add(base.F32_div(base.F32_mul(base.F32_sub(d, e), float32(60)), base.F32_sub(f, g)), C), C)
	a = m.M
	l = ah
	goto g
t:
	if base.F32_eq(f, e) != 0 {
		goto v
	}
	l = float32(0)
	goto g
u:
	q = l
	r = p
	s = base.F32_div(E, F)
	goto l
}
func Fn12626(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, b, v, w, x, y, f, z, A, i, c, B, o, C, D int32
	var g, E, p, F, e, q, G, H, d, r, I, J, j, K, L, N int32
	var O, P, h, Q, R, S, T, s, U, V, W, X, Y, k, Z, aa int32
	var ab, ac int32
	var l int64
	var ad, n, ae, af float64
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 832579410329606
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	if l1 == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193851
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+184))
	f = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193852
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	ad = Fn12625(m, l0, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193854
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	c = Fn3477(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193855
	if c == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193856
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(C < D) == 0 {
		goto d
	}
	n = float64(0)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193857
	g = Fn3478(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193859
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	e = *(*int32)(unsafe.Add(a, uint32(p+F<<3)+16))
	if uint32(e+-2042) < 4721 {
		goto c
	}
	if uint32(e+-6765) < 456 {
		goto c
	}
	if uint32(e+-7223) < 4294961929 {
		goto c
	}
	if e&8190 == 1858 {
		goto c
	}
	if uint32(e+-1894) < 38 {
		goto c
	}
	if 105 < uint32(e+-1934) {
		d = g
		r = p
		goto f
	}
c:
	q = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	d = q
	r = H
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193860
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(r+I<<3)+152))
	j = m.T0[J].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193861
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+100))
	ae = m.T0[O].(func(*base.Module, int32, int32) float64)(m, d, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193862
	h = Fn22911(m, 83039216)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193863
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_sub(ad, ae)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193864
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+192))
	s = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193865
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+148))
	m.T0[X].(func(*base.Module, int32, int32))(m, d, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193866
	if j == k {
		goto b
	}
	af = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193856
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z < aa {
		n = base.F64_add(n, af)
		goto e
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = ab
	m.G0 = b + 48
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
func Fn12805(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, j, d, H, I, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, c, f, X, Y, g, Z, aa, h, ab, i, ac, k int32
	var ad, ae, l, af, e, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var n, ar, as, at, au, av int32
	var o int64
	_, _, _ = ad, ah, an
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 793009876631556
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if l0 == p {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184638
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	s = *(*int32)(unsafe.Add(a, _consts[142]))
	if l0 == s {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[144]))
	if l0 == t {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, _consts[146]))
	if l0 == u {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[148]))
	if l0 == v {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, _consts[150]))
	if l0 == w {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, _consts[152]))
	if l0 == x {
		goto k
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[154]))
	if l0 != z {
		j = y
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[155]))
	d = A
c:
	H = *(*int32)(unsafe.Add(a, _consts[142]))
	if l0 == H {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, _consts[144]))
	if l0 == I {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, _consts[146]))
	if l0 == J {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, _consts[148]))
	if l0 == K {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, _consts[150]))
	if l0 == L {
		goto p
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[152]))
	if l0 == O {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, _consts[154]))
	if l0 != P {
		c = N
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[156]))
	c = Q
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184639
	f = Fn22911(m, 82569200)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184640
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1584(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184641
	g = Fn1572(m, f, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184643
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[157]))
	h = Fn1572(m, g, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184645
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto d
	}
	i = Fn1572(m, h, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184647
	if i == k {
		goto d
	}
	ad = Fn1586(m, i, 12313)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184648
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	l = Fn1573(m, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184649
	e = Fn22911(m, 83072288)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184651
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[148]))
	aj = *(*int32)(unsafe.Add(a, _consts[150]))
	ak = *(*int32)(unsafe.Add(a, _consts[152]))
	al = *(*int32)(unsafe.Add(a, _consts[154]))
	am = base.B2i32(l0 == ai) | base.B2i32(l0 == aj) | base.B2i32(l0 == ak) | base.B2i32(l0 == al)
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 793121545781248
	ap = Fn398(m, l)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	n = 0
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	at = base.I32_div_s(e-as, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ar+at))) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ap
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = au
	m.G0 = b + 48
	return e
d:
	Fn22909(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = j
	goto c
f:
	G = *(*int32)(unsafe.Add(a, _consts[143]))
	j = G
	goto e
g:
	F = *(*int32)(unsafe.Add(a, _consts[145]))
	d = F
	goto c
h:
	E = *(*int32)(unsafe.Add(a, _consts[147]))
	d = E
	goto c
i:
	D = *(*int32)(unsafe.Add(a, _consts[149]))
	d = D
	goto c
j:
	C = *(*int32)(unsafe.Add(a, _consts[151]))
	d = C
	goto c
k:
	B = *(*int32)(unsafe.Add(a, _consts[153]))
	d = B
	goto c
l:
	W = *(*int32)(unsafe.Add(a, _consts[158]))
	c = W
	goto b
m:
	V = *(*int32)(unsafe.Add(a, _consts[159]))
	c = V
	goto b
n:
	U = *(*int32)(unsafe.Add(a, _consts[160]))
	c = U
	goto b
o:
	T = *(*int32)(unsafe.Add(a, _consts[161]))
	c = T
	goto b
p:
	S = *(*int32)(unsafe.Add(a, _consts[162]))
	c = S
	goto b
q:
	R = *(*int32)(unsafe.Add(a, _consts[163]))
	c = R
	goto b
a:
	return 0
}
func Fn13072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, b, C, D, E, F, G, e, H, I, J, K, c, L, N int32
	var O, P, Q, R, S, T, U, f, V, W, X, Y, n, Z, i, j int32
	var o, aa, p, g, ab, q, ac, ad, ae, af, ag, k, ah, ai, aj, ak int32
	var r, al, am int32
	var s, t, d, u, an, h, v, w, l, x, y, z float64
	A = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 48638
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	if l2 == A {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48639
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	D = Fn1732(m, l2, 61170)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48640
	F = Fn1732(m, l2, 61169)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto f
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 48641
	e = Fn19325(m, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48643
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+224))
	c = m.T0[K].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 48644
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48645
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+108))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto g
	}
	s = float64(0)
	y = s
	z = s
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48653
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	k = Fn22911(m, 83101624)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48654
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	Fn13485(m, k, z, y)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	r = k
i:
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = al
	m.G0 = b + 32
	return r
b:
	Fn22909(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 48655
	aj = Fn13073(m, l0, l1, l2)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		r = aj
		goto i
	}
a:
	return 0
g:
	t = float64(0)
	d = t
	u = t
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48646
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+104))
	f = m.T0[U].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48648
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+16))
	if uint32(Y+-6501) < 2 {
		i = f
		goto k
	}
	n = Fn25607(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	i = n
k:
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48650
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	o = Fn13392(m, j, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48651
	g = Fn13073(m, l0, o, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48652
	if g == q {
		goto b
	}
	an = *(*float64)(unsafe.Add(a, uint32(g)+8))
	h = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if base.F64_ne(d, d) != 0 {
		w = d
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
	l = h
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 48645
	x = base.F64_add(u, an)
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad<<3)+108))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		d = l
		u = x
		goto j
	}
	y = l
	z = x
	goto h
d:
	l = w
	goto l
c:
	if base.F64_ge(d, h) != 0 {
		goto m
	}
	v = h
n:
	w = v
	goto d
m:
	v = d
	goto n
}
func Fn13148(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32, l4 float64, l5 float64, l6 int32) {
	a := m.M
	var I, J, b, K, L, N, O, P, Q, R, j, S, c, r, k, T int32
	var U, s, V, W, d, X, t, u, Y, v, w, l, x, y, z, A int32
	var e, Z, aa, B, n, ab, o, p, C, D, E, ac, F, ad, ae, af int32
	var ag, ah, ai, q, aj, ak, al int32
	var G, H, f, g, h, i, am float64
	_ = I
	I = 0
	J = m.G0
	b = J - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 3
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	if l6 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 185818
c:
	Fn22909(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	N = *(*int32)(unsafe.Add(a, uint32(l6)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	if O&-2 == 2180 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 185817
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = *(*int32)(unsafe.Add(a, uint32(l6)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+16))
	if base.B2i32(R&-2 == 2176) == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 185818
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l6
	c = l6
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 185819
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	T = Fn13132(m, r, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 185820
	V = Fn13132(m, s, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if k == 124 {
		goto h
	}
	if k == 92 {
		goto i
	}
	if k != 45 {
		goto j
	}
	G = base.F64_promote_f32(base.F32_mul(base.F32_demote_f64(base.F64_add(l1, l4)), float32(0.5)))
	f = G
	g = G
	h = base.F64_promote_f32(base.F32_demote_f64(base.F64_add(l2, l5)))
	i = base.F64_promote_f32(base.F32_demote_f64(l2))
b:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 185821
	d = Fn22907(m, 82492040, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	t = 16
	u = b + t
	Y = m.G0
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(Y-t)+12)) = u
	if v < 1 {
		goto k
	}
	w = u
	l = (d + 19) & -8
	x = v
l:
	y = (w + 7) & -8
	am = *(*float64)(unsafe.Add(a, uint32(y)))
	*(*float64)(unsafe.Add(a, uint32(l))) = am
	z = 8
	A = x + -1
	if A != 0 {
		w = y + z
		l = l + z
		x = A
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 185822
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	e = Fn22907(m, 82492552, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	aa = m.G0
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = aa - 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	if B < 1 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = (e + 15) & -4
	p = ab
	C = B
n:
	D = 4
	E = p + D
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = E
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	F = C + -1
	if F != 0 {
		o = o + D
		p = E
		C = F
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 185824
	if l0 == 0 {
		goto c
	}
	Fn19242(m, l0, f, i, g, h, d, e, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, _consts[1])) = ak
	m.G0 = b + 64
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 185825
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	af = *(*int32)(unsafe.Add(a, uint32(l6)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+16))
	if ag&-2 == 2180 {
		q = l6
		goto p
	}
	ah = Fn25607(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	q = ah
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 185826
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	Fn13149(m, l0, q, l3, l1, l2, l4, l5)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto o
f:
	j = Fn25607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 185818
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	if j == 0 {
		goto c
	}
	c = j
	goto g
a:
	return
h:
	H = base.F64_promote_f32(base.F32_mul(base.F32_demote_f64(base.F64_add(l2, l5)), float32(0.5)))
	f = base.F64_promote_f32(base.F32_demote_f64(l1))
	g = base.F64_promote_f32(base.F32_demote_f64(base.F64_add(l1, l4)))
	h = H
	i = H
	goto b
i:
	f = base.F64_promote_f32(base.F32_demote_f64(l1))
	g = base.F64_promote_f32(base.F32_demote_f64(base.F64_add(l1, l4)))
	h = base.F64_promote_f32(base.F32_demote_f64(l2))
	i = base.F64_promote_f32(base.F32_demote_f64(base.F64_add(l2, l5)))
	goto b
j:
	f = base.F64_promote_f32(base.F32_demote_f64(l1))
	g = base.F64_promote_f32(base.F32_demote_f64(base.F64_add(l1, l4)))
	h = base.F64_promote_f32(base.F32_demote_f64(base.F64_add(l2, l5)))
	i = base.F64_promote_f32(base.F32_demote_f64(l2))
	goto b
}
func Fn13290(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var l, v, b, n, g, w, x, y, o, z, e, A, B, C, D, E int32
	var F, G, H, c, d, I, J, K, L, N, O, i, f, P, p, q int32
	var Q, R, r, S, T, j, U, V, W, s, X, h, Y, Z, k, aa int32
	var ab, ac, ad, ae, af, t, u, ag int32
	_, _, _, _, _ = C, E, Q, V, ab
	l = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l0 == l {
		t = n
		u = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106790
	g = Fn2179(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106791
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106792
	x = Fn1709(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		c = g
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106793
	o = Fn13291(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106794
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	e = Fn22911(m, 82569200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106795
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1584(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106796
	C = Fn1586(m, e, 100)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106797
	E = Fn1572(m, e, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106798
	G = Fn1573(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = G
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106799
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82569200)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106800
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106802
	J = Fn1709(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn1571(m, d, J+1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106803
	N = Fn1709(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 1 {
		goto g
	}
	i = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106804
	f = Fn1702(m, c, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 4294967285 < uint32(f+-58) {
		goto b
	}
	if 4294967269 < uint32(f&-33+-91) {
		goto b
	}
	if uint32(f+-45) < 2 {
		goto b
	}
	if f == 95 {
		goto b
	}
	p = 95
	q = 106805
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	Q = Fn1586(m, d, p)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106803
	r = i + 1
	S = Fn1709(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if r < S {
		i = r
		goto h
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106807
	j = Fn1846(m, d, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if uint32(j+-97) < 26 {
		goto d
	}
	if j == 95 {
		goto d
	}
	if 4294967269 < uint32(j+-91) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106808
	V = Fn1844(m, d, 0, 95)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106809
	s = Fn1573(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106810
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	h = Fn22911(m, 82569200)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106811
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1584(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106812
	k = Fn1572(m, h, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106814
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto c
	}
	ab = Fn1586(m, k, 45)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106815
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ad = Fn1573(m, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = af
	u = ad
e:
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return u
c:
	Fn22909(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	p = f
	q = 106806
	goto i
}
func Fn13823(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 int32) {
	a := m.M
	var s, t, b, i, e, u, k, v, w, x, l, y, z, A, B, c int32
	var C, n, f, D, E, F, G, d, H, o, I, J, K, L, g, N int32
	var O, P, p, Q, R, S, T, U, V, W, q, h, X, Y, Z, aa int32
	var ab, j, ac int32
	var ad, ae, r, af, ag float64
	_ = O
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == s {
		j = i
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if u != 0 {
		j = i
		goto c
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 186387
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186388
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+184))
	l = m.T0[x].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186389
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+152))
	c = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186390
	if c == n {
		goto b
	}
	ad = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186391
	ae = *(*float64)(unsafe.Add(a, uint32(c)+16))
	f = Fn22911(m, 83039216)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186392
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	r = float64(-0.5)
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_add(base.F64_add(l4, base.F64_mul(ae, r)), r)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_add(l2, base.F64_mul(base.F64_sub(base.F64_sub(l3, l2), ad), float64(0.5)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186393
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+192))
	d = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l5 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186394
	o = Fn13819(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186395
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186396
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+192))
	g = m.T0[L].(func(*base.Module, int32, int32) int32)(m, d, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186397
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 377312876953600
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	af = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ag = *(*float64)(unsafe.Add(a, uint32(c)+16))
	p = Fn13684(m, af, ag)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[1])) = S
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186399
	if g == R {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+120))
	m.T0[V].(func(*base.Module, int32, int32))(m, g, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186401
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == q {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+148))
	m.T0[Z].(func(*base.Module, int32, int32))(m, h, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = ab
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 48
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
func Fn14151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, b, o, p, d, q, r, e, s, t, f, u, v, h, w int32
	var x, y, z, A, B, c, C, D, E, F, G, H, I, i, j, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, k, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var l int64
	_, _, _, _, _, _, _, _, _ = F, H, J, P, R, U, aa, ad, af
	g = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 326847011225605
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if l2 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76101
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	p = *(*int32)(unsafe.Add(a, _consts[164]))
	d = Fn15667(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76102
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	r = *(*int32)(unsafe.Add(a, _consts[165]))
	e = Fn15667(m, l2, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76103
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	t = *(*int32)(unsafe.Add(a, _consts[166]))
	f = Fn15667(m, l2, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76104
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	v = *(*int32)(unsafe.Add(a, _consts[167]))
	h = Fn15667(m, l2, v, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76105
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76106
	x = Fn1709(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76107
	z = *(*int32)(unsafe.Add(a, _consts[168]))
	A = Fn2174(m, d, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76108
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	c = Fn22911(m, 82569200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76109
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn1584(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76110
	E = *(*int32)(unsafe.Add(a, _consts[169]))
	F = Fn1723(m, c, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76111
	H = Fn1626(m, c, x+-1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76112
	if A != 0 {
		goto d
	}
	i = 45508
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	J = Fn1723(m, c, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76113
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	L = Fn1708(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76114
	O = *(*int32)(unsafe.Add(a, _consts[171]))
	P = Fn1723(m, c, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76115
	R = Fn1723(m, c, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76116
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	T = *(*int32)(unsafe.Add(a, _consts[76]))
	U = Fn1723(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76117
	W = *(*int32)(unsafe.Add(a, _consts[172]))
	X = Fn1714(m, W, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 76118
	Z = *(*int32)(unsafe.Add(a, _consts[173]))
	aa = Fn1723(m, c, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	if f == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 76119
	ac = *(*int32)(unsafe.Add(a, _consts[174]))
	ad = Fn1723(m, c, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76120
	af = Fn1723(m, c, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 76121
	ah = Fn1573(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = aj
	m.G0 = b + 48
	return ah
b:
	Fn22909(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	i = 45512
	goto e
}
func Fn14982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, p, f, q, g, r, s, t, u, v int32
	var w, x, y, z, A, d, B, C, D, E, h, F, G, H, I, J int32
	var K, L, e, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, i, ag, ah, ai, aj, ak, al, am int32
	_, _, _, _, _, _, _, _, _, _, _, _ = j, t, v, y, D, G, J, P, R, X, ad, ah
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64401
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64402
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64403
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64404
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	p = *(*int32)(unsafe.Add(a, _consts[107]))
	f = Fn15668(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64405
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn5512(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64406
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	s = *(*int32)(unsafe.Add(a, _consts[175]))
	t = Fn1723(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64407
	v = Fn1723(m, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64408
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	x = *(*int32)(unsafe.Add(a, _consts[109]))
	y = Fn1723(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64409
	A = *(*int32)(unsafe.Add(a, _consts[110]))
	d = Fn15668(m, l2, A, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64410
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	C = *(*int32)(unsafe.Add(a, _consts[111]))
	D = Fn1723(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64411
	h = Fn5512(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64412
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	G = Fn1723(m, c, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64413
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	I = *(*int32)(unsafe.Add(a, _consts[76]))
	J = Fn1723(m, c, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64414
	L = *(*int32)(unsafe.Add(a, _consts[176]))
	e = Fn15667(m, l2, L, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64415
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	O = *(*int32)(unsafe.Add(a, _consts[177]))
	P = Fn1723(m, c, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64416
	R = Fn1723(m, c, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64417
	T = *(*int32)(unsafe.Add(a, _consts[178]))
	U = Fn15667(m, l2, T, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64418
	W = *(*int32)(unsafe.Add(a, _consts[179]))
	X = Fn1723(m, c, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64419
	Z = *(*int32)(unsafe.Add(a, _consts[83]))
	aa = Fn15667(m, l2, Z, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64420
	ac = *(*int32)(unsafe.Add(a, _consts[114]))
	ad = Fn1723(m, c, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64421
	af = *(*int32)(unsafe.Add(a, _consts[83]))
	i = Fn15667(m, l2, af, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64422
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	ah = Fn1723(m, c, i)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64423
	aj = Fn1573(m, c)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		al = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = al
		m.G0 = b + 32
		return aj
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15215(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, x, b, y, z, A, B, C, D, c, f, E, g, F, n, G int32
	var h, H, o, I, i, J, d, K, p, L, N, q, j, O, r, P int32
	var s, e, t, Q, R, S, u, T, v, U, k, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae int32
	var w int64
	l = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 688702300880900
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if l1 == l {
		c = l
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if uint32(B+-862) < 26 {
		c = l1
		goto c
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = C
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160352
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+101)))
	if E == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160354
	if c == 0 {
		goto b
	}
	g = Fn3701(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160355
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	n = Fn22911(m, 83182432)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if g == 0 {
		goto b
	}
	h = Fn5395(m, g, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160358
	o = Fn22911(m, 83182688)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160359
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160360
	i = Fn22911(m, 82742072)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160361
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	d = Fn22911(m, 82741296)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160363
	L = Fn5376(m, h, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160364
	j = Fn4186(m, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160365
	r = Fn2054(m, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160367
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if j == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if s != 0 {
		goto f
	}
	e = r
g:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160369
	if e == t {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+16))
	if S&-2 == 738 {
		v = e
		goto h
	}
	u = Fn25607(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	v = u
h:
	U = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160370
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	k = Fn22911(m, 83182944)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160372
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+124))
	m.T0[Y].(func(*base.Module, int32, int32))(m, c, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+104))
	ab = *(*int32)(unsafe.Add(a, _consts[180]))
	if aa != ab {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160373
	Fn3708(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = ad
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = s
	goto g
}
func Fn15679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, c, u, v, d, w, x, y, h, z, k, A, B int32
	var C, D, E, f, l, i, F, G, H, I, n, J, o, e, j, K int32
	var L, N, p, O, P, Q, g, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af int32
	var q int64
	_, _ = Y, aa
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 427813102419973
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	c = Fn22911(m, 82646704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99609
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn3419(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99611
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto c
	}
	d = Fn3477(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99612
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99613
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(x < y) == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99614
	h = Fn3478(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99615
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	k = 0
	if h == k {
		f = k
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if 4294967293 < uint32(C+-6651) {
		f = h
		goto d
	}
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99616
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99617
	i = Fn3618(m, c, l+-1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99619
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if 4294967293 < uint32(I+-6651) {
		o = i
		goto g
	}
	n = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	o = n
g:
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99620
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if f == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99621
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if e == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[181]))
	if e == K {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[182]))
	if e == L {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[183]))
	if e == N {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[184]))
	if e == p {
		goto b
	}
	if j == p {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[185]))
	if j == O {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[186]))
	if e == P {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[187]))
	if j == Q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99623
	g = Fn22911(m, 83205264)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[188]))
	U = *(*int32)(unsafe.Add(a, _consts[130]))
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = base.I32_div_s(g-W, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99625
	Y = Fn3413(m, c, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99626
	aa = Fn3413(m, c, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99613
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ac < ad {
		goto f
	}
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = ae
	m.G0 = b + 48
	return c
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, A, b, B, o, C, f, D, k, c, E, F, G, p, g, H int32
	var I, J, K, q, L, e, r, N, s, O, t, P, u, l, Q, R int32
	var S, h, v, d, T, U, V int32
	var w int64
	var W, X, Y, Z, x, i, j, aa, ab, ac, ad, y, z float64
	n = 0
	A = m.G0
	b = A - 48
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 778613146255365
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	if l2 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181286
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	if l1 == 0 {
		goto b
	}
	W = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	X = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181287
	Y = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	o = Fn16113(m, l0, l1, l2, l3, 1, Y, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181288
	Z = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	f = Fn16113(m, l0, l1, l2, l3, 0, Z, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181290
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if k == 0 {
		goto b
	}
	c = Fn3477(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181291
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	if c == 0 {
		goto b
	}
	x = float64(0.5)
	i = base.F64_mul(W, x)
	j = base.F64_mul(X, x)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181292
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(F < G) == 0 {
		h = f
		goto c
	}
	p = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181293
	g = Fn3478(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181295
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if uint32(K+-7109) < 2 {
		e = g
		goto e
	}
	q = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	e = q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181296
	aa = *(*float64)(unsafe.Add(a, uint32(e)+16))
	r = Fn16113(m, l0, l1, l2, l3, 1, base.F64_sub(aa, i), p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181297
	ab = *(*float64)(unsafe.Add(a, uint32(e)+32))
	s = Fn16113(m, l0, l1, l2, l3, 1, base.F64_add(i, ab), r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	t = Fn16113(m, l0, l1, l2, l3, 0, base.F64_sub(ac, j), s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181299
	ad = *(*float64)(unsafe.Add(a, uint32(e)+24))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	l = Fn16113(m, l0, l1, l2, l3, u, base.F64_add(j, ad), t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181292
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if R < S {
		p = l
		goto d
	}
	h = l
c:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 181300
	d = Fn22911(m, 83106976)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181301
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if h != 0 {
		y = *(*float64)(unsafe.Add(a, uint32(h)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181302
		z = *(*float64)(unsafe.Add(a, uint32(h)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
		*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_add(i, z)
		*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_add(j, y)
		*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_sub(z, i)
		*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_sub(y, j)
		U = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = U
		m.G0 = b + 48
		return d
	}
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
func Fn16639(m *base.Module, l0 int32) {
	a := m.M
	var n, o, b, p, q, r, h, s, t, u, c, v, w, x, y, z int32
	var A, B, d, e, C, D, E, F, i, G, H, I, J, K, L, N int32
	var O, P, f, Q, R, S, T, j, U, V, W, X, Y, Z, aa, ab int32
	var ac, g, ad, ae, af, ag, k, ah, ai, aj, ak, al, am, an, ao, ap int32
	var l, aq, ar, as int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 61653
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = Fn25522(m, 83250648)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61654
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	t = Fn25510(m, 83183456)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, 7)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61655
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = Fn15630(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61656
	e = Fn22911(m, 83202184)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61657
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	D = *(*int32)(unsafe.Add(a, _consts[189]))
	E = *(*int32)(unsafe.Add(a, _consts[190]))
	Fn15624(m, e, 1, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61658
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	J = Fn15626(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	P = base.I32_div_s(c-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61659
	f = Fn22911(m, 83202184)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61660
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	R = *(*int32)(unsafe.Add(a, _consts[164]))
	S = *(*int32)(unsafe.Add(a, _consts[191]))
	Fn15624(m, f, 1, R, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = 0
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61661
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	X = Fn15626(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	ac = base.I32_div_s(c-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61662
	g = Fn22911(m, 83202184)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61663
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	ae = *(*int32)(unsafe.Add(a, _consts[83]))
	af = *(*int32)(unsafe.Add(a, _consts[192]))
	Fn15624(m, g, 1, ae, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	k = 0
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	aj = base.I32_div_s(c-ai, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ah+aj))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61664
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	ak = Fn15631(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	ap = base.I32_div_s(c-ao, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(an+ap))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61665
	l = Fn15228(m, h, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61666
	Fn9042(m, l0, l)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		as = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = as
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, u, b, v, w, x, y, z, A, c, B, g, C, o, D, E int32
	var F, G, H, I, h, J, p, q, r, K, L, i, N, O, j, d int32
	var P, k, l, Q, R, n, s, S, T, U, e, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae int32
	var t int64
	_, _, _ = J, N, Y
	f = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 266116173660165
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if l1 == f {
		c = f
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 == 1436 {
		c = l1
		goto c
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61961
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61962
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	B = *(*int32)(unsafe.Add(a, _consts[165]))
	g = Fn15667(m, l3, B, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61963
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61964
	o = Fn5530(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61965
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	E = Fn12457(m, o, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = E
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61967
	J = 0
	p = *(*int32)(unsafe.Add(a, _consts[193]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	r = Fn5794(m, l2, h, q, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61968
	if c == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if L != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61970
	i = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i == 0 {
		goto b
	}
	N = Fn3413(m, i, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61971
	j = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = Fn22911(m, 83245648)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61973
	k = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if k == 0 {
		goto b
	}
	l = Fn17649(m, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61975
	R = 0
	n = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	if n == R {
		goto b
	}
	s = Fn16831(m, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61977
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	if l == 0 {
		goto b
	}
	T = Fn17680(m, l, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = 0
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = base.I32_div_s(d-W, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61979
	if j == e {
		goto b
	}
	Y = Fn3413(m, j, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aa + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 61980
	ab = Fn8460(m)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = ad
		m.G0 = b + 48
		return ab
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61966
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, _consts[195])))
	if G&1 != 0 {
		goto g
	}
	Fn12513(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[196]))
	h = I
	goto e
}
func Fn16901(m *base.Module) {
	a := m.M
	var p, q, b, r, s, t, e, u, v, w, x, f, y, i, z, A int32
	var B, j, C, D, E, c, F, G, H, I, J, K, L, d, g, N int32
	var O, P, k, Q, R, S, T, U, V, W, X, Y, h, Z, aa, ab int32
	var ac, l, ad, ae, af, ag, ah, ai, aj, ak, al, n, am, an, ao, ap int32
	var o int64
	_, _ = p, ao
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 363319873503236
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = Fn25510(m, 82575928)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = Fn22907(m, s, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[197]))
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84593
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	w = Fn3469(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[198])) = w
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 84594
	f = Fn22911(m, 83259448)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84595
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	i = *(*int32)(unsafe.Add(a, _consts[199]))
	if i&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[199])) = i | 1
	Fn16901(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84596
	A = Fn25522(m, 83259448)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = Fn1569(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84597
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	D = Fn25510(m, 83183456)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = Fn22907(m, D, 5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84598
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	G = Fn15630(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84599
	g = Fn22911(m, 83202184)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84600
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	O = *(*int32)(unsafe.Add(a, _consts[197]))
	Fn15622(m, g, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 0
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	S = base.I32_div_s(c-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84601
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	T = Fn15629(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84602
	h = Fn22911(m, 83202184)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	aa = *(*int32)(unsafe.Add(a, _consts[200]))
	ab = *(*int32)(unsafe.Add(a, _consts[201]))
	Fn15624(m, h, 1, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = 0
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	af = base.I32_div_s(c-ae, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ad+af))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84604
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	ag = Fn15631(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	al = base.I32_div_s(c-ak, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aj+al))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84605
	n = Fn15228(m, j, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84606
	Fn9042(m, f, n)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		ao = 0
		*(*int32)(unsafe.Add(a, _consts[202])) = f
		ap = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = ap
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17403(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, b, y, i, j, z, q, A, e, B, r, f, C, k, c int32
	var D, E, F, g, G, s, H, I, J, K, L, d, h, N, l, O int32
	var n, P, Q, R, t, u, S, v, T, o, U, V, W, X, Y, Z int32
	var p int64
	var aa, ab, ac, ad float64
	w = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 644236504465415
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == w {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150000
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	aa = Fn15477(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 150001
	q = Fn12062(m, aa)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150003
	if l1 == 0 {
		goto b
	}
	e = Fn16962(m, l1, q)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150005
	if e == r {
		goto b
	}
	f = Fn13004(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150007
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	c = Fn16573(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150008
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150009
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(E < F) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150010
	g = Fn3478(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150011
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	s = 0
	if g == s {
		d = s
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if J&-2 == 4954 {
		d = g
		goto c
	}
	K = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = K
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150012
	h = Fn17401(m, l0, b, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150013
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150014
	l = Fn16958(m, h, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150015
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	n = Fn17404(m, l0, f, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150017
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	if n == 0 {
		goto b
	}
	ab = Fn15477(m, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150018
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ac = Fn17405(m, l0, f, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150019
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	if l == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150020
	ad = *(*float64)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	u = Fn16970(m, ac, ad)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150021
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	v = Fn12063(m, ab)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150023
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	o = Fn16962(m, e, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150024
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	Fn16971(m, h, o, u, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150009
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W < X {
		goto e
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = Y
	m.G0 = b + 48
	return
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
	return
}
func Fn17680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, A, b, B, s, h, l, e, n, C, t, o, D, E, f, u int32
	var i, F, G, H, I, v, J, p, K, c, L, w, x, N, O, q int32
	var j, P, y, Q, R, S, T, U, k, z, V, W, d, X, Y, Z int32
	var aa, g, ab, ac, ad int32
	_ = Z
	r = 0
	A = m.G0
	b = A - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 46305
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46306
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46307
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if l == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46308
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n < 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46309
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C < n {
		goto f
	}
	t = -4
	o = *(*int32)(unsafe.Add(a, uint32((e+15)&t+n<<2+t)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	if o == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if D == 0 {
		f = s
		goto g
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	f = E
g:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46312
	if f == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46313
	i = Fn4397(m, f, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46314
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if 4294967293 < uint32(I+-3669) {
		g = i
		goto c
	}
	v = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if v != 0 {
		g = v
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46315
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	p = Fn17682(m, h, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46317
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == 0 {
		goto b
	}
	c = Fn3477(m, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46318
	if c == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46319
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(N < O) == 0 {
		g = x
		goto c
	}
	q = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46320
	j = Fn3478(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46321
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	y = 0
	if j == y {
		k = y
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+16))
	if 4294967293 < uint32(S+-3669) {
		k = j
		goto d
	}
	T = Fn25607(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = T
d:
	if q != 0 {
		goto j
	}
	d = k
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46319
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if X < Y {
		q = d
		goto i
	}
	if d != 0 {
		goto l
	}
	g = 0
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = ab
	m.G0 = b + 48
	return g
f:
	Fn22930(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46322
	z = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	V = Fn17659(m, q, k, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = V
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46323
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Z = Fn4402(m, f, l1, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = d
	goto c
}
func Fn18135(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, u, e, o, v, w, x, f, y, d, z, A, g int32
	var p, c, B, C, D, h, E, F, i, G, H, j, I, J, K, L int32
	var k, N, O, l, P, Q, R, S, T, U, q, V, n, W int32
	_, _ = K, T
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 81698
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	Fn18298(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81700
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	o = e
h:
	v = Fn21045(m, o, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if v != 58 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81701
	Fn18140(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81700
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f != 0 {
		o = f
		goto h
	}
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
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81702
	Fn18298(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81703
	d = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81704
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81706
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	p = g
j:
	c = Fn21045(m, p, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 33 < c {
		goto k
	}
	switch c + -10 {
	case 0, 3:
		goto c
	case 1, 2:
		goto d
	default:
	}
	if c != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81722
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = Fn1573(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81724
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	Q = Fn2179(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = S
	m.G0 = b + 32
	return Q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81706
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n != 0 {
		p = n
		goto j
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	Fn18140(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81720
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	T = Fn1586(m, d, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	q = 81721
	goto f
k:
	if c == 34 {
		goto l
	}
	if c == 125 {
		goto c
	}
	if c != 59 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81707
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn18140(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81708
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
m:
	Fn18140(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81710
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	E = Fn21045(m, h, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81712
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	G = Fn21045(m, i, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 34 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81714
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	I = Fn21045(m, j, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81715
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	K = Fn1586(m, d, I)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81716
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81718
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	N = Fn21045(m, k, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 34 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = 81719
	goto f
g:
	goto n
}
func Fn18267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, b, u, e, v, w, x, y, z, f, A, B, C, D, g int32
	var E, F, G, c, H, I, J, K, L, j, N, k, O, P, Q, R int32
	var S, T, l, U, p, n, V, W, X, Y, d, Z, aa, ab, q, ac int32
	var ad int32
	var r, h, i, o float64
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 46555
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	e = Fn17681(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46557
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+132))
	r = m.T0[y].(func(*base.Module, int32) float64)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 46558
	f = Fn17681(m, l0, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46560
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+144))
	g = m.T0[D].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46561
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46562
	F = Fn1709(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46563
	c = Fn22911(m, 82679816)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46564
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	I = *(*int32)(unsafe.Add(a, _consts[204]))
	Fn4241(m, c, g, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 46565
	K = Fn4243(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46566
	j = Fn4244(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46568
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	k = Fn2179(m, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46569
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	h = Fn21108(m, k, math.Float64frombits(uint64(0x7ff8000000000000)))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if base.F64_eq(h, h) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46570
	Q = Fn21105(m, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 46571
c:
	aa = Fn12180(m, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = aa
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = ac
	m.G0 = b + 32
	return q
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 46582
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46581
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 46572
	S = Fn4243(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		o = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46573
	l = Fn4244(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46575
	if l == p {
		goto b
	}
	n = Fn2179(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46576
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	i = Fn21108(m, n, math.Float64frombits(uint64(0x7ff8000000000000)))
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if base.F64_eq(i, i) != 0 {
		o = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46577
	X = Fn21105(m, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		o = i
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 46578
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46579
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 83045880)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46580
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = o
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = h
	q = d
	goto h
}
func Fn18784(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.M
	var z, A, b, B, c, C, q, D, r, E, g, F, G, h, H, I int32
	var J, f, K, i, L, N, O, P, j, Q, k, s, R, l, S, n int32
	var T, o, U, p, t, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, u, d, v, e, w, x, y, af, ag float64
	_ = z
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 188479
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	c = Fn22911(m, 83333328)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188480
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = Fn22911(m, 83119808)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188481
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn13868(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 188482
	f = Fn22911(m, 83102656)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188483
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188484
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	ad = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = ae
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = ad
	i = 0
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188486
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	u = base.F64_add(l2, float64(-1.5707963267948966))
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	d = base.F64_div(base.F64_mul(u, float64(180)), float64(3.141592653589793))
	if base.F64_lt(base.F64_abs(base.F64_neg(d)), float64(0.05)) == i {
		goto d
	}
	e = float64(0)
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = P
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188488
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	w = float64(0)
	Fn13873(m, j, w, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188490
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	s = 0
	x = base.F64_convert_i32_s(s - E)
	Fn13873(m, k, x, base.F64_convert_i32_s(s-r))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188492
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	Fn13873(m, l, x, base.F64_convert_i32_s(r))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188494
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	y = float64(0)
	Fn13873(m, n, y, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188496
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto b
	}
	Fn13876(m, o, base.F64_add(e, float64(1.5707963267948966)))
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188498
	if p == t {
		goto b
	}
	af = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	V = Fn13875(m, p, af, ag)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		X = 0
		Y = *(*int32)(unsafe.Add(a, _consts[9]))
		Z = *(*int32)(unsafe.Add(a, _consts[10]))
		aa = base.I32_div_s(c-Z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(X)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
		ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = ab
		m.G0 = b + 32
		return c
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
d:
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(90), d)), float64(0.05)) != 0 {
		e = float64(1.5707963267948966)
		goto c
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(180), d)), float64(0.05)) != 0 {
		e = float64(3.141592653589793)
		goto c
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(270), d)), float64(0.05)) != 0 {
		e = float64(4.71238898038469)
		goto c
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(360), d)), float64(0.05)) != 0 {
		goto e
	}
	v = u
f:
	e = v
	goto c
e:
	v = float64(0)
	goto f
}
func Fn18832(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, C, b, D, E, c, F, g, G, p, q, h, r, i, H, j int32
	var I, s, t, k, u, v, J, l, K, L, N, O, d, P, w, x int32
	var Q, R, S, T, e, U, n, y, V, W, X, Y, f, Z, z, aa int32
	var ab, ac, ad, ae, af int32
	var o int64
	var A, ag float64
	_ = B
	B = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 748054453944326
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = base.F64_convert_i32_s(E)
	c = Fn13622(m, A, A)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174171
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	G = 0
	p = *(*int32)(unsafe.Add(a, _consts[205]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if g == G {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174173
	r = *(*int32)(unsafe.Add(a, uint32(g)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if h == 0 {
		goto a
	}
	i = Fn12318(m, h, q, p, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174174
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	I = 0
	s = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if j == I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174176
	u = *(*int32)(unsafe.Add(a, uint32(j)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	if k == 0 {
		goto a
	}
	v = Fn12318(m, k, t, s, u)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174178
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto a
	}
	ag = Fn17892(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 174179
	if c == 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174180
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174181
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+192))
	d = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l1, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174183
	if i == w {
		goto a
	}
	x = Fn12321(m, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174185
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	if d == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+192))
	e = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174187
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if n == 0 {
		goto a
	}
	y = Fn18269(m, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174189
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	if e == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+192))
	f = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174191
	if f == z {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+120))
	m.T0[ac].(func(*base.Module, int32, int32))(m, f, c)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = ae
		m.G0 = b + 48
		return
	}
b:
	return
a:
	Fn22909(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19074(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var o, p, b, q, r, s, i, t, c, u, v, w, x, d, y, z int32
	var A, B, C, e, D, E, F, G, f, H, I, J, K, L, g, N int32
	var O, P, Q, h, R, l, S, T, U, V, W, X, Y int32
	var n, j, k float64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 168788
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	r = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if r&1 != 0 {
		goto c
	}
	Fn19062(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168789
	n = float64(6)
	i = Fn13622(m, n, n)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168790
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	c = Fn22911(m, 83039216)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168791
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	j = base.F64_add(l1, float64(-22))
	k = base.F64_add(l2, float64(-10))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168792
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168793
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+192))
	d = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168795
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+120))
	m.T0[B].(func(*base.Module, int32, int32))(m, d, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168796
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	e = Fn22911(m, 83039216)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168797
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(base.F64_add(j, float64(3)), float64(6))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168798
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+192))
	f = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168800
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+120))
	m.T0[K].(func(*base.Module, int32, int32))(m, f, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168801
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	g = Fn22911(m, 83039216)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168802
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_add(k, float64(3))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_add(j, float64(6))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168803
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+192))
	h = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168804
	l = Fn13825(m, float64(3))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168806
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if h == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+120))
	m.T0[V].(func(*base.Module, int32, int32))(m, h, l)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		X = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = X
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn19341(m *base.Module) {
	a := m.M
	var b, c int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[207])) = b
	*(*int32)(unsafe.Add(a, _consts[208])) = b
	*(*int32)(unsafe.Add(a, _consts[209])) = b
	*(*int32)(unsafe.Add(a, _consts[210])) = b
	*(*int32)(unsafe.Add(a, _consts[211])) = b
	*(*int32)(unsafe.Add(a, _consts[212])) = b
	*(*int32)(unsafe.Add(a, _consts[213])) = b
	*(*int32)(unsafe.Add(a, _consts[214])) = b
	*(*int32)(unsafe.Add(a, _consts[215])) = b
	*(*int32)(unsafe.Add(a, _consts[216])) = b
	*(*int32)(unsafe.Add(a, _consts[217])) = b
	*(*int32)(unsafe.Add(a, _consts[218])) = b
	*(*int32)(unsafe.Add(a, _consts[219])) = b
	*(*int32)(unsafe.Add(a, _consts[220])) = b
	*(*int32)(unsafe.Add(a, _consts[221])) = b
	*(*int32)(unsafe.Add(a, _consts[222])) = b
	*(*int32)(unsafe.Add(a, _consts[223])) = b
	*(*int32)(unsafe.Add(a, _consts[224])) = b
	*(*int32)(unsafe.Add(a, _consts[225])) = b
	*(*int32)(unsafe.Add(a, _consts[226])) = b
	*(*int32)(unsafe.Add(a, _consts[227])) = b
	*(*int32)(unsafe.Add(a, _consts[228])) = b
	*(*int32)(unsafe.Add(a, _consts[229])) = b
	*(*int32)(unsafe.Add(a, _consts[230])) = b
	*(*int32)(unsafe.Add(a, _consts[231])) = b
	*(*int32)(unsafe.Add(a, _consts[232])) = b
	*(*int32)(unsafe.Add(a, _consts[233])) = b
	*(*int32)(unsafe.Add(a, _consts[234])) = b
	*(*int32)(unsafe.Add(a, _consts[235])) = b
	*(*int32)(unsafe.Add(a, _consts[236])) = b
	*(*int32)(unsafe.Add(a, _consts[237])) = b
	*(*int32)(unsafe.Add(a, _consts[238])) = b
	*(*int32)(unsafe.Add(a, _consts[239])) = b
	*(*int32)(unsafe.Add(a, _consts[240])) = b
	*(*int32)(unsafe.Add(a, _consts[241])) = b
	*(*int32)(unsafe.Add(a, _consts[242])) = b
	*(*int32)(unsafe.Add(a, _consts[243])) = b
	*(*int32)(unsafe.Add(a, _consts[244])) = b
	c = *(*int32)(unsafe.Add(a, _consts[245]))
	*(*int32)(unsafe.Add(a, _consts[246])) = c
	*(*int32)(unsafe.Add(a, _consts[247])) = b
	*(*int32)(unsafe.Add(a, _consts[248])) = b
	*(*int32)(unsafe.Add(a, _consts[249])) = b
	*(*int32)(unsafe.Add(a, _consts[250])) = b
	*(*int32)(unsafe.Add(a, _consts[251])) = b
	*(*int32)(unsafe.Add(a, _consts[252])) = b
	*(*int32)(unsafe.Add(a, _consts[253])) = b
	*(*int32)(unsafe.Add(a, _consts[254])) = b
	*(*int32)(unsafe.Add(a, _consts[255])) = b
	*(*int32)(unsafe.Add(a, _consts[256])) = b
	*(*int32)(unsafe.Add(a, _consts[257])) = b
	*(*int32)(unsafe.Add(a, _consts[258])) = b
	*(*int32)(unsafe.Add(a, _consts[259])) = b
	*(*int32)(unsafe.Add(a, _consts[260])) = b
	*(*int32)(unsafe.Add(a, _consts[261])) = b
	*(*int32)(unsafe.Add(a, _consts[262])) = b
	*(*int32)(unsafe.Add(a, _consts[263])) = b
	*(*int32)(unsafe.Add(a, _consts[264])) = b
	*(*int32)(unsafe.Add(a, _consts[265])) = b
	*(*int32)(unsafe.Add(a, _consts[266])) = b
	*(*int32)(unsafe.Add(a, _consts[267])) = b
	*(*int32)(unsafe.Add(a, _consts[268])) = b
	*(*int32)(unsafe.Add(a, _consts[269])) = b
	*(*int32)(unsafe.Add(a, _consts[270])) = b
	*(*int32)(unsafe.Add(a, _consts[271])) = b
	*(*int32)(unsafe.Add(a, _consts[272])) = b
	*(*int32)(unsafe.Add(a, _consts[273])) = b
	*(*int32)(unsafe.Add(a, _consts[274])) = b
	*(*int32)(unsafe.Add(a, _consts[275])) = b
	*(*int32)(unsafe.Add(a, _consts[276])) = b
	Fn25600(m, 83354752, 69)
	a = m.M
	return
}
func Fn19515(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, i, r, c, s, d, t, u, v, f, w, x, y int32
	var z, e, A, B, C, D, E, F, j, h, G, H, I, J, K, k int32
	var L, l, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, g int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var n int64
	_, _, _, _, _, _ = o, J, O, S, V, ad
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 82605106003972
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	i = *(*int32)(unsafe.Add(a, _consts[277]))
	if i&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[277])) = i | 1
	Fn19510(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19234
	c = Fn19284(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19235
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	d = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19236
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	u = *(*int32)(unsafe.Add(a, _consts[278]))
	Fn1721(m, d, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19237
	f = Fn22911(m, 82569200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19238
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1584(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 19239
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19240
	y = Fn1709(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 1 {
		goto f
	}
	e = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19241
	A = *(*int32)(unsafe.Add(a, _consts[279]))
	B = Fn1955(m, c, A, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19242
	D = *(*int32)(unsafe.Add(a, _consts[280]))
	E = Fn1955(m, c, D, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19243
	j = e + 2
	h = Fn19522(m, c, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19244
	Fn19523(m, d, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19245
	I = *(*int32)(unsafe.Add(a, _consts[281]))
	J = Fn1723(m, d, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19246
	k = Fn1706(m, c, j, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19247
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	l = Fn19524(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19248
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	O = Fn1723(m, d, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = h + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 19240
	aa = Fn1709(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if g < aa {
		e = g
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19253
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn19523(m, d, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19254
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ad = Fn1586(m, d, 41)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19255
	af = Fn1573(m, d)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = ah
		m.G0 = b + 32
		return af
	}
a:
	return 0
e:
	Fn22909(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19251
	U = *(*int32)(unsafe.Add(a, _consts[280]))
	V = Fn1723(m, f, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19252
	X = *(*int32)(unsafe.Add(a, _consts[279]))
	Y = Fn1709(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = Y + e
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19250
	Q = Fn1702(m, c, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn1586(m, f, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = e + 1
	goto c
}
func Fn19737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, z, b, A, h, B, C, i, j, k, D, c, E, l, F, n int32
	var d, G, H, e, I, J, K, L, o, N, O, p, q, r, P, s int32
	var f, Q, R, S, T, g, U, V, W, X, t, Y, Z, u, aa, ab int32
	var v, w, x int64
	_ = y
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, _consts[282]))
	if h != B {
		goto c
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15746
	if l3 == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15747
	i = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, _consts[285]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	k = Fn19733(m, l0, l2, l4, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 15748
	c = Fn22911(m, 83347544)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15749
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Fn19194(m, c, l, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 15750
	if l1 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15751
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = Fn19682(m, l1, k, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 15752
	H = *(*int32)(unsafe.Add(a, _consts[130]))
	t = H
f:
	Y = Fn19912(m, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = Y
g:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = aa
	m.G0 = b + 32
	return u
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
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15753
	t = d
	goto f
c:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	L = *(*int32)(unsafe.Add(a, _consts[283]))
	if h != L {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15757
	o = Fn19733(m, l0, l2, l4, l5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15758
	O = 0
	p = *(*int32)(unsafe.Add(a, _consts[283]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if l1 == O {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15759
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	r = Fn19677(m, l1, o, q, p, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if r != 0 {
		u = r
		goto g
	}
	s = b + 16
	x = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(s))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15760
	f = Fn22911(m, 83355544)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15761
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	R = *(*int32)(unsafe.Add(a, _consts[286]))
	Fn19355(m, f, R, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15762
	Fn22925(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15754
	e = Fn22911(m, 82587408)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15755
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn1610(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15756
	Fn22925(m, e)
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
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15763
	g = Fn22911(m, 83355544)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15764
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	V = *(*int32)(unsafe.Add(a, _consts[284]))
	Fn19355(m, g, V, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15765
	Fn22925(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, u, v, f, w, x, y, z, h, A, g int32
	var B, c, i, j, k, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, l, aa, n, o int32
	var d, e, ab, ac, ad, ae, af int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13824
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if l4 == p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13825
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+100))
	f = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l4, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13827
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if 4294967293 < uint32(z+-1777) {
		g = f
		goto d
	}
	h = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	g = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13828
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if B != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13829
	c = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if c != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if i != 0 {
		goto g
	}
	j = 89314056
h:
	if i != 0 {
		goto i
	}
	k = 13844
j:
	d = j
	e = k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = Fn19912(m, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = ae
	m.G0 = b + 32
	return ac
c:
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
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = 89314052
	e = 13845
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13832
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+164))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13833
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+128))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13834
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+132))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13835
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+204))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13836
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+208))
	l = m.T0[Z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if l != 0 {
		goto o
	}
	n = 89311944
p:
	if l != 0 {
		goto q
	}
	o = 13838
r:
	d = n
	e = o
	goto b
g:
	j = 89314072
	goto h
i:
	k = 13843
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = 89314068
	e = 13842
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = 89314064
	e = 13841
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = 89314060
	e = 13840
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = 89314056
	e = 13839
	goto b
o:
	n = 89314052
	goto p
q:
	o = 13837
	goto r
}
func Fn20176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, B, b, q, r, s, c, C, D, t, l, f, g, E, F, G int32
	var H, I, d, J, K, L, N, h, O, u, P, v, e, i, Q, R int32
	var S, T, U, V, j, W, X, w, Y, Z, n, aa, x, ab, ac, ad int32
	var y, z, o, A, ae, p, af, ag int32
	var ah int64
	_, _ = U, Y
	k = 0
	B = m.G0
	b = B - 240
	m.G0 = b
	q = -1
	r = k
	s = k
	c = k
f:
	if q == 1 {
		f = r
		g = s
		goto g
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 172
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	l = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	f = C
	g = b + 176
g:
	if f != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 14530
	if l4 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ad = int32(m.ExcTag)
	ah = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ad == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	Fn95(m, w, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, _consts[1])) = ab
	m.G0 = b + 240
	return x
i:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(X)+164))
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if f != 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 14538
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 216
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = 15358
	n = Fn22911(m, 83387520)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	x = n
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 14531
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+100))
	d = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l4, F)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 14534
	if d == 0 {
		u = c
		goto n
	}
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if 4294967293 < uint32(N+-1777) {
		v = d
		e = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	h = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if h != 0 {
		v = h
		e = h
		goto d
	}
	u = h
n:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = u
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	i = Fn19924(m, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 14536
	if i != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	S = Fn2165(m, i, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 14537
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 196
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 15358
	j = Fn22911(m, 83387520)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	x = j
	goto c
k:
	y = int32(ah)
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(y+4)))
	o = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if A == 0 {
		goto e
	}
	if b == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if ae == b {
		goto p
	}
	p = 0
q:
	if p != 0 {
		af = *(*int32)(unsafe.Add(a, uint32(b)+236))
		q = p
		r = z
		s = g
		c = af
		goto f
	}
	Fn95(m, o, z)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	p = A
	goto q
}
func Fn20410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, s, b, t, c, u, v, w, x, y, z, A, B, C, j, D int32
	var k, d, E, F, G, H, I, e, J, K, L, N, O, P, g, Q int32
	var R, h, S, T, U, V, W, X, l, Y, n, Z, aa, ab, i, o int32
	var ac, ad, f, ae, af, ag, p, ah, ai, aj, ak, al, am int32
	var q int64
	_ = ac
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 77120432766980
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if l2 == r {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if c == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if w&-2 == 1552 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if base.B2i32(z&-2 == 1548) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17959
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if C&-2 == 1548 {
		k = c
		goto f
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
	k = j
f:
	d = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17961
	if d == 0 {
		goto b
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+100))
	e = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17963
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		g = E
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if uint32(N+-1) < 2 {
		g = e
		goto d
	}
	O = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = O
d:
	Q = Fn11852(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = Q
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17970
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 65979287601152
	f = Fn22911(m, 83387520)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[1])) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	p = *(*int32)(unsafe.Add(a, _consts[287]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 17971
	if l1 == af {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17972
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah+ai<<3)+144))
	m.T0[aj].(func(*base.Module, int32, int32, int32, int32, int32))(m, l1, o, f, p, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = al
	m.G0 = b + 48
	return
b:
	Fn22909(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17969
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+16))
	if X&-2 == 1552 {
		n = c
		goto h
	}
	l = Fn25607(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	n = l
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aa = Fn11881(m, n, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	i = aa
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17964
	h = Fn22911(m, 82587408)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17965
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	Fn1610(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17966
	Fn22925(m, h)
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
func Fn20903(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	a := m.M
	var o, p, b, q, j, k, r, e, s, c, t, u, v, w, x, y int32
	var z, l, i, A, g, B, C, D, E, F, d, G, H, I, J, K int32
	var L, h, N, O, P, Q, R, S, T int32
	var f, n float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 180137
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if l3 == o {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180138
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	e = Fn20479(m, l3, k, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180139
	c = Fn22911(m, 83119808)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180140
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn13868(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180141
	Fn13873(m, c, float64(12), float64(0))
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180142
	Fn13873(m, c, l2, float64(0))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180143
	f = base.F64_convert_i32_s(r)
	Fn13873(m, c, l2, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180144
	Fn13873(m, c, float64(12), f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180145
	n = base.F64_mul(f, float64(0.5))
	Fn13873(m, c, float64(0), n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180146
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180147
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	i = Fn12086(m, e, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180149
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	g = Fn12079(m, i, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180151
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+120))
	m.T0[E].(func(*base.Module, int32, int32))(m, g, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180152
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn12007(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180153
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180154
	Fn12013(m, d, l2, float64(0))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180155
	Fn12015(m, d, float64(12), float64(0))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180156
	Fn12015(m, d, float64(0), n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180157
	Fn12015(m, d, float64(12), f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180158
	Fn12015(m, d, l2, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180159
	h = Fn12079(m, e, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180161
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+120))
	m.T0[Q].(func(*base.Module, int32, int32))(m, h, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = S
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
a:
	return
}
func Fn21174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, D, b, q, r, s, E, F, g, t, c, d, h, G, H, i int32
	var I, J, K, L, j, N, O, k, P, Q, R, S, T, U, V, u int32
	var W, v, w, X, e, Y, Z, aa, l, ab, ac, ad, ae, x, af, y int32
	var ag, ah, ai, aj, ak, z, A, n, B, C, al, o, am, f, an int32
	var ao int64
	_ = ad
	p = 0
	D = m.G0
	b = D - 208
	m.G0 = b
	q = -1
	r = p
	s = p
e:
	if q == 1 {
		c = r
		d = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 3
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F
	g = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	t = b + 8
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	c = E
	d = b + 184
f:
	if c != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 5950
	h = Fn21175(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 5952
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	if h != 0 {
		goto i
	}
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	an = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, _consts[1])) = an
	m.G0 = b + 208
	return f
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto j
a:
	ak = int32(m.ExcTag)
	ao = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ak == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return 0
m:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 5960
	ai = Fn21168(m, l1, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = ai
	goto c
h:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(V)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if c != 1 {
		goto n
	}
	W = 0
	v = *(*int32)(unsafe.Add(a, _consts[288]))
	*(*int32)(unsafe.Add(a, _consts[288])) = W
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 5962
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v
	w = Fn1583(m, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 5963
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = w
	e = Fn22911(m, 82569200)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 5964
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	Fn1584(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 5965
	aa = *(*int32)(unsafe.Add(a, _consts[289]))
	l = Fn1572(m, e, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 5967
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	if l != 0 {
		goto o
	}
	Fn22909(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
i:
	i = Fn5061(m, h, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 5954
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i
	if i != 0 {
		goto p
	}
	Fn22909(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
p:
	K = Fn5022(m, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	if K != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 5955
	j = Fn21176(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 5957
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = j
	if j != 0 {
		goto r
	}
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 5961
	T = Fn21170(m, l1, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = T
	goto c
r:
	k = Fn5061(m, j, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 5959
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	if k != 0 {
		goto s
	}
	Fn22909(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
s:
	R = Fn5022(m, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto m
	}
	f = 0
	goto c
n:
	Fn95(m, u, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
o:
	ad = Fn1572(m, l, w)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 5968
	x = Fn1573(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 5969
	Fn21082(m, x)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = y
	goto c
k:
	z = int32(ao)
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(z+4)))
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	B = b + 8
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if C == 0 {
		goto d
	}
	if B == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if al == B {
		goto t
	}
	o = 0
u:
	if o != 0 {
		goto v
	}
	Fn95(m, n, A)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	q = o
	r = A
	s = d
	goto e
d:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	o = C
	goto u
}
func Fn21335(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, w, b, x, j, y, z, c, A, e, B, C, D, E, p, F int32
	var q, G, d, k, r, f, H, I, J, K, s, L, t, N, g, O int32
	var P, Q, h, R, S, T, l, U, V, W, i, X, Y, Z, n, u int32
	var aa, ab, ac, v, ad, ae, af, ag, ah int32
	_, _, _, _, _ = P, S, Y, ab, ae
	o = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 182098023415810
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == o {
		goto b
	}
	y = Fn3474(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if y != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42399
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42400
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = Fn3618(m, c, A+-1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42402
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if E&-2 == 738 {
		q = e
		goto e
	}
	p = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	q = p
e:
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if G < l1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42406
	if d == 0 {
		goto b
	}
	k = d
g:
	r = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if r < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42407
	f = Fn3618(m, k, r+-1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42409
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if K&-2 == 738 {
		t = f
		goto h
	}
	s = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	t = s
h:
	N = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if N <= l1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42410
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42411
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	P = Fn3624(m, g, O+-1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42412
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42413
	R = *(*int32)(unsafe.Add(a, uint32(h)+16))
	S = Fn3624(m, h, R+-1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 42414
	l = Fn21368(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42415
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+8))
	W = *(*int32)(unsafe.Add(a, _consts[290]))
	if V != W {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42416
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42417
	X = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Y = Fn3624(m, i, X+-1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42406
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n != 0 {
		k = n
		goto g
	}
b:
	Fn22909(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = ag
	m.G0 = b + 32
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42418
	v = Fn2054(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42420
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if c == 0 {
		goto b
	}
	ae = Fn3413(m, c, v)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42403
	u = Fn2054(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42405
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if d == 0 {
		goto b
	}
	ab = Fn3413(m, d, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn21610(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, s, b, t, o, u, v, w, x, y, z, l, f, A, B, k int32
	var C, e, D, q, E, F, G, g, H, I, J, h, K, L, N, n int32
	var O, P, Q, R, S, T, U, V int32
	var i, j, c, d, W, X, Y, Z, aa, r float32
	_ = D
	p = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 94204
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if l1 == p {
		goto h
	}
	i = *(*float32)(unsafe.Add(a, uint32(l1)+20))
	j = *(*float32)(unsafe.Add(a, uint32(l1)+16))
	c = *(*float32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*float32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if o == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94205
	Fn21603(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94206
	Fn21606(m, l0, o)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94207
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn21600(m, l0, d, c, base.F32_sub(j, d), base.F32_sub(i, c))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94208
	Fn21607(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94209
	Fn21608(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if 4294967293 < uint32(z+-1) {
		f = 0
		goto b
	}
	l = 1
	W = *(*float32)(unsafe.Add(a, uint32(l1)+40))
	if base.F32_gt(W, float32(0)) != 0 {
		f = l
		goto b
	}
	X = *(*float32)(unsafe.Add(a, uint32(l1)+44))
	if base.F32_gt(X, float32(0)) != 0 {
		f = l
		goto b
	}
	Y = *(*float32)(unsafe.Add(a, uint32(l1)+48))
	if base.F32_gt(Y, float32(0)) != 0 {
		f = l
		goto b
	}
	Z = *(*float32)(unsafe.Add(a, uint32(l1)+52))
	if base.F32_gt(Z, float32(0)) != 0 {
		f = l
		goto b
	}
	aa = *(*float32)(unsafe.Add(a, uint32(l1)+56))
	f = base.F32_gt(aa, float32(0))
b:
	if f == 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if A != 0 {
		goto j
	}
	r = *(*float32)(unsafe.Add(a, uint32(l1)+40))
	if base.F32_eq(r, float32(-1)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94211
	Fn21590(m, l0, r)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if k == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94212
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn21604(m, l0, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	D = base.B2i32(e == -1)
	if e == -1 {
		goto m
	}
	q = 15
	if e&q == q {
		goto n
	}
m:
	if e == -1 {
		g = e
		goto e
	}
	if e&8 == 0 {
		g = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94215
	Fn21597(m, l0, j, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94216
	Fn21598(m, l0, j, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = G
e:
	if g == -1 {
		h = g
		goto f
	}
	if g&4 == 0 {
		h = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94218
	Fn21597(m, l0, d, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94219
	Fn21598(m, l0, d, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = J
f:
	if h == -1 {
		n = h
		goto g
	}
	if h&2 == 0 {
		n = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94221
	Fn21597(m, l0, d, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94222
	Fn21598(m, l0, j, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = N
g:
	if n == -1 {
		goto c
	}
	if n&1 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 94224
	Fn21597(m, l0, d, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94225
	Fn21598(m, l0, j, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 94227
	Fn21605(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94228
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn21595(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = U
	m.G0 = b + 32
	return
h:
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
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94229
	Fn21602(m, l0, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 94226
	Fn21600(m, l0, d, c, base.F32_sub(j, d), base.F32_sub(i, c))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn21993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, v, f, w, d, x, y, z, g, A, B, h, C int32
	var e, D, i, E, F, j, G, H, k, I, J, l, K, L, n, N int32
	var c, O, P, Q, R, S, T, U, p, V, W, X int32
	var q int64
	var o, r, Y, Z float32
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 893241528418309
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = *(*int32)(unsafe.Add(a, _consts[291]))
	f = Fn22769(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207975
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207977
	d = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+100))
	g = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207978
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 207979
	o = *(*float32)(unsafe.Add(a, uint32(g)+20))
	B = *(*int32)(unsafe.Add(a, _consts[292]))
	h = Fn22523(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207981
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	e = Fn22729(m, h, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207982
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	i = Fn22911(m, 83472760)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207983
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Fn21865(m, i, e, o, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207984
	j = Fn22911(m, 83472760)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207985
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	Fn21865(m, j, e, o, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207986
	k = Fn22911(m, 83472760)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207987
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	Fn21865(m, k, e, o, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 207988
	l = Fn22911(m, 83490080)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207989
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	r = float32(0)
	Fn22236(m, l, 5, r, float32(4), r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207990
	n = Fn22237(m, l, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207991
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	c = Fn22911(m, 83491128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207992
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn22249(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207993
	Fn22244(m, c, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207994
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn22244(m, c, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207995
	Fn22244(m, c, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207996
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Fn22244(m, c, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 207997
	Fn22244(m, c, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207998
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if c == p {
		goto b
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = W
	Y = *(*float32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = V
	Z = *(*float32)(unsafe.Add(a, uint32(c)+24))
	*(*float32)(unsafe.Add(a, uint32(c)+24)) = base.F32_add(Y, Z)
	m.G0 = b + 48
	return c
a:
	return 0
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
}
func Fn22157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, v, f, w, d, x, y, z, g, A, B, h, C int32
	var e, D, i, E, F, j, G, H, k, I, J, l, K, L, n, N int32
	var c, O, P, Q, R, S, T, U, p, V, W, X int32
	var q int64
	var o, r, Y, Z float32
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 893348902600709
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = *(*int32)(unsafe.Add(a, _consts[291]))
	f = Fn22769(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208000
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208002
	d = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+100))
	g = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208003
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 208004
	o = *(*float32)(unsafe.Add(a, uint32(g)+20))
	B = *(*int32)(unsafe.Add(a, _consts[292]))
	h = Fn22523(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208006
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	e = Fn22729(m, h, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208007
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	i = Fn22911(m, 83472760)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208008
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Fn21865(m, i, e, o, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208009
	j = Fn22911(m, 83472760)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208010
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	Fn21865(m, j, e, o, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208011
	k = Fn22911(m, 83472760)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208012
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	Fn21865(m, k, e, o, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 208013
	l = Fn22911(m, 83490080)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208014
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	r = float32(0)
	Fn22236(m, l, 5, r, float32(4), r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208015
	n = Fn22237(m, l, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208016
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	c = Fn22911(m, 83491128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208017
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn22249(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208018
	Fn22244(m, c, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208019
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn22244(m, c, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208020
	Fn22244(m, c, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Fn22244(m, c, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 208022
	Fn22244(m, c, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208023
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if c == p {
		goto b
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = W
	Y = *(*float32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = V
	Z = *(*float32)(unsafe.Add(a, uint32(c)+24))
	*(*float32)(unsafe.Add(a, uint32(c)+24)) = base.F32_add(Y, Z)
	m.G0 = b + 48
	return c
a:
	return 0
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
}
func Fn23995(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, A, b, B, p, C, g, D, c, E, F, d, G, H, I, J int32
	var K, L, e, q, h, r, s, i, N, O, j, t, P, u, f, Q int32
	var R, k, S, T, l, U, n, V, v, W, X, w, Y, o, Z, x int32
	var aa, ab, ac int32
	var y int64
	_, _ = z, W
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 161709813661700
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	p = *(*int32)(unsafe.Add(a, _consts[293]))
	if p&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[293])) = p | 1
	Fn23996(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37653
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if l0 == 0 {
		goto b
	}
	g = Fn4073(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37655
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto b
	}
	c = Fn4107(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37656
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37657
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.B2i32(F != 0) == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37659
	d = Fn4100(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37660
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto g
	}
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37661
	if l2 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q < 1 {
		goto h
	}
	h = (l2 + 15) & -4
	r = q
	s = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37662
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37664
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	N = Fn1714(m, i, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto j
	}
	j = s
k:
	t = r + -1
	if t != 0 {
		h = h + 4
		r = t
		s = j
		goto i
	}
	if j != 0 {
		goto e
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37665
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	u = *(*int32)(unsafe.Add(a, _consts[294]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	f = Fn22911(m, 82569200)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37666
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1584(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37667
	k = Fn1572(m, f, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37669
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[295]))
	l = Fn1572(m, k, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37671
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	n = Fn1572(m, l, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37673
	if n == v {
		goto b
	}
	W = Fn1586(m, n, 39)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37674
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	w = Fn1573(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37675
	o = Fn24163(m, u, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37677
	if o == x {
		goto b
	}
	Fn22925(m, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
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
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = ab
	m.G0 = b + 32
	return
g:
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if uint32(J+-1) < 2 {
		e = d
		goto c
	}
	K = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
	goto c
j:
	j = 1
	goto k
}
func Fn24113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, w, b, x, j, k, l, y, n, z, h, A, g, B, C, D int32
	var E, o, i, d, c, F, G, H, I, J, p, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, q, Y, Z, aa, ab, ac, ad, r int32
	var ae, af, ag, ah, ai, e, s, aj, ak, al, am, t, u, an, f, ao int32
	_ = v
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 172464411770881
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, _consts[293]))
	if l&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[293])) = l | 1
	Fn23996(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40156
	n = 0
	Fn24093(m, l2, n, n, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 40157
	h = Fn24092(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40158
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40159
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40160
	B = Fn1708(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40161
	D = Fn1709(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 1 <= D {
		goto i
	}
	t = 0
j:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 40162
	if (base.B2i32(k < 4)|t)&1 != 0 {
		goto k
	}
	u = 89435048
l:
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	f = an
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = ao
	m.G0 = b + 32
	return f
a:
	return 0
m:
	t = base.B2i32(e != 0)
	goto j
h:
	am = *(*int32)(unsafe.Add(a, _consts[296]))
	f = am
	goto b
d:
	Fn22909(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	o = 0
	i = o
	d = o
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40163
	c = Fn24221(m, g, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40164
	G = Fn24222(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	switch k {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40171
	Y = Fn1928(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40172
	aa = Fn1929(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40173
	ac = Fn1927(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto t
	}
	r = d
u:
	e = r
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40161
	s = G + i
	aj = Fn1709(m, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj <= s {
		goto m
	}
	i = s
	d = e
	goto n
f:
	ai = *(*int32)(unsafe.Add(a, _consts[296]))
	f = ai
	goto b
e:
	ah = *(*int32)(unsafe.Add(a, _consts[296]))
	f = ah
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40174
	ae = Fn1930(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		e = d
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, _consts[296]))
	f = ag
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40168
	S = Fn1927(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40169
	U = Fn1929(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40170
	W = Fn1928(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto v
	}
	q = d
w:
	e = q
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40167
	P = Fn24095(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		e = d
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[296]))
	f = R
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40166
	L = Fn1931(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		e = d
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[296]))
	f = O
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40165
	I = Fn1924(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		e = d
		goto c
	}
	p = c + -178
	if 7 < uint32(p) {
		goto x
	}
	if int32(1)<<(uint(p)%32)&131 != 0 {
		e = d
		goto c
	}
x:
	K = *(*int32)(unsafe.Add(a, _consts[296]))
	f = K
	goto b
v:
	q = 1
	goto w
t:
	r = 1
	goto u
k:
	u = 89435044
	goto l
}
func Fn25357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bx, c, t, by, b, f, U, h, i, j, V, W, X, Y, Z, aa int32
	var bz, ab, u, ac, ad, ae, bA, af, bB, v, bC, bD, g, ag, k, ah int32
	var w, x, ai, aj, ak, al, am, an, bE, y, z, ao, A, ap, B, C int32
	var aq, ar, e, D, as, at, au, av, aw, ax, E, bF, F, ay, az, aA int32
	var aB, aC, bG, bH, aD, aE, bI, bJ, aF, aG, l, aH, bK, bL, bM, aI int32
	var bN, bO, aJ, bP, bQ, bR, bS, aK, bT, bU, aL, aM, bV, aN, G, bW int32
	var aO, bX, n, aP, bY, bZ, b0, aQ, b1, b2, aR, b3, b4, b5, b6, aS int32
	var b7, b8, aT, aU, b9, aV, H, I, ca, cb, cc, cd, ce, o, aW, cf int32
	var cg, ch, aX, ci, cj, aY, ck, cl, cm, cn, aZ, co, cp, a0, a1, cq int32
	var a2, a3, J, K, L, a4, N, a5, a6, a7, O, p, a8, P, a9, ba int32
	var cr, cs, ct, cu, q, bb, cv, cw, cx, bc, cy, cz, bd, cA, cB, cC int32
	var cD, be, cE, cF, bf, bg, cG, bh, Q, R, cH, cI, cJ, cK, cL, cM int32
	var r, bi, cN, cO, cP, bj, cQ, cR, bk, cS, cT, cU, cV, bl, cW, cX int32
	var bm, bn, cY, bo, bp, S, cZ, T, c0, c1, c2, c3, s, c4, c5, c6 int32
	var bq, c7, c8, br, c9, da, db, dc, bs, dd, de, bt, bu, df, bv, bw int32
	var d int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int64
	bx = m.G0
	c = bx - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if t != 0 {
		goto j
	}
	by = Fn25366(m, l0, l1)
	a = m.M
	d = by
a:
	m.G0 = c + 32
	return d
j:
	b = l0 + l1*28 + 64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	U = l1 * -11796480
	h = U + 5898240
	if t == 1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = j - i
	W = -11796479
	if W < V {
		goto k
	}
	X = W
l:
	Y = i + X
	Z = base.B2i32(Y != j)
	aa = 23592960
	bz = base.I32_div_u_s(Y-(j+Z), aa)
	ab = j + (bz+Z)*aa
	u = ab - i
	ac = 11796480
	if u < ac {
		goto m
	}
	ad = ac
n:
	ae = ab - (i + ad) + 23592959
	bA = base.I32_rem_u_s(ae, int32(23592960))
	af = bA - ae + u
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = c + 24
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bD = base.I32_div_s(af, int32(2))
	if af&-2 == 11796480 {
		goto o
	}
	g = bD
p:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	Fn25332(m, v, g)
	a = m.M
	ag = bB + h + g
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 65535 < k {
		goto c
	}
	if t != 2 {
		goto b
	}
	ah = g >> 31
	if uint32(g^ah-ah) <= 57 {
		goto c
	}
	w = c + 16
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ai = 0
	aj = 31
	ak = x >> (uint(aj) % 32)
	al = f >> (uint(aj) % 32)
	am = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(x^ak-ak)*base.I64_extend_i32_s(f^al-al)+32768) >> 16))
	if x^f < ai {
		goto q
	}
	an = am
r:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	Fn25332(m, w, ag)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = 65536 - bE
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ao = z >> 31
	A = z ^ ao - ao
	if 1 <= A {
		goto s
	}
	B = 2147483647
t:
	C = 0
	aq = y>>31 | 1
	if z < C {
		goto u
	}
	ar = aq
v:
	if ar < 0 {
		goto w
	}
	e = B
x:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	as = 0
	at = 31
	au = e >> (uint(at) % 32)
	av = D >> (uint(at) % 32)
	aw = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(e^au-au)*base.I64_extend_i32_s(D^av-av)+32768) >> 16))
	if e^D < as {
		goto y
	}
	ax = aw
z:
	E = 0
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = E - bF
	ay = 31
	az = e >> (uint(ay) % 32)
	aA = F >> (uint(ay) % 32)
	aB = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(e^az-az)*base.I64_extend_i32_s(F^aA-aA)+32768) >> 16))
	if e^F < E {
		goto A
	}
	aC = aB
B:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = bG + bH
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	aE = aD + aC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = bI + bJ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF
	aG = ax + aF
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
	l = c + 8
	aH = 0
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bK == aH {
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(b)))
	dh = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(bL+bM<<3+-8))) = dh
D:
	aN = 0
E:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aH)
	G = aN
F:
	if G != 0 {
		d = G
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bW<<(uint(aO)%32) - aG
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bX<<(uint(aO)%32) - aE
	n = c + 8
	aP = 0
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bY == aP {
		goto G
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	dj = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(bZ+b0<<3+-8))) = dj
H:
	aV = 0
I:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aP)
	H = aV
J:
	if H != 0 {
		d = H
		goto a
	}
	if l2 != 0 {
		d = 0
		goto a
	}
	I = c + 8
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	Fn25332(m, I, ca+h)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cb + cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cd + ce
	o = c + 8
	aW = 0
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cf == aW {
		goto K
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	dl = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(cg+ch<<3+-8))) = dl
L:
	a2 = 0
M:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aW)
	a3 = a2
N:
	d = a3
	goto a
b:
	S = c + 16
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	Fn25332(m, S, cZ+h)
	a = m.M
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(T)
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c0 + c1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c2 + c3
	s = c + 16
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if c4 == T {
		goto O
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)))
	ds = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(c5+c6<<3+-8))) = ds
P:
	bv = 0
Q:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(T)
	bw = bv
R:
	d = bw
	goto a
k:
	X = V
	goto l
m:
	ad = u
	goto n
o:
	g = -5898240 - U
	goto p
c:
	J = c + 16
	K = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a4 = k >> 31
	N = k ^ a4 - a4
	if 1 <= N {
		goto S
	}
	O = 2147483647
T:
	p = 0
	a8 = K>>31 | 1
	if L < p {
		goto U
	}
	P = a8
V:
	if k < 0 {
		goto W
	}
	a9 = P
X:
	if 0 < a9 {
		goto Y
	}
	ba = p - O
Z:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	Fn25332(m, J, ag)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cr + cs
	ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ct + cu
	q = c + 16
	bb = 0
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cv == bb {
		goto aa
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	do = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(cw+cx<<3+-8))) = do
ab:
	bh = 0
ac:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bb)
	Q = bh
ad:
	if Q != 0 {
		d = Q
		goto a
	}
	if l2 != 0 {
		d = 0
		goto a
	}
	R = c + 16
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = cH
	Fn25332(m, R, cI+h)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cJ + cK
	cL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cL + cM
	r = c + 16
	bi = 0
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cN == bi {
		goto ae
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(b)))
	dq = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(cO+cP<<3+-8))) = dq
af:
	bo = 0
ag:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bi)
	bp = bo
ah:
	d = bp
	goto a
q:
	an = ai - am
	goto r
s:
	ap = y >> 31
	dg = base.I64_div_u_s(base.I64_extend_i32_s(y^ap-ap)<<16+base.I64_extend_i32_u(int32(uint32(A)>>1)), base.I64_extend_i32_u(A))
	B = base.I32_wrap_i64(dg)
	goto t
u:
	ar = C - aq
	goto v
w:
	e = C - B
	goto x
y:
	ax = as - aw
	goto z
A:
	aC = E - aB
	goto B
C:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aI) <= uint32(bN) {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJ = bO + aI<<3
	bP = *(*int32)(unsafe.Add(a, uint32(aJ+-8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 2 < uint32(bP-bQ+1) {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aJ+-4)))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(bR-bS+1) < 3 {
		G = 0
		goto F
	}
d:
	aK = Fn25358(m, b, 1)
	a = m.M
	if aK != 0 {
		aN = aK
		goto E
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	di = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(bU+aL<<3))) = di
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(bT+aL))) = uint8(aM)
	bV = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV + aM
	goto D
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aQ) <= uint32(b1) {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aR = b2 + aQ<<3
	b3 = *(*int32)(unsafe.Add(a, uint32(aR+-8)))
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 2 < uint32(b3-b4+1) {
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aR+-4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(b5-b6+1) < 3 {
		H = 0
		goto J
	}
e:
	aS = Fn25358(m, b, 1)
	a = m.M
	if aS != 0 {
		aV = aS
		goto I
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	dk = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b8+aT<<3))) = dk
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(b7+aT))) = uint8(aU)
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b9 + aU
	goto H
K:
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aX) <= uint32(ci) {
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aY = cj + aX<<3
	ck = *(*int32)(unsafe.Add(a, uint32(aY+-8)))
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 2 < uint32(ck-cl+1) {
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aY+-4)))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(cm-cn+1) < 3 {
		a3 = 0
		goto N
	}
f:
	aZ = Fn25358(m, b, 1)
	a = m.M
	if aZ != 0 {
		a2 = aZ
		goto M
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	dm = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(cp+a0<<3))) = dm
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(co+a0))) = uint8(a1)
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cq + a1
	goto L
S:
	a5 = 31
	a6 = L >> (uint(a5) % 32)
	a7 = K >> (uint(a5) % 32)
	dn = base.I64_div_s(base.I64_extend_i32_s(L^a6-a6)*base.I64_extend_i32_s(K^a7-a7)+base.I64_extend_i32_u(int32(uint32(N)>>1)), base.I64_extend_i32_u(N))
	O = base.I32_wrap_i64(dn)
	goto T
U:
	P = p - a8
	goto V
W:
	a9 = p - P
	goto X
Y:
	ba = O
	goto Z
aa:
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bc) <= uint32(cy) {
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = cz + bc<<3
	cA = *(*int32)(unsafe.Add(a, uint32(bd+-8)))
	cB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 2 < uint32(cA-cB+1) {
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bd+-4)))
	cD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(cC-cD+1) < 3 {
		Q = 0
		goto ad
	}
g:
	be = Fn25358(m, b, 1)
	a = m.M
	if be != 0 {
		bh = be
		goto ac
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	dp = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(cF+bf<<3))) = dp
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(cE+bf))) = uint8(bg)
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cG + bg
	goto ab
ae:
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bj) <= uint32(cQ) {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bk = cR + bj<<3
	cS = *(*int32)(unsafe.Add(a, uint32(bk+-8)))
	cT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 2 < uint32(cS-cT+1) {
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bk+-4)))
	cV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(cU-cV+1) < 3 {
		bp = 0
		goto ah
	}
h:
	bl = Fn25358(m, b, 1)
	a = m.M
	if bl != 0 {
		bo = bl
		goto ag
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	dr = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(cX+bm<<3))) = dr
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(cW+bm))) = uint8(bn)
	cY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cY + bn
	goto af
O:
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bq) <= uint32(c7) {
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	br = c8 + bq<<3
	c9 = *(*int32)(unsafe.Add(a, uint32(br+-8)))
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 2 < uint32(c9-da+1) {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(br+-4)))
	dc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(db-dc+1) < 3 {
		bw = 0
		goto R
	}
i:
	bs = Fn25358(m, b, 1)
	a = m.M
	if bs != 0 {
		bv = bs
		goto Q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	de = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	dt = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(de+bt<<3))) = dt
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(dd+bt))) = uint8(bu)
	df = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = df + bu
	goto P
}
